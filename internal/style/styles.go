package style

import "github.com/charmbracelet/lipgloss"

var (
	// Header / Footer bar
	HeaderBar = lipgloss.NewStyle().
			Background(Stone).
			Foreground(Gold).
			Bold(true).
			Padding(0, 2)

	HeaderProject = lipgloss.NewStyle().
			Background(Stone).
			Foreground(IvoryMuted)

	HeaderProjectActive = lipgloss.NewStyle().
				Background(Stone).
				Foreground(Gold).
				Bold(true)

	FooterBar = lipgloss.NewStyle().
			Background(Stone).
			Padding(0, 2)

	// Border rules between chrome and body
	RuleLine = lipgloss.NewStyle().
			Foreground(GoldDim)

	// Scroll edge decorations
	ScrollEdgeStyle = lipgloss.NewStyle().
			Foreground(GoldDim).
			Background(Parchment)

	// Body panel background
	BodyPanel = lipgloss.NewStyle().
			Background(Parchment)

	// Keybind formatting
	KeyName = lipgloss.NewStyle().
		Background(Stone).
		Foreground(GoldBright).
		Bold(true)

	KeyDesc = lipgloss.NewStyle().
		Background(Stone).
		Foreground(Marble)

	KeySep = lipgloss.NewStyle().
		Background(Stone).
		Foreground(GoldDim)

	// Chronicle entries
	EntryProse = lipgloss.NewStyle().
			Foreground(Ivory).
			PaddingLeft(1).
			PaddingRight(1)

	EntryMeta = lipgloss.NewStyle().
			Foreground(GoldDim).
			Italic(true).
			PaddingLeft(1)

	// Card border
	CardBorder = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(GoldDim).
			BorderBackground(Parchment).
			Background(ParchmentDark).
			Padding(1, 2)

	// Panel (forms)
	PanelBorder = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(Gold).
			Background(Onyx).
			Padding(1, 2)

	PanelTitle = lipgloss.NewStyle().
			Foreground(Gold).
			Bold(true)

	// Muse bar
	MuseText = lipgloss.NewStyle().
			Foreground(GoldBright).
			Italic(true).
			PaddingLeft(2)

	MuseIdle = lipgloss.NewStyle().
			Foreground(GoldDim).
			Italic(true).
			PaddingLeft(2)

	// Column header
	ColHeaderActive = lipgloss.NewStyle().
			Foreground(Gold).
			Background(Parchment).
			Bold(true).
			PaddingLeft(1).
			PaddingRight(1)

	ColHeaderInactive = lipgloss.NewStyle().
				Foreground(IvoryMuted).
				Background(Parchment).
				PaddingLeft(1).
				PaddingRight(1)

	// Column divider
	ColDivStyle = lipgloss.NewStyle().
			Foreground(GoldDim).
			Background(Parchment)

	// Tab bar
	TabActive = lipgloss.NewStyle().
			Foreground(Gold).
			Background(Parchment).
			Bold(true).
			Padding(0, 1)

	TabInactive = lipgloss.NewStyle().
			Foreground(IvoryMuted).
			Background(Parchment).
			Padding(0, 1)

	TabBar = lipgloss.NewStyle().
		Background(Parchment)

	// Form inputs
	InputLabel = lipgloss.NewStyle().
			Foreground(Ivory).
			Bold(true)

	InputDesc = lipgloss.NewStyle().
			Foreground(IvoryMuted).
			Italic(true)

	// Text styles
	TextMuted = lipgloss.NewStyle().
			Foreground(IvoryMuted)

	TextError = lipgloss.NewStyle().
			Foreground(ErrColor)

	SpinnerStyle = lipgloss.NewStyle().
			Foreground(GoldBright)

	// Loading/empty states
	EmptyState = lipgloss.NewStyle().
			Foreground(IvoryMuted).
			PaddingLeft(2)
)
