package main

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

var safeRemoteName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]*$`)
var safeSCPRemote = regexp.MustCompile(`^[A-Za-z0-9._-]+@[A-Za-z0-9._-]+:[A-Za-z0-9._/-]+$`)

func networkGit(path string, args ...string) error {
	base := []string{"-c", "core.hooksPath=/dev/null", "-c", "core.fsmonitor=false", "-c", "protocol.ext.allow=never", "-c", "credential.helper=", "-c", "core.sshCommand=/usr/bin/ssh -o BatchMode=yes", "-C", path}
	cmd := exec.Command("git", append(base, args...)...)
	blocked := map[string]bool{"GIT_SSH": true, "GIT_SSH_COMMAND": true, "GIT_ASKPASS": true, "SSH_ASKPASS": true, "GIT_EXEC_PATH": true, "GIT_CONFIG_COUNT": true, "GIT_CONFIG_PARAMETERS": true, "GIT_PROTOCOL": true}
	env := make([]string, 0, len(os.Environ())+4)
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if !blocked[key] {
			env = append(env, entry)
		}
	}
	cmd.Env = append(env, "GIT_TERMINAL_PROMPT=0", "GIT_ASKPASS=/usr/bin/false", "GIT_LFS_SKIP_SMUDGE=1", "GIT_SSH_COMMAND=/usr/bin/ssh -o BatchMode=yes")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git %s failed: %w", args[0], err)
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

func (a *App) SyncRepository(id string) (Repository, error) {
	a.mu.Lock()
	var repo Repository
	var index int
	for i, r := range a.config.Repositories {
		if r.ID == id {
			repo = r
			index = i
			break
		}
	}
	a.mu.Unlock()
	if repo.ID == "" {
		return Repository{}, errors.New("repository not found")
	}
	source := repo.Path
	if repo.SourcePath != "" {
		source = repo.SourcePath
	}
	remotes, err := git(source, "remote")
	if err != nil {
		return Repository{}, errors.New("cannot list repository remotes")
	}
	list := strings.Fields(remotes)
	remote := ""
	for _, candidate := range list {
		if candidate == "origin" {
			remote = "origin"
			break
		}
	}
	if remote == "" && len(list) == 1 {
		remote = list[0]
	}
	if remote == "" {
		return Repository{}, errors.New("repository needs exactly one remote or an origin remote")
	}
	if !safeRemoteName.MatchString(remote) {
		return Repository{}, errors.New("unsupported remote name")
	}
	remoteURL, err := git(source, "remote", "get-url", remote)
	if err != nil || !allowedRemote(remoteURL) {
		return Repository{}, errors.New("remote URL must use HTTPS, SSH, or an absolute local path")
	}
	if err := networkGit(source, "fetch", "--no-recurse-submodules", remote); err != nil {
		return Repository{}, err
	}
	// Fetch updates remote refs only. The selected worktree and pinned SHA stay fixed.
	a.mu.Lock()
	defer a.mu.Unlock()
	if index >= len(a.config.Repositories) || a.config.Repositories[index].ID != id {
		return Repository{}, errors.New("repository changed while fetching")
	}
	repo = a.config.Repositories[index]
	repo.Status = "fetched " + remote + "; pinned commit unchanged"
	a.config.Repositories[index] = repo
	if err := a.saveLocked(); err != nil {
		return Repository{}, err
	}
	return repo, nil
}

func (a *App) RestoreRepository(id string) (Repository, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.incident != nil {
		return Repository{}, errors.New("end the active incident before changing repository selection")
	}
	for i, r := range a.config.Repositories {
		if r.ID == id {
			path := r.Path
			if r.SourcePath != "" {
				path = r.SourcePath
			}
			current, err := inspectRepo(path)
			if err != nil {
				return Repository{}, err
			}
			current.ID = id
			a.config.Repositories[i] = current
			return current, a.saveLocked()
		}
	}
	return Repository{}, errors.New("repository not found")
}

func (a *App) PullRepository(id string) (Repository, error) {
	a.mu.Lock()
	if a.incident != nil {
		a.mu.Unlock()
		return Repository{}, errors.New("end the active incident before pulling")
	}
	var r Repository
	for _, item := range a.config.Repositories {
		if item.ID == id {
			r = item
			break
		}
	}
	a.mu.Unlock()
	if r.ID == "" {
		return Repository{}, errors.New("repository not found")
	}
	path := r.Path
	if r.SourcePath != "" {
		path = r.SourcePath
	}
	current, err := inspectRepo(path)
	if err != nil {
		return Repository{}, err
	}
	if current.Status != "clean" || current.Branch == "detached HEAD" {
		return Repository{}, errors.New("pull requires a clean, checked-out branch in the imported repository")
	}
	remoteURL, err := git(path, "remote", "get-url", "origin")
	if err != nil || !allowedRemote(remoteURL) {
		return Repository{}, errors.New("origin must use HTTPS, SSH, or an absolute local path")
	}
	if err := networkGit(path, "pull", "--rebase", "--no-recurse-submodules", "origin", current.Branch); err != nil {
		return Repository{}, err
	}
	updated, err := inspectRepo(path)
	if err != nil {
		return Repository{}, err
	}
	updated.ID = id
	a.mu.Lock()
	defer a.mu.Unlock()
	for i, item := range a.config.Repositories {
		if item.ID == id {
			// A managed pin stays fixed until the user explicitly restores or pins again.
			if item.SourcePath != "" {
				item.Status = "source branch updated; pinned commit unchanged"
				a.config.Repositories[i] = item
				return item, a.saveLocked()
			}
			a.config.Repositories[i] = updated
			return updated, a.saveLocked()
		}
	}
	return Repository{}, errors.New("repository changed during pull")
}
