package httpclient

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/dheeraj080/PostBoy/internal/config"
	"github.com/tidwall/gjson"
)

// CheckAssertions evaluates assertions against a response and returns one
// human-readable message per failed assertion.
func CheckAssertions(res Response, assertions []config.Assertion) []string {
	var failures []string
	for i, a := range assertions {
		if msg := checkAssertion(res, a); msg != "" {
			failures = append(failures, fmt.Sprintf("#%d %s: %s", i+1, describeAssertion(a), msg))
		}
	}
	return failures
}

func checkAssertion(res Response, a config.Assertion) string {
	typ := strings.ToLower(strings.TrimSpace(a.Type))
	op := strings.ToLower(strings.TrimSpace(a.Op))
	if op == "" {
		op = "eq"
	}

	switch typ {
	case "status":
		want, err := strconv.Atoi(strings.TrimSpace(a.Value))
		if err != nil {
			return fmt.Sprintf("invalid status value %q", a.Value)
		}
		return compareInt("status", res.StatusCode, want, op)
	case "body":
		return compareString("body", string(res.Body), a.Value, op)
	case "json":
		value := gjson.GetBytes(res.Body, a.Path)
		if !value.Exists() {
			return fmt.Sprintf("json %q does not exist", a.Path)
		}
		return compareString(fmt.Sprintf("json %q", a.Path), value.String(), a.Value, op)
	case "header":
		return compareString(fmt.Sprintf("header %q", a.Path), res.Headers.Get(a.Path), a.Value, op)
	default:
		return fmt.Sprintf("unknown assertion type %q", a.Type)
	}
}

func compareString(label, got, want, op string) string {
	switch op {
	case "eq":
		if got == want {
			return ""
		}
		return fmt.Sprintf("%s = %q, want %q", label, got, want)
	case "contains":
		if strings.Contains(got, want) {
			return ""
		}
		return fmt.Sprintf("%s = %q, does not contain %q", label, got, want)
	case "exists":
		if got != "" {
			return ""
		}
		return fmt.Sprintf("%s is empty", label)
	default:
		return fmt.Sprintf("unknown assertion op %q", op)
	}
}

func compareInt(label string, got, want int, op string) string {
	if op != "eq" {
		return fmt.Sprintf("op %q is not valid for status", op)
	}
	if got == want {
		return ""
	}
	return fmt.Sprintf("%s = %d, want %d", label, got, want)
}

func describeAssertion(a config.Assertion) string {
	if a.Path != "" {
		return a.Type + " " + a.Path
	}
	return a.Type
}
