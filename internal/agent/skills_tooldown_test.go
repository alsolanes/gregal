package agent

import (
	"strings"
	"testing"
)

func TestSkillThatWorksAroundAFailedToolIsNotSaved(t *testing.T) {
	dir := t.TempDir()
	_, err := DesaSkill([]string{dir}, "web-sense-navegador", "Construir i validar una web quan el navegador no respon: tests amb jsdom.", "1. Prova amb jsdom.")
	if err == nil || !strings.Contains(err.Error(), "temporary") {
		t.Fatalf("err = %v", err)
	}
	if _, err := DesaSkill([]string{dir}, "web-estatica", "Construir una web estàtica i publicar-la amb publish.", "1. write index.html\n2. publish"); err != nil {
		t.Fatalf("una skill normal s'ha de desar: %v", err)
	}
}
