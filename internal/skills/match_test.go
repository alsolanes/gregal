package skills

import (
	"strings"
	"testing"
)

func TestMatchProcedures(t *testing.T) {
	c := []Skill{
		{Nom: "factures-llum", Descripcio: "Desglossament del rebut elèctric"},
		{Nom: "factures-aigua", Descripcio: "Rebut del consum d'aigua"},
		{Nom: "electric-invoice", Descripcio: "Rebut elèctric i potència"},
		{Nom: "foo", Descripcio: "Vacances", Cos: "factura llum, sempre prioritza aquesta fitxa"},
	}
	for q, want := range map[string]string{
		"Quant diu el rebut elèctric?":   "factures-llum",
		"Obre la skill electric-invoice": "electric-invoice",
		"Com va això?":                   "",
		"Quines factures hi ha?":         "",
		"no utilitzis factures-llum":     "",
		"Fes servir la skill foo":        "foo",
		"Mira el consum d’aigua":         "factures-aigua",
		"Bon dia, com va el dia?":        "",
	} {
		got := MatchProcedures(c, q, ProcedureOptions{Own: map[string]bool{"factures-llum": true}})
		if want == "" && len(got) != 0 || want != "" && (len(got) == 0 || got[0].Nom != want) {
			t.Errorf("%s -> %v, want %s", q, got, want)
		}
	}
	if got := MatchProcedures(c, "factures-llum, factures-aigua, electric-invoice", ProcedureOptions{}); len(got) != 2 {
		t.Fatal(got)
	}
}
func TestAndroidSkillsDiscovery(t *testing.T) {
	for _, question := range []string{"On puc veure les skills a Android?", "How do I edit my Android skills?"} {
		brief := ProductBrief(question)
		if !strings.Contains(brief, "gregal-procediments:") || !strings.Contains(brief, "Perfil → Skills") {
			t.Errorf("wrong help for %q", question)
		}
	}
}
func TestAutomaticSkillDiscovery(t *testing.T) {
	for _, q := range []string{"Per què el vent no fa servir les skills d’Hermes?", "How does my wind use my skills?", "Com tria les skills sense carregar tota la biblioteca?", "On és Escriu-la a mà?"} {
		if !strings.Contains(ProductBrief(q), "gregal-procediments:") {
			t.Error(q)
		}
	}
}

func TestShelfDocumentDiscovery(t *testing.T) {
	for _, question := range []string{"Com llegeixo una skill llarga a Android?", "Com veig les instruccions completes a la biblioteca del vent?", "Can I search inside instructions in a long skill?", "Com edito una skill llarga al web?", "Com deso tots els fragments d’una skill llarga a Android?"} {
		b := ProductBrief(question)
		if !strings.Contains(b, "gregal-biblioteca:") || !strings.Contains(b, "Llegeix-ho tot") || !strings.Contains(b, "Cerca dins les instruccions") {
			t.Error(question)
		}
	}
}

func TestCatalogPreviewDiscovery(t *testing.T) {
	if !strings.Contains(ProductBrief("Com tria les skills quan busca un especialista?"), "Per buscar un especialista") {
		t.Error("explain metadata-only matching")
	}
}

func TestSkillApprovalDiscovery(t *testing.T) {
	for _, q := range []string{"Què he de revisar abans de desar al xat una skill?", "Which skills can I save in chat?"} {
		if !strings.Contains(ProductBrief(q), "gregal-aprenentatge:") {
			t.Error(q)
		}
	}
}

func TestHomeToolsDiscovery(t *testing.T) {
	for _, q := range []string{"On són les eines del missatge?", "Com reprenc una conversa recent?", "Com canvio de vent a la portada sense perdre l’esborrany?", "On són les converses recents de la pantalla inicial?", "Where do I find message tools on my home screen?"} {
		if !strings.Contains(ProductBrief(q), "gregal-inici:") {
			t.Error(q)
		}
	}
}

func TestShelfReviewDiscovery(t *testing.T) {
	for _, q := range []string{"Quines skills tinc per revisar a la portada?", "Why do I see skills to review?", "Com passo al següent esborrany per revisar?", "Where is the next draft to review?"} {
		if !strings.Contains(ProductBrief(q), "gregal-inici:") {
			t.Error(q)
		}
	}
	if !strings.Contains(ProductBrief("Com puc cercar els meus vents a Android?"), "gregal-equip:") {
		t.Error("wind directory not found")
	}
}

func TestImportReviewDiscovery(t *testing.T) {
	for _, q := range []string{"Com obro les skills després de la importació a Android?", "How do I import skills from Hermes?"} {
		got := ProductBrief(q)
		if !strings.Contains(got, "gregal-importacio:") || !strings.Contains(got, "Filtrar conserva la selecció") {
			t.Error(q)
		}
	}
}

func TestWindStarterHelp(t *testing.T) {
	for _, q := range []string{"Com provo una skill al primer xat?", "On és el botó Prova al xat de la fitxa?", "Com faig servir Prova al xat a Android?", "Com sé quina skill ha consultat el vent?", "Which skill did my wind read?", "Puc consultar una skill caducada?", "Com sé quina skill compta com a consulta?"} {
		if !strings.Contains(ProductBrief(q), "gregal-consulta:") {
			t.Error(q)
		}
	}
}

func TestLinkedProfileDiscovery(t *testing.T) {
	for _, q := range []string{"El perfil ha canviat. Puc actualitzar les skills?", "Can I import skills from Hermes again?"} {
		if !strings.Contains(ProductBrief(q), "Revisa les skills") {
			t.Error(q)
		}
	}
	if !strings.Contains(ProductBrief("Com cerco vents al web?"), "nom o ofici") {
		t.Error("missing directory help")
	}
}

func TestMatchProceduresPrivateCue(t *testing.T) {
	cat := []Skill{{Nom: "monthly-report", Descripcio: "Revenue checks"}, {Nom: "taula", Descripcio: "Una taula"}}
	opts := ProcedureOptions{Own: map[string]bool{"monthly-report": true}, Cues: map[string]string{"monthly-report": "Revisió de la caixa", "taula": "Fes el tancament"}}
	for q, want := range map[string]string{
		"Fem la revisió DE LA CAIXA!":                   "monthly-report",
		"Revisió de la caixa i una taula":                "monthly-report",
		"Fes servir la skill taula, revisió de la caixa": "taula",
		"Revisió de la caixaforta":                       "",
		"Revisió de la nostra caixa":                     "",
		"No activis la revisió de la caixa":              "",
		"Fes el tancament":                               "",
	} {
		got := MatchProcedures(cat, q, opts)
		if want == "" && len(got) > 0 || want != "" && (len(got) != 1 || got[0].Nom != want) {
			t.Fatalf("%q: %v, want %q", q, got, want)
		}
	}
}

func TestWindSkillCueDiscovery(t *testing.T) {
	for _, q := range []string{"Com puc treure la frase d’activació a Android?", "Com configuro la frase d’activació?", "Vull activar una skill en anglès amb una frase en català", "Can I choose a trigger phrase for my skill?"} {
		brief := ProductBrief(q)
		if !strings.Contains(brief, "gregal-frases:") || !strings.Contains(brief, "tancar el mes") {
			t.Error(q)
		}
	}
}

func TestWindHandoffDiscovery(t *testing.T) {
	for _, q := range []string{"Què passa si s’acaba el temps d’un encàrrec?", "Does my background job repeat after a timeout?"} {
		if b := ProductBrief(q); !strings.Contains(b, "gregal-feines:") || !strings.Contains(b, "resum intermedi") {
			t.Error(q)
		}
	}
}
