package drassana

import (
	"strings"
	"testing"
)

const planBo = `# Plan: Millores del backlog
from: main

## P1 — Valida la mida de les tasques
why: Una tasca L no s'hauria de poder començar.
  Avui passa.
type: bug
size: S
hints: internal/backlog/backlog.go
check: go test ./internal/backlog
release: v1.2.3 "Backlog més estricte"
criteria:
- ` + "`go test ./internal/backlog -run TestMidaL`" + ` passa
- CheckMove refusa una L

## P2: Missatge més clar
why: El missatge no diu què cal fer.
depends_on: [P1]
criteria:
- el missatge diu «split it»
`

func TestParsePlan(t *testing.T) {
	p, err := ParsePlan(planBo)
	if err != nil {
		t.Fatal(err)
	}
	if p.Title != "Millores del backlog" || p.Base != "drassana" || p.From != "main" || len(p.Pieces) != 2 {
		t.Fatalf("plan: %+v", p)
	}
	comprovaP1(t, p.Pieces[0])
	if got := p.Pieces[1].DependsOn; len(got) != 1 || got[0] != "P1" {
		t.Fatalf("depends_on: %v", got)
	}
}

// comprovaP1 mira els camps de la primera peça de planBo.
func comprovaP1(t *testing.T, p1 Piece) {
	t.Helper()
	if p1.Key != "P1" || p1.Type != "bug" || p1.Size != "S" || len(p1.Criteria) != 2 || p1.Check != "go test ./internal/backlog" {
		t.Fatalf("P1: %+v", p1)
	}
	if !strings.Contains(p1.Why, "Avui passa.") {
		t.Fatalf("why multilínia: %q", p1.Why)
	}
	if p1.Release == nil || p1.Release.Version != "1.2.3" || p1.Release.Title != "Backlog més estricte" {
		t.Fatalf("release: %+v", p1.Release)
	}
}

func TestParsePlanRefusa(t *testing.T) {
	cases := map[string]string{
		"sense criteris":  "# Plan: x\n## A — a\nwhy: w\n",
		"mida L":          "# Plan: x\n## A — a\nwhy: w\nsize: L\ncriteria:\n- c\n",
		"dep desconeguda": "# Plan: x\n## A — a\nwhy: w\ndepends_on: Z\ncriteria:\n- c\n",
		"cicle":           "# Plan: x\n## A — a\nwhy: w\ndepends_on: B\ncriteria:\n- c\n## B — b\nwhy: w\ndepends_on: A\ncriteria:\n- c\n",
		"duplicada":       "# Plan: x\n## A — a\nwhy: w\ncriteria:\n- c\n## A — b\nwhy: w\ncriteria:\n- c\n",
		"sense títol":     "## A — a\nwhy: w\ncriteria:\n- c\n",
		"text solt":       "# Plan: x\n## A — a\nwhy: w\ncriteria:\n- c\nhints: a\nbla bla\n",
		"release dolenta": "# Plan: x\n## A — a\nwhy: w\nrelease: next\ncriteria:\n- c\n",
		"base dolenta":    "# Plan: x\nbase: -x\n## A — a\nwhy: w\ncriteria:\n- c\n",
	}
	for nom, text := range cases {
		if _, err := ParsePlan(text); err == nil {
			t.Errorf("%s: s'havia de refusar", nom)
		}
	}
}

func TestPieceMarkdownRoundTrip(t *testing.T) {
	p, _ := ParsePlan(planBo)
	pc := p.Pieces[0]
	got, err := PieceFromIssue(42, pc.Title, issueBody(&PieceState{Piece: pc}))
	if err != nil {
		t.Fatal(err)
	}
	if got.Key != "I42" || got.Why != pc.Why || strings.Join(got.Criteria, "|") != strings.Join(pc.Criteria, "|") || got.Check != pc.Check || got.Release != nil {
		t.Fatalf("round trip:\n%+v\n%+v", got, pc)
	}
}

func TestPieceFromIssueHumana(t *testing.T) {
	pc, err := PieceFromIssue(7, "El botó no desa", "Quan premo Desa no passa res.\r\n\r\n- [ ] el botó desa\r\n- [x] hi ha un test\r\n")
	if err != nil {
		t.Fatal(err)
	}
	if pc.Why != "Quan premo Desa no passa res." || len(pc.Criteria) != 2 {
		t.Fatalf("%+v", pc)
	}
	if _, err := PieceFromIssue(8, "Vague", "Hauria d'anar millor."); err == nil {
		t.Fatal("sense criteris s'havia de refusar")
	}
}

func TestParsePieces(t *testing.T) {
	good, bad := ParsePieces("Here you go:\n## S1 — Bo\nwhy: w\ncriteria:\n- c\n\n## S2 — Dolent\nwhy: w\n\n## S3 — Amb dep\nwhy: w\ndepends_on: S1\ncriteria:\n- c\n")
	if len(good) != 1 || good[0].Title != "Bo" || len(bad) != 2 {
		t.Fatalf("good=%+v bad=%v", good, bad)
	}
}
