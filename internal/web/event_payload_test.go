package web

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// contracteNormalitzat llegeix docs/api-contract.md amb els espais
// col·lapsats, perquè les frases partides en línies es puguin buscar senceres.
func contracteNormalitzat(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("../../docs/api-contract.md")
	if err != nil {
		t.Fatalf("no puc llegir el contracte: %v", err)
	}
	return strings.Join(strings.Fields(string(raw)), " ")
}

// campsDeNivellSuperior treu els noms de camp de primer nivell d'un objecte
// escrit com al contracte: `{key, call_id, checks:[{command,code}], reason?}`.
func campsDeNivellSuperior(obj string) []string {
	obj = strings.TrimSpace(obj)
	obj = strings.TrimSuffix(strings.TrimPrefix(obj, "{"), "}")
	var camps []string
	depth, start := 0, 0
	afegeix := func(tros string) {
		nom, _, _ := strings.Cut(tros, ":")
		nom = strings.TrimSuffix(strings.TrimSpace(nom), "?")
		if nom != "" {
			camps = append(camps, nom)
		}
	}
	for i, c := range obj {
		switch c {
		case '{', '[':
			depth++
		case '}', ']':
			depth--
		case ',':
			if depth == 0 {
				afegeix(obj[start:i])
				start = i + 1
			}
		}
	}
	afegeix(obj[start:])
	return camps
}

// objecteDespresDe retorna el primer `{…}` (amb els niats) que el contracte
// escriu just després d'ancora.
func objecteDespresDe(t *testing.T, doc, ancora string) string {
	t.Helper()
	i := strings.Index(doc, ancora)
	if i < 0 {
		t.Fatalf("el contracte ja no diu %q: actualitza aquest test", ancora)
	}
	rest := doc[i+len(ancora):]
	j := strings.Index(rest, "{")
	if j < 0 {
		t.Fatalf("cap objecte després de %q", ancora)
	}
	depth := 0
	for k, c := range rest[j:] {
		switch c {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return rest[j : j+k+1]
			}
		}
	}
	t.Fatalf("objecte sense tancar després de %q", ancora)
	return ""
}

// Tot camp que el contracte promet al payload durable d'un event ha de ser
// a payloadFields: si no, interactiveEventPayload el llença en silenci i el
// client que es reconnecta no el veu mai.
func TestPayloadsDurablesSegonsElContracte(t *testing.T) {
	doc := contracteNormalitzat(t)
	casos := []struct {
		ancora string
		events []string
	}{
		{"The approval payload contains `", []string{"approve_request"}},
		{"the question payload contains `", []string{"question_request"}},
		{"`approve_resolved` / `question_resolved` events carry `", []string{"approve_resolved", "question_resolved"}},
		{"durable kind `bet` with payload `", []string{"bet"}},
		{"`autonomous_checkpoint` with a structured durable `payload`: `", []string{"autonomous_checkpoint"}},
		{"`steps_exhausted` (`", []string{"steps_exhausted"}},
		{"`doc_changed` (`", []string{"doc_changed"}},
	}
	for _, c := range casos {
		camps := campsDeNivellSuperior(objecteDespresDe(t, doc, c.ancora))
		if len(camps) == 0 {
			t.Fatalf("cap camp després de %q", c.ancora)
		}
		for _, ev := range c.events {
			for _, camp := range camps {
				if !slices.Contains(payloadFields[ev], camp) {
					t.Errorf("el contracte promet %q al payload de %s, però payloadFields no el desa", camp, ev)
				}
			}
		}
	}
}

// El payload de `progress` porta «exactament» els camps de la taula del
// contracte: ni un de menys (es perdria) ni un de més (no documentat).
func TestPayloadProgressIgualALaTaulaDelContracte(t *testing.T) {
	raw, err := os.ReadFile("../../docs/api-contract.md")
	if err != nil {
		t.Fatalf("no puc llegir el contracte: %v", err)
	}
	doc := string(raw)
	ini := strings.Index(doc, "`progress` tells a client")
	fi := strings.Index(doc, "Cadence:")
	if ini < 0 || fi < ini {
		t.Fatal("no trobo la taula de `progress` al contracte: actualitza aquest test")
	}
	nom := regexp.MustCompile("`([a-z_]+)`")
	var taula []string
	for _, linia := range strings.Split(doc[ini:fi], "\n") {
		if !strings.HasPrefix(linia, "| `") {
			continue
		}
		cel := strings.Split(linia, "|")[1]
		for _, m := range nom.FindAllStringSubmatch(cel, -1) {
			taula = append(taula, m[1])
		}
	}
	if len(taula) < 5 {
		t.Fatalf("la taula de `progress` només té %d camps: el format ha canviat", len(taula))
	}
	desats := slices.Clone(payloadFields["progress"])
	slices.Sort(taula)
	slices.Sort(desats)
	if !slices.Equal(taula, desats) {
		t.Errorf("progress: el contracte diu %v i payloadFields desa %v", taula, desats)
	}
}

func TestCampsDeNivellSuperior(t *testing.T) {
	got := campsDeNivellSuperior("{number, checks:[{command,code,output?}], review}")
	if !slices.Equal(got, []string{"number", "checks", "review"}) {
		t.Fatalf("got %v", got)
	}
	got = campsDeNivellSuperior("{key,call_id,approved?}")
	if !slices.Equal(got, []string{"key", "call_id", "approved"}) {
		t.Fatalf("got %v", got)
	}
}
