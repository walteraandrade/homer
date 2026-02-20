package tui

import tea "github.com/charmbracelet/bubbletea"

type Action int

const (
	ActionNone Action = iota
	ActionQuit
	ActionSettings
	ActionBack
	ActionHelp
	ActionNextProject
	ActionPrevProject
	ActionAddProject
)

func MapKey(msg tea.KeyMsg) Action {
	switch msg.String() {
	case "q", "ctrl+c":
		return ActionQuit
	case "s":
		return ActionSettings
	case "esc":
		return ActionBack
	case "?":
		return ActionHelp
	case "tab":
		return ActionNextProject
	case "shift+tab":
		return ActionPrevProject
	case "a":
		return ActionAddProject
	default:
		return ActionNone
	}
}
