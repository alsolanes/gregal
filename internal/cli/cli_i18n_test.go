package cli

import (
	"os"
	"path/filepath"

	"testing"
)

func TestConfigLanguage(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		name, contents, want string
	}{
		{"catalan", "lang: ca\nroles: invalid\n", "ca"},
		{"english", "lang: en\n", "en"},
		{"missing", "roles: {}\n", "en"},
		{"unsupported", "lang: fr\n", "en"},
		{"malformed", "lang: [\n", "en"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(dir, tc.name+".yaml")
			if err := os.WriteFile(path, []byte(tc.contents), 0o600); err != nil {
				t.Fatal(err)
			}
			if got := configLanguage(path); got != tc.want {
				t.Fatalf("configLanguage() = %q, want %q", got, tc.want)
			}
		})
	}
	if got := configLanguage(filepath.Join(dir, "missing.yaml")); got != "en" {
		t.Fatalf("missing config language = %q, want en", got)
	}
}
