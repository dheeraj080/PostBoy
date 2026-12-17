package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/dheeraj080/PostBoy/internal/collection"
	"github.com/dheeraj080/PostBoy/internal/config"
	"github.com/dheeraj080/PostBoy/internal/httpclient"
)

func (m *Model) applyConfig(c config.Config, cols []collection.Collection) {
	c = config.Normalize(c)
	m.cfg = c
	m.envIndex = c.ActiveEnv
	m.timeout = c.Timeout()
	m.client = httpclient.NewWithConfig(c)
	m.collections = cols

	var origin *config.Origin
	saved := config.Request{}
	if c.Origin != nil {
		if ci, ri := collection.Find(cols, c.Origin.CollectionID, c.Origin.RequestID); ri >= 0 {
			o := *c.Origin
			origin = &o
			saved = cols[ci].Requests[ri]
		}
	}
	m.loadRequest(c.Draft, origin, saved)
}

func (m *Model) env() config.Environment { return m.cfg.Environments[m.envIndex] }

// activeVars overlays collection variables onto the active environment.
func (m *Model) activeVars() map[string]string {
	env := make(map[string]string, len(m.env().Vars))
	for k, v := range m.env().Vars {
		env[k] = v
	}
	if ci, ri := m.originCollection(); ri >= 0 {
		for k, v := range m.collections[ci].Variables {
			env[k] = v
		}
	}
	return env
}

func (m *Model) persistConfig() error {
	m.cfg.ActiveEnv = m.envIndex
	m.cfg.Draft = m.currentRequest()
	m.cfg.Origin = m.origin
	if m.dir == "" {
		return nil
	}
	return config.Save(m.dir, m.cfg)
}

func (m *Model) persistOrWarn() {
	if err := m.persistConfig(); err != nil {
		m.setStatus("Could not save config: "+err.Error(), true)
	}
}

func (m *Model) setStatus(msg string, isErr bool) {
	m.status = msg
	m.statusErr = isErr
}

func (m *Model) supportsBody() bool { return httpclient.SupportsBody(m.method) }

// isTyping reports whether the focused element is a free-text input, in
// which case single-character shortcuts must not be intercepted.
func (m *Model) isTyping() bool {
	switch m.focus {
	case focusURL:
		return true
	case focusResContent:
		return m.resp.inputMode != respInputNone
	case focusReqContent:
		switch m.reqTab {
		case reqTabBody:
			if !m.supportsBody() {
				return false
			}
			switch m.bodyMode {
			case config.BodyRaw, config.BodyFile:
				return true
			default:
				return m.form.editing
			}
		case reqTabHeaders:
			return m.headers.editing
		case reqTabParams:
			return m.params.editing
		case reqTabAuth:
			return m.auth.editing
		}
	}
	return false
}

func (m *Model) cancelInlineEdits() {
	m.headers.cancelEdit()
	m.params.cancelEdit()
	m.auth.cancelEdit()
	m.form.cancelEdit()
	m.bodyFileInput.Blur()
	m.stopRespInput()
}

func (m *Model) setFocus(f focusArea) tea.Cmd {
	m.focus = f
	m.urlInput.Blur()
	m.bodyInput.Blur()
	m.form.input.Blur()
	m.bodyFileInput.Blur()
	switch {
	case f == focusURL:
		return m.urlInput.Focus()
	case f == focusReqContent && m.reqTab == reqTabBody && m.supportsBody():
		switch m.bodyMode {
		case config.BodyFile:
			return m.bodyFileInput.Focus()
		case config.BodyURLEncoded, config.BodyMultipart:
			return nil
		default:
			return m.bodyInput.Focus()
		}
	}
	return nil
}

func (m *Model) cycleFocus(forward bool) tea.Cmd {
	idx := 0
	for i, f := range focusOrder {
		if f == m.focus {
			idx = i
			break
		}
	}
	if forward {
		idx = (idx + 1) % len(focusOrder)
	} else {
		idx = (idx - 1 + len(focusOrder)) % len(focusOrder)
	}
	return m.setFocus(focusOrder[idx])
}

func (m *Model) moveTab(forward bool) {
	switch m.focus {
	case focusReqTabs:
		maxTab := reqTabBody
		if !m.supportsBody() {
			maxTab = reqTabHeaders
		}
		if forward && m.reqTab < maxTab {
			m.reqTab++
		} else if !forward && m.reqTab > 0 {
			m.reqTab--
		}
	case focusResTabs:
		prev := m.resTab
		if forward && m.resTab < resTabHeaders {
			m.resTab++
		} else if !forward && m.resTab > 0 {
			m.resTab--
		}
		if prev != m.resTab {
			m.syncViewport()
		}
	}
}

func (m *Model) cycleMethod() {
	for i, meth := range httpclient.Methods {
		if meth == m.method {
			m.method = httpclient.Methods[(i+1)%len(httpclient.Methods)]
			break
		}
	}
	if !m.supportsBody() && m.reqTab == reqTabBody {
		m.reqTab = reqTabHeaders
		m.setFocus(m.focus)
	}
}

func (m *Model) usableWidth() int { return max(m.termWidth-4, 20) }

const (
	paneHeadRows   = 2
	chromeRows     = 8
	bodyChromeRows = 3
)

// columnWidths returns the inner widths for the two panes: requests left,
// responses right. left + right + 1 (divider) = termWidth - frame (4).
func (m *Model) columnWidths() (int, int) {
	innerW := m.termWidth - frameStyle.GetHorizontalFrameSize()
	left := max((innerW-1)/2, 24)
	right := max(innerW-1-left, 24)
	return left, right
}

// panelHeight returns the inner content height for the main panels.
func (m *Model) panelHeight() int {
	innerH := frameStyle.GetVerticalFrameSize()
	return max(m.termHeight-innerH-chromeRows, 3)
}

// layout sizes stateful components. It runs in Update (never View) so sizes
// persist on the model and scrolling works.
func (m *Model) layout() {
	leftW, rightW := m.columnWidths()
	inner := leftW - panelStyle.GetHorizontalPadding()
	ph := m.panelHeight()

	m.bodyInput.SetWidth(max(inner, 8))
	m.bodyInput.SetHeight(max(ph-bodyChromeRows, 1))
	m.viewport.Width = max(rightW-rightPaneStyle.GetHorizontalPadding(), 8)
	m.viewport.Height = max(ph-1, 1)

	m.headers.setWidth(inner)
	m.params.setWidth(inner)
	m.form.setWidth(inner)
	m.auth.input.Width = max(inner-18, 10)
	m.bodyFileInput.Width = max(inner-4, 10)
	m.envVars.setWidth(max(m.termWidth-20, 30))

	m.urlInput.Width = max(m.termWidth-frameStyle.GetHorizontalFrameSize()-m.urlChromeWidth()-4, 10)

	// The response body may have to be re-wrapped for the new width.
	if m.resp.hasBody() {
		m.refreshResponse(true)
	}
}

// urlChromeWidth measures the rendered siblings in the URL bar using the
// exact same strings renderURLBar uses, so the box gets the remainder.
func (m *Model) urlChromeWidth() int {
	parts := m.renderURLBarParts()
	return lipgloss.Width(parts.brand) + lipgloss.Width(parts.method) + lipgloss.Width(parts.send) + 3 // 3 gaps
}

// syncViewport loads the active response tab's content into the viewport
// and scrolls to the top.
func (m *Model) syncViewport() { m.refreshResponse(false) }
