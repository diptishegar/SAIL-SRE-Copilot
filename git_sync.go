package main

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

var safeRemoteName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]*$`)
var safeSCPRemote = regexp.MustCompile(`^[A-Za-z0-9._-]+@[A-Za-z0-9._-]+:[A-Za-z0-9._/-]+$`)

func networkGit(path string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	base := []string{"-c", "core.hooksPath=/dev/null", "-c", "core.fsmonitor=false", "-c", "protocol.ext.allow=never", "-c", "credential.helper=", "-c", "core.sshCommand=/usr/bin/ssh -o BatchMode=yes", "-C", path}
	cmd := exec.CommandContext(ctx, "git", append(base, args...)...)
	cmd.WaitDelay = 2 * time.Second
	blocked := map[string]bool{"GIT_SSH": true, "GIT_SSH_COMMAND": true, "GIT_ASKPASS": true, "SSH_ASKPASS": true, "GIT_EXEC_PATH": true, "GIT_CONFIG_COUNT": true, "GIT_CONFIG_PARAMETERS": true, "GIT_PROTOCOL": true}
	env := make([]string, 0, len(os.Environ())+4)
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if !blocked[key] {
			env = append(env, entry)
		}
	}
	cmd.Env = append(env, "GIT_TERMINAL_PROMPT=0", "GIT_ASKPASS=/usr/bin/false", "GIT_LFS_SKIP_SMUDGE=1", "GIT_SSH_COMMAND=/usr/bin/ssh -o BatchMode=yes")
	if output, err := cmd.CombinedOutput(); err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return errors.New("Git fetch timed out after one minute")
		}
		// Git can include remote URLs and credentials in errors.
		message := strings.ToLower(string(output))
		switch {
		case strings.Contains(message, "host key verification failed"):
			return errors.New("Git fetch failed because SSH could not verify the remote host key")
		case strings.Contains(message, "permission denied"), strings.Contains(message, "authentication failed"), strings.Contains(message, "could not read username"):
			return errors.New("Git fetch could not authenticate to the remote")
		case strings.Contains(message, "couldn't find remote ref"):
			return errors.New("Git fetch could not find the upstream branch")
		case strings.Contains(message, "could not resolve"), strings.Contains(message, "failed to connect"), strings.Contains(message, "connection timed out"):
			return errors.New("Git fetch could not reach the remote")
		default:
			return fmt.Errorf("git %s failed: %w", args[0], err)
		}
	}
	return nil
}

func allowedRemote(raw string) bool {
	if strings.ContainsAny(raw, "\x00\n\r\t ") {
		return false
	}
	if safeSCPRemote.MatchString(raw) {
		return true
	}
	if filepath.IsAbs(raw) {
		return true
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	switch u.Scheme {
	case "https", "ssh":
		return u.Host != ""
	case "file":
		return u.Host == "" && filepath.IsAbs(u.Path)
	default:
		return false
	}
}

func defaultRemote(source string) (string, error) {
	remotes, err := git(source, "remote")
	if err != nil {
		return "", errors.New("cannot list repository remotes")
	}
	list := strings.Fields(remotes)
	for _, candidate := range list {
		if candidate == "origin" {
			return candidate, nil
		}
	}
	if len(list) == 1 {
		return list[0], nil
	}
	return "", errors.New("repository needs exactly one remote or an origin remote")
}

func fetchRepository(source, remote string, refs ...string) error {
	if !safeRemoteName.MatchString(remote) {
		return errors.New("unsupported remote name")
	}
	remoteURL, err := git(source, "remote", "get-url", remote)
	if err != nil || !allowedRemote(remoteURL) {
		return errors.New("remote URL must use HTTPS, SSH, or an absolute local path")
	}
	return networkGit(source, append([]string{"fetch", "--no-recurse-submodules", remote}, refs...)...)
}

func (a *App) SyncRepository(id string) (Repository, error) {
	a.repositoryMu.Lock()
	defer a.repositoryMu.Unlock()
	a.mu.Lock()
	defer a.mu.Unlock()
	for i, repo := range a.config.Repositories {
		if repo.ID != id {
			continue
		}
		a.mu.Unlock()
		remote, err := defaultRemote(repo.source())
		if err == nil {
			err = fetchRepository(repo.source(), remote)
		}
		a.mu.Lock()
		if err != nil {
			return Repository{}, err
		}
		repo.Status = "fetched " + remote
		return a.updateRepositoryLocked(i, repo)
	}
	return Repository{}, errors.New("repository not found")
}

func (a *App) RestoreRepository(id string) (Repository, error) {
	a.repositoryMu.Lock()
	defer a.repositoryMu.Unlock()
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.incident != nil {
		return Repository{}, errors.New("end the active incident before changing repository selection")
	}
	for i, repo := range a.config.Repositories {
		if repo.ID != id {
			continue
		}
		current, err := inspectRepo(repo.source())
		if err != nil {
			return Repository{}, err
		}
		current.ID = id
		return a.updateRepositoryLocked(i, current)
	}
	return Repository{}, errors.New("repository not found")
}

func (a *App) PullRepository(id string) (Repository, error) {
	a.repositoryMu.Lock()
	defer a.repositoryMu.Unlock()
	a.mu.Lock()
	if a.incident != nil {
		a.mu.Unlock()
		return Repository{}, errors.New("end the active incident before pulling")
	}
	var repo Repository
	var index int
	for i, item := range a.config.Repositories {
		if item.ID == id {
			repo, index = item, i
			break
		}
	}
	a.mu.Unlock()
	if repo.ID == "" {
		return Repository{}, errors.New("repository not found")
	}
	updated, err := pullSourceBranch(repo.source())
	if err != nil {
		return Repository{}, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if repo.SourcePath != "" {
		repo.Status = "source branch updated"
		return a.updateRepositoryLocked(index, repo)
	}
	updated.ID = id
	return a.updateRepositoryLocked(index, updated)
}

func pullSourceBranch(path string) (Repository, error) {
	current, err := inspectRepo(path)
	if err != nil {
		return Repository{}, err
	}
	if current.Branch == "detached HEAD" {
		return Repository{}, errors.New("check out a branch in the imported repository before pulling. If a rebase is in progress, finish or abort it in Git")
	}
	changes, err := git(path, "status", "--porcelain=v1", "--untracked-files=no", "--ignore-submodules=none")
	if err != nil {
		return Repository{}, err
	}
	if changes != "" {
		return Repository{}, errors.New("commit or stash changes to tracked files in the imported checkout before pulling")
	}
	remote, _ := git(path, "config", "--get", "branch."+current.Branch+".remote")
	upstreamRef, _ := git(path, "config", "--get", "branch."+current.Branch+".merge")
	var forkPoint string
	if remote == "" || upstreamRef == "" {
		remote, err = defaultRemote(path)
		if err != nil {
			return Repository{}, err
		}
		upstreamRef = "refs/heads/" + current.Branch
	} else {
		forkPoint, _ = git(path, "merge-base", "--fork-point", "@{upstream}", current.Commit)
	}
	if !strings.HasPrefix(upstreamRef, "refs/heads/") || gitCommand(path, "check-ref-format", upstreamRef).Run() != nil {
		return Repository{}, errors.New("the imported branch must track an upstream branch")
	}
	if err := fetchRepository(path, remote, upstreamRef); err != nil {
		return Repository{}, err
	}
	upstream, err := git(path, "rev-parse", "--verify", "FETCH_HEAD^{commit}")
	if err != nil {
		return Repository{}, err
	}
	branch, err := git(path, "branch", "--show-current")
	if err != nil || branch != current.Branch {
		return Repository{}, errors.New("the imported branch changed during fetch. Retry on the intended branch")
	}
	head, err := git(path, "rev-parse", "HEAD")
	if err != nil || head != current.Commit {
		return Repository{}, errors.New("the imported HEAD changed during fetch. Retry on the intended commit")
	}
	base, err := git(path, "merge-base", head, upstream)
	if err != nil {
		return Repository{}, errors.New("the imported branch and its upstream have no common history")
	}
	replayBase := upstream
	if forkPoint != "" && gitCommand(path, "merge-base", "--is-ancestor", forkPoint, upstream).Run() != nil {
		replayBase = forkPoint
	}
	switch {
	case base == head:
		if _, err := git(path, "merge", "--ff-only", "--no-autostash", "--no-overwrite-ignore", upstream); err != nil {
			return Repository{}, err
		}
	case base != upstream || replayBase != upstream:
		args := []string{"rebase", "--no-autostash", "--no-update-refs", upstream}
		if replayBase != upstream {
			args = []string{"rebase", "--no-autostash", "--no-update-refs", "--onto", upstream, replayBase}
		}
		if err := protectLocalFiles(path, head, upstream, replayBase); err != nil {
			return Repository{}, err
		}
		if _, err := git(path, args...); err != nil {
			return Repository{}, fmt.Errorf("%w\nIf Git paused the rebase, resolve it or abort it in the imported checkout", err)
		}
	}
	return inspectRepo(path)
}

// Git rebase may overwrite ignored files when switching commits.
func protectLocalFiles(path, head, upstream, replayBase string) error {
	local, err := gitCommand(path, "ls-files", "--others", "--directory", "--no-empty-directory", "-z").Output()
	if err != nil {
		return fmt.Errorf("cannot check local files before rebasing: %w", err)
	}
	if len(local) == 0 {
		return nil
	}
	incoming, err := gitCommand(path, "diff", "--name-only", "--diff-filter=A", "--no-renames", "-z", head, upstream, "--").Output()
	if err != nil {
		return fmt.Errorf("cannot check incoming paths before rebasing: %w", err)
	}
	replayed, err := gitCommand(path, "log", "--format=", "--name-only", "--diff-filter=A", "--no-renames", "-z", replayBase+".."+head, "--").Output()
	if err != nil {
		return fmt.Errorf("cannot check replayed paths before rebasing: %w", err)
	}
	ignoreCase, _ := git(path, "config", "--bool", "core.ignorecase")
	normalize := func(name string) string {
		if ignoreCase == "true" {
			name = strings.ToLower(name)
		}
		return strings.TrimSuffix(name, "/")
	}
	locals := strings.Split(strings.TrimSuffix(string(local), "\x00"), "\x00")
	files := make(map[string]bool, len(locals))
	for i, name := range locals {
		locals[i] = normalize(name)
		files[locals[i]] = true
	}
	sort.Strings(locals)
	for _, name := range strings.Split(string(incoming)+string(replayed), "\x00") {
		if name == "" {
			continue
		}
		name = normalize(name)
		prefix := name + "/"
		i := sort.SearchStrings(locals, prefix)
		if i < len(locals) && strings.HasPrefix(locals[i], prefix) {
			return fmt.Errorf("rebase would overwrite local files under %q. Move them before pulling", name)
		}
		for part := name; part != "."; part = filepath.Dir(part) {
			if files[part] {
				return fmt.Errorf("rebase would overwrite local files at %q. Move them before pulling", part)
			}
		}
	}
	return nil
}
