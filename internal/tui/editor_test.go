package tui

import (
	"reflect"
	"testing"
)

func TestSplitEditorCommand(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    []string
		wantErr bool
	}{
		{name: "simple", in: "vi", want: []string{"vi"}},
		{name: "with flags", in: "code --wait", want: []string{"code", "--wait"}},
		{name: "quoted path", in: `"C:\Program Files\Vim\gvim.exe" -f`, want: []string{`C:\Program Files\Vim\gvim.exe`, "-f"}},
		{name: "single quotes", in: "'my editor' -f", want: []string{"my editor", "-f"}},
		{name: "empty", in: "  ", want: nil},
		{name: "unterminated quote", in: `"vi`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := splitEditorCommand(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("splitEditorCommand(%q) error = %v, wantErr %v", tt.in, err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("splitEditorCommand(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
