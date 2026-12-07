package web

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"gregal/internal/config"
)

func argsDeProva(t *testing.T, v map[string]string) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Amb «Edicions automàtiques» l'escriptura d'un fitxer dins del workspace no
// ha de passar per la finestra d'aprovació, encara que el config porti la
// plantilla `write/edit: ask`: això és el que feia eternitzar cada canvi.
// Fora del workspace, «Demana abans de canviar» i una regla de ruta que digui
// «ask» continuen preguntant.
func TestEdicioAutoAprovadaDinsDelWorkspace(t *testing.T) {
	ws := t.TempDir()
	s := goalTestServer(t)
	s.cfg.Permissions = config.PermissionsCfg{Tools: map[string]string{"write": "ask", "edit": "ask"}}
	dins := argsDeProva(t, map[string]string{"path": filepath.Join(ws, "a.txt"), "content": "x"})
	fora := argsDeProva(t, map[string]string{"path": filepath.Join(filepath.Dir(ws), "a.txt"), "content": "x"})

	for _, tc := range []struct {
		nom, eina, args, motiu string
		vol                    bool
	}{
		{"write dins", "write", dins, "permissions del config", true},
		{"edit relatiu dins", "edit", `{"path":"sub/a.txt","old_string":"a","new_string":"b"}`, "", true},
		{"write fora", "write", fora, "", false},
		{"bash", "bash", `{"command":"ls"}`, "", false},
		{"regla de ruta", "write", dins, "permissions rule edit docs/**", false},
	} {
		if got := s.edicioAutoAprovada(tc.eina, tc.args, ws, tc.motiu); got != tc.vol {
			t.Errorf("%s: %v, volia %v", tc.nom, got, tc.vol)
		}
	}

	// «Demana abans de canviar» mana sobre l'access.
	s.cfg.Permissions.Access = "ask"
	if s.edicioAutoAprovada("write", dins, ws, "") {
		t.Error("amb access ask no s'ha d'autoaprovar")
	}
}
