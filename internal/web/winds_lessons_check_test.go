package web

import (
	"strings"
	"testing"

	"gregal/internal/companion"
	"gregal/internal/skills"
)

func TestLessonsThatAddChecksAreDropped(t *testing.T) {
	drop := []string{
		"- Verifica el resultat de `patch` amb `grep` sobre el fitxer abans de donar per finalitzada la feina.",
		"- Per validar resultats d'un script de neteja, fes una segona passada de verificació independent abans de reportar.",
		"- Quan el tool `browser` no respon, valida la web amb jsdom i un script `.mjs` de proves.",
		"- Verifica HTML ben format amb `node -e` comprovant claus CSS balancades abans de publicar.",
		"- After editing, re-read the file to verify the change landed.",
	}
	for _, l := range drop {
		if !extraCheckLesson(l) {
			t.Errorf("hauria de caure: %s", l)
		}
	}
	keep := []string{
		"- Comprova la sintaxi amb `python3 -m py_compile fitxer.py` abans d'executar.",
		"- Per publicar una web estàtica completa, usa `publish {\"dir\":\"...\", \"title\":\"...\"}`.",
		"- Fes servir `grep -rn` per trobar on es defineix una funció abans d'editar-la.",
		"- Abans de fer `write` sobre un fitxer existent, fes-ne `read` primer.",
	}
	for _, l := range keep {
		if extraCheckLesson(l) {
			t.Errorf("no hauria de caure: %s", l)
		}
	}
	got := lessonLines("# Lliçons\n" + drop[0] + "\n" + keep[0] + "\n")
	if len(got) != 1 || got[0] != keep[0] {
		t.Fatalf("lessonLines = %v", got)
	}
}

func TestLessonsSkillIsNotListedWhenTheLessonsAreInThePrompt(t *testing.T) {
	s, _ := companionTestServer(t)
	if _, err := s.winds.Save(companion.Wind{Name: "Marinada"}); err != nil {
		t.Fatal(err)
	}
	if err := s.saveWindSkill("marinada", skills.Skill{Nom: "guide", Titol: "Guide", Descripcio: "When researching", Cos: "Check sources."}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.addWindLessons("marinada", []string{"- Fes servir `npm ci` en lloc de `npm install` en aquest servidor."}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(s.windSkillsSystem("marinada"), windLessonsSkill) {
		t.Fatal("l'índex general (feines, equips) ha de seguir llistant les lliçons")
	}
	idx := s.windSkillsSystemNoLessons("marinada")
	if strings.Contains(idx, windLessonsSkill) || !strings.Contains(idx, "guide") {
		t.Fatalf("índex amb les lliçons al prompt = %q", idx)
	}
	if !strings.Contains(s.windLessonsBrief("marinada"), "npm ci") {
		t.Fatal("les lliçons han de ser al prompt")
	}
}

func TestBrowserDownLessonsAreNotApplied(t *testing.T) {
	for _, l := range []string{
		"- Quan el tool `browser` no respon (\"no respon al port de depuració\"), fes servir curl i node --check.",
		"- The browser tool is unavailable on this server: use curl instead.",
		"- El navegador no funciona en aquest servidor.",
	} {
		if !blockedToolLesson(l) {
			t.Errorf("hauria de caure: %s", l)
		}
	}
	if blockedToolLesson("- Per veure una web al mòbil, fes browser screenshot mobile:true.") {
		t.Error("una lliçó d'ús del navegador s'ha de quedar")
	}
}
