package tui

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

type urlBarParts struct {
	brand  string
	method string
	send   string
}

func (m Model) renderURLBarParts() urlBarParts {
	return urlBarParts{
		brand:  brandStyle.Render("PostBoy"),
		method: m.renderMethodChip(),
		send:   m.sendLabel(),
	}
}

// sendLabel is the Send button's content for the current state.
func (m Model) sendLabel() string {
	if m.loading {
		return sendButtonLoadingStyle.Render("Loading...")
	}
	return sendButtonStyle.Render("Send")
}

// renderMethodChip renders the [POST] chip: an orange bold label inside a
// grey rounded border.
func (m Model) renderMethodChip() string {
	return methodChipStyle.Render("[" + strings.ToUpper(m.method) + "]")
}

// renderURLBar renders the three-row URL band: brand, method chip, the
// orange-bordered URL box and the Send button.
func (m Model) renderURLBar() string {
	innerW := m.termWidth - frameStyle.GetHorizontalFrameSize()

	parts := m.renderURLBarParts()
	brandW := lipgloss.Width(parts.brand)
	chip := rows3(parts.method, lipgloss.Width(parts.method))
	sendW := lipgloss.Width(parts.send)

	boxW := innerW - (brandW + 1 + lipgloss.Width(chip[1]) + 1 + 1 + sendW)
	if boxW < 24 {
		boxW = 24
	}
	box := rows3(m.renderURLBox(boxW), boxW)

	gap := fill(1)
	blankBrand, blankSend := fill(brandW), fill(sendW)
	rows := [3]string{
		fitLine(blankBrand+gap+chip[0]+gap+box[0]+gap+blankSend, innerW),
		fitLine(parts.brand+gap+chip[1]+gap+box[1]+gap+parts.send, innerW),
		fitLine(blankBrand+gap+chip[2]+gap+box[2]+gap+blankSend, innerW),
	}
	return strings.Join(rows[:], "\n")
}

// renderURLBox renders the orange-bordered URL box: three rows total, with
// the styled URL (scheme orange, rest white, block caret) inside.
func (m Model) renderURLBox(boxW int) string {
	borderW := urlBoxStyle.GetHorizontalBorderSize()
	interior := max(boxW-borderW-urlBoxStyle.GetHorizontalPadding(), 1)
	st := urlBoxStyle.Width(max(boxW-borderW, interior+urlBoxStyle.GetHorizontalPadding()))
	return st.Render(fitLine(m.renderURLValue(interior), interior))
}

// renderURLValue paints the URL text: the scheme in orange, the rest in
// white, and an orange block caret at the editing position. The value comes
// from the bubbles textinput model; only the styling is done here so the
// scheme can be coloured separately.
func (m Model) renderURLValue(w int) string {
	if w <= 0 {
		return ""
	}
	value := m.urlInput.Value()
	runes := []rune(value)
	if len(runes) == 0 {
		ph := truncate(m.urlInput.Placeholder, w)
		if !m.urlInput.Focused() {
			return fitLine(urlPlaceholderStyle.Render(ph), w)
		}
		phRunes := []rune(ph)
		if len(phRunes) == 0 {
			return fitLine(urlCursorStyle.Render(" "), w)
		}
		first, rest := string(phRunes[0]), string(phRunes[1:])
		return fitLine(urlCursorStyle.Render(first)+urlPlaceholderStyle.Render(rest), w)
	}

	schemeLen := 0
	for _, p := range []string{"https://", "http://", "{{BASE_URL}}"} {
		if strings.HasPrefix(value, p) {
			schemeLen = len([]rune(p))
			break
		}
	}

	pos := m.urlInput.Position()
	if pos < 0 {
		pos = 0
	}
	if pos > len(runes) {
		pos = len(runes)
	}
	caretAtEnd := m.urlInput.Focused() && pos == len(runes)

	// Window of runes that stays visible; the caret always has a cell.
	visible := w
	if caretAtEnd {
		visible = max(w-1, 1)
	}
	start := 0
	if pos >= visible {
		start = pos - visible + 1
	}
	end := min(len(runes), start+visible)

	var b strings.Builder
	for i := start; i < end; i++ {
		ch := string(runes[i])
		switch {
		case i == pos && m.urlInput.Focused():
			b.WriteString(urlCursorStyle.Render(ch))
		case i < schemeLen:
			b.WriteString(urlSchemeStyle.Render(ch))
		default:
			b.WriteString(urlTextStyle.Render(ch))
		}
	}
	if caretAtEnd {
		b.WriteString(urlCursorStyle.Render(" "))
	}
	return fitLine(b.String(), w)
}

// renderHeaderLine shows the request title and response status on the left
// and the environment badge on the right.

func (m Model) renderHeaderLine() string {
	innerW := m.termWidth - frameStyle.GetHorizontalFrameSize()

	left := titleStyle.Render(m.requestTitle())
	switch {
	case m.statusErr:
		left += fill(2) + statusRedStyle.Render(m.status)
	case m.statusCode != 0:
		left += fill(2) + statusGreenBold.Render(
			fmt.Sprintf("%d %s", m.statusCode, http.StatusText(m.statusCode)))
		if m.responseTime > 0 {
			left += statusMetaStyle.Render(" • " + m.responseTime.Round(time.Millisecond).String())
		}
	case m.status != "" && m.status != "Ready":
		left += fill(2) + statusMetaStyle.Render(m.status)
	}

	badge := roundedChip("● "+m.env().Name, envBadgeEdgeStyle, envBadgeStyle)
	return fitRow(left, badge, innerW)
}

// renderRequestPanel renders the active request tab's content.

func (m Model) renderRequestPanel(width, height int) string {
	focused := m.focus == focusReqContent
	style := panelStyle
	if focused {
		style = focusedPanelStyle
	}
	inner := width - panelStyle.GetHorizontalPadding()
	var content string
	switch m.reqTab {
	case reqTabParams:
		content = m.params.View(focused, inner, height)
	case reqTabAuth:
		content = m.auth.View(focused, inner)
	case reqTabHeaders:
		content = m.headers.View(focused, inner, height)
	case reqTabBody:
		content = m.renderBodyTab(inner, height)
	}
	return style.Width(width).Height(height).MaxHeight(height).Render(content)
}

// renderResponsePanel renders the viewport (or the empty state): one row
// less than the request panel, because the response header is three rows.

func (m Model) renderRequestTabs(innerW int) string {
	tabs := []struct {
		tab     requestTab
		name    string
		enabled bool
	}{
		{reqTabParams, "PARAMS", true},
		{reqTabAuth, "AUTH", true},
		{reqTabHeaders, "HEADERS", true},
		{reqTabBody, "BODY", m.supportsBody()},
	}
	var labelCells, ruleCells []string
	for _, t := range tabs {
		st, ruleFn := inactiveTabStyle, rule
		switch {
		case !t.enabled:
			st, ruleFn = disabledTabStyle, rule
		case m.reqTab == t.tab:
			st, ruleFn = activeTabStyle, activeRule
		}
		cell := st.Render(t.name)
		labelCells = append(labelCells, cell)
		ruleCells = append(ruleCells, ruleFn(lipgloss.Width(cell)))
	}
	labels := strings.Join(labelCells, "")
	ruleRow := strings.Join(ruleCells, "")
	if w := lipgloss.Width(ruleRow); w < innerW {
		ruleRow += rule(innerW - w)
	}
	return fitLine(labels, innerW) + "\n" + fitLine(ruleRow, innerW)
}

// renderFooterRule is the rule above the footer.
