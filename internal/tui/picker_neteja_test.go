package tui

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gregal/internal/llm"
	"gregal/internal/session"
)

// TestResumeMenuAmagaVentsIAparta: les converses dels Vents no surten al
// selector, i les d'una carpeta que ja no existeix van al final marcades;
// triar-ne una ho explica sense tancar el selector.
func TestResumeMenuAmagaVentsIAparta(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	dir := session.DefaultDir()
	viva := t.TempDir()
	desa := func(name, ws string, at time.Time) {
		t.Helper()
		if _, err := session.SaveSession(dir, session.Session{Name: name, Title: name, Role: "code", Workspace: ws, Convo: []llm.Message{{Role: "user", Content: "hola"}}}); err != nil {
			t.Fatal(err)
		}
	}
	desa("rotllana-colla", "", time.Now())
	desa("company-xaloc", "", time.Now())
	desa("sessio-perduda", filepath.Join(viva, "ja-no-hi-es"), time.Now())
	desa("sessio-bona", viva, time.Now())
	mn := resumeMenu()
	if mn == nil {
		t.Fatal("hi havia d'haver selector")
	}
	var texts []string
	for _, it := range mn.items {
		texts = append(texts, it.text)
	}
	joined := strings.Join(texts, "\n")
	if strings.Contains(joined, "rotllana-") || strings.Contains(joined, "company-") {
		t.Fatalf("les converses dels Vents no hi han de sortir:\n%s", joined)
	}
	last := mn.items[len(mn.items)-1]
	if !strings.HasPrefix(last.text, "⚠") || !strings.Contains(last.text, "sessio-perduda") {
		t.Fatalf("la de la carpeta perduda ha d'anar al final, marcada:\n%s", joined)
	}
	m := Model{menu: mn}
	mn.idx = len(mn.items) - 1
	m.menuKeys("enter")
	if m.menu != mn {
		t.Fatal("triar una conversa perduda no ha de tancar el selector")
	}
	m.menuKeys("esc")
	if m.menu != nil {
		t.Fatal("Esc ha de tancar el selector, no tornar-hi")
	}
}

// TestCutBytesNoTrencaCaracters: retallar mai deixa mig caràcter.
func TestCutBytesNoTrencaCaracters(t *testing.T) {
	got := shortArgs(strings.Repeat("à", 10), 5)
	if strings.ContainsRune(got, '�') || got != "àà…" {
		t.Fatalf("retall trencat: %q", got)
	}
}
