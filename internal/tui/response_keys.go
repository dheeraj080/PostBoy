package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func (m *Model) startRespInput(mode respInputMode, value, placeholder string) tea.Cmd {
	v := &m.resp
	v.inputMode = mode
	v.saveConfirm = ""
	v.input.SetValue(value)
	v.input.Placeholder = placeholder
	v.input.CursorEnd()
	v.input.Width = max(m.usableWidth()-40, 20)
	return v.input.Focus()
}

func (m *Model) stopRespInput() {
	m.resp.inputMode = respInputNone
	m.resp.saveConfirm = ""
	m.resp.saveHeaders = false
	m.resp.input.Blur()
}

// updateResponseKeys handles keys while the response panel is focused.
// handled is false when the key should go to the viewport.
func (m *Model) updateResponseKeys(msg tea.KeyMsg) (cmd tea.Cmd, handled bool) {
	v := &m.resp
	if v.inputMode != respInputNone {
		switch msg.String() {
		case "esc":
			m.stopRespInput()
		case "enter":
			m.commitRespInput()
		default:
			v.input, cmd = v.input.Update(msg)
			if v.inputMode == respInputSave {
				v.saveConfirm = ""
			}
		}
		return cmd, true
	}

	if !v.hasBody() {
		return nil, false
	}
	switch msg.String() {
	case "/":
		return m.startRespInput(respInputSearch, v.search, "search…"), true
	case "f":
		if m.resTab == resTabBody {
			return m.startRespInput(respInputFilter, v.filter, "JSON path, e.g. data.#.id"), true
		}
	case "n", "N":
		if len(v.matches) > 0 {
			if msg.String() == "n" {
				v.current = (v.current + 1) % len(v.matches)
			} else {
				v.current = (v.current - 1 + len(v.matches)) % len(v.matches)
			}
			m.refreshResponse(true)
			m.scrollToCurrentMatch()
			return nil, true
		}
	case "r":
		if m.resTab == resTabBody && !v.binary {
			v.rawMode = !v.rawMode
			m.refreshResponse(false)
			if v.rawMode {
				m.setStatus("Showing raw body", false)
			} else {
				m.setStatus("Showing formatted body", false)
			}
			return nil, true
		}
	case "y":
		data := v.exportBytes()
		if m.resTab == resTabHeaders {
			data = []byte(plainHeaders(v.headers))
		}
		if v.binary && m.resTab == resTabBody {
			m.setStatus("Cannot copy a binary body; press s to save it", true)
			return nil, true
		}
		if err := copyToClipboard(string(data)); err != nil {
			m.setStatus("Copy failed: "+err.Error(), true)
		} else {
			m.setStatus(fmt.Sprintf("✓ Copied %s to clipboard", formatSize(len(data))), false)
		}
		return nil, true
	case "s":
		m.resp.saveHeaders = m.resTab == resTabHeaders
		name := m.defaultSaveName()
		if m.resp.saveHeaders {
			name = "response-headers.txt"
		}
		return m.startRespInput(respInputSave, name, "file name"), true
	case "esc":
		if v.search != "" || v.filter != "" {
			v.search, v.filter, v.filterErr, v.filterPlain = "", "", "", ""
			m.refreshResponse(false)
			m.setStatus("Search and filter cleared", false)
			return nil, true
		}
	}
	return nil, false
}

func (m *Model) commitRespInput() {
	v := &m.resp
	val := v.input.Value()
	switch v.inputMode {
	case respInputSearch:
		v.search = val
		v.current = 0
		m.stopRespInput()
		m.refreshResponse(true)
		switch {
		case val == "":
			m.setStatus("Search cleared", false)
		case len(v.matches) == 0:
			m.setStatus(fmt.Sprintf("No matches for %q", val), true)
		default:
			m.scrollToCurrentMatch()
			m.setStatus(fmt.Sprintf("%d matches for %q • n/N: next/previous", len(v.matches), val), false)
		}
	case respInputFilter:
		v.applyFilter(val)
		m.stopRespInput()
		m.refreshResponse(false)
		switch {
		case v.filter == "":
			m.setStatus("Filter cleared", false)
		case v.filterErr != "":
			m.setStatus("Filter: "+v.filterErr, true)
		default:
			m.setStatus("Filter applied: "+v.filter+" • Esc to clear", false)
		}
	case respInputSave:
		path := m.resolveSavePath(val)
		if path == "" {
			m.setStatus("File name cannot be empty", true)
			return
		}
		if _, err := os.Stat(path); err == nil && v.saveConfirm != path {
			v.saveConfirm = path
			m.setStatus(fmt.Sprintf("%s exists — press Enter again to overwrite", path), true)
			return
		}
		data := v.exportBytes()
		if v.saveHeaders {
			data = []byte(plainHeaders(v.headers))
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			m.setStatus("Save failed: "+err.Error(), true)
			return
		}
		m.stopRespInput()
		m.setStatus(fmt.Sprintf("✓ Saved %s to %s", formatSize(len(data)), path), false)
	}
}

func (m *Model) resolveSavePath(name string) string {
	name = expandPath(name)
	if name == "" {
		return ""
	}
	if filepath.IsAbs(name) {
		return name
	}
	dir := m.opts.ExportDir
	if dir == "" {
		if wd, err := os.Getwd(); err == nil {
			dir = wd
		}
	}
	return filepath.Join(dir, name)
}

func (m *Model) defaultSaveName() string {
	ct := strings.ToLower(m.resp.contentType)
	ext := ".txt"
	switch {
	case m.resp.filter != "" && m.resp.filterErr == "":
		ext = ".json"
	case strings.Contains(ct, "json"):
		ext = ".json"
	case strings.Contains(ct, "html"):
		ext = ".html"
	case strings.Contains(ct, "xml"):
		ext = ".xml"
	case strings.HasPrefix(ct, "image/png"):
		ext = ".png"
	case strings.HasPrefix(ct, "image/jpeg"):
		ext = ".jpg"
	case strings.HasPrefix(ct, "image/gif"):
		ext = ".gif"
	case strings.HasPrefix(ct, "application/pdf"):
		ext = ".pdf"
	case m.resp.binary:
		ext = ".bin"
	}
	return "response" + ext
}

// renderResponseToolbar returns the input line or tool hints shown next to
// the response tabs.
