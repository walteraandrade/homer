package settings

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/waltervargas/homer/internal/config"
	"github.com/waltervargas/homer/internal/style"
)

type SavedMsg struct {
	Config config.Config
	Err    error
}

type Model struct {
	projectIndex int
	pathInputs   []textinput.Model
	nameInputs   []textinput.Model
	apiKeyInput  textinput.Model
	modelInput   textinput.Model
	focused      int // 0..N-1 = project fields (path,name pairs), then apikey, model
	cfg          config.Config
	err          string
	width        int
	height       int
}

func New(cfg config.Config) Model {
	m := Model{cfg: cfg}

	for _, pc := range cfg.Projects {
		pi := textinput.New()
		pi.Placeholder = "/home/user/projects/myrepo"
		pi.SetValue(pc.Path)
		pi.Width = 50

		ni := textinput.New()
		ni.Placeholder = "my-project"
		ni.SetValue(pc.Name)
		ni.Width = 50

		m.pathInputs = append(m.pathInputs, pi)
		m.nameInputs = append(m.nameInputs, ni)
	}

	ak := textinput.New()
	ak.Placeholder = "sk-or-..."
	ak.SetValue(cfg.Narrator.APIKey)
	ak.Width = 50
	ak.EchoMode = textinput.EchoPassword

	mi := textinput.New()
	mi.Placeholder = "anthropic/claude-3.5-sonnet"
	mi.SetValue(cfg.Narrator.Model)
	mi.Width = 50

	m.apiKeyInput = ak
	m.modelInput = mi

	// Focus first field
	if len(m.pathInputs) > 0 {
		m.pathInputs[0].Focus()
	} else {
		m.apiKeyInput.Focus()
	}

	return m
}

func (m *Model) totalFields() int {
	return len(m.cfg.Projects)*2 + 2 // (path+name per project) + apikey + model
}

func (m *Model) focusedInput() *textinput.Model {
	nProjects := len(m.cfg.Projects)
	if m.focused < nProjects*2 {
		projIdx := m.focused / 2
		if m.focused%2 == 0 {
			return &m.pathInputs[projIdx]
		}
		return &m.nameInputs[projIdx]
	}
	globalIdx := m.focused - nProjects*2
	if globalIdx == 0 {
		return &m.apiKeyInput
	}
	return &m.modelInput
}

func (m *Model) blurAll() {
	for i := range m.pathInputs {
		m.pathInputs[i].Blur()
	}
	for i := range m.nameInputs {
		m.nameInputs[i].Blur()
	}
	m.apiKeyInput.Blur()
	m.modelInput.Blur()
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
	for i := range m.pathInputs {
		m.pathInputs[i].Width = w
	}
	for i := range m.nameInputs {
		m.nameInputs[i].Width = w
	}
	m.apiKeyInput.Width = w
	m.modelInput.Width = w
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab", "shift+tab":
			m.err = ""
			m.blurAll()
			total := m.totalFields()
			if msg.String() == "tab" {
				m.focused = (m.focused + 1) % total
			} else {
				m.focused = (m.focused - 1 + total) % total
			}
			m.focusedInput().Focus()
			return m, nil

		case "[":
			if len(m.cfg.Projects) > 1 {
				m.projectIndex = (m.projectIndex - 1 + len(m.cfg.Projects)) % len(m.cfg.Projects)
			}
			return m, nil
		case "]":
			if len(m.cfg.Projects) > 1 {
				m.projectIndex = (m.projectIndex + 1) % len(m.cfg.Projects)
			}
			return m, nil

		case "enter":
			// Validate all project paths
			for i := range m.pathInputs {
				path := strings.TrimSpace(m.pathInputs[i].Value())
				if path == "" {
					m.err = fmt.Sprintf("project %d: path cannot be empty", i+1)
					return m, nil
				}
			}
			// Build updated config
			m.cfg.Projects = make([]config.ProjectConfig, len(m.pathInputs))
			for i := range m.pathInputs {
				m.cfg.Projects[i] = config.ProjectConfig{
					Path: strings.TrimSpace(m.pathInputs[i].Value()),
					Name: strings.TrimSpace(m.nameInputs[i].Value()),
				}
			}
			m.cfg.Narrator.APIKey = m.apiKeyInput.Value()
			m.cfg.Narrator.Model = m.modelInput.Value()
			cfg := m.cfg
			return m, func() tea.Msg {
				err := config.Save(cfg)
				return SavedMsg{Config: cfg, Err: err}
			}
		}
	}

	var cmd tea.Cmd
	inp := m.focusedInput()
	*inp, cmd = inp.Update(msg)
	return m, cmd
}

func (m Model) View() string {
	var b strings.Builder

	// Project fields
	for i := range m.cfg.Projects {
		if len(m.cfg.Projects) > 1 {
			label := fmt.Sprintf("Project %d", i+1)
			if i == m.projectIndex {
				label += " *"
			}
			b.WriteString(style.PanelTitle.Render(label) + "\n")
		}
		b.WriteString(style.InputLabel.Render("Repository Path:") + "\n")
		b.WriteString(style.InputDesc.Render("  Absolute path to the git repository") + "\n")
		b.WriteString("  " + m.pathInputs[i].View() + "\n\n")
		b.WriteString(style.InputLabel.Render("Project Name:") + "\n")
		b.WriteString(style.InputDesc.Render("  Display name shown in the header") + "\n")
		b.WriteString("  " + m.nameInputs[i].View() + "\n\n")
	}

	// Separator
	if len(m.cfg.Projects) > 0 {
		b.WriteString(style.RuleLine.Render(strings.Repeat("─", 40)) + "\n\n")
	}

	// Global narrator config
	b.WriteString(style.InputLabel.Render("API Key:") + "\n")
	b.WriteString(style.InputDesc.Render("  OpenRouter API key for LLM narration") + "\n")
	b.WriteString("  " + m.apiKeyInput.View() + "\n\n")
	b.WriteString(style.InputLabel.Render("Model:") + "\n")
	b.WriteString(style.InputDesc.Render("  OpenRouter model identifier") + "\n")
	b.WriteString("  " + m.modelInput.View() + "\n\n")

	if m.err != "" {
		b.WriteString(style.TextError.Render(m.err) + "\n")
	}

	return style.Panel("Settings", b.String(), m.width, m.height)
}

func (m Model) FooterKeys() []style.KeyBind {
	return style.FormatKeys("tab", "switch", "enter", "save", "esc", "back")
}
