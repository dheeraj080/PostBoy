package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) renderFooterRule() string {
	return rule(m.termWidth - frameStyle.GetHorizontalFrameSize())
}

// renderFooter renders the global key hints: orange key, grey label,
// separated by two background-filled spaces. Items are dropped from the
// middle when the terminal is too narrow, keeping Send and Quit.
func (m Model) renderFooter() string {
	innerW := m.termWidth - frameStyle.GetHorizontalFrameSize()
	var parts []string
	width := 0
	for _, kb := range m.keys.footerBindings() {
		h := kb.Help()
		p := footerKeyStyle.Render(shortKey(h.Key)) + fill(1) + footerDescStyle.Render(shortDesc(h.Desc))
		parts = append(parts, p)
		width += lipgloss.Width(p)
	}
	for w := width + 2*max(len(parts)-1, 0); w > innerW && len(parts) > 2; {
		mid := len(parts) / 2
		width -= lipgloss.Width(parts[mid])
		parts = append(parts[:mid], parts[mid+1:]...)
		w = width + 2*max(len(parts)-1, 0)
	}
	return fitLine(strings.Join(parts, fill(2)), innerW)
}

// rows3 splits a rendered block into exactly three rows of w cells.
func rows3(s string, w int) [3]string {
	lines := strings.Split(s, "\n")
	var out [3]string
	for i := range out {
		if i < len(lines) {
			out[i] = fitLine(lines[i], w)
		} else {
			out[i] = fill(w)
		}
	}
	return out
}

func shortKey(k string) string {
	if i := strings.Index(k, " /"); i > 0 {
		return k[:i]
	}
	return k
}

func shortDesc(s string) string {
	if i := strings.Index(s, " ("); i > 0 {
		return s[:i]
	}
	return s
}
