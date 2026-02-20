package tui

import (
	"math/rand"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// MusePhase represents the current pipeline phase for the muse bar.
type MusePhase int

const (
	MuseIdle MusePhase = iota
	MuseWatching
	MuseReading
	MusePersisting
	MuseAnalyzing
	MuseNarrating
	MuseComplete
	MuseError
)

// MuseFadeMsg signals the muse should transition from Complete to Idle.
type MuseFadeMsg struct{}

var museQuotes = map[MusePhase][]string{
	MuseWatching: {
		"The muses stir... something approaches.",
		"A rustling in the branches of fate.",
		"The oracle watches the sacred grove.",
	},
	MuseReading: {
		"Hermes bears tidings of new works.",
		"The messenger arrives from distant shores.",
		"Scrolls unfurl with fresh inscriptions.",
	},
	MusePersisting: {
		"The scribe commits to memory...",
		"Carved into the tablets of history.",
		"The archive grows with new records.",
	},
	MuseAnalyzing: {
		"Apollo reveals the pattern of fate...",
		"The threads of the Moirai take shape.",
		"Patterns emerge from the weave of time.",
	},
	MuseNarrating: {
		"The blind poet weaves his tale...",
		"Calliope whispers the words...",
		"The epic verse takes form...",
	},
	MuseComplete: {
		"The song is sung.",
		"So it was written.",
		"The tale rests upon the page.",
	},
	MuseIdle: {
		"Homer rests, but watches still...",
	},
}

func museQuote(phase MusePhase) string {
	quotes := museQuotes[phase]
	if len(quotes) == 0 {
		return ""
	}
	return quotes[rand.Intn(len(quotes))]
}

func museStatus(phase MusePhase, detail string) string {
	if phase == MuseError && detail != "" {
		return "Even gods falter — " + detail
	}
	return museQuote(phase)
}

func museFadeTick() tea.Cmd {
	return tea.Tick(3*time.Second, func(time.Time) tea.Msg {
		return MuseFadeMsg{}
	})
}
