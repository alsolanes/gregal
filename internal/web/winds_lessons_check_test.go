package web

import "testing"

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
