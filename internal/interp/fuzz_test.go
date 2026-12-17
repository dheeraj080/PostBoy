package interp

import "testing"

// FuzzExpand guards the template expander (nested references, dynamic values
// and secret substitution) against panics and runaway recursion.
func FuzzExpand(f *testing.F) {
	for _, seed := range []string{
		"{{BASE}}/users/{{ID}}",
		"{{ secret.TOKEN }}",
		"{{$uuid}}-{{$timestamp}}-{{$randomInt}}",
		"{{A}}",
		"{{ {{BAD}} }}",
		"{{{",
		"}}",
		"{{ secret. }}",
		"{{$unknown}}",
		"plain text",
	} {
		f.Add(seed, false)
		f.Add(seed, true)
	}

	secrets := fakeSecrets{"TOKEN": "s3cr3t"}
	env := map[string]string{
		"BASE": "https://api.test",
		"A":    "{{B}}",
		"B":    "{{A}}",
	}

	f.Fuzz(func(t *testing.T, input string, mask bool) {
		_ = Expand(input, env, secrets, mask)
	})
}
