package tools

import (
	"strings"
	"testing"
)

func TestLocalBrowserOnly(t *testing.T) {
	step := func(kv ...any) map[string]any {
		m := map[string]any{}
		for i := 0; i < len(kv); i += 2 {
			m[kv[i].(string)] = kv[i+1]
		}
		return m
	}
	for name, c := range map[string]struct {
		args map[string]any
		want string
	}{
		"local page":       {step("action", "open", "url", "http://localhost:5173/"), ""},
		"loopback address": {step("action", "open", "url", "http://127.0.0.1:8000/index.html"), ""},
		"keys":             {step("action", "press", "key", "ArrowLeft"), ""},
		"local batch":      {step("action", "batch", "steps", []any{step("action", "open", "url", "http://localhost:3000"), step("action", "press", "key", "Enter")}), ""},
		"outside site":     {step("action", "open", "url", "https://example.com/"), "local pages"},
		"lookalike host":   {step("action", "open", "url", "http://localhost.example.com/"), "local pages"},
		"file":             {step("action", "open", "url", "file:///etc/passwd"), "local pages"},
		"hidden in batch":  {step("action", "batch", "steps", []any{step("action", "open", "url", "http://localhost:3000"), step("action", "tab_new", "url", "https://example.com")}), "local pages"},
		"user's Chrome":    {step("action", "open", "url", "http://localhost:3000", "chrome", true), "Chrome"},
		"handoff":          {step("action", "handoff", "text", "sign in"), "nobody"},
	} {
		if got := LocalBrowserOnly("run-test", c.args); (got == "") != (c.want == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: %q", name, got)
		}
	}
}
