package web

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/agent"
)

// Una ordre normal dins de la carpeta de projectes (sed -i, > fitxer) passa
// sense targeta, escrigui el model la carpeta com l'escrigui. Escriure fora,
// esborrar-ho tot o tocar fitxers de la persona continua preguntant.
func TestWindProjectesCommandsPassInEveryForm(t *testing.T) {
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	t.Setenv("GREGAL_PROJECTES", "")
	pd := projectesDir()
	rel, err := filepath.Rel(home, pd)
	if err != nil || strings.HasPrefix(rel, "..") {
		t.Fatalf("la carpeta de projectes ha de ser dins de la carpeta de l'usuari: %s", pd)
	}
	joc := filepath.Join(pd, "joc")
	slash := filepath.ToSlash(joc)
	tilde := "~/" + filepath.ToSlash(rel) + "/joc"
	formes := []string{`"` + joc + `"`, slash, tilde, "$HOME/" + filepath.ToSlash(rel) + "/joc"}
	if len(slash) > 2 && slash[1] == ':' {
		formes = append(formes, "/"+strings.ToLower(slash[:1])+slash[2:])
	}
	pol := &agent.Policy{ProjectDir: t.TempDir()}
	decide := func(cmd string) string {
		b, _ := json.Marshal(map[string]string{"command": cmd})
		args := string(b)
		d, _ := pol.Decide(agent.ModeCode, "bash", args)
		if d == "ask" {
			if pp := windProjectesPolicy(pol, "bash", args); pp != pol {
				d, _ = pp.Decide(agent.ModeCode, "bash", args)
			}
		}
		return d
	}
	for _, f := range formes {
		for _, cmd := range []string{
			`cd ` + f + ` && sed -i 's/a/b/g' index.html`,
			`cd ` + f + ` && echo hola > notes.txt`,
			`cd ` + f + ` && sed -i 's/X/Y/g' index.html && grep -c 'Y' index.html; node --check <(sed -n '/<script>/,/<\/script>/p' index.html | sed '1d;$d') 2>&1 || echo "check fallat"`,
		} {
			if d := decide(cmd); d != "allow" {
				t.Errorf("dins de projectes ha de passar sol, és %q: %s", d, cmd)
			}
		}
	}
	if d := decide(`echo hola > ` + tilde + `/notes.txt`); d != "allow" {
		t.Errorf("escriure a ~/…/projectes ha de passar sol, és %q", d)
	}
	for _, cmd := range []string{
		`cd "` + joc + `" && echo hola > ` + filepath.ToSlash(filepath.Join(t.TempDir(), "x.txt")),
		`cd "` + joc + `" && rm -rf .`,
		`sed -i 's/a/b/' ~/.bashrc`,
		`cd ` + tilde + ` && echo x > $HOME/.bashrc`,
	} {
		if d := decide(cmd); d == "allow" {
			t.Errorf("ha de continuar preguntant: %s", cmd)
		}
	}
}

func TestOrdreAProjectesNeedsTheWholeFolderName(t *testing.T) {
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	pd := filepath.Join(home, "gregal", "projectes")
	for _, c := range []struct {
		cmd string
		ok  bool
	}{
		{`cd ~/gregal/projectes && mkdir joc`, true},
		{`ls ~/gregal/projectes`, true},
		{`cd ~/gregal/projectes-vell/joc && echo x > a`, false},
		{`cd ~/gregal && ls`, false},
	} {
		if got := ordreAProjectes(c.cmd, pd); got != c.ok {
			t.Errorf("ordreAProjectes(%q) = %v, vull %v", c.cmd, got, c.ok)
		}
	}
}
