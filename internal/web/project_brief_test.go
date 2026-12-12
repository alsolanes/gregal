package web

import (
	"strings"
	"testing"
)

func TestProjectBriefUsesOnlyActiveOwnedSites(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	dir := t.TempDir()
	s := &Server{user: &User{Name: "anna"}, cwd: dir}
	sites := map[string]*webSite{}
	for _, name := range []string{"botiga", "aliena", "pendent"} {
		sites[name] = &webSite{Name: name, Owner: "anna", Visibility: webPrivate, Current: 1, Versions: []webVersion{{N: 1, Source: dir}, {N: 2, Source: "draft"}}}
	}
	sites["aliena"].Owner = "bert"
	sites["pendent"].Current = 0
	if err := saveWebsLocked(sites); err != nil {
		t.Fatal(err)
	}
	for _, msg := range []string{"Modifica la web botiga", "Canvia el títol de /share/botiga/", "Update the website"} {
		got := s.projectBrief(dir, nil, msg)
		if !strings.Contains(got, "/share/botiga/ (private, v1)") || strings.Contains(got, "aliena") || strings.Contains(got, "/share/pendent/") || strings.Contains(got, "source=") {
			t.Fatalf("%s: %s", msg, got)
		}
	}
	s.user.Roots = []string{dir}
	if got := s.projectBrief(dir, nil, "Modifica la web botiga"); !strings.Contains(got, "source=") {
		t.Fatal("missing authorized active source")
	}
	if got := s.projectBrief(dir, nil, "Què em recomanes per sopar?"); got != "" {
		t.Fatal(got)
	}
}

func TestRelevantLessons(t *testing.T) {
	lines := []string{"old npm", "old cloudflared", "recent DNS"}
	for i := 1; i < windLessonsInBrief; i++ {
		lines = append(lines, "other")
	}
	got := relevantLessons(lines, "Configura el túnel de Cloudflare")
	if len(got) != windLessonsInBrief || got[0] != "old cloudflared" || got[1] != "recent DNS" {
		t.Fatal(got)
	}
	if plain := relevantLessons(lines, "Què fem avui?"); plain[0] != "recent DNS" || len(plain) != windLessonsInBrief {
		t.Fatal(plain)
	}
	if lines[1] != "old cloudflared" || lines[2] != "recent DNS" {
		t.Fatal("mutated stored lessons")
	}
}
