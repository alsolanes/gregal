package agent

import (
	"path/filepath"
	"testing"
)

// L'script d'un sed és dades, no un camí: una adreça com '/<script>/,/<\/script>/p'
// semblava una escriptura fora del projecte i una feina del projecte
// demanava permís (prova del joc, Cafè Tramuntana).
func TestSedScriptIsNotAPath(t *testing.T) {
	proj := t.TempDir()
	joc := filepath.Join(proj, "joc")
	cmd := `cd "` + joc + `" && sed -i 's/CEL·LULA/CEL/g' index.html && grep -c 'CEL·' index.html; node --check <(sed -n '/<script>/,/<\/script>/p' index.html | sed '1d;$d') 2>&1 || echo "check fallat"`
	if escriuFora(cmd, proj) {
		t.Fatal("un sed dins del projecte no escriu fora pel seu script")
	}
	if !ordreSegura(cmd, proj, nil, nil) {
		t.Fatal("l'ordre del joc ha de passar sola dins del projecte")
	}
	if got := treuScriptsSed(`sed -n '/<script>/,/<\/script>/p' f | sed '1d;$d'`); got != `sed -n '' f | sed ''` {
		t.Fatalf("scripts sense treure: %q", got)
	}
	if got := treuScriptsSed(`sed -e '/a/d' -e "/b/d" "/abs/file"`); got != `sed -e '' -e '' "/abs/file"` {
		t.Fatalf("amb -e, els scripts són els que el segueixen i el fitxer es queda: %q", got)
	}
	if got := treuScriptsSed(`sed -i 's/a/b/w /x/out' f`); got != `sed -i 's/a/b/w /x/out' f` {
		t.Fatalf("un script que escriu (w) es mira sencer: %q", got)
	}
}

// sed -i i perl -i reescriuen fitxers: fora del projecte, com qualsevol
// escriptura, demanen permís (abans passaven sense preguntar).
func TestInPlaceEditsOutsideTheProjectAsk(t *testing.T) {
	proj := t.TempDir()
	fora := filepath.Join(t.TempDir(), "x.txt")
	dins := filepath.Join(proj, "web", "index.html")
	for _, c := range []struct {
		cmd  string
		fora bool
	}{
		{`sed -i 's/a/b/' ~/.bashrc`, true},
		{`sed -i.bak 's/a/b/' "` + fora + `"`, true},
		{`sed --in-place -e 's/a/b/' ` + filepath.ToSlash(fora), true},
		{`perl -pi -e 's/a/b/' "` + fora + `"`, true},
		{`sed -i 's/a/b/w ` + filepath.ToSlash(fora) + `' index.html`, true},
		{`echo x > $HOME/.bashrc`, true},
		{`echo x >> "${HOME}/.profile"`, true},
		{`sed -i 's/a/b/' "` + dins + `"`, false},
		{`sed -i 's|/api/v1|/api/v2|g' index.html`, false},
		{`sed -n '/a/p' "` + fora + `"`, false}, // llegir no és escriure
		{`grep -i x "` + fora + `" | sed 's/a/b/'`, false},
	} {
		if got := escriuFora(c.cmd, proj); got != c.fora {
			t.Errorf("escriuFora(%q) = %v, vull %v", c.cmd, got, c.fora)
		}
	}
}
