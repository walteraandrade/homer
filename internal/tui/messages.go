package tui

import (
	"github.com/waltervargas/homer/internal/analyzer"
	"github.com/waltervargas/homer/internal/db"
	gitpkg "github.com/waltervargas/homer/internal/git"
	"github.com/waltervargas/homer/internal/watcher"
)

type ProjectInitializedMsg struct {
	ProjectIndex int
	ProjectID    int64
	Repo         *gitpkg.Repo
}

type SeedDoneMsg struct {
	ProjectIndex int
	Commits      []gitpkg.CommitInfo
}

type WatcherReadyMsg struct {
	ProjectIndex int
	Ch           <-chan watcher.Event
	Stop         func()
}

type WatcherEventMsg struct {
	ProjectIndex int
}

type NewCommitsMsg struct {
	ProjectIndex int
	Commits      []gitpkg.CommitInfo
}

type CommitsPersistedMsg struct {
	ProjectIndex int
	Commits      []gitpkg.CommitInfo
}

type UnitsReadyMsg struct {
	ProjectIndex  int
	Units         []analyzer.NarrativeUnit
	RecentEntries []db.ChronicleEntry
}

type NarrationDoneMsg struct {
	ProjectIndex int
	Entry        db.ChronicleEntry
}

type NarrationErrorMsg struct {
	ProjectIndex int
	UnitTitle    string
	Err          error
}

type EntriesLoadedMsg struct {
	ProjectIndex int
	Entries      []db.ChronicleEntry
}

type ErrorMsg struct {
	Err error
}
