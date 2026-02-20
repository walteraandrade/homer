package style

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// KeyBind represents a single keybind for the footer.
type KeyBind struct {
	Key  string
	Desc string
}

// Header renders the full-width header bar with project names.
func Header(projectNames []string, activeIndex int, width int) string {
	left := HeaderBar.Render(IconOmega + " Homer")

	if len(projectNames) > 0 {
		var names []string
		for i, name := range projectNames {
			if name == "" {
				name = "unnamed"
			}
			if i == activeIndex {
				names = append(names, HeaderProjectActive.Render(name))
			} else {
				names = append(names, HeaderProject.Render(name))
			}
		}
		left += HeaderProject.Render("  ") + strings.Join(names, HeaderProject.Render(" "+Separator+" "))
	}

	leftLen := lipgloss.Width(left)
	pad := width - leftLen
	if pad < 0 {
		pad = 0
	}
	bar := left + HeaderBar.Render(strings.Repeat(" ", pad))
	rule := RuleLine.Render(strings.Repeat(Rule, width))
	return bar + "\n" + rule
}

// ScrollEdge renders a decorative scroll edge between chrome and body.
func ScrollEdge(width int) string {
	if width <= 0 {
		return ""
	}
	// Pattern: ═══╬═══╬═══
	segment := ScrollCap + ScrollCap + ScrollCap + Meander
	segLen := 4
	repeats := width / segLen
	remainder := width % segLen

	edge := strings.Repeat(segment, repeats) + strings.Repeat(ScrollCap, remainder)
	return ScrollEdgeStyle.Render(edge)
}

// Footer renders the full-width footer bar with a top border rule.
func Footer(keys []KeyBind, errMsg string, width int) string {
	var parts []string
	for _, k := range keys {
		parts = append(parts, KeyName.Render(k.Key)+" "+KeyDesc.Render(k.Desc))
	}
	content := strings.Join(parts, KeySep.Render(" "+Separator+" "))

	if errMsg != "" {
		errStr := TextError.Background(Stone).Render(errMsg)
		content = errStr + KeySep.Render("  "+Separator+"  ") + content
	}

	contentLen := lipgloss.Width(content)
	pad := width - contentLen - 4 // account for FooterBar padding
	if pad < 0 {
		pad = 0
	}
	rule := RuleLine.Render(strings.Repeat(Rule, width))
	bar := FooterBar.Render(content + strings.Repeat(" ", pad))
	return rule + "\n" + bar
}

// MuseBar renders the muse status line.
func MuseBar(text string, idle bool, width int) string {
	var s lipgloss.Style
	if idle {
		s = MuseIdle
	} else {
		s = MuseText
	}
	rendered := s.Render(text)
	renderedLen := lipgloss.Width(rendered)
	pad := width - renderedLen
	if pad < 0 {
		pad = 0
	}
	return rendered + strings.Repeat(" ", pad)
}

// Card wraps content in a rounded-border card.
func Card(content string, width int) string {
	w := width - 6 // border (2) + padding (4)
	if w < 10 {
		w = 10
	}
	return CardBorder.Width(w).Render(content)
}

// Panel wraps form content in a centered bordered panel with title.
func Panel(title, content string, width, height int) string {
	panelWidth := width - 20
	if panelWidth > 60 {
		panelWidth = 60
	}
	if panelWidth < 30 {
		panelWidth = 30
	}

	inner := PanelTitle.Render(title) + "\n\n" + content
	box := PanelBorder.Width(panelWidth).Render(inner)

	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, box)
}

// ColumnDivider renders a vertical gold line for separating chronicle columns.
func ColumnDivider(height int) string {
	var b strings.Builder
	for i := 0; i < height; i++ {
		b.WriteString(ColDivStyle.Render(ColDiv))
		if i < height-1 {
			b.WriteString("\n")
		}
	}
	return b.String()
}

// RenderTabBar renders a tab bar for when projects exceed visible columns.
func RenderTabBar(names []string, activeIndex, width int) string {
	var tabs []string
	for i, name := range names {
		if name == "" {
			name = "unnamed"
		}
		if i == activeIndex {
			tabs = append(tabs, TabActive.Render(name))
		} else {
			tabs = append(tabs, TabInactive.Render(name))
		}
	}
	content := strings.Join(tabs, TabBar.Render(" "))
	contentLen := lipgloss.Width(content)
	pad := width - contentLen
	if pad < 0 {
		pad = 0
	}
	return TabBar.Width(width).Render(content + strings.Repeat(" ", pad))
}

// FormatKeys is a convenience for building a []KeyBind.
func FormatKeys(pairs ...string) []KeyBind {
	var keys []KeyBind
	for i := 0; i+1 < len(pairs); i += 2 {
		keys = append(keys, KeyBind{Key: pairs[i], Desc: pairs[i+1]})
	}
	return keys
}

// FormatMeta renders the chronicle entry metadata line.
func FormatMeta(timeStr, narratorName, model string) string {
	meta := timeStr
	if narratorName != "" {
		meta += fmt.Sprintf("  %s  %s", Separator, narratorName)
	}
	if model != "" {
		meta += fmt.Sprintf(" (%s)", model)
	}
	return EntryMeta.Render(meta)
}
