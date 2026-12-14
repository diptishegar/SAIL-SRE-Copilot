package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testGit(t *testing.T, path string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", path}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestRepositoryImportAndPinnedRef(t *testing.T) {
	root := t.TempDir()
	repo := filepath.Join(root, "example")
	if err := os.Mkdir(repo, 0700); err != nil {
		t.Fatal(err)
	}
	testGit(t, repo, "init")
	testGit(t, repo, "config", "user.name", "Test")
	testGit(t, repo, "config", "user.email", "test@example.invalid")
	testGit(t, repo, "config", "commit.gpgsign", "false")
	file := filepath.Join(repo, "service.txt")
	if err := os.WriteFile(file, []byte("v1"), 0600); err != nil {
		t.Fatal(err)
	}
	testGit(t, repo, "add", ".")
	testGit(t, repo, "commit", "-m", "initial")
	first := testGit(t, repo, "rev-parse", "HEAD")
	testGit(t, repo, "tag", "v1")
	if err := os.WriteFile(file, []byte("v2"), 0600); err != nil {
		t.Fatal(err)
	}
	testGit(t, repo, "commit", "-am", "next")
	app := &App{dataDir: filepath.Join(root, "data"), config: appConfig{Repositories: []Repository{}}}
	if err := os.MkdirAll(app.dataDir, 0700); err != nil {
		t.Fatal(err)
	}
	imported, err := app.AddRepository(repo)
	if err != nil {
		t.Fatal(err)
	}
	if imported.Commit == first {
		t.Fatal("expected current HEAD")
	}
	pinned, err := app.SetRepositoryRef(imported.ID, "v1")
	if err != nil {
		t.Fatal(err)
	}
	if pinned.Commit != first || pinned.Path == imported.Path || pinned.SourcePath != imported.Path {
		t.Fatalf("wrong pinned worktree: %+v", pinned)
	}
	data, err := os.ReadFile(filepath.Join(pinned.Path, "service.txt"))
	if err != nil || string(data) != "v1" {
		t.Fatalf("wrong version in worktree: %q, %v", data, err)
	}
	original, _ := os.ReadFile(file)
	if string(original) != "v2" {
		t.Fatal("source worktree was modified")
	}
	if err := os.WriteFile(filepath.Join(pinned.Path, "scratch.txt"), []byte("keep this work"), 0600); err != nil {
		t.Fatal(err)
	}
	repaired, err := app.SetRepositoryRef(imported.ID, "v1")
	if err != nil || repaired.Commit != first || repaired.Path == pinned.Path {
		t.Fatalf("repinning did not bypass the dirty managed checkout: %+v %v", repaired, err)
	}
	if got, err := os.ReadFile(filepath.Join(pinned.Path, "scratch.txt")); err != nil || string(got) != "keep this work" {
		t.Fatalf("repinning changed local work: %q %v", got, err)
	}
	reused, err := app.SetRepositoryRef(imported.ID, "v1")
	if err != nil || reused.Path != repaired.Path {
		t.Fatalf("repinning did not reuse the clean worktree: %+v %v", reused, err)
	}
}

func TestCodexProtocolSmoke(t *testing.T) {
	if os.Getenv("SAIL_CODEX_SMOKE") != "1" && os.Getenv("SURAJ_CODEX_SMOKE") != "1" {
		t.Skip("set SAIL_CODEX_SMOKE=1 for installed Codex integration")
	}
	root := t.TempDir()
	app := &App{dataDir: root}
	models, err := app.ListModels()
	if app.codex != nil {
		defer app.codex.close()
	}
	if err != nil {
		t.Fatal(err)
	}
	if len(models) == 0 {
		t.Fatal("Codex returned no selectable models")
	}
	t.Logf("Codex App Server returned %d models with isolated MCP configuration", len(models))
	repo := filepath.Join(app.dataDir, "synthetic-repo")
	if err := os.Mkdir(repo, 0700); err != nil {
		t.Fatal(err)
	}
	testGit(t, repo, "init")
	testGit(t, repo, "config", "user.name", "Test")
	testGit(t, repo, "config", "user.email", "test@example.invalid")
	testGit(t, repo, "config", "commit.gpgsign", "false")
	if err := os.WriteFile(filepath.Join(repo, "README.md"), []byte("Synthetic service fixture.\n"), 0600); err != nil {
		t.Fatal(err)
	}
	testGit(t, repo, "add", ".")
	testGit(t, repo, "commit", "-m", "fixture")
	app.config = appConfig{Repositories: []Repository{}, Agents: []Agent{{Name: "Generic SRE"}}, DefaultAgent: "Generic SRE", HistoryDir: filepath.Join(root, "incidents")}
	imported, err := app.AddRepository(repo)
	if err != nil {
		t.Fatal(err)
	}
	readme := filepath.Join(repo, "README.md")
	if err := os.WriteFile(readme, []byte("A newer version of the fixture.\n"), 0600); err != nil {
		t.Fatal(err)
	}
	testGit(t, repo, "commit", "-am", "move the imported HEAD")
	if err := os.WriteFile(readme, []byte("Unsaved fixture edit.\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "untracked.txt"), []byte("Untracked fixture.\n"), 0600); err != nil {
		t.Fatal(err)
	}
	sourceStatus := testGit(t, repo, "status", "--porcelain")
	sourceHead := testGit(t, repo, "rev-parse", "HEAD")
	model := models[0].ID
	for _, candidate := range models {
		if candidate.IsDefault {
			model = candidate.ID
		}
	}
	t.Logf("Selected model %s", model)
	if _, err := app.StartIncident("Synthetic service", imported.ID, model, "low"); err != nil {
		t.Fatal(err)
	}
	incident := app.GetState().ActiveIncident
	if incident.PinnedCommit != imported.Commit || incident.PinnedPath == imported.Path {
		t.Fatalf("incident did not pin the imported version in its own checkout: %+v", incident)
	}
	if text, err := os.ReadFile(filepath.Join(incident.PinnedPath, "README.md")); err != nil || string(text) != "Synthetic service fixture.\n" {
		t.Fatalf("incident has wrong source: %q %v", text, err)
	}
	if got := testGit(t, repo, "status", "--porcelain"); got != sourceStatus {
		t.Fatalf("starting an incident changed the imported checkout: %s", got)
	}
	if got := testGit(t, repo, "rev-parse", "HEAD"); got != sourceHead {
		t.Fatalf("starting an incident changed source HEAD: %s", got)
	}
	events := make(chan string, 16)
	app.codex.onEvent = func(kind, value, threadID string) {
		if threadID != "" && threadID != incident.ThreadID {
			return
		}
		if kind == "delta" || kind == "error" || kind == "done" {
			events <- kind + ":" + value
		}
	}
	if err := app.SendMessage("On a live call, the synthetic service is returning HTTP 503. Its Kubernetes pod is api-0 in namespace demo. What should I check first?"); err != nil {
		t.Fatal(err)
	}
	deadline := time.After(60 * time.Second)
	var response strings.Builder
	for {
		select {
		case event := <-events:
			if strings.HasPrefix(event, "error:") {
				t.Fatal(event)
			}
			if strings.HasPrefix(event, "delta:") {
				response.WriteString(strings.TrimPrefix(event, "delta:"))
			}
			if strings.HasPrefix(event, "done:") {
				answer := strings.TrimSpace(response.String())
				if !strings.HasPrefix(answer, "## ") || !strings.Contains(answer, "```") || len(strings.Fields(answer)) > 120 {
					t.Fatalf("expected a concise live reply with a heading and command block, got %q", answer)
				}
				t.Logf("Codex streamed a live reply for the synthetic incident (%d words)\n%s", len(strings.Fields(answer)), answer)
				return
			}
		case <-deadline:
			t.Fatal("timed out waiting for Codex turn")
		}
	}
}
