package main

import (
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// managedCheckout gives Codex a detached checkout of the selected commit.
// A dirty or missing managed worktree is left in place and bypassed.
func (a *App) managedCheckout(id, source, sha string) (string, error) {
	a.worktreeMu.Lock()
	defer a.worktreeMu.Unlock()

	if filepath.Base(id) != id || (len(sha) != 40 && len(sha) != 64) {
		return "", errors.New("invalid repository pin")
	}
	if _, err := hex.DecodeString(sha); err != nil {
		return "", errors.New("invalid repository commit")
	}
	root := filepath.Join(a.dataDir, "worktrees")
	if err := os.MkdirAll(root, 0700); err != nil {
		return "", err
	}
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	list, err := gitCommand(source, "worktree", "list", "--porcelain", "-z").Output()
	if err != nil {
		return "", errors.New("cannot read registered worktrees from the imported repository")
	}
	registered := make(map[string]bool)
	for _, field := range strings.Split(string(list), "\x00") {
		if path, ok := strings.CutPrefix(field, "worktree "); ok {
			registered[path] = true
		}
	}

	base := filepath.Join(root, id+"-"+sha[:12])
	for index := 0; ; index++ {
		path := base
		if index > 0 {
			path = fmt.Sprintf("%s-%d", base, index)
		}
		info, err := os.Lstat(path)
		if err == nil {
			if registered[path] && info.IsDir() && verifyManagedCheckout(path, sha) == nil {
				return path, nil
			}
			continue
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		if registered[path] {
			continue
		}
		if _, err := git(source, "worktree", "add", "--detach", path, sha); err != nil {
			return "", fmt.Errorf("could not check out pinned commit %.12s: %w", sha, err)
		}
		if err := verifyManagedCheckout(path, sha); err != nil {
			return "", err
		}
		return path, nil
	}
}

func verifyManagedCheckout(path, sha string) error {
	actual, err := inspectCheckout(path, true)
	if err != nil {
		return err
	}
	if actual.Path != path || actual.Commit != sha || actual.Branch != "detached HEAD" {
		return errors.New("the incident worktree no longer matches the pinned commit")
	}
	if actual.Status != "clean" {
		return errors.New("the incident worktree has local changes. Start a new incident to reopen the pinned commit")
	}
	return nil
}
