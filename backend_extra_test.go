package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSafeSyncPinsRemoteCommitWithoutChangingSource(t *testing.T) {
	root := t.TempDir()
	remote := filepath.Join(root, "remote.git")
	source := filepath.Join(root, "source")
	if err := os.Mkdir(remote, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(source, 0700); err != nil {
		t.Fatal(err)
	}
	testGit(t, remote, "init", "--bare")
	testGit(t, source, "init", "-b", "main")
	testGit(t, source, "config", "user.name", "Test")
	testGit(t, source, "config", "user.email", "test@example.invalid")
	testGit(t, source, "config", "commit.gpgsign", "false")
	file := filepath.Join(source, "service.txt")
	if err := os.WriteFile(file, []byte("v1"), 0600); err != nil {
		t.Fatal(err)
	}
	testGit(t, source, "add", ".")
	testGit(t, source, "commit", "-m", "v1")
	first := testGit(t, source, "rev-parse", "HEAD")
	testGit(t, source, "remote", "add", "origin", remote)
	testGit(t, source, "push", "-u", "origin", "main")
	app := &App{dataDir: filepath.Join(root, "data"), config: appConfig{Repositories: []Repository{}}}
	if err := os.MkdirAll(app.dataDir, 0700); err != nil {
		t.Fatal(err)
	}
	imported, err := app.AddRepository(source)
	if err != nil {
		t.Fatal(err)
	}
	notes := filepath.Join(source, "notes.txt")
	if err := os.WriteFile(notes, []byte("local notes"), 0600); err != nil {
		t.Fatal(err)
	}
	publisher := filepath.Join(root, "publisher")
	testGit(t, root, "clone", "-b", "main", remote, publisher)
	testGit(t, publisher, "config", "user.name", "Test")
	testGit(t, publisher, "config", "user.email", "test@example.invalid")
	testGit(t, publisher, "config", "commit.gpgsign", "false")
	if err := os.WriteFile(filepath.Join(publisher, "service.txt"), []byte("v2"), 0600); err != nil {
		t.Fatal(err)
	}
	testGit(t, publisher, "commit", "-am", "v2")
	second := testGit(t, publisher, "rev-parse", "HEAD")
	testGit(t, publisher, "push", "origin", "main")
	synced, err := app.SyncRepository(imported.ID)
	if err != nil {
		t.Fatal(err)
	}
	if synced.Commit != first || synced.Path != imported.Path {
		t.Fatal("fetch changed selected worktree or pinned SHA")
	}
	if got := testGit(t, source, "rev-parse", "origin/main"); got != second {
		t.Fatal("fetch did not update the upstream ref")
	}
	if got := testGit(t, source, "rev-parse", "HEAD"); got != first {
		t.Fatal("source HEAD changed")
	}
	pinned, err := app.SetRepositoryRef(imported.ID, first)
	if err != nil {
		t.Fatal(err)
	}
	if pinned.Commit != first || pinned.SourcePath != imported.Path {
		t.Fatalf("wrong remote pin: %+v", pinned)
	}
	content, err := os.ReadFile(filepath.Join(pinned.Path, "service.txt"))
	if err != nil || string(content) != "v1" {
		t.Fatalf("wrong pinned content %q: %v", content, err)
	}
	old, err := os.ReadFile(file)
	if err != nil || string(old) != "v1" {
		t.Fatal("source worktree was modified")
	}
	if _, err := app.PullRepository(imported.ID); err != nil {
		t.Fatal(err)
	}
	if got := testGit(t, source, "rev-parse", "HEAD"); got != second {
		t.Fatal("pull did not update source branch")
	}
	if current, err := app.CurrentRepository(); err != nil || current.Commit != first || current.Path != pinned.Path {
		t.Fatalf("pin changed after pull: %+v %v", current, err)
	}
	restored, err := app.RestoreRepository(imported.ID)
	if err != nil || restored.Path != imported.Path || restored.Commit != second || restored.SourcePath != "" || restored.Status != "untracked files" {
		t.Fatalf("restore failed: %+v %v", restored, err)
	}
	if content, err := os.ReadFile(notes); err != nil || string(content) != "local notes" {
		t.Fatalf("pull or restore changed untracked notes: %q, %v", content, err)
	}
	testGit(t, source, "reset", "--keep", first)
	restored, err = app.RestoreRepository(imported.ID)
	if err != nil || restored.Commit != first {
		t.Fatalf("restore failed to refresh an already selected source checkout: %+v %v", restored, err)
	}

	// The local branch and its tracked upstream can have different names.
	testGit(t, source, "remote", "rename", "origin", "team")
	testGit(t, source, "branch", "-m", "local")
	testGit(t, source, "add", "notes.txt")
	testGit(t, source, "commit", "-m", "local notes")
	local := testGit(t, source, "rev-parse", "HEAD")
	ignore := filepath.Join(source, "ignored.txt")
	if err := os.WriteFile(ignore, []byte("ignored local data"), 0600); err != nil {
		t.Fatal(err)
	}
	testGit(t, source, "config", "core.excludesFile", filepath.Join(root, "excludes"))
	if err := os.WriteFile(filepath.Join(root, "excludes"), []byte("ignored.txt\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(publisher, "ignored.txt"), []byte("from upstream"), 0600); err != nil {
		t.Fatal(err)
	}
	testGit(t, publisher, "add", "-f", "ignored.txt")
	testGit(t, publisher, "commit", "-m", "track ignored path")
	upstream := testGit(t, publisher, "rev-parse", "HEAD")
	testGit(t, publisher, "push", "origin", "main")
	if _, err := app.PullRepository(imported.ID); err == nil || !strings.Contains(err.Error(), "would overwrite local files") {
		t.Fatalf("pull failed to detect ignored file collision: %v", err)
	}
	if content, err := os.ReadFile(ignore); err != nil || string(content) != "ignored local data" {
		t.Fatalf("pull changed ignored local data: %q %v", content, err)
	}
	if got := testGit(t, source, "rev-parse", "HEAD"); got != local {
		t.Fatal("collision changed source HEAD")
	}
	if err := os.Rename(ignore, filepath.Join(source, "saved-local.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("local tracked edit"), 0600); err != nil {
		t.Fatal(err)
	}
	testGit(t, source, "add", "service.txt")
	dirty := testGit(t, source, "status", "--porcelain")
	if _, err := app.PullRepository(imported.ID); err == nil || !strings.Contains(err.Error(), "tracked files") {
		t.Fatalf("pull should preserve staged edits: %v", err)
	}
	if got := testGit(t, source, "status", "--porcelain"); got != dirty {
		t.Fatal("pull changed the source index")
	}
	testGit(t, source, "restore", "--staged", "--worktree", "service.txt")
	updated, err := app.PullRepository(imported.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Commit == local || updated.Branch != "local" || testGit(t, source, "rev-parse", "HEAD^") != upstream {
		t.Fatalf("local commit was not rebased onto the configured upstream: %+v", updated)
	}
	if data, err := os.ReadFile(filepath.Join(source, "saved-local.txt")); err != nil || string(data) != "ignored local data" {
		t.Fatalf("rebase changed unrelated untracked files: %q %v", data, err)
	}
}

func TestIncidentPagesFollowFilesAndDelete(t *testing.T) {
	root := t.TempDir()
	app := &App{dataDir: root, config: appConfig{HistoryDir: filepath.Join(root, "incidents")}, incident: &Incident{ID: "abc"}, history: []IncidentRecord{{ID: "abc", Title: "Example", StartedAt: "2026-12-13T09:00:00Z"}}}
	if err := app.savePageLocked(IncidentPage{IncidentRecord: app.history[0]}); err != nil {
		t.Fatal(err)
	}
	if err := app.SaveIncidentMessages("abc", []SavedMessage{{Role: "user", Text: "check"}, {Role: "assistant", Text: "step"}}); err != nil {
		t.Fatal(err)
	}
	page, err := app.ReadIncidentPage("abc")
	if err != nil || len(page.Messages) != 2 {
		t.Fatalf("saved page: %+v %v", page, err)
	}
	if err := app.DeleteIncident("abc"); err == nil {
		t.Fatal("deleted the active incident")
	}
	app.StopIncident()
	if err := app.DeleteIncident("abc"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(app.pagePath("abc")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("deleted page remains on disk: %v", err)
	}
	app.loadHistory()
	if len(app.history) != 0 || len(app.ListIncidents()) != 0 {
		t.Fatal("deleted incident returned after reloading history")
	}
	app.history = []IncidentRecord{page.IncidentRecord}
	if err := app.savePageLocked(page); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(app.pagePath("abc")); err != nil {
		t.Fatal(err)
	}
	if len(app.ListIncidents()) != 0 {
		t.Fatal("manually deleted page still listed")
	}
	if err := app.DeleteIncident("abc"); err != nil {
		t.Fatal(err)
	}
	if len(app.history) != 0 {
		t.Fatal("delete kept metadata")
	}
}

func TestMigrationCopiesSettingsAndAgentsWithoutDeletingLegacy(t *testing.T) {
	root := t.TempDir()
	oldDir := filepath.Join(root, "Suraj")
	newDir := filepath.Join(root, "SAIL")
	if err := os.MkdirAll(filepath.Join(oldDir, "agents"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(newDir, 0700); err != nil {
		t.Fatal(err)
	}
	oldAgent := filepath.Join(oldDir, "agents", "incident.md")
	if err := os.WriteFile(oldAgent, []byte("Generic synthetic instructions"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg := appConfig{Agents: []Agent{{Name: "Imported", Path: oldAgent}}, DefaultAgent: "Imported"}
	b, _ := json.Marshal(cfg)
	if err := os.WriteFile(filepath.Join(oldDir, "config.json"), b, 0600); err != nil {
		t.Fatal(err)
	}
	if err := migrateSurajData(oldDir, newDir); err != nil {
		t.Fatal(err)
	}
	migrated, err := os.ReadFile(filepath.Join(newDir, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	var got appConfig
	if err := json.Unmarshal(migrated, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Agents) != 1 || !strings.HasPrefix(got.Agents[0].Path, filepath.Join(newDir, "agents")) {
		t.Fatalf("agent path not migrated: %+v", got.Agents)
	}
	if content, err := os.ReadFile(got.Agents[0].Path); err != nil || string(content) != "Generic synthetic instructions" {
		t.Fatal("agent content not copied")
	}
	if _, err := os.Stat(oldAgent); err != nil {
		t.Fatal("legacy agent was removed")
	}
	if err := migrateSurajData(oldDir, newDir); err != nil {
		t.Fatal(err)
	}
	again, _ := os.ReadFile(filepath.Join(newDir, "config.json"))
	if !bytes.Equal(migrated, again) {
		t.Fatal("migration was not idempotent")
	}
}

func TestReplayRevealsSegmentsProgressively(t *testing.T) {
	app := &App{}
	app.incident = &Incident{ID: "synthetic-active"}
	if _, err := app.LoadReplayTranscript("[00:01] Operator: synthetic evidence"); err == nil {
		t.Fatal("loaded replay into an active incident")
	}
	app.incident = nil
	state, err := app.LoadReplayTranscript("[00:01] Operator: Requests are slow\n[00:04] Engineer: Check gateway latency\n[00:08] Operator: Final fix was a cache restart")
	if err != nil || state.Total != 3 || state.Next != 1 {
		t.Fatalf("unexpected replay state: %+v %v", state, err)
	}
	first, err := app.NextReplaySegment()
	if err != nil {
		t.Fatal(err)
	}
	if first.Timestamp != "00:01" || first.Speaker != "Operator" || strings.Contains(first.Text, "Final fix") {
		t.Fatalf("future segment leaked: %+v", first)
	}
	if _, err := app.NextReplaySegment(); err == nil {
		t.Fatal("advanced before pending segment was sent")
	}
	app.mu.Lock()
	app.transcript = ""
	app.replay.Pending = false
	app.mu.Unlock()
	second, err := app.NextReplaySegment()
	if err != nil || second.Index != 2 || strings.Contains(second.Text, "Final fix") {
		t.Fatalf("wrong second segment: %+v %v", second, err)
	}
}

type captureWriteCloser struct{ bytes.Buffer }

func (w *captureWriteCloser) Close() error { return nil }

func TestCodexServerDeclinesUnexpectedCommandAndMCPRequests(t *testing.T) {
	w := &captureWriteCloser{}
	s := &codexServer{in: w, pending: make(map[int]chan rpcReply), closed: make(chan struct{}), onEvent: func(string, string, string) {}}
	requests := "{\"id\":1,\"method\":\"item/commandExecution/requestApproval\",\"params\":{}}\n{\"id\":2,\"method\":\"mcpServer/tool/call\",\"params\":{}}\n"
	s.readLoop(strings.NewReader(requests))
	dec := json.NewDecoder(bytes.NewReader(w.Bytes()))
	for id := 1; id <= 2; id++ {
		var response struct {
			ID     int `json:"id"`
			Result struct {
				Decision string `json:"decision"`
			} `json:"result"`
		}
		if err := dec.Decode(&response); err != nil {
			t.Fatal(err)
		}
		if response.ID != id || response.Result.Decision != "decline" {
			t.Fatalf("request was not denied: %+v", response)
		}
	}
}
