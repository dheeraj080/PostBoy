package tui

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) renderResponsePanel() string {
	height := max(m.panelHeight()-1, 1)
	_, rightW := m.columnWidths()
	inner := rightW - rightPaneStyle.GetHorizontalPadding()

	var content string
	if m.resTab == resTabBody && m.respBody == "" && m.statusCode == 0 {
		content = dimStyle.Render("Response will appear here")
	} else {
		content = m.viewport.View()
	}
	return fixBlock(content, inner, height)
}

// renderResponseHeader renders the response tab row (tabs + key hints), the
// rule below it and the status line: three rows of paneW-2 cells.
func (m Model) renderResponseHeader(paneW int) string {
	innerW := paneW - rightPaneStyle.GetHorizontalPadding()
	labels, tabRule := m.responseTabBlocks(innerW)
	// The hints share the tab labels' row; only as many as fit next to the
	// labels are shown.
	row1 := fitRow(labels, m.responseActionsFor(innerW-lipgloss.Width(labels)), innerW)
	row2 := fitLine(tabRule, innerW)
	row3 := fitLine(m.renderResponseStatusLine(innerW), innerW)
	return row1 + "\n" + row2 + "\n" + row3
}

// responseTabBlocks returns the response tab labels and the rule row that
// carries the accent underline below the active tab.
func (m Model) responseTabBlocks(innerW int) (labels, ruleRow string) {
	tabs := []struct {
		tab  responseTab
		name string
	}{
		{resTabBody, "BODY"},
		{resTabHeaders, "HEADERS"},
	}
	var labelCells, ruleCells []string
	for _, t := range tabs {
		st, ruleFn := inactiveTabStyle, rule
		if m.resTab == t.tab {
			st, ruleFn = activeTabStyle, activeRule
		}
		cell := st.Render(t.name)
		labelCells = append(labelCells, cell)
		ruleCells = append(ruleCells, ruleFn(lipgloss.Width(cell)))
	}
	ruleRow = strings.Join(ruleCells, "")
	if w := lipgloss.Width(ruleRow); w < innerW {
		ruleRow += rule(innerW - w)
	}
	return strings.Join(labelCells, ""), ruleRow
}

// renderResponseStatusLine renders "201 Created  142ms  1.4 KB": the code in
// bold green, the timing and size in grey.
func (m Model) renderResponseStatusLine(innerW int) string {
	if m.resp.inputMode != respInputNone {
		return m.renderResponseToolbar()
	}
	if m.statusCode == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(statusGreenBold.Render(
		fmt.Sprintf("%d %s", m.statusCode, http.StatusText(m.statusCode))))
	if m.responseTime > 0 {
		b.WriteString(fill(2) + statusMetaStyle.Render(m.responseTime.Round(time.Millisecond).String()))
	}
	if m.respSize > 0 {
		b.WriteString(fill(2) + statusMetaStyle.Render(formatSize(m.respSize)))
	}
	return fitLine(b.String(), innerW)
}

func (m Model) responseActionsFor(avail int) string {
	if !(m.resp.hasBody() || m.resp.binary) || avail <= 0 {
		return ""
	}
	plain := dimStyle.Render("y copy • s save")
	chipFilter := roundedChip("f: filter", hintChipEdgeStyle, hintChipStyle)
	chipPretty := roundedChip("r: pretty", hintChipEdgeStyle, hintChipStyle)
	chips := chipFilter + fill(1) + chipPretty
	switch {
	case lipgloss.Width(chips)+2+lipgloss.Width(plain) <= avail:
		return chips + fill(2) + plain
	case lipgloss.Width(chipPretty)+2+lipgloss.Width(chipFilter) <= avail:
		return chips
	case lipgloss.Width(chipFilter) <= avail:
		return chipFilter
	}
	return ""
}

// renderRequestTabs renders the request tab labels and the rule row below
// them: the active tab gets an accent underline sitting on the rule.
