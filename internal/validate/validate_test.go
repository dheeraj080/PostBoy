package validate

import (
	"strings"
	"testing"

	"github.com/dheeraj080/PostBoy/internal/collection"
	"github.com/dheeraj080/PostBoy/internal/config"
)

func wantProblem(t *testing.T, problems []string, fragment string) {
	t.Helper()
	for _, p := range problems {
		if strings.Contains(p, fragment) {
			return
		}
	}
	t.Errorf("problems %q do not contain %q", problems, fragment)
}

func TestConfigDefaultIsValid(t *testing.T) {
	if got := Config(config.Default()); len(got) != 0 {
		t.Fatalf("default config has problems: %v", got)
	}
}

func TestConfigProblems(t *testing.T) {
	cfg := config.Default()
	cfg.Environments[0].Name = ""
	cfg.Environments[0].Vars["bad-name"] = "x"
	cfg.SecretNames = []string{"also-bad"}
	cfg.TimeoutSeconds = -1

	got := Config(cfg)
	wantProblem(t, got, "environment[0] has no name")
	wantProblem(t, got, `invalid variable name "bad-name"`)
	wantProblem(t, got, `invalid secret name "also-bad"`)
	wantProblem(t, got, "timeout_seconds must not be negative")
}

func TestCollectionsDefaultIsValid(t *testing.T) {
	cols := []collection.Collection{{
		Name:     "api",
		Requests: []config.Request{{Method: "GET", URL: "http://example.com"}},
	}}
	if got := Collections(cols); len(got) != 0 {
		t.Fatalf("unexpected problems: %v", got)
	}
}

func TestCollectionsProblems(t *testing.T) {
	cols := []collection.Collection{
		{
			Name:      "",
			Variables: map[string]string{"bad-name": "x"},
			Requests: []config.Request{{
				Method:         "",
				URL:            "",
				ExpectedStatus: 700,
				Headers:        []config.KeyValue{{Key: ""}},
				Assertions: []config.Assertion{
					{Type: "cookie"},
					{Type: "json", Op: "gt"},
					{Type: "header"},
					{Type: "status", Value: "abc"},
				},
				Captures: map[string]string{"bad-name": "x"},
				SetVars:  map[string]string{"also-bad": "x"},
			}},
		},
		{Name: ""},
	}

	got := Collections(cols)
	wantProblem(t, got, "collections[0] has no name")
	wantProblem(t, got, "duplicate collection name")
	wantProblem(t, got, `invalid variable name "bad-name"`)
	wantProblem(t, got, "method is empty")
	wantProblem(t, got, "URL is empty")
	wantProblem(t, got, "expected_status 700 out of range")
	wantProblem(t, got, "headers[0] has no key")
	wantProblem(t, got, `unknown type "cookie"`)
	wantProblem(t, got, `unknown op "gt"`)
	wantProblem(t, got, "assertions[2]: path is required")
	wantProblem(t, got, `invalid status value "abc"`)
	wantProblem(t, got, `invalid capture variable name "bad-name"`)
	wantProblem(t, got, `invalid set_vars name "also-bad"`)
}
