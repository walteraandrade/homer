package tui

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/waltervargas/homer/internal/analyzer"
	"github.com/waltervargas/homer/internal/config"
	"github.com/waltervargas/homer/internal/db"
	gitpkg "github.com/waltervargas/homer/internal/git"
	"github.com/waltervargas/homer/internal/narrator"
	"github.com/waltervargas/homer/internal/style"
	"github.com/waltervargas/homer/internal/tui/chronicle"
	"github.com/waltervargas/homer/internal/tui/settings"
	"github.com/waltervargas/homer/internal/tui/setup"
	"github.com/waltervargas/homer/internal/watcher"
)

type Screen int

const (
	ScreenSetup Screen = iota
	ScreenChronicle
	ScreenSettings
)

type projectState struct {
	index     int
	cfg       config.ProjectConfig
	projectID int64
	repo      *gitpkg.Repo

	watchCh   <-chan watcher.Event
	watchStop func()

	pendingUnits  []analyzer.NarrativeUnit
	pendingRecent []db.ChronicleEntry

	musePhase  MusePhase
	museDetail string
}

type Model struct {
	screen    Screen
	setup     setup.Model
	chronicle chronicle.Model
	settings  settings.Model

	cfg      config.Config
	database *sql.DB
	narrator narrator.Narrator
	projects []projectState

	activeProject int

	ctx    context.Context
	cancel context.CancelFunc

	width  int
	height int
	err    error
}

func NewModel(cfg config.Config, database *sql.DB) Model {
	ctx, cancel := context.WithCancel(context.Background())
	m := Model{
		cfg:      cfg,
		database: database,
		narrator: buildNarrator(cfg),
		ctx:      ctx,
		cancel:   cancel,
	}

	if !cfg.HasProjects() {
		m.screen = ScreenSetup
		m.setup = setup.New()
	} else {
		m.screen = ScreenChronicle
		for i, pc := range cfg.Projects {
			m.projects = append(m.projects, projectState{index: i, cfg: pc})
		}
		m.initChronicleColumns()
	}

	return m
}

func (m *Model) initChronicleColumns() {
	names := make([]string, len(m.projects))
	for i, ps := range m.projects {
		name := ps.cfg.Name
		if name == "" {
			name = "unnamed"
		}
		names[i] = name
	}
	m.chronicle.SetColumns(names)
}

func (m Model) Init() tea.Cmd {
	var cmds []tea.Cmd
	if m.screen == ScreenSetup {
		cmds = append(cmds, m.setup.Init())
	}
	for i := range m.projects {
		cmds = append(cmds, m.initProject(i))
	}
	return tea.Batch(cmds...)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		bodyH := m.bodyHeight()
		m.chronicle.SetSize(msg.Width, bodyH)
		m.setup.SetSize(msg.Width, bodyH)
		m.settings.SetSize(msg.Width, bodyH)

	case tea.KeyMsg:
		action := MapKey(msg)
		switch action {
		case ActionQuit:
			switch m.screen {
			case ScreenSetup:
				if msg.String() == "ctrl+c" {
					return m, m.quit()
				}
			case ScreenChronicle:
				return m, m.quit()
			}
		case ActionSettings:
			if m.screen == ScreenChronicle {
				m.settings = settings.New(m.cfg)
				m.screen = ScreenSettings
				return m, m.settings.Init()
			}
		case ActionBack:
			if m.screen == ScreenSettings {
				m.screen = ScreenChronicle
				return m, nil
			}
		case ActionNextProject:
			if m.screen == ScreenChronicle && len(m.projects) > 1 {
				m.activeProject = (m.activeProject + 1) % len(m.projects)
				m.chronicle.NextColumn()
				return m, nil
			}
		case ActionPrevProject:
			if m.screen == ScreenChronicle && len(m.projects) > 1 {
				m.activeProject = (m.activeProject - 1 + len(m.projects)) % len(m.projects)
				m.chronicle.PrevColumn()
				return m, nil
			}
		case ActionAddProject:
			if m.screen == ScreenChronicle {
				m.setup = setup.New()
				m.screen = ScreenSetup
				return m, m.setup.Init()
			}
		}

	case setup.DoneMsg:
		pc := config.ProjectConfig{Path: msg.Path, Name: msg.Name}
		m.cfg.Projects = append(m.cfg.Projects, pc)
		if err := config.Save(m.cfg); err != nil {
			m.err = fmt.Errorf("save config: %w", err)
		}
		idx := len(m.projects)
		m.projects = append(m.projects, projectState{index: idx, cfg: pc})
		name := pc.Name
		if name == "" {
			name = "unnamed"
		}
		m.chronicle.AddColumn(name)
		m.activeProject = idx
		m.screen = ScreenChronicle
		return m, m.initProject(idx)

	case settings.SavedMsg:
		if msg.Err != nil {
			m.err = fmt.Errorf("save config: %w", msg.Err)
			m.screen = ScreenChronicle
			return m, nil
		}
		m.cfg = msg.Config
		m.narrator = buildNarrator(m.cfg)
		m.screen = ScreenChronicle
		// TODO: detect per-project path changes and re-init
		return m, nil

	case MuseFadeMsg:
		for i := range m.projects {
			if m.projects[i].musePhase == MuseComplete {
				m.projects[i].musePhase = MuseIdle
				m.projects[i].museDetail = ""
			}
		}
		return m, nil

	case ProjectInitializedMsg:
		ps := &m.projects[msg.ProjectIndex]
		ps.projectID = msg.ProjectID
		ps.repo = msg.Repo
		ps.musePhase = MuseWatching
		return m, tea.Batch(
			m.loadEntries(msg.ProjectIndex),
			m.ingestNewCommits(msg.ProjectIndex),
		)

	case SeedDoneMsg:
		ps := &m.projects[msg.ProjectIndex]
		cmds := []tea.Cmd{m.startWatcher(msg.ProjectIndex)}
		if len(msg.Commits) > 0 {
			ps.musePhase = MuseReading
			cmds = append(cmds, m.persistCommits(msg.ProjectIndex, msg.Commits))
		}
		return m, tea.Batch(cmds...)

	case WatcherReadyMsg:
		ps := &m.projects[msg.ProjectIndex]
		ps.watchCh = msg.Ch
		ps.watchStop = msg.Stop
		ps.musePhase = MuseWatching
		return m, m.listenWatcher(msg.ProjectIndex)

	case EntriesLoadedMsg:
		m.chronicle.SetEntries(msg.ProjectIndex, msg.Entries)
		return m, nil

	case WatcherEventMsg:
		ps := &m.projects[msg.ProjectIndex]
		ps.musePhase = MuseReading
		return m, tea.Batch(
			m.readNewCommits(msg.ProjectIndex),
			m.listenWatcher(msg.ProjectIndex),
		)

	case NewCommitsMsg:
		ps := &m.projects[msg.ProjectIndex]
		if len(msg.Commits) == 0 {
			ps.musePhase = MuseWatching
			return m, nil
		}
		ps.musePhase = MusePersisting
		return m, m.persistCommits(msg.ProjectIndex, msg.Commits)

	case CommitsPersistedMsg:
		m.projects[msg.ProjectIndex].musePhase = MuseAnalyzing
		return m, m.analyzeCommits(msg.ProjectIndex, msg.Commits)

	case UnitsReadyMsg:
		ps := &m.projects[msg.ProjectIndex]
		if len(msg.Units) == 0 {
			ps.musePhase = MuseWatching
			return m, nil
		}
		ps.pendingUnits = msg.Units
		ps.pendingRecent = msg.RecentEntries
		m.chronicle.SetLoading(msg.ProjectIndex, true)
		ps.musePhase = MuseNarrating
		return m, m.narrateUnit(msg.ProjectIndex, ps.pendingUnits[0], ps.pendingRecent)

	case NarrationDoneMsg:
		ps := &m.projects[msg.ProjectIndex]
		if msg.Entry.ID != 0 {
			m.chronicle.AddEntry(msg.ProjectIndex, msg.Entry)
			ps.pendingRecent = append([]db.ChronicleEntry{msg.Entry}, ps.pendingRecent...)
		}
		ps.pendingUnits = ps.pendingUnits[1:]
		if len(ps.pendingUnits) > 0 {
			return m, m.narrateUnit(msg.ProjectIndex, ps.pendingUnits[0], ps.pendingRecent)
		}
		m.chronicle.SetLoading(msg.ProjectIndex, false)
		ps.musePhase = MuseComplete
		return m, museFadeTick()

	case NarrationErrorMsg:
		ps := &m.projects[msg.ProjectIndex]
		m.err = fmt.Errorf("narrate %q: %w", msg.UnitTitle, msg.Err)
		ps.musePhase = MuseError
		ps.museDetail = msg.UnitTitle
		ps.pendingUnits = ps.pendingUnits[1:]
		if len(ps.pendingUnits) > 0 {
			ps.musePhase = MuseNarrating
			return m, m.narrateUnit(msg.ProjectIndex, ps.pendingUnits[0], ps.pendingRecent)
		}
		m.chronicle.SetLoading(msg.ProjectIndex, false)
		return m, nil

	case ErrorMsg:
		m.err = msg.Err
		return m, nil
	}

	switch m.screen {
	case ScreenSetup:
		var cmd tea.Cmd
		m.setup, cmd = m.setup.Update(msg)
		return m, cmd
	case ScreenChronicle:
		var cmd tea.Cmd
		m.chronicle, cmd = m.chronicle.Update(msg)
		return m, cmd
	case ScreenSettings:
		var cmd tea.Cmd
		m.settings, cmd = m.settings.Update(msg)
		return m, cmd
	}

	return m, nil
}

// chromeLines: header(1) + header rule(1) + scroll edge(1) + muse(1) + scroll edge(1) + footer rule(1) + footer(1) = 7
const chromeLines = 7

func (m Model) bodyHeight() int {
	h := m.height - chromeLines
	if h < 1 {
		h = 1
	}
	return h
}

func (m Model) View() string {
	names := make([]string, len(m.projects))
	for i, ps := range m.projects {
		names[i] = ps.cfg.Name
	}
	header := style.Header(names, m.activeProject, m.width)

	var museBar string
	if m.screen == ScreenChronicle && len(m.projects) > 0 {
		ps := m.projects[m.activeProject]
		text := museStatus(ps.musePhase, ps.museDetail)
		museBar = style.MuseBar(text, ps.musePhase == MuseIdle, m.width)
	} else {
		museBar = style.MuseBar("", true, m.width)
	}

	scrollTop := style.ScrollEdge(m.width)

	var body string
	switch m.screen {
	case ScreenSetup:
		body = m.setup.View()
	case ScreenChronicle:
		body = m.chronicle.View()
	case ScreenSettings:
		body = m.settings.View()
	}

	scrollBottom := style.ScrollEdge(m.width)

	var footerKeys []style.KeyBind
	switch m.screen {
	case ScreenSetup:
		footerKeys = m.setup.FooterKeys()
	case ScreenChronicle:
		keys := []string{"a", "add", "s", "settings", "q", "quit"}
		if len(m.projects) > 1 {
			keys = append([]string{"tab", "switch"}, keys...)
		}
		footerKeys = style.FormatKeys(keys...)
	case ScreenSettings:
		footerKeys = m.settings.FooterKeys()
	}

	var errStr string
	if m.err != nil {
		errStr = m.err.Error()
	}
	footer := style.Footer(footerKeys, errStr, m.width)

	return header + "\n" + museBar + "\n" + scrollTop + "\n" + body + "\n" + scrollBottom + "\n" + footer
}

func (m Model) quit() tea.Cmd {
	m.cancel()
	for _, ps := range m.projects {
		if ps.watchStop != nil {
			ps.watchStop()
		}
	}
	return tea.Quit
}

func (m Model) initProject(idx int) tea.Cmd {
	ps := m.projects[idx]
	return func() tea.Msg {
		path := config.ExpandHome(ps.cfg.Path)
		repo, err := gitpkg.OpenRepo(path)
		if err != nil {
			return ErrorMsg{Err: fmt.Errorf("open repo %q: %w", path, err)}
		}

		name := ps.cfg.Name
		if name == "" {
			name = "unnamed"
		}

		projectID, err := db.UpsertProject(m.database, name, path)
		if err != nil {
			return ErrorMsg{Err: fmt.Errorf("upsert project %q: %w", name, err)}
		}

		return ProjectInitializedMsg{
			ProjectIndex: idx,
			ProjectID:    projectID,
			Repo:         repo,
		}
	}
}

func (m Model) loadEntries(idx int) tea.Cmd {
	ps := m.projects[idx]
	return func() tea.Msg {
		entries, err := db.GetChronicleEntries(m.database, ps.projectID, 100)
		if err != nil {
			return ErrorMsg{Err: err}
		}
		return EntriesLoadedMsg{ProjectIndex: idx, Entries: entries}
	}
}

func (m Model) ingestNewCommits(idx int) tea.Cmd {
	ps := m.projects[idx]
	return func() tea.Msg {
		path := config.ExpandHome(ps.cfg.Path)
		proj, err := db.GetProjectByPath(m.database, path)
		if err != nil || proj == nil {
			return SeedDoneMsg{ProjectIndex: idx}
		}
		if ps.repo == nil {
			return SeedDoneMsg{ProjectIndex: idx}
		}

		commits, err := ps.repo.ReadNewCommits(proj.LastCommitHash, 50)
		if err != nil || len(commits) == 0 {
			return SeedDoneMsg{ProjectIndex: idx}
		}

		return SeedDoneMsg{ProjectIndex: idx, Commits: commits}
	}
}

func (m Model) startWatcher(idx int) tea.Cmd {
	ps := m.projects[idx]
	return func() tea.Msg {
		path := config.ExpandHome(ps.cfg.Path)
		ch, stop, err := watcher.Watch(path, 300*time.Millisecond)
		if err != nil {
			return ErrorMsg{Err: fmt.Errorf("watch %q: %w", path, err)}
		}
		return WatcherReadyMsg{ProjectIndex: idx, Ch: ch, Stop: stop}
	}
}

func (m Model) listenWatcher(idx int) tea.Cmd {
	ps := m.projects[idx]
	if ps.watchCh == nil {
		return nil
	}
	ch := ps.watchCh
	return func() tea.Msg {
		_, ok := <-ch
		if !ok {
			return nil
		}
		return WatcherEventMsg{ProjectIndex: idx}
	}
}

func (m Model) readNewCommits(idx int) tea.Cmd {
	ps := m.projects[idx]
	return func() tea.Msg {
		if ps.repo == nil {
			return ErrorMsg{Err: fmt.Errorf("repo not initialized for project %d", idx)}
		}

		path := config.ExpandHome(ps.cfg.Path)
		proj, err := db.GetProjectByPath(m.database, path)
		if err != nil {
			return ErrorMsg{Err: err}
		}
		if proj == nil {
			return ErrorMsg{Err: fmt.Errorf("project not found: %s", path)}
		}

		commits, err := ps.repo.ReadNewCommits(proj.LastCommitHash, 50)
		if err != nil {
			return ErrorMsg{Err: err}
		}

		return NewCommitsMsg{ProjectIndex: idx, Commits: commits}
	}
}

func (m Model) persistCommits(idx int, commits []gitpkg.CommitInfo) tea.Cmd {
	ps := m.projects[idx]
	return func() tea.Msg {
		for _, c := range commits {
			if err := db.InsertCommit(m.database, ps.projectID, c.Hash, c.Author, c.Message, c.Branch, c.Timestamp); err != nil {
				return ErrorMsg{Err: fmt.Errorf("insert commit %s: %w", c.Hash, err)}
			}
		}

		if err := db.UpdateLastCommitHash(m.database, ps.projectID, commits[len(commits)-1].Hash); err != nil {
			return ErrorMsg{Err: fmt.Errorf("update last commit hash: %w", err)}
		}

		return CommitsPersistedMsg{ProjectIndex: idx, Commits: commits}
	}
}

func (m Model) analyzeCommits(idx int, commits []gitpkg.CommitInfo) tea.Cmd {
	ps := m.projects[idx]
	return func() tea.Msg {
		units := analyzer.Analyze(commits)

		recent, err := db.GetRecentEntries(m.database, ps.projectID, 3)
		if err != nil {
			return ErrorMsg{Err: fmt.Errorf("get recent entries: %w", err)}
		}

		return UnitsReadyMsg{ProjectIndex: idx, Units: units, RecentEntries: recent}
	}
}

func (m Model) narrateUnit(idx int, unit analyzer.NarrativeUnit, recent []db.ChronicleEntry) tea.Cmd {
	ps := m.projects[idx]
	return func() tea.Msg {
		unitID, err := db.InsertNarrativeUnit(
			m.database, ps.projectID,
			unit.Type, unit.Title,
			unit.FirstCommitHash, unit.LastCommitHash,
			len(unit.Commits), unit.StartedAt, unit.EndedAt,
		)
		if err != nil {
			return NarrationErrorMsg{ProjectIndex: idx, UnitTitle: unit.Title, Err: err}
		}
		if unitID == 0 {
			return NarrationDoneMsg{ProjectIndex: idx}
		}

		ctx, cancel := context.WithTimeout(m.ctx, 30*time.Second)
		defer cancel()

		input := narrator.NarrativeInput{
			ProjectName:   ps.cfg.Name,
			Unit:          unit,
			RecentEntries: recent,
		}

		out, err := m.narrator.Narrate(ctx, input)
		if err != nil {
			return NarrationErrorMsg{ProjectIndex: idx, UnitTitle: unit.Title, Err: err}
		}

		entryID, err := db.InsertChronicleEntry(
			m.database, ps.projectID, unitID, out.Prose, out.Narrator, out.Model,
		)
		if err != nil {
			return NarrationErrorMsg{ProjectIndex: idx, UnitTitle: unit.Title, Err: err}
		}

		return NarrationDoneMsg{
			ProjectIndex: idx,
			Entry: db.ChronicleEntry{
				ID:              entryID,
				ProjectID:       ps.projectID,
				NarrativeUnitID: unitID,
				Prose:           out.Prose,
				Narrator:        out.Narrator,
				Model:           out.Model,
			},
		}
	}
}

func buildNarrator(cfg config.Config) narrator.Narrator {
	heuristic := &narrator.Heuristic{}
	if cfg.Narrator.APIKey == "" {
		return heuristic
	}
	primary := narrator.NewOpenRouter(cfg.Narrator.APIKey, cfg.Narrator.Model)
	return &narrator.FallbackNarrator{Primary: primary, Fallback: heuristic}
}
