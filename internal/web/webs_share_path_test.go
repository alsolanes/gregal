package web

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWebNameFromDir(t *testing.T) {
	for dir, want := range map[string]string{
		"C:/projectes/Receptes de l'àvia": "receptes-de-l-avia",
		"/home/x/web-cv/":                 "web-cv",
		"":                                "",
		// 40 xifres hexadecimals són la forma d'un enllaç antic /share/<id>/: no pot ser un nom.
		"/home/x/" + strings.Repeat("ab", 20): "",
	} {
		if got := webNameFromDir(dir); got != want {
			t.Fatalf("%q → %q, vull %q", dir, got, want)
		}
	}
}

// Sense nom, publicar posa la web a la carpeta del domini amb el nom de la carpeta del projecte, i
// una altra carpeta que es digui igual no la trepitja.
func TestPublishDefaultsToShareFolderOnTheDomain(t *testing.T) {
	rig := newWebsRig(t, "")
	t.Setenv("GREGAL_PUBLIC_URL", "http://gregal.example.org")
	s := rig.s
	root := t.TempDir()
	mk := func(parent string) string {
		dir := filepath.Join(root, parent, "Receptes de l'àvia")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<!doctype html><title>Receptes</title><h1>Canelons</h1>"), 0o644); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	dir := mk("a")
	args, _ := json.Marshal(map[string]string{"dir": dir})
	if need, where := s.webNeedsPublicDecision(string(args)); !need || where != "http://gregal.example.org/share/receptes-de-l-avia/" {
		t.Fatalf("la primera vegada s'ha de preguntar, amb l'enllaç a la carpeta: %v %q", need, where)
	}
	grantWebPublic(s.remindOwner(), s.webArgName(string(args)))
	out, err := s.runPublishTool(context.Background(), root, string(args))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "http://gregal.example.org/share/receptes-de-l-avia/") || strings.Contains(out, "PRIVATE") {
		t.Fatalf("rebut: %s", out)
	}
	page := rig.do("", "GET", "http://gregal.example.org/share/receptes-de-l-avia/", "", nil)
	if page.Code != 200 || !strings.Contains(page.Body.String(), "Canelons") {
		t.Fatalf("/share/<nom>/: %d %s", page.Code, page.Body.String())
	}
	if _, err := s.runPublishTool(context.Background(), root, `{"dir":"`+filepath.ToSlash(mk("b"))+`"}`); err == nil || !strings.Contains(err.Error(), "another folder") {
		t.Fatalf("una altra carpeta amb el mateix nom: %v", err)
	}
	if rec := rig.do("", "GET", "http://gregal.example.org/share/no-existeix/", "", nil); rec.Code != 404 {
		t.Fatalf("un nom que no existeix: %d", rec.Code)
	}
}
