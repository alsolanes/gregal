package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/config"
)

// /mouse es desa al config: en reobrir, la tria (roda o selecció)
// continua. Sense això cada reinici tornava la roda i no es podia
// seleccionar text "altre cop".
func TestMouseEsDesa(t *testing.T) {
	m := planTestModel(t)
	m.cfg.Roles["code"] = m.cfg.Roles["chat"]
	m.cfg.Roles["reviewer"] = m.cfg.Roles["chat"]
	m.cfgPath = filepath.Join(t.TempDir(), "config.yaml")
	mod, _ := m.runCommand("/mouse off")
	if mod.(Model).mouseOn {
		t.Fatal("/mouse off ha de desactivar")
	}
	raw, err := os.ReadFile(m.cfgPath)
	if err != nil {
		t.Fatalf("el config s'ha de desar: %v", err)
	}
	if !strings.Contains(string(raw), "mouse:") {
		t.Fatalf("al fitxer hi ha d'haver la clau mouse:\n%s", raw)
	}
	cfg2, _, err := config.Load(m.cfgPath)
	if err != nil {
		t.Fatalf("recarregar: %v", err)
	}
	if cfg2.MouseOn() {
		t.Fatal("l'off s'ha de conservar en desar i carregar")
	}
	mod, _ = mod.(Model).runCommand("/mouse on")
	if !mod.(Model).mouseOn {
		t.Fatal("/mouse on ha de reactivar")
	}
}
