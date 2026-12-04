package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type IncidentRecord struct {
	ID           string `json:"id"`
	Project      string `json:"project"`
	RepoID       string `json:"repoId"`
	PinnedCommit string `json:"pinnedCommit"`
	PinnedPath   string `json:"pinnedPath"`
	Model        string `json:"model"`
	Effort       string `json:"effort"`
	StartedAt    string `json:"startedAt"`
	EndedAt      string `json:"endedAt,omitempty"`
}

func (a *App) loadHistory() {
	b, err := os.ReadFile(filepath.Join(a.dataDir, "history.json"))
	if err != nil {
		a.history = []IncidentRecord{}
		return
	}
	var records []IncidentRecord
	if json.Unmarshal(b, &records) == nil {
		a.history = records
	} else {
		a.history = []IncidentRecord{}
	}
}

func (a *App) closeStaleHistory() {
	changed := false
	for i := range a.history {
		if a.history[i].EndedAt == "" {
			a.history[i].EndedAt = time.Now().UTC().Format(time.RFC3339)
			changed = true
		}
	}
	if changed {
		_ = a.saveHistoryLocked()
	}
}

func (a *App) saveHistoryLocked() error {
	b, err := json.MarshalIndent(a.history, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(a.dataDir, "history.json.tmp")
	if err := os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(a.dataDir, "history.json"))
}

func (a *App) ListIncidents() []IncidentRecord {
	a.mu.Lock()
	defer a.mu.Unlock()
	result := make([]IncidentRecord, len(a.history))
	copy(result, a.history)
	return result
}

func (a *App) endIncidentLocked() {
	if a.incident == nil {
		return
	}
	for i := len(a.history) - 1; i >= 0; i-- {
		if a.history[i].ID == a.incident.ID && a.history[i].EndedAt == "" {
			a.history[i].EndedAt = time.Now().UTC().Format(time.RFC3339)
			break
		}
	}
	_ = a.saveHistoryLocked()
}

// migrateSurajData copies only settings and imported agent instructions. Existing
// worktree paths stay in place because moving a registered worktree is unsafe.
func migrateSurajData(oldDir, newDir string) error {
	newConfig := filepath.Join(newDir, "config.json")
	if _, err := os.Stat(newConfig); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	b, err := os.ReadFile(filepath.Join(oldDir, "config.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var cfg appConfig
	if err := json.Unmarshal(b, &cfg); err != nil {
		return err
	}
	oldAgentDir := filepath.Join(oldDir, "agents") + string(filepath.Separator)
	newAgentDir := filepath.Join(newDir, "agents")
	for i, ag := range cfg.Agents {
		if !strings.HasPrefix(ag.Path, oldAgentDir) {
			continue
		}
		info, err := os.Lstat(ag.Path)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		content, err := os.ReadFile(ag.Path)
		if err != nil {
			continue
		}
		if err := os.MkdirAll(newAgentDir, 0700); err != nil {
			return err
		}
		dest := filepath.Join(newAgentDir, newID()+".md")
		if err := os.WriteFile(dest, content, 0600); err != nil {
			return err
		}
		cfg.Agents[i].Path = dest
	}
	encoded, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp := newConfig + ".tmp"
	if err := os.WriteFile(tmp, encoded, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, newConfig)
}
