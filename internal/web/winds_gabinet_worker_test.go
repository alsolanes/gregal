package web

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"gregal/internal/config"
	"gregal/internal/llm"
)

// gabinetFake substitueix el model: el pla, la síntesi i els treballadors.
type gabinetFake struct {
	mu     sync.Mutex
	plans  []string // una per volta
	merges []string
	briefs []string
	work   func(ctx context.Context, brief string) (string, error)
}

func (f *gabinetFake) install(t *testing.T) {
	t.Helper()
	savedPet, savedLoop := petChatter, gabinetWorkerLoop
	t.Cleanup(func() { waitBackground(); petChatter, gabinetWorkerLoop = savedPet, savedLoop })
	petChatter = func(_ context.Context, _ *llm.Client, _ *config.Config, _ config.Provider, _ config.Role, msgs []llm.Message) (string, error) {
		f.mu.Lock()
		defer f.mu.Unlock()
		pop := func(list *[]string) string {
			if len(*list) == 0 {
				return ""
			}
			out := (*list)[0]
			if len(*list) > 1 {
				*list = (*list)[1:]
			}
			return out
		}
		if strings.Contains(msgs[0].Content, "chief of staff in a chat") {
			return pop(&f.plans), nil
		}
		return pop(&f.merges), nil
	}
	gabinetWorkerLoop = func(_ *Server, ctx context.Context, brief string, emit func(kind, text string)) (exploracio, error) {
		f.mu.Lock()
		f.briefs = append(f.briefs, brief)
		f.mu.Unlock()
		emit("activity", `{"phase":"tool","tool":"web_search"}`)
		if f.work != nil {
			text, err := f.work(ctx, brief)
			return exploracio{text: text}, err
		}
		return exploracio{text: "Fet: la meva part"}, nil
	}
}

func TestGabinetControl(t *testing.T) {
	text, next, q, opts := gabinetControl("Resum.\n\n**NEXT: revisa les xifres**")
	if text != "Resum." || next != "revisa les xifres" || q != "" || opts != nil {
		t.Errorf("next: %q %q %q %v", text, next, q, opts)
	}
	text, _, q, opts = gabinetControl("Resum.\nASK: Quin? | A | B")
	if text != "Resum." || q != "Quin?" || len(opts) != 2 || opts[1] != "B" {
		t.Errorf("ask: %q %q %v", text, q, opts)
	}
	if text, next, _, _ := gabinetControl("Només text"); text != "Només text" || next != "" {
		t.Errorf("sense control: %q %q", text, next)
	}
}

func TestGabinetWorkRunsWavesAndSavesResults(t *testing.T) {
	s := gabinetTestServer(t)
	f := &gabinetFake{}
	f.work = func(_ context.Context, brief string) (string, error) {
		if strings.Contains(brief, "Busca dades") {
			return "", errors.New("proveïdor caigut")
		}
		return "Text escrit", nil
	}
	f.install(t)
	rot := Rotllana{ID: "fil-w"}
	if _, err := gabinetUpdate(s, rot.ID, true, func(st *gabinetState) {
		st.Lang = "ca"
		st.Workers = []gabinetWorker{
			{ID: "gab-1", Name: "Ratxa", Role: "Recerca", Task: "Busca dades", State: "waiting"},
			{ID: "gab-2", Name: "Brisa", Role: "Redacció", Task: "Escriu-ho", After: []string{"gab-1"}, State: "waiting", Acts: true},
		}
	}); err != nil {
		t.Fatal(err)
	}
	res := s.gabinetWork(context.Background(), s.gabinetOn(rot), []string{"gab-1", "gab-2"}, "informe")
	st, _ := gabinetLoad(s, rot.ID)
	if res["gab-1"] != "" || res["gab-2"] != "Text escrit" || st.Workers[0].State != "failed" || st.Workers[0].Note == "" || st.Workers[1].State != "done" {
		t.Fatalf("un treballador caigut no atura qui l'esperava: %v %+v", res, st.Workers)
	}
	gabinetCheckBriefs(t, f.briefs)
	h := s.gabinetHistory(rot)
	if len(h) != 1 || h[0].Kind != "worker" || h[0].SpeakerID != "gab-2" || h[0].SpeakerName != "Brisa" {
		t.Errorf("al fil hi ha d'haver el resultat de la Brisa: %+v", h)
	}
}

// gabinetCheckBriefs: qui només llegeix rep la consigna de lectura; qui té
// acts, la de construir amb el seu encàrrec.
func gabinetCheckBriefs(t *testing.T, briefs []string) {
	t.Helper()
	if len(briefs) != 2 || !strings.Contains(briefs[0], "do not create or change files") {
		t.Errorf("consigna de lectura: %q", briefs)
		return
	}
	if !strings.Contains(briefs[1], "BUILDING") || !strings.Contains(briefs[1], "Escriu-ho") {
		t.Errorf("consigna de construir: %q", briefs[1])
	}
}

func TestGabinetMergeFallsBackWithoutTheModel(t *testing.T) {
	s := gabinetTestServer(t)
	(&gabinetFake{}).install(t) // la síntesi torna buit
	st := gabinetState{Lang: "ca", Workers: []gabinetWorker{{ID: "gab-1", Name: "Ratxa", Role: "Recerca"}, {ID: "gab-2", Name: "Brisa", Role: "Redacció"}}}
	if text, _, _, _ := s.gabinetMerge(context.Background(), s.gabinetOn(Rotllana{}), st, nil, "x", []string{"gab-1"}, map[string]string{"gab-1": "Només jo"}); text != "Només jo" {
		t.Errorf("amb un sol resultat, és la resposta: %q", text)
	}
	text, next, q, _ := s.gabinetMerge(context.Background(), s.gabinetOn(Rotllana{}), st, nil, "x", []string{"gab-1", "gab-2"}, map[string]string{"gab-1": "a", "gab-2": "b"})
	if !strings.Contains(text, "cada part") || next != "" || q != "" {
		t.Errorf("sense síntesi: %q %q %q", text, next, q)
	}
}

// Un treballador que espera un permís ho diu a la seva targeta (què demana i
// a qui contestar), i en resoldre's torna a «treballant». Abans la targeta
// deia «treballant» mentre el torn estava aturat esperant un sí.
func TestGabinetWorkerShowsTheApprovalItWaitsFor(t *testing.T) {
	s := gabinetTestServer(t)
	f := &gabinetFake{}
	f.install(t)
	rot := Rotllana{ID: "fil-permis"}
	if _, err := gabinetUpdate(s, rot.ID, true, func(st *gabinetState) {
		st.Lang = "ca"
		st.Workers = []gabinetWorker{{ID: "gab-1", Name: "Ventolina", Role: "Desenvolupament", Task: "Fes-ho", State: "waiting", Acts: true}}
	}); err != nil {
		t.Fatal(err)
	}
	var seen gabinetWorker
	gabinetWorkerLoop = func(_ *Server, _ context.Context, _ string, emit func(kind, text string)) (exploracio, error) {
		emit("approve_request", `{"key":"k1","type":"approve","name":"bash","what":"npm install"}`)
		st, _ := gabinetLoad(s, rot.ID)
		seen = st.Workers[0]
		emit("ask_resolved", `{"key":"k1"}`)
		st, _ = gabinetLoad(s, rot.ID)
		if st.Workers[0].Asks != "" || st.Workers[0].State != "working" {
			t.Errorf("resolt, torna a treballar: %+v", st.Workers[0])
		}
		return exploracio{text: "Fet"}, nil
	}
	s.gabinetWork(context.Background(), s.gabinetOn(rot), []string{"gab-1"}, "fes-ho")
	if seen.Asks != "npm install" || seen.AsksIn == "" || seen.State != "working" {
		t.Fatalf("la targeta ha de dir què espera i a qui: %+v", seen)
	}
	if st, _ := gabinetLoad(s, rot.ID); st.Workers[0].Asks != "" || st.Workers[0].State != "done" {
		t.Errorf("acabat, sense permís pendent: %+v", st.Workers[0])
	}
}
