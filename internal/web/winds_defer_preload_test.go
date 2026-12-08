package web

import (
	"testing"

	"gregal/internal/llm"
)

// Una feina de construir porta les eines de construir des del primer pas, i
// carregar-ne una que ja hi és no canvia la llista (la caché de prefix
// depèn que la llista d'eines no es mogui a mig torn).
func TestBuildTaskPreloadKeepsToolListStable(t *testing.T) {
	all := []llm.ToolSpec{{Name: "read"}, {Name: "bash"}, {Name: "browser"}, {Name: "publish"}, {Name: "app"}, {Name: "read_image"}, {Name: "docx"}}
	active, def := deferWindSpecs(all)
	l := newWindToolLoader(def)
	l.Preload(windPreloadBuild...)
	first := l.With(active)
	names := map[string]bool{}
	for _, s := range first {
		names[s.Name] = true
	}
	for _, n := range windPreloadBuild {
		if !names[n] {
			t.Fatalf("%s havia de ser-hi des del primer pas: %v", n, names)
		}
	}
	if names["docx"] {
		t.Fatal("la resta continua diferida")
	}
	_ = l.Load(`{"names":["browser","publish"]}`)
	if got := l.With(active); len(got) != len(first) {
		t.Fatalf("carregar una eina ja precarregada no ha de canviar la llista: %d → %d", len(first), len(got))
	}
}

// patch s'usa tant com edit: és de les de sempre, no es carrega a mig torn.
func TestPatchIsACoreWindTool(t *testing.T) {
	active, def := deferWindSpecs([]llm.ToolSpec{{Name: "edit"}, {Name: "patch"}, {Name: "docx"}})
	if _, deferred := def["patch"]; deferred {
		t.Fatal("patch no ha de ser diferida")
	}
	found := false
	for _, s := range active {
		found = found || s.Name == "patch"
	}
	if !found {
		t.Fatal("patch ha de ser a la llista des del primer pas")
	}
}
