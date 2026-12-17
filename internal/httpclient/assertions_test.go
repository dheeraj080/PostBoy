package httpclient

import (
	"net/http"
	"testing"

	"github.com/dheeraj080/PostBoy/internal/config"
)

func TestCheckAssertions(t *testing.T) {
	res := Response{
		StatusCode: 201,
		Headers:    http.Header{"Content-Type": {"application/json; charset=utf-8"}},
		Body:       []byte(`{"data":{"id":42,"name":"alice"}}`),
	}

	tests := []struct {
		name       string
		assertions []config.Assertion
		want       int
	}{
		{
			name:       "status equal",
			assertions: []config.Assertion{{Type: "status", Value: "201"}},
		},
		{
			name:       "status mismatch",
			assertions: []config.Assertion{{Type: "status", Value: "200"}},
			want:       1,
		},
		{
			name:       "body contains",
			assertions: []config.Assertion{{Type: "body", Op: "contains", Value: "alice"}},
		},
		{
			name:       "json equal",
			assertions: []config.Assertion{{Type: "json", Path: "data.id", Value: "42"}},
		},
		{
			name:       "json mismatch",
			assertions: []config.Assertion{{Type: "json", Path: "data.id", Value: "7"}},
			want:       1,
		},
		{
			name:       "json exists missing",
			assertions: []config.Assertion{{Type: "json", Path: "data.missing", Op: "exists"}},
			want:       1,
		},
		{
			name:       "header contains",
			assertions: []config.Assertion{{Type: "header", Path: "Content-Type", Op: "contains", Value: "json"}},
		},
		{
			name:       "header exists missing",
			assertions: []config.Assertion{{Type: "header", Path: "X-None", Op: "exists"}},
			want:       1,
		},
		{
			name:       "unknown type",
			assertions: []config.Assertion{{Type: "cookie"}},
			want:       1,
		},
		{
			name:       "invalid status op",
			assertions: []config.Assertion{{Type: "status", Op: "contains", Value: "201"}},
			want:       1,
		},
		{
			name: "counts each failure",
			assertions: []config.Assertion{
				{Type: "status", Value: "200"},
				{Type: "json", Path: "data.name", Value: "bob"},
			},
			want: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CheckAssertions(res, tt.assertions)
			if len(got) != tt.want {
				t.Fatalf("failures=%v want %d", got, tt.want)
			}
		})
	}
}
