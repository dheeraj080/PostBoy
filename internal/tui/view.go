package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const (
	minWidth  = 80
	minHeight = 24
)

// View implements tea.Model. It must not mutate component sizes; see layout.
//
// Layout, top to bottom (all rows are exactly innerWidth cells wide):
//
//	3 rows  URL bar   brand | method chip | URL box | Send
//	1 row   status    title • status • time            env badge
//	H-8     panes     request tabs + rule + panel  │  response tabs + rule + status + viewport
//	1 row   footer rule
//	1 row   footer    key/desc pairs
func (m Model) View() string {
	if m.termWidth == 0 || m.termHeight == 0 {
		return "Initializing..."
	}
	if m.termWidth < minWidth || m.termHeight < minHeight {
		msg := lipgloss.NewStyle().Foreground(statusWarn).Background(darkBg).Render(
			fmt.Sprintf("Terminal too small (%dx%d)\nResize to at least %dx%d",
				m.termWidth, m.termHeight, minWidth, minHeight))
		placed := lipgloss.Place(m.termWidth, m.termHeight, lipgloss.Center, lipgloss.Center, msg)
		return fixBlock(placed, m.termWidth, m.termHeight)
	}

	switch m.modal {
	case modalHistory:
		return fixBlock(m.renderHistoryModal(), m.termWidth, m.termHeight)
	case modalSecrets:
		return fixBlock(m.renderSecretsModal(), m.termWidth, m.termHeight)
	case modalEnv:
		return fixBlock(m.renderEnvModal(), m.termWidth, m.termHeight)
	case modalHelp:
		return fixBlock(m.renderHelpModal(), m.termWidth, m.termHeight)
	case modalCollections:
		return fixBlock(m.renderCollectionsModal(), m.termWidth, m.termHeight)
	case modalSave:
		return fixBlock(m.renderSaveModal(), m.termWidth, m.termHeight)
	case modalImport:
		return fixBlock(m.renderImportModal(), m.termWidth, m.termHeight)
	}

	content := strings.Join([]string{
		m.renderURLBar(),
		m.renderHeaderLine(),
		m.renderMain(),
		m.renderFooterRule(),
		m.renderFooter(),
	}, "\n")
	return frameStyle.Width(m.termWidth - 2).Height(m.termHeight - 2).Render(content)
}

// renderMain joins the two panes, re-padding each side so a short row can
// never shift the divider.
func (m Model) renderMain() string {
	leftW, rightW := m.columnWidths()
	left := strings.Split(m.renderLeftPane(), "\n")
	right := strings.Split(m.renderRightPane(), "\n")
	h := max(len(left), len(right))
	for len(left) < h {
		left = append(left, "")
	}
	for len(right) < h {
		right = append(right, "")
	}
	rows := make([]string, h)
	for i := range rows {
		// The right pane carries the one-cell divider as its left border.
		rows[i] = fitLine(left[i], leftW) + fitLine(right[i], rightW+1)
	}
	return strings.Join(rows, "\n")
}

// renderLeftPane renders the request tab bar (labels + rule) and the panel
// below it: paneHeadRows + panelHeight rows in total.
func (m Model) renderLeftPane() string {
	leftW, _ := m.columnWidths()
	innerW := leftW - panelStyle.GetHorizontalPadding()
	head := panelStyle.Width(leftW).Height(paneHeadRows).Render(m.renderRequestTabs(innerW))
	panel := m.renderRequestPanel(leftW, m.panelHeight())
	return head + "\n" + panel
}

// renderRightPane renders the response tab bar, status line and viewport,
// with the pane divider as its left border.
func (m Model) renderRightPane() string {
	_, rightW := m.columnWidths()
	style := rightPaneStyle
	if m.focus == focusResContent {
		style = focusedRightPaneStyle
	}
	column := strings.Join([]string{
		m.renderResponseHeader(rightW),
		m.renderResponsePanel(),
	}, "\n")
	return style.Width(rightW).Height(m.panelHeight() + paneHeadRows).Render(column)
}

// urlBarParts holds the fixed-width siblings of the URL box.
