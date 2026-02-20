package chronicle

import (
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/waltervargas/homer/internal/db"
	"github.com/waltervargas/homer/internal/style"
)

const minColWidth = 50

type Column struct {
	viewport viewport.Model
	entries  []db.ChronicleEntry
	name     string
	loading  bool
	ready    bool
}

type Model struct {
	columns   []Column
	activeCol int
	width     int
	height    int
	showTabs  bool
}

func New() Model {
	return Model{}
}

func (m *Model) SetColumns(names []string) {
	m.columns = make([]Column, len(names))
	for i, name := range names {
		m.columns[i] = Column{
			name:    name,
			loading: true,
		}
	}
	if m.width > 0 && m.height > 0 {
		m.layout()
	}
}

func (m *Model) AddColumn(name string) {
	col := Column{name: name, loading: true}
	if m.width > 0 && m.height > 0 {
		col.viewport = viewport.New(minColWidth, m.colViewportHeight())
		col.ready = true
	}
	m.columns = append(m.columns, col)
	m.layout()
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	if len(m.columns) == 0 {
		return m, nil
	}

	// Only forward viewport events to the active column
	idx := m.activeCol
	if idx >= 0 && idx < len(m.columns) && m.columns[idx].ready {
		var cmd tea.Cmd
		m.columns[idx].viewport, cmd = m.columns[idx].viewport.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m *Model) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.layout()
}

func (m *Model) SetEntries(colIdx int, entries []db.ChronicleEntry) {
	if colIdx < 0 || colIdx >= len(m.columns) {
		return
	}
	col := &m.columns[colIdx]
	col.entries = entries
	col.loading = false
	if col.ready {
		col.viewport.SetContent(m.renderColumn(colIdx))
		col.viewport.GotoBottom()
	}
}

func (m *Model) AddEntry(colIdx int, entry db.ChronicleEntry) {
	if colIdx < 0 || colIdx >= len(m.columns) {
		return
	}
	col := &m.columns[colIdx]
	col.entries = append([]db.ChronicleEntry{entry}, col.entries...)
	col.loading = false
	if col.ready {
		col.viewport.SetContent(m.renderColumn(colIdx))
		col.viewport.GotoBottom()
	}
}

func (m *Model) SetLoading(colIdx int, v bool) {
	if colIdx < 0 || colIdx >= len(m.columns) {
		return
	}
	m.columns[colIdx].loading = v
}

func (m *Model) NextColumn() {
	if len(m.columns) > 0 {
		m.activeCol = (m.activeCol + 1) % len(m.columns)
	}
}

func (m *Model) PrevColumn() {
	if len(m.columns) > 0 {
		m.activeCol = (m.activeCol - 1 + len(m.columns)) % len(m.columns)
	}
}

func (m Model) ActiveColumn() int {
	return m.activeCol
}

func (m Model) ColumnCount() int {
	return len(m.columns)
}

func (m Model) View() string {
	if len(m.columns) == 0 {
		return style.EmptyState.Render("no projects configured. press 'a' to add one.")
	}

	visibleCols, startCol := m.visibleRange()
	vpHeight := m.colViewportHeight()

	var rendered []string
	for i := startCol; i < startCol+visibleCols; i++ {
		col := m.columns[i]
		colWidth := m.colWidth(visibleCols)

		// Column header
		var header string
		if i == m.activeCol {
			header = style.ColHeaderActive.Width(colWidth).Render(col.name)
		} else {
			header = style.ColHeaderInactive.Width(colWidth).Render(col.name)
		}

		// Column body
		var body string
		if col.ready {
			body = col.viewport.View()
		} else {
			body = style.EmptyState.Render("initializing...")
		}

		// Pad body to exact height
		bodyLines := strings.Count(body, "\n") + 1
		if bodyLines < vpHeight {
			body += strings.Repeat("\n", vpHeight-bodyLines)
		}

		rendered = append(rendered, header+"\n"+body)
	}

	// Join columns horizontally with dividers
	var content string
	if len(rendered) == 1 {
		content = rendered[0]
	} else {
		divider := style.ColumnDivider(vpHeight + 1) // +1 for column header
		content = lipgloss.JoinHorizontal(lipgloss.Top, interleave(rendered, divider)...)
	}

	// Tab bar if overflow
	if m.showTabs && len(m.columns) > visibleCols {
		names := make([]string, len(m.columns))
		for i, col := range m.columns {
			names[i] = col.name
		}
		tabBar := style.RenderTabBar(names, m.activeCol, m.width)
		content = tabBar + "\n" + content
	}

	return content
}

func (m *Model) layout() {
	if len(m.columns) == 0 || m.width == 0 || m.height == 0 {
		return
	}

	visibleCols, _ := m.visibleRange()
	m.showTabs = len(m.columns) > visibleCols
	colWidth := m.colWidth(visibleCols)
	vpHeight := m.colViewportHeight()

	for i := range m.columns {
		col := &m.columns[i]
		if !col.ready {
			col.viewport = viewport.New(colWidth, vpHeight)
			col.ready = true
		} else {
			col.viewport.Width = colWidth
			col.viewport.Height = vpHeight
		}
		col.viewport.SetContent(m.renderColumn(i))
	}
}

func (m Model) visibleRange() (visibleCols, startCol int) {
	n := len(m.columns)
	if n == 0 {
		return 0, 0
	}

	maxCols := m.width / minColWidth
	if maxCols < 1 {
		maxCols = 1
	}
	visibleCols = n
	if visibleCols > maxCols {
		visibleCols = maxCols
	}

	// Center active column in visible window
	startCol = m.activeCol - visibleCols/2
	if startCol < 0 {
		startCol = 0
	}
	if startCol+visibleCols > n {
		startCol = n - visibleCols
	}
	return
}

func (m Model) colWidth(visibleCols int) int {
	if visibleCols <= 0 {
		return m.width
	}
	dividers := visibleCols - 1
	return (m.width - dividers) / visibleCols
}

func (m Model) colViewportHeight() int {
	h := m.height - 1 // column header line
	if m.showTabs {
		h-- // tab bar
	}
	if h < 1 {
		h = 1
	}
	return h
}

func (m Model) renderColumn(colIdx int) string {
	col := m.columns[colIdx]
	visibleCols, _ := m.visibleRange()
	colWidth := m.colWidth(visibleCols)

	if len(col.entries) == 0 {
		if col.loading {
			return style.EmptyState.Render("loading chronicle...")
		}
		return style.EmptyState.Render("no entries yet. waiting for commits...")
	}

	var b strings.Builder
	for i := len(col.entries) - 1; i >= 0; i-- {
		e := col.entries[i]
		meta := style.FormatMeta(
			e.CreatedAt.Format("Jan 2 15:04"),
			e.Narrator,
			e.Model,
		)

		maxWidth := colWidth - 6
		if maxWidth < 20 {
			maxWidth = 20
		}

		prose := style.EntryProse.MaxWidth(maxWidth).Render(e.Prose)
		cardContent := meta + "\n" + prose

		b.WriteString(style.Card(cardContent, colWidth))
		b.WriteString("\n")
	}

	if col.loading {
		b.WriteString(style.SpinnerStyle.Render("  narrating..."))
		b.WriteString("\n")
	}

	return b.String()
}

func interleave(items []string, sep string) []string {
	if len(items) == 0 {
		return nil
	}
	result := make([]string, 0, len(items)*2-1)
	for i, item := range items {
		if i > 0 {
			result = append(result, sep)
		}
		result = append(result, item)
	}
	return result
}
