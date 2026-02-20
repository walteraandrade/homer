package tui

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/waltervargas/homer/internal/analyzer"
	"github.com/waltervargas/homer/internal/config"
	"github.com/waltervargas/homer/internal/db"
	gitpkg "github.com/waltervargas/homer/internal/git"
	"github.com/waltervargas/homer/internal/narrator"
	"github.com/waltervargas/homer/internal/watcher"
)

func setupTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dir := t.TempDir()
	database, err := db.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	return database
}

func setupTestRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	repo, err := gogit.PlainInit(dir, false)
	if err != nil {
		t.Fatalf("init repo: %v", err)
	}

	wt, err := repo.Worktree()
	if err != nil {
		t.Fatalf("worktree: %v", err)
	}

	f, err := os.Create(filepath.Join(dir, "README.md"))
	if err != nil {
		t.Fatalf("create file: %v", err)
	}
	f.WriteString("# test")
	f.Close()

	if _, err := wt.Add("README.md"); err != nil {
		t.Fatalf("git add: %v", err)
	}

	_, err = wt.Commit("initial commit", &gogit.CommitOptions{
		Author: &object.Signature{
			Name:  "test",
			Email: "test@test.com",
			When:  time.Now(),
		},
	})
	if err != nil {
		t.Fatalf("commit: %v", err)
	}

	return dir
}

func setupTestModel(t *testing.T) Model {
	t.Helper()
	repoPath := setupTestRepo(t)
	database := setupTestDB(t)

	cfg := config.Config{
		Projects: []config.ProjectConfig{
			{Path: repoPath, Name: "test-project"},
		},
	}

	m := NewModel(cfg, database)
	return m
}

type mockNarrator struct {
	narrateFn func(ctx context.Context, input narrator.NarrativeInput) (narrator.NarrativeOutput, error)
}

func (n *mockNarrator) Narrate(ctx context.Context, input narrator.NarrativeInput) (narrator.NarrativeOutput, error) {
	return n.narrateFn(ctx, input)
}

func TestInitProjectReturnsMsg(t *testing.T) {
	m := setupTestModel(t)

	cmd := m.initProject(0)
	msg := cmd()

	pMsg, ok := msg.(ProjectInitializedMsg)
	if !ok {
		t.Fatalf("expected ProjectInitializedMsg, got %T", msg)
	}

	if pMsg.ProjectID == 0 {
		t.Error("expected non-zero project ID")
	}
	if pMsg.Repo == nil {
		t.Error("expected non-nil repo")
	}
	if pMsg.ProjectIndex != 0 {
		t.Errorf("expected ProjectIndex 0, got %d", pMsg.ProjectIndex)
	}
}

func TestProjectInitializedSetsFields(t *testing.T) {
	m := setupTestModel(t)

	repo, _ := gitpkg.OpenRepo(m.projects[0].cfg.Path)

	msg := ProjectInitializedMsg{
		ProjectIndex: 0,
		ProjectID:    42,
		Repo:         repo,
	}

	model, _ := m.Update(msg)
	updated := model.(Model)

	if updated.projects[0].projectID != 42 {
		t.Errorf("projectID = %d, want 42", updated.projects[0].projectID)
	}
	if updated.projects[0].repo == nil {
		t.Error("repo should be set")
	}
}

func TestPersistCommitsMsg(t *testing.T) {
	m := setupTestModel(t)

	projectID, err := db.UpsertProject(m.database, "test", m.projects[0].cfg.Path)
	if err != nil {
		t.Fatalf("upsert project: %v", err)
	}
	m.projects[0].projectID = projectID

	commits := []gitpkg.CommitInfo{
		{Hash: "abc123", Author: "dev", Message: "first", Branch: "main", Timestamp: time.Now()},
		{Hash: "def456", Author: "dev", Message: "second", Branch: "main", Timestamp: time.Now()},
	}

	cmd := m.persistCommits(0, commits)
	msg := cmd()

	pMsg, ok := msg.(CommitsPersistedMsg)
	if !ok {
		t.Fatalf("expected CommitsPersistedMsg, got %T", msg)
	}

	if len(pMsg.Commits) != 2 {
		t.Errorf("expected 2 commits, got %d", len(pMsg.Commits))
	}

	proj, err := db.GetProjectByPath(m.database, m.projects[0].cfg.Path)
	if err != nil {
		t.Fatalf("get project: %v", err)
	}
	if proj.LastCommitHash != "def456" {
		t.Errorf("last commit hash = %q, want %q", proj.LastCommitHash, "def456")
	}
}

func TestAnalyzeCommitsMsg(t *testing.T) {
	m := setupTestModel(t)

	projectID, _ := db.UpsertProject(m.database, "test", m.projects[0].cfg.Path)
	m.projects[0].projectID = projectID

	now := time.Now()
	commits := []gitpkg.CommitInfo{
		{Hash: "aaa", Author: "dev", Message: "one", Branch: "main", Timestamp: now},
		{Hash: "bbb", Author: "dev", Message: "two", Branch: "main", Timestamp: now.Add(5 * time.Minute)},
		{Hash: "ccc", Author: "dev", Message: "three", Branch: "main", Timestamp: now.Add(10 * time.Minute)},
	}

	cmd := m.analyzeCommits(0, commits)
	msg := cmd()

	uMsg, ok := msg.(UnitsReadyMsg)
	if !ok {
		t.Fatalf("expected UnitsReadyMsg, got %T", msg)
	}

	if len(uMsg.Units) != 1 {
		t.Fatalf("expected 1 unit, got %d", len(uMsg.Units))
	}
	if uMsg.Units[0].Type != analyzer.TypeBurst {
		t.Errorf("expected burst, got %s", uMsg.Units[0].Type)
	}
}

func TestNarrateUnitSuccess(t *testing.T) {
	m := setupTestModel(t)

	projectID, _ := db.UpsertProject(m.database, "test", m.projects[0].cfg.Path)
	m.projects[0].projectID = projectID
	m.narrator = &narrator.Heuristic{}

	now := time.Now()
	unit := analyzer.NarrativeUnit{
		Type:            analyzer.TypeSingle,
		Title:           "test commit",
		Commits:         []gitpkg.CommitInfo{{Hash: "abc12345", Author: "dev", Message: "test commit", Branch: "main", Timestamp: now}},
		FirstCommitHash: "abc12345",
		LastCommitHash:  "abc12345",
		StartedAt:       now,
		EndedAt:         now,
	}

	cmd := m.narrateUnit(0, unit, nil)
	msg := cmd()

	nMsg, ok := msg.(NarrationDoneMsg)
	if !ok {
		t.Fatalf("expected NarrationDoneMsg, got %T", msg)
	}

	if nMsg.Entry.ID == 0 {
		t.Error("expected non-zero entry ID")
	}
	if nMsg.Entry.Narrator != "heuristic" {
		t.Errorf("narrator = %q, want %q", nMsg.Entry.Narrator, "heuristic")
	}
	if nMsg.Entry.Prose == "" {
		t.Error("expected non-empty prose")
	}
}

func TestNarrateUnitTimeout(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // already cancelled

	m := setupTestModel(t)
	m.ctx = ctx
	m.cancel = func() {}

	projectID, _ := db.UpsertProject(m.database, "test", m.projects[0].cfg.Path)
	m.projects[0].projectID = projectID
	m.narrator = &mockNarrator{
		narrateFn: func(ctx context.Context, input narrator.NarrativeInput) (narrator.NarrativeOutput, error) {
			return narrator.NarrativeOutput{}, ctx.Err()
		},
	}

	now := time.Now()
	unit := analyzer.NarrativeUnit{
		Type:            analyzer.TypeSingle,
		Title:           "timeout test",
		Commits:         []gitpkg.CommitInfo{{Hash: "abc12345", Author: "dev", Message: "test", Branch: "main", Timestamp: now}},
		FirstCommitHash: "abc12345",
		LastCommitHash:  "abc12345",
		StartedAt:       now,
		EndedAt:         now,
	}

	cmd := m.narrateUnit(0, unit, nil)
	msg := cmd()

	errMsg, ok := msg.(NarrationErrorMsg)
	if !ok {
		t.Fatalf("expected NarrationErrorMsg, got %T", msg)
	}
	if errMsg.Err == nil {
		t.Error("expected non-nil error")
	}
	if errMsg.UnitTitle != "timeout test" {
		t.Errorf("unit title = %q, want %q", errMsg.UnitTitle, "timeout test")
	}
}

func TestIngestNewCommitsFirstRun(t *testing.T) {
	m := setupTestModel(t)

	repo, _ := gitpkg.OpenRepo(m.projects[0].cfg.Path)
	projectID, _ := db.UpsertProject(m.database, "test", m.projects[0].cfg.Path)
	m.projects[0].projectID = projectID
	m.projects[0].repo = repo

	cmd := m.ingestNewCommits(0)
	msg := cmd()
	seedMsg, ok := msg.(SeedDoneMsg)
	if !ok {
		t.Fatalf("expected SeedDoneMsg, got %T", msg)
	}
	if len(seedMsg.Commits) == 0 {
		t.Fatal("expected non-empty commits")
	}

	model, batchCmd := m.Update(seedMsg)
	updated := model.(Model)
	if updated.projects[0].watchCh != nil {
		t.Error("watchCh should not be set before WatcherReadyMsg")
	}
	if batchCmd == nil {
		t.Error("expected batch cmd from SeedDoneMsg with commits")
	}
}

func TestIngestNewCommitsAtHead(t *testing.T) {
	m := setupTestModel(t)

	repo, _ := gitpkg.OpenRepo(m.projects[0].cfg.Path)
	projectID, _ := db.UpsertProject(m.database, "test", m.projects[0].cfg.Path)
	m.projects[0].projectID = projectID
	m.projects[0].repo = repo

	commits, _ := repo.ReadNewCommits("", 1)
	if len(commits) == 0 {
		t.Fatal("expected at least 1 commit in test repo")
	}
	headHash := commits[len(commits)-1].Hash
	db.UpdateLastCommitHash(m.database, projectID, headHash)

	cmd := m.ingestNewCommits(0)
	msg := cmd()
	seedMsg, ok := msg.(SeedDoneMsg)
	if !ok {
		t.Fatalf("expected SeedDoneMsg, got %T", msg)
	}
	if len(seedMsg.Commits) != 0 {
		t.Errorf("expected 0 commits when at HEAD, got %d", len(seedMsg.Commits))
	}
}

func TestIngestNewCommitsAfterOfflineCommits(t *testing.T) {
	m := setupTestModel(t)

	repo, _ := gitpkg.OpenRepo(m.projects[0].cfg.Path)
	projectID, _ := db.UpsertProject(m.database, "test", m.projects[0].cfg.Path)
	m.projects[0].projectID = projectID
	m.projects[0].repo = repo

	commits, _ := repo.ReadNewCommits("", 1)
	oldHash := commits[len(commits)-1].Hash
	db.UpdateLastCommitHash(m.database, projectID, oldHash)

	goRepo, _ := gogit.PlainOpen(m.projects[0].cfg.Path)
	wt, _ := goRepo.Worktree()
	f, _ := os.Create(filepath.Join(m.projects[0].cfg.Path, "new.txt"))
	f.WriteString("offline work")
	f.Close()
	wt.Add("new.txt")
	wt.Commit("offline commit", &gogit.CommitOptions{
		Author: &object.Signature{Name: "test", Email: "t@t.com", When: time.Now()},
	})

	cmd := m.ingestNewCommits(0)
	msg := cmd()
	seedMsg, ok := msg.(SeedDoneMsg)
	if !ok {
		t.Fatalf("expected SeedDoneMsg, got %T", msg)
	}
	if len(seedMsg.Commits) != 1 {
		t.Fatalf("expected 1 new commit, got %d", len(seedMsg.Commits))
	}
	if seedMsg.Commits[0].Message == "" {
		t.Error("expected non-empty commit message")
	}
}

func TestWatcherReadySetsFields(t *testing.T) {
	m := setupTestModel(t)

	ch := make(chan watcher.Event)
	stopCalled := false
	stop := func() { stopCalled = true }

	model, _ := m.Update(WatcherReadyMsg{ProjectIndex: 0, Ch: ch, Stop: stop})
	updated := model.(Model)

	if updated.projects[0].watchCh == nil {
		t.Error("watchCh should be set")
	}
	if updated.projects[0].watchStop == nil {
		t.Error("watchStop should be set")
	}

	updated.projects[0].watchStop()
	if !stopCalled {
		t.Error("expected stop to be called")
	}
	close(ch)
}

func TestQuitCleansUpWatcher(t *testing.T) {
	m := setupTestModel(t)

	stopCalled := false
	m.projects[0].watchStop = func() { stopCalled = true }
	m.projects[0].watchCh = make(chan watcher.Event)

	m.quit()

	if !stopCalled {
		t.Error("expected watchStop to be called on quit")
	}
}

func TestQuitCancelsContext(t *testing.T) {
	m := setupTestModel(t)

	m.quit()

	if m.ctx.Err() == nil {
		t.Error("expected context to be cancelled after quit")
	}
}

func TestNarrationDoneChainsNextUnit(t *testing.T) {
	m := setupTestModel(t)

	m.projects[0].pendingUnits = []analyzer.NarrativeUnit{
		{Type: "single", Title: "first"},
		{Type: "single", Title: "second"},
	}
	m.projects[0].pendingRecent = nil

	entry := db.ChronicleEntry{ID: 1, Prose: "test prose", Narrator: "heuristic"}
	model, cmd := m.Update(NarrationDoneMsg{ProjectIndex: 0, Entry: entry})
	updated := model.(Model)

	if len(updated.projects[0].pendingUnits) != 1 {
		t.Errorf("pending units = %d, want 1", len(updated.projects[0].pendingUnits))
	}
	if updated.projects[0].pendingUnits[0].Title != "second" {
		t.Errorf("next unit = %q, want %q", updated.projects[0].pendingUnits[0].Title, "second")
	}
	if cmd == nil {
		t.Error("expected cmd for next unit narration")
	}
}

func TestNarrationDoneLastUnitStopsLoading(t *testing.T) {
	m := setupTestModel(t)

	m.chronicle.SetSize(80, 24)

	m.projects[0].pendingUnits = []analyzer.NarrativeUnit{
		{Type: "single", Title: "only"},
	}
	m.chronicle.SetLoading(0, true)

	entry := db.ChronicleEntry{ID: 1, Prose: "done", Narrator: "heuristic"}
	model, cmd := m.Update(NarrationDoneMsg{ProjectIndex: 0, Entry: entry})
	updated := model.(Model)

	if updated.projects[0].musePhase != MuseComplete {
		t.Errorf("musePhase = %d, want MuseComplete", updated.projects[0].musePhase)
	}
	if cmd == nil {
		t.Error("expected museFadeTick cmd after last unit")
	}
}

func TestNarrationErrorChainsNextUnit(t *testing.T) {
	m := setupTestModel(t)

	m.projects[0].pendingUnits = []analyzer.NarrativeUnit{
		{Type: "single", Title: "failing"},
		{Type: "single", Title: "next"},
	}

	model, cmd := m.Update(NarrationErrorMsg{ProjectIndex: 0, UnitTitle: "failing", Err: context.DeadlineExceeded})
	updated := model.(Model)

	if updated.err == nil {
		t.Error("expected error to be set")
	}
	if len(updated.projects[0].pendingUnits) != 1 {
		t.Errorf("pending units = %d, want 1", len(updated.projects[0].pendingUnits))
	}
	if cmd == nil {
		t.Error("expected cmd for next unit")
	}
}

func TestWindowSizeSetsChronicle(t *testing.T) {
	m := setupTestModel(t)

	model, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	updated := model.(Model)

	if updated.width != 120 {
		t.Errorf("width = %d, want 120", updated.width)
	}
	if updated.height != 40 {
		t.Errorf("height = %d, want 40", updated.height)
	}
}

func TestQKeyOnSetupDoesNotQuit(t *testing.T) {
	database := setupTestDB(t)
	cfg := config.Config{}
	m := NewModel(cfg, database)

	if m.screen != ScreenSetup {
		t.Fatalf("expected ScreenSetup, got %d", m.screen)
	}

	model, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	updated := model.(Model)

	if updated.screen != ScreenSetup {
		t.Errorf("expected to stay on ScreenSetup, got %d", updated.screen)
	}
	if cmd != nil {
		msg := cmd()
		if _, ok := msg.(tea.QuitMsg); ok {
			t.Error("q key should not quit on Setup screen")
		}
	}
}

func TestCtrlCOnSetupQuits(t *testing.T) {
	database := setupTestDB(t)
	cfg := config.Config{}
	m := NewModel(cfg, database)

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})

	if cmd == nil {
		t.Fatal("expected quit cmd from ctrl+c on Setup")
	}
}

func TestNewCommitsEmptyReturnsNil(t *testing.T) {
	m := setupTestModel(t)
	ch := make(chan watcher.Event, 1)
	m.projects[0].watchCh = ch

	model, cmd := m.Update(NewCommitsMsg{ProjectIndex: 0, Commits: nil})
	_ = model.(Model)

	if cmd != nil {
		t.Error("expected nil cmd for empty commits")
	}
}

func TestWatcherEventBatchesReadAndListen(t *testing.T) {
	m := setupTestModel(t)
	ch := make(chan watcher.Event, 1)
	m.projects[0].watchCh = ch

	repo, _ := gitpkg.OpenRepo(m.projects[0].cfg.Path)
	m.projects[0].repo = repo
	projectID, _ := db.UpsertProject(m.database, "test", m.projects[0].cfg.Path)
	m.projects[0].projectID = projectID

	_, cmd := m.Update(WatcherEventMsg{ProjectIndex: 0})
	if cmd == nil {
		t.Fatal("expected batch cmd from WatcherEventMsg")
	}
}

func TestReadNewCommitsNilRepo(t *testing.T) {
	m := setupTestModel(t)
	m.projects[0].repo = nil

	cmd := m.readNewCommits(0)
	msg := cmd()

	errMsg, ok := msg.(ErrorMsg)
	if !ok {
		t.Fatalf("expected ErrorMsg, got %T", msg)
	}
	if errMsg.Err == nil {
		t.Error("expected non-nil error")
	}
}

func TestMultiProjectInit(t *testing.T) {
	repo1 := setupTestRepo(t)
	repo2 := setupTestRepo(t)
	database := setupTestDB(t)

	cfg := config.Config{
		Projects: []config.ProjectConfig{
			{Path: repo1, Name: "project-1"},
			{Path: repo2, Name: "project-2"},
		},
	}

	m := NewModel(cfg, database)

	if len(m.projects) != 2 {
		t.Fatalf("expected 2 projects, got %d", len(m.projects))
	}
	if m.projects[0].cfg.Name != "project-1" {
		t.Errorf("project 0 name = %q, want %q", m.projects[0].cfg.Name, "project-1")
	}
	if m.projects[1].cfg.Name != "project-2" {
		t.Errorf("project 1 name = %q, want %q", m.projects[1].cfg.Name, "project-2")
	}
	if m.chronicle.ColumnCount() != 2 {
		t.Errorf("chronicle columns = %d, want 2", m.chronicle.ColumnCount())
	}
}
