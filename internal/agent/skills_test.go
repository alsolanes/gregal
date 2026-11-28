package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/skills"
)

// L'eina `skill` obre la del projecte i, si el nom no hi és, diu quines
// hi ha: un nom mal escrit no ha de costar un pas perdut.
func TestEinaSkill(t *testing.T) {
	original := skills.Habilitades()
	t.Cleanup(func() { _ = skills.DefineixHabilitades(original) })
	dir := t.TempDir()
	sk := filepath.Join(dir, ".gregal", "skills")
	if err := os.MkdirAll(sk, 0o755); err != nil {
		t.Fatal(err)
	}
	cos := "---\nnom: desplegament\ndescripcio: com es desplega això\n---\nAmb make deploy i prou.\n"
	if err := os.WriteFile(filepath.Join(sk, "desplegament.md"), []byte(cos), 0o600); err != nil {
		t.Fatal(err)
	}

	out, _, err := ExecIn("", dir, "skill", `{"nom":"desplegament"}`)
	if err != nil {
		t.Fatalf("hauria d'obrir-la: %v", err)
	}
	if !strings.Contains(out, "make deploy") {
		t.Fatalf("el cos ha de sortir sencer: %q", out)
	}

	// Una integrada, sense projecte que la tapi. El paràmetre es diu name
	// (nom és el d'abans i encara val).
	if out, _, err := ExecIn("", dir, "skill", `{"name":"sessions"}`); err != nil || !strings.Contains(out, "sessio-") {
		t.Fatalf("la integrada de sessions ha de sortir: %v %q", err, out)
	}

	_, _, err = ExecIn("", dir, "skill", `{"nom":"desplegamnt"}`)
	if err == nil || !strings.Contains(err.Error(), "desplegament") {
		t.Fatalf("un nom que no hi és ha de dir quines hi ha: %v", err)
	}
	if err := skills.DefineixHabilitades(nil); err != nil {
		t.Fatal(err)
	}
	_, _, err = ExecIn("", dir, "skill", `{"name":"data-science"}`)
	if err == nil || !strings.Contains(err.Error(), "desactivada") {
		t.Fatalf("una skill desactivada no s'hauria d'obrir: %v", err)
	}
}

// L'eina és de lectura: no demana permís i el menú de permisos no
// l'ofereix (denegar-la només trencaria el que sap de si mateix).
func TestSkillEsDeLectura(t *testing.T) {
	if d, _ := DefaultPolicy().For("skill", `{"nom":"gregal"}`); d != "allow" {
		t.Fatalf("hauria de ser allow: %s", d)
	}
}
