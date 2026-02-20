package setup

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/waltervargas/homer/internal/style"
)

type DoneMsg struct {
	Path string
	Name string
}

type Model struct {
	pathInput textinput.Model
	nameInput textinput.Model
	focused   int
	width     int
	height    int
}

func New() Model {
	pi := textinput.New()
	pi.Placeholder = "/path/to/your/repo"
	pi.Focus()
	pi.Width = 50

	ni := textinput.New()
	ni.Placeholder = "my-project"
	ni.Width = 50

	return Model{
		pathInput: pi,
		nameInput: ni,
	}
}

func (m *Model) SetSize(width, height int) {
	m.width = width
	m.height = height
	w := width - 30
	if w > 50 {
		w = 50
	}
	if w < 20 {
		w = 20
	}
	m.pathInput.Width = w
	m.nameInput.Width = w
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab", "shift+tab":
			if m.focused == 0 {
				m.focused = 1
				m.pathInput.Blur()
				m.nameInput.Focus()
			} else {
				m.focused = 0
				m.nameInput.Blur()
				m.pathInput.Focus()
			}
			return m, nil

		case "enter":
			if m.pathInput.Value() != "" {
				name := m.nameInput.Value()
				if name == "" {
					name = "unnamed"
				}
				return m, func() tea.Msg {
					return DoneMsg{Path: m.pathInput.Value(), Name: name}
				}
			}
		}
	}

	var cmd tea.Cmd
	if m.focused == 0 {
		m.pathInput, cmd = m.pathInput.Update(msg)
	} else {
		m.nameInput, cmd = m.nameInput.Update(msg)
	}
	return m, cmd
}

func (m Model) View() string {
	var b strings.Builder
	b.WriteString(style.InputLabel.Render("Repository path:") + "\n")
	b.WriteString(style.InputDesc.Render("  Absolute path to your git repo") + "\n")
	b.WriteString("  " + m.pathInput.View() + "\n\n")
	b.WriteString(style.InputLabel.Render("Project name:") + "\n")
	b.WriteString(style.InputDesc.Render("  Display name shown in the header") + "\n")
	b.WriteString("  " + m.nameInput.View())
	return style.Panel("Setup", b.String(), m.width, m.height)
}

// FooterKeys returns the keybinds for the setup screen.
func (m Model) FooterKeys() []style.KeyBind {
	return style.FormatKeys("tab", "switch", "enter", "confirm", "ctrl+c", "quit")
}

// Deprecated compat
func (m *Model) SetWidth(width int) {
	m.SetSize(width, 24)
}

// FormatField renders a single labeled form field.
func FormatField(label, desc, input string) string {
	return fmt.Sprintf("%s\n%s\n  %s",
		style.InputLabel.Render(label+":"),
		style.InputDesc.Render("  "+desc),
		input,
	)
}
