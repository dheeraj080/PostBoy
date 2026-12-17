package importer

import "testing"

// FuzzParseCurl guards the hand-written tokenizer and option parser against
// panics on malformed or hostile curl command lines.
func FuzzParseCurl(f *testing.F) {
	for _, seed := range []string{
		`curl http://localhost:8080/api`,
		`curl -X POST -H 'Content-Type: application/json' -d '{"a":1}' https://example.com`,
		`curl --user agent --data-urlencode 'a=b c' --url https://example.com/x`,
		`curl -H "X-Test: {{TOKEN}}" -F 'file=@a.txt' https://example.com/upload`,
		"curl \\\n  -X PUT \\\n  https://example.com",
		`curl -d $'a\nb' https://example.com`,
		`curl^`,
		"curl `",
		"curl \x00 -X",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, cmd string) {
		_, _, _ = ParseCurl(cmd)
	})
}

// FuzzTokenize exercises the shell-quoting state machine directly, including
// unbalanced quotes and continuation markers that ParseCurl may reject early.
func FuzzTokenize(f *testing.F) {
	for _, seed := range []string{
		`curl -X POST "https://example.com"`,
		`'single quoted' "double quoted" $'ansi quoted'`,
		`unclosed " quote`,
		`back\\slash`,
		"\n\\\r\n",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, cmd string) {
		_, _ = tokenize(normalizeContinuations(cmd))
	})
}
