package agent

import (
	"testing"

	"gregal/internal/llm"
)

func TestDocumentToolsOnlyForOfficeTasks(t *testing.T) {
	code := []llm.Message{{Role: "user", Content: "Create stats.py with a median function"}}
	office := []llm.Message{{Role: "user", Content: "Crea vendes.pptx amb un gràfic"}}
	has := func(hist []llm.Message, compact bool, name string) bool {
		for _, s := range SpecsForHist(ModeCode, compact, hist) {
			if s.Name == name {
				return true
			}
		}
		return false
	}
	for _, compact := range []bool{false, true} {
		for _, name := range []string{"office_create", "office_read", "office_render", "pdf_read", "pdf_edit", "pdf_create", "doc", "notebook"} {
			if has(code, compact, name) {
				t.Fatalf("una tasca de codi no ha de veure l'eina documental %s (compact=%v)", name, compact)
			}
		}
		if compact && has(code, true, "skill") {
			t.Fatal("una tasca de codi no ha de veure skill en mode compacte")
		}
		if !has(office, compact, "office_create") || !has(office, compact, "office_render") || !has(office, compact, "notebook") {
			t.Fatalf("una tasca d'Office ha de tenir les eines documentals (compact=%v)", compact)
		}
		if !compact && !has(office, false, "doc") {
			t.Fatal("una tasca d'Office ha de tenir doc en el perfil complet")
		}
		if compact && !has(office, true, "skill") {
			t.Fatal("una tasca d'Office ha de tenir skill en mode compacte")
		}
	}
	if !has(code, false, "skill") {
		t.Fatal("el perfil complet ha de conservar skill en una tasca de codi")
	}
	if !OfficeAlHist([]llm.Message{{Role: "user", Content: "fes un full de càlcul"}}) || OfficeAlHist([]llm.Message{{Role: "user", Content: "refactor the parser"}}) {
		t.Fatal("detecció d'Office")
	}
}

func names(specs []string) map[string]bool {
	m := map[string]bool{}
	for _, s := range specs {
		m[s] = true
	}
	return m
}

func specNames(mode string, compact bool) map[string]bool {
	var out []string
	for _, s := range SpecsFor(mode, compact) {
		out = append(out, s.Name)
	}
	return names(out)
}

func specNamesHist(mode string, compact bool, hist []llm.Message) map[string]bool {
	var out []string
	for _, s := range SpecsForHist(mode, compact, hist) {
		out = append(out, s.Name)
	}
	return names(out)
}

func TestSpecsForModes(t *testing.T) {
	code := specNames(ModeCode, false)
	chat := specNames(ModeChat, false)
	if !code["write"] || code["office_create"] || code["doc"] || code["notebook"] {
		t.Fatal("el mode code ha de tenir eines d'escriptura i amagar les documentals sense conversa d'Office")
	}
	if chat["write"] || chat["edit"] || chat["office_edit"] || chat["git_commit"] || chat["office_render"] {
		t.Fatal("chat no ha d'ensenyar eines d'escriptura ni documentals sense conversa d'Office")
	}
	if !chat["read"] {
		t.Fatal("chat ha de poder llegir")
	}
	chatOffice := specNamesHist(ModeChat, false, []llm.Message{{Role: "user", Content: "llegeix aquest pdf"}})
	if !chatOffice["office_render"] || !chatOffice["pdf_read"] || chatOffice["pdf_edit"] {
		t.Fatal("chat amb un PDF ha de poder llegir i revisar, no editar")
	}
	compact := specNames(ModeCode, true)
	if len(compact) >= len(code) || compact["browser"] || compact["gh_pr_create"] || compact["office_create"] || compact["skill"] || !compact["edit"] || !compact["bash"] {
		t.Fatalf("conjunt compacte: %v", compact)
	}
}
