package crida

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRaiseDedupesAndDecisionNeedsReason(t *testing.T) {
	s := Open(t.TempDir())
	c, isNew, err := s.Raise(Call{From: "seguretat", To: "anna", Kind: KindDecision, Why: "JWT o sessions?", Ref: "goal-1/auth",
		Options: []Option{{Label: "JWT", Tradeoff: "sense estat"}, {Label: "Sessions", Tradeoff: "revocables"}}})
	if err != nil || !isNew || c.State != StateOpen {
		t.Fatalf("raise: %+v %v %v", c, isNew, err)
	}
	again, isNew, err := s.Raise(Call{From: "seguretat", To: "Anna", Kind: KindDecision, Why: "un altre text", Ref: "goal-1/auth"})
	if err != nil || isNew || again.ID != c.ID {
		t.Fatalf("an open call with the same ref must not repeat: %+v %v %v", again, isNew, err)
	}
	if _, err := s.Answer(c.ID, "anna", "Sessions", ""); err == nil {
		t.Fatal("a decision without a reason must be refused")
	}
	done, err := s.Answer(c.ID, "anna", "Sessions", "cal poder tancar sessions robades")
	if err != nil || done.State != StateAnswered || done.Reason == "" || done.AnsweredBy != "anna" {
		t.Fatalf("answer: %+v %v", done, err)
	}
	if _, err := s.Answer(c.ID, "anna", "JWT", "x"); err != ErrClosed {
		t.Fatalf("answering twice = %v, want ErrClosed", err)
	}
	open, _ := s.List(StateOpen, "")
	if len(open) != 0 {
		t.Fatalf("open = %v", open)
	}
	// Tancada, la mateixa Ref pot tornar a cridar.
	if _, isNew, _ := s.Raise(Call{Why: "torna-hi", Ref: "goal-1/auth", To: "anna"}); !isNew {
		t.Fatal("a closed ref can raise a new call")
	}
}

func TestListFiltersByPerson(t *testing.T) {
	s := Open(t.TempDir())
	_, _, _ = s.Raise(Call{Why: "a", To: "anna"})
	_, _, _ = s.Raise(Call{Why: "b", To: "marta"})
	_, _, _ = s.Raise(Call{Why: "c"})
	got, _ := s.List(StateOpen, "anna")
	if len(got) != 2 || got[0].Why != "a" || got[1].Why != "c" {
		t.Fatalf("anna sees %+v", got)
	}
}

func TestWaitReturnsWhenAnswered(t *testing.T) {
	s := Open(t.TempDir())
	c, _, _ := s.Raise(Call{Why: "quina base de dades?"})
	go func() {
		time.Sleep(30 * time.Millisecond)
		_, _ = s.Answer(c.ID, "anna", "SQLite", "")
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	got, err := s.Wait(ctx, c.ID, 10*time.Millisecond)
	if err != nil || got.Answer != "SQLite" {
		t.Fatalf("wait: %+v %v", got, err)
	}
}

func TestMentionedIgnoresEmails(t *testing.T) {
	people := []Person{{Name: "anna", GitHub: "annagh"}, {Name: "marta"}}
	got := Mentioned("@annagh mira això; escriu a marta@exemple.cat, i @Marta també. @ningu", people)
	if len(got) != 2 || got[0].Name != "anna" || got[1].Name != "marta" {
		t.Fatalf("mentioned = %+v", got)
	}
	if got := Mentioned("correu: anna@exemple.cat", people); len(got) != 0 {
		t.Fatalf("an email is not a mention: %+v", got)
	}
}

func TestScanCodeOnlyComments(t *testing.T) {
	root := t.TempDir()
	write := func(name, body string) {
		p := filepath.Join(root, filepath.FromSlash(name))
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("main.go", "package main\n\n// TODO(@anna): quina cua fem servir?\nvar x = \"@anna no és comentari\"\n")
	write("app.py", "x = 1  # @marta revisa el càlcul\n")
	write("node_modules/dep/a.js", "// @anna\n")
	write(".git/x", "// @anna\n")
	hits, err := ScanCode(root, []Person{{Name: "anna"}, {Name: "marta"}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 2 {
		t.Fatalf("hits = %+v", hits)
	}
	if hits[0].File != "app.py" || hits[0].Person.Name != "marta" || hits[1].File != "main.go" || hits[1].Line != 3 {
		t.Fatalf("hits = %+v", hits)
	}
}
