package tui

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// editorFinishedMsg is emitted after the external editor exits.
type editorFinishedMsg struct {
	body string
	err  error
}

// openBodyEditorCmd suspends the TUI and opens the raw request body in the
// user's $VISUAL/$EDITOR. If neither is set, Notepad (Windows) or vi is used.
var openBodyEditorCmd = func(text string) tea.Cmd {
	return func() tea.Msg {
		f, err := os.CreateTemp("", "postboy-body-*.txt")
		if err != nil {
			return editorFinishedMsg{err: err}
		}
		path := f.Name()
		if _, err := f.WriteString(text); err != nil {
			f.Close()
			os.Remove(path)
			return editorFinishedMsg{err: err}
		}
		f.Close()

		editor := strings.TrimSpace(os.Getenv("VISUAL"))
		if editor == "" {
			editor = strings.TrimSpace(os.Getenv("EDITOR"))
		}
		if editor == "" {
			if runtime.GOOS == "windows" {
				editor = "notepad"
			} else {
				editor = "vi"
			}
		}
		parts, err := splitEditorCommand(editor)
		if err != nil {
			os.Remove(path)
			return editorFinishedMsg{err: err}
		}
		if len(parts) == 0 {
			os.Remove(path)
			return editorFinishedMsg{err: os.ErrInvalid}
		}
		cmd := exec.Command(parts[0], append(parts[1:], path)...)
		return tea.ExecProcess(cmd, func(err error) tea.Msg {
			data, rerr := os.ReadFile(path)
			os.Remove(path)
			if err != nil {
				return editorFinishedMsg{err: err}
			}
			if rerr != nil {
				return editorFinishedMsg{err: rerr}
			}
			return editorFinishedMsg{body: string(data)}
		})()
	}
}

// splitEditorCommand splits $VISUAL/$EDITOR into an argv slice. Unlike
// strings.Fields it honours quotes, so paths such as
// `"C:\Program Files\Vim\gvim.exe" -f` work as expected.
func splitEditorCommand(s string) ([]string, error) {
	var (
		args    []string
		cur     strings.Builder
		quote   byte
		started bool
	)
	// On Windows a backslash is a path separator, not a shell escape.
	escapes := runtime.GOOS != "windows"
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == quote {
				quote = 0
				continue
			}
			if escapes && quote == '"' && c == '\\' && i+1 < len(s) {
				n := s[i+1]
				if strings.IndexByte("\"\\$`\n", n) >= 0 {
					cur.WriteByte(n)
					i++
					continue
				}
			}
			cur.WriteByte(c)
			continue
		}
		switch {
		case c == '\'' || c == '"':
			quote, started = c, true
		case escapes && c == '\\' && i+1 < len(s):
			cur.WriteByte(s[i+1])
			i++
			started = true
		case c == ' ' || c == '\t':
			if started {
				args = append(args, cur.String())
				cur.Reset()
				started = false
			}
		default:
			cur.WriteByte(c)
			started = true
		}
	}
	if quote != 0 {
		return nil, fmt.Errorf("unterminated quote in editor command %q", s)
	}
	if started {
		args = append(args, cur.String())
	}
	return args, nil
}
