package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDocsThemeDefaultIsGregal(t *testing.T) {
	if got := docsTheme("").Name; got != "gregal" {
		t.Fatalf("sense marca ni tria, el tema de Docs ha de ser gregal: %q", got)
	}
	if got := docsTheme("Elegant").Name; got != "elegant" {
		t.Fatalf("un tema triat: %q", got)
	}
	if got := docsTheme("no-existeix").Name; got != "gregal" {
		t.Fatalf("un nom desconegut és com no triar-ne cap: %q", got)
	}

	s := backlogServer(t)
	rec := httptest.NewRecorder()
	s.handleDocTheme(rec, httptest.NewRequest(http.MethodGet, "/api/docs/theme?theme=modern", nil))
	var out struct {
		Vars    map[string]string   `json:"vars"`
		Name    string              `json:"name"`
		Default string              `json:"default"`
		Themes  []map[string]string `json:"themes"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Name != "modern" || out.Default != "gregal" || out.Vars["--doc-accent"] != "#EF476F" {
		t.Fatalf("%+v", out)
	}
	found := false
	for _, th := range out.Themes {
		if th["name"] == "gregal" && th["accent2"] == "#E0A458" {
			found = true
		}
	}
	if !found {
		t.Fatalf("falta gregal a la llista: %+v", out.Themes)
	}
}

func TestWordExportDoesNotRepeatTheTitle(t *testing.T) {
	if got := withoutTitleHeading("# Informe\n\n*5 de desembre*\n\n## Context", "informe"); got != "*5 de desembre*\n\n## Context" {
		t.Fatalf("%q", got)
	}
	for _, md := range []string{"# Un altre títol\n\nText", "## Informe\n\nText", "Informe"} {
		if got := withoutTitleHeading(md, "Informe"); got != md {
			t.Fatalf("no és el títol, es queda: %q → %q", md, got)
		}
	}
}
