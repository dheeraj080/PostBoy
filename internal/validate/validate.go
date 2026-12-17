// Package validate checks persisted config and collections for problems that
// Normalize cannot repair automatically.
package validate

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/dheeraj080/PostBoy/internal/collection"
	"github.com/dheeraj080/PostBoy/internal/config"
	"github.com/dheeraj080/PostBoy/internal/interp"
)

// Config returns human-readable problems in cfg.
func Config(cfg config.Config) []string {
	var out []string
	for i, env := range cfg.Environments {
		where := fmt.Sprintf("config: environment[%d]", i)
		if strings.TrimSpace(env.Name) == "" {
			out = append(out, where+" has no name")
		}
		for name := range env.Vars {
			if !interp.ValidVarName(name) {
				out = append(out, fmt.Sprintf("%s: invalid variable name %q", where, name))
			}
		}
	}
	for _, name := range cfg.SecretNames {
		if !interp.ValidSecretName(name) {
			out = append(out, fmt.Sprintf("config: invalid secret name %q", name))
		}
	}
	if cfg.TimeoutSeconds < 0 {
		out = append(out, "config: timeout_seconds must not be negative")
	}
	// Draft is an in-progress editor buffer, not a saved request; an empty
	// method or URL there is expected and Normalize fills in the defaults.
	return out
}

// Collections returns human-readable problems in cols.
func Collections(cols []collection.Collection) []string {
	var out []string
	names := make(map[string]bool, len(cols))
	for i, c := range cols {
		where := fmt.Sprintf("collections[%d]", i)
		if strings.TrimSpace(c.Name) == "" {
			out = append(out, where+" has no name")
		}
		if names[c.Name] {
			out = append(out, fmt.Sprintf("%s: duplicate collection name %q", where, c.Name))
		}
		names[c.Name] = true
		for name := range c.Variables {
			if !interp.ValidVarName(name) {
				out = append(out, fmt.Sprintf("%s: invalid variable name %q", where, name))
			}
		}
		for j, r := range c.Requests {
			out = append(out, request(fmt.Sprintf("%s.requests[%d]", where, j), r)...)
		}
	}
	return out
}

func request(where string, r config.Request) []string {
	var out []string
	if strings.TrimSpace(r.Method) == "" {
		out = append(out, where+": method is empty")
	}
	if strings.TrimSpace(r.URL) == "" {
		out = append(out, where+": URL is empty")
	}
	if r.TimeoutSeconds < 0 {
		out = append(out, where+": timeout_seconds must not be negative")
	}
	if r.ExpectedStatus < 0 || r.ExpectedStatus > 599 {
		out = append(out, fmt.Sprintf("%s: expected_status %d out of range", where, r.ExpectedStatus))
	}

	for _, list := range []struct {
		name  string
		items []config.KeyValue
	}{
		{"headers", r.Headers}, {"params", r.Params}, {"form", r.Form},
	} {
		for i, kv := range list.items {
			if strings.TrimSpace(kv.Key) == "" {
				out = append(out, fmt.Sprintf("%s: %s[%d] has no key", where, list.name, i))
			}
		}
	}

	for i, a := range r.Assertions {
		whereA := fmt.Sprintf("%s.assertions[%d]", where, i)
		typ := strings.ToLower(strings.TrimSpace(a.Type))
		switch typ {
		case "status", "body", "json", "header":
		default:
			out = append(out, fmt.Sprintf("%s: unknown type %q", whereA, a.Type))
		}
		switch op := strings.ToLower(strings.TrimSpace(a.Op)); op {
		case "", "eq", "contains", "exists":
		default:
			out = append(out, fmt.Sprintf("%s: unknown op %q", whereA, a.Op))
		}
		if (typ == "json" || typ == "header") && strings.TrimSpace(a.Path) == "" {
			out = append(out, whereA+": path is required")
		}
		if typ == "status" {
			if _, err := strconv.Atoi(strings.TrimSpace(a.Value)); err != nil {
				out = append(out, fmt.Sprintf("%s: invalid status value %q", whereA, a.Value))
			}
		}
	}

	for name := range r.Captures {
		if !interp.ValidVarName(name) {
			out = append(out, fmt.Sprintf("%s: invalid capture variable name %q", where, name))
		}
	}
	for name := range r.SetVars {
		if !interp.ValidVarName(name) {
			out = append(out, fmt.Sprintf("%s: invalid set_vars name %q", where, name))
		}
	}
	return out
}
