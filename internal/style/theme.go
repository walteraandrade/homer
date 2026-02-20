package style

import "github.com/charmbracelet/lipgloss"

// Colors — white & gold Greek identity
var (
	Gold       = lipgloss.Color("#C9A84C")
	GoldBright = lipgloss.Color("#E8D282")
	GoldDim    = lipgloss.Color("#8B7635")

	Ivory      = lipgloss.Color("#F5F0E8")
	IvoryMuted = lipgloss.Color("#B8B0A0")
	Marble     = lipgloss.Color("#D4CFC4")

	Obsidian = lipgloss.Color("#0D0D0D")
	Onyx     = lipgloss.Color("#1A1A18")
	Stone    = lipgloss.Color("#2A2924")

	// Parchment palette for scroll body
	Parchment     = lipgloss.Color("#2A2820")
	ParchmentDark = lipgloss.Color("#232118")

	ErrColor = lipgloss.Color("#C44D4D")
)

// Unicode constants
const (
	IconOmega = "Ω"
	Separator = "·"
	Rule      = "─"
	ScrollCap = "═"
	Meander   = "╬"
	ColDiv    = "│"
)
