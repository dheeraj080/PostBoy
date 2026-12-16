package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dheeraj080/PostBoy/internal/httpclient"
)

func TestSaveHeadersFromHeadersTab(t *testing.T) {
	m := withResponse(t, newTestModel(t), "application/json", []byte(usersJSON))
	m.resTab = resTabHeaders

	m = press(t, m, "s")
	if !m.resp.saveHeaders || m.resp.input.Value() != "response-headers.txt" {
		t.Fatalf("save state: headers=%v name=%q", m.resp.saveHeaders, m.resp.input.Value())
	}
	m = press(t, m, "enter")

	data, err := os.ReadFile(filepath.Join(m.opts.ExportDir, "response-headers.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "Content-Type: application/json") || strings.Contains(string(data), "alice") {
		t.Fatalf("saved headers = %q", data)
	}
}

func TestCancelInvalidatesLateResponse(t *testing.T) {
	m := newTestModel(t)
	m.loading = true
	m.cancelReq = func() {}
	id := m.reqID

	m.cancelInFlight()
	if m.reqID == id || m.loading || m.cancelReq != nil || m.status != "Cancelled" {
		t.Fatalf("cancel state: id=%d loading=%v cancel=%v status=%q", m.reqID, m.loading, m.cancelReq != nil, m.status)
	}

	// A response from the cancelled request must not overwrite the UI.
	m = update(t, m, responseMsg{id: id, res: &httpclient.Response{StatusCode: 200}})
	if m.status != "Cancelled" || m.statusCode != 0 {
		t.Fatalf("late response was accepted: status=%q code=%d", m.status, m.statusCode)
	}
}

func TestSendIgnoredWhileModalOpen(t *testing.T) {
	m := newTestModel(t)
	m.modal = modalHelp
	id := m.reqID

	m = press(t, m, "alt+r")
	if m.modal != modalHelp || m.reqID != id {
		t.Fatalf("send leaked into modal: modal=%d id=%d", m.modal, m.reqID)
	}
}
