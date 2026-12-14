package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"
)

type IncidentRecord struct {
	ID           string `json:"id"`
	Title        string `json:"title,omitempty"`
	Project      string `json:"project"`
	RepoID       string `json:"repoId"`
	PinnedCommit string `json:"pinnedCommit"`
	PinnedPath   string `json:"pinnedPath"`
	Model        string `json:"model"`
	Effort       string `json:"effort"`
	StartedAt    string `json:"startedAt"`
	EndedAt      string `json:"endedAt,omitempty"`
}

type SavedMessage struct {
	Role string `json:"role"`
	Text string `json:"text"`
}
type IncidentPage struct {
	IncidentRecord
	Messages []SavedMessage `json:"messages"`
}

func (a *App) historyDir() string {
	if a.config.HistoryDir != "" {
		return a.config.HistoryDir
	}
	if os.Getenv("SAIL_DATA_DIR") != "" {
		return filepath.Join(a.dataDir, "incidents")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Dustbin", "SAIL Incidents")
}
func (a *App) HistoryDirectory() string { a.mu.Lock(); defer a.mu.Unlock(); return a.historyDir() }
func (a *App) SetHistoryDirectory(path string) error {
	path = strings.TrimSpace(path)
	if !filepath.IsAbs(path) {
		return errors.New("choose an absolute folder")
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	info, err := os.Stat(resolved)
	if err != nil || !info.IsDir() {
		return errors.New("choose an existing folder")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	old := a.historyDir()
	if old == resolved {
		return nil
	}
	if err := os.MkdirAll(resolved, 0700); err != nil {
		return err
	}
	for _, r := range a.history {
		b, err := os.ReadFile(filepath.Join(old, r.ID+".json"))
		if err != nil {
			continue
		}
		if _, err := os.Stat(filepath.Join(resolved, r.ID+".json")); err == nil {
			return errors.New("destination already contains an incident with the same ID")
		}
		if err := os.WriteFile(filepath.Join(resolved, r.ID+".json"), b, 0600); err != nil {
			return err
		}
	}
	a.config.HistoryDir = resolved
	if err := a.saveLocked(); err != nil {
		return err
	}
	for _, r := range a.history {
		_ = os.Remove(filepath.Join(old, r.ID+".json"))
	}
	return nil
}
func (a *App) pagePath(id string) string { return filepath.Join(a.historyDir(), id+".json") }
func (a *App) savePageLocked(page IncidentPage) error {
	if err := os.MkdirAll(a.historyDir(), 0700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(page, "", "  ")
	if err != nil {
		return err
	}
	tmp := a.pagePath(page.ID) + ".tmp"
	if err := os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, a.pagePath(page.ID))
}
func (a *App) ReadIncidentPage(id string) (IncidentPage, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, r := range a.history {
		if r.ID == id {
			b, err := os.ReadFile(a.pagePath(id))
			if err != nil {
				return IncidentPage{}, err
			}
			var p IncidentPage
			err = json.Unmarshal(b, &p)
			return p, err
		}
	}
	return IncidentPage{}, errors.New("incident not found")
}
func (a *App) SaveIncidentMessages(id string, messages []SavedMessage) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.incident == nil || a.incident.ID != id {
		return errors.New("incident is no longer active")
	}
	for _, r := range a.history {
		if r.ID == id {
			return a.savePageLocked(IncidentPage{IncidentRecord: r, Messages: messages})
		}
	}
	return errors.New("incident not found")
}
func (a *App) DeleteIncident(id string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.incident != nil && a.incident.ID == id {
		return errors.New("end the active incident before deleting its page")
	}
	for i, r := range a.history {
		if r.ID == id {
			if err := os.Remove(a.pagePath(id)); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			previous := a.history
			a.history = slices.Delete(slices.Clone(previous), i, i+1)
			if err := a.saveHistoryLocked(); err != nil {
				a.history = previous
				return fmt.Errorf("saved chat removed. Retry to update the history index. %w", err)
			}
			return nil
		}
	}
	return errors.New("incident not found")
}

func (a *App) loadHistory() {
	b, err := os.ReadFile(filepath.Join(a.dataDir, "history.json"))
	if err != nil {
		a.history = []IncidentRecord{}
		_ = os.WriteFile(filepath.Join(a.dataDir, "incident-pages-migrated"), []byte("1"), 0600)
		return
	}
	var records []IncidentRecord
	if json.Unmarshal(b, &records) == nil {
		a.history = records
	} else {
		a.history = []IncidentRecord{}
	}
	marker := filepath.Join(a.dataDir, "incident-pages-migrated")
	if _, err := os.Stat(marker); errors.Is(err, os.ErrNotExist) {
		_ = os.MkdirAll(a.historyDir(), 0700)
		for _, r := range a.history {
			if _, err := os.Stat(a.pagePath(r.ID)); errors.Is(err, os.ErrNotExist) {
				_ = a.savePageLocked(IncidentPage{IncidentRecord: r, Messages: []SavedMessage{}})
			}
		}
		_ = os.WriteFile(marker, []byte("1"), 0600)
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
	result := make([]IncidentRecord, 0, len(a.history))
	for _, r := range a.history {
		if _, err := os.Stat(a.pagePath(r.ID)); err == nil {
			result = append(result, r)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].StartedAt > result[j].StartedAt })
	return result
}

func (a *App) endIncidentLocked() {
	if a.incident == nil {
		return
	}
	for i := len(a.history) - 1; i >= 0; i-- {
		if a.history[i].ID == a.incident.ID && a.history[i].EndedAt == "" {
			a.history[i].EndedAt = time.Now().UTC().Format(time.RFC3339)
			if b, err := os.ReadFile(a.pagePath(a.history[i].ID)); err == nil {
				var p IncidentPage
				if json.Unmarshal(b, &p) == nil {
					p.IncidentRecord = a.history[i]
					_ = a.savePageLocked(p)
				}
			}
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
