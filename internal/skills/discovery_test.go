package skills

import (
	"fmt"
	"strings"
	"testing"
)

func TestProductDiscovery(t *testing.T) {
	for q, id := range map[string]string{"Com puc detectar Hermes sense triar cap carpeta?": "importacio", "Com activo els esborranys automàtics?": "aprenentatge", "How do I share a skill?": "aprenentatge", "Com funciona la cerca semàntica?": "aprenentatge", "On surt Converteix-ho en una skill?": "bibliotecari", "Com puc millorar una skill?": "bibliotecari", "Com funciona el perfil detectat?": "importacio", "Com activo /persistent?": "persistent", "Com puc importar skills?": "importacio", "Hi ha cap vent Bibliotecari?": "bibliotecari", "What does the Librarian do?": "bibliotecari", "Qui són els vents?": "equip", "Què és la Rotllana?": "grups", "On és la memòria?": "memoria", "Com creo rutines?": "feines", "Què és l’Estudi?": "estudi", "Com afegeixo connexions?": "connexions", "Com importo l’Ada d’Hermes?": "importacio"} {
		if !strings.Contains(ProductBrief(q), "gregal-"+id+":") {
			t.Error(q)
		}
	}
	if ProductBrief("Bon dia!") != "" {
		t.Fatal("unrelated prompt")
	}
}
func TestMenuDiscovery(t *testing.T) {
	for _, q := range []string{"On són els xats al menú lateral d’Android?", "How do I open the spaces menu?"} {
		if !strings.Contains(ProductBrief(q), "gregal-menus:") {
			t.Error(q)
		}
	}
}

func TestBudgetSearch(t *testing.T) {
	t.Setenv("GREGAL_SKILL_INDEX_CHARS", "512")
	var cat []Skill
	for i := 0; i < 200; i++ {
		cat = append(cat, Skill{Nom: fmt.Sprintf("test-%d", i), Descripcio: strings.Repeat("à", 150)})
	}
	cat[199].Cos = "orquídies"
	idx := Index(cat)
	if len([]rune(idx)) > 512 || strings.Contains(idx, "test-199") || !strings.Contains(Search(cat, "orquidies"), "test-199") {
		t.Fatal(idx)
	}
}

func TestRankedSkillSearch(t *testing.T) {
	cat := []Skill{{Nom: "alpha", Descripcio: "total"}, {Nom: "beta", Descripcio: "total"}, {Nom: "gamma", Descripcio: "total"}, {Nom: "delta", Descripcio: "total"}, {Nom: "offtopic", Descripcio: "other"}}
	result := RankedSearch(cat, "total", map[string]int{"beta": 2, "offtopic": 10}, map[string]int{"delta": 4}, 3)
	if !strings.HasPrefix(result, "- delta:") || strings.Index(result, "beta") > strings.Index(result, "alpha") || strings.Contains(result, "offtopic") || strings.Count(result, "\n") != 3 {
		t.Fatal(result)
	}
}
