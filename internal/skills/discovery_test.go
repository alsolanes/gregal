package skills

import (
	"fmt"
	"strings"
	"testing"
)

func TestProductDiscovery(t *testing.T) {
	for q, id := range map[string]string{"Com puc detectar Hermes sense triar cap carpeta?": "importacio", "On surt Converteix-ho en una skill?": "bibliotecari", "Com puc millorar una skill?": "bibliotecari", "Com funciona el perfil detectat?": "importacio", "Com activo /persistent?": "persistent", "Com puc importar skills?": "importacio", "Hi ha cap vent Bibliotecari?": "bibliotecari", "What does the Librarian do?": "bibliotecari", "Qui són els vents?": "equip", "Què és la Rotllana?": "grups", "On és la memòria?": "memoria", "Com creo rutines?": "feines", "Què és l’Estudi?": "estudi", "Com afegeixo connexions?": "connexions", "Com importo l’Ada d’Hermes?": "importacio"} {
		if !strings.Contains(ProductBrief(q), "gregal-"+id+":") {
			t.Error(q)
		}
	}
	if ProductBrief("Bon dia!") != "" {
		t.Fatal("unrelated prompt")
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
