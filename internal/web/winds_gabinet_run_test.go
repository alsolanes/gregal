package web

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func gabinetWait(t *testing.T, s *Server, id string) gabinetState {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if st, _ := gabinetLoad(s, id); !gabinetRunning(st.Run) && !s.windTurnBusy("rotllana", id) {
			return st
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("el gabinet no ha acabat")
	return gabinetState{}
}

func gabinetStartHTTP(t *testing.T, s *Server, msg string) string {
	t.Helper()
	rec := postJSON(t, s.handleGabinet, `{"message":"`+msg+`"}`)
	if rec.Code != 200 {
		t.Fatalf("start: %d %s", rec.Code, rec.Body.String())
	}
	var out struct {
		Rotllana Rotllana `json:"rotllana"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out.Rotllana.ID
}

func gabinetKinds(s *Server, id string) []string {
	rot, _ := s.rotllanaByID(id)
	var out []string
	for _, m := range s.gabinetHistory(rot) {
		who := m.SpeakerID
		if m.Role == "user" {
			who = "user"
		}
		out = append(out, who+"/"+m.Kind)
	}
	return out
}

const gabinetTwoWorkers = `{"mode":"team","say":"La Recerca busca i la Redacció escriu.","workers":[{"role":"Recerca","task":"Busca dades"},{"role":"Redacció","task":"Escriu-ho","after":["Recerca"]}]}`

func TestGabinetEndToEndPlansWorksAndMerges(t *testing.T) {
	s := gabinetTestServer(t)
	f := &gabinetFake{plans: []string{gabinetTwoWorkers}, merges: []string{"Aquí tens l'informe complet."}}
	f.install(t)
	id := gabinetStartHTTP(t, s, "Prepara un informe sobre el mercat de bicicletes")
	st := gabinetWait(t, s, id)
	if st.Run != "done" || len(st.Workers) != 2 || st.Workers[0].State != "done" || st.Workers[1].State != "done" {
		t.Fatalf("estat final: %+v", st)
	}
	want := []string{"user/", "gregal/gabinet-plan", "gab-1/worker", "gab-2/worker", "gregal/"}
	if got := gabinetKinds(s, id); strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("fil = %v, want %v", got, want)
	}
	// La Redacció ha esperat la Recerca i n'ha rebut el resultat.
	if len(f.briefs) != 2 || !strings.Contains(f.briefs[1], "RESULT FROM "+st.Workers[0].Name) || !strings.Contains(f.briefs[1], "Escriu-ho") {
		t.Errorf("la redacció no ha rebut la recerca: %q", f.briefs)
	}
	if !strings.Contains(f.briefs[0], "do not create or change files") {
		t.Error("un treballador sense acts només llegeix")
	}
}

func TestGabinetWorkersWithoutDependenciesRunInParallel(t *testing.T) {
	s := gabinetTestServer(t)
	f := &gabinetFake{plans: []string{`{"workers":[{"role":"A","task":"a"},{"role":"B","task":"b"},{"role":"Revisió","task":"revisa","after":["A","B"]}]}`}, merges: []string{"Fet."}}
	var started sync.WaitGroup
	started.Add(2)
	f.work = func(ctx context.Context, brief string) (string, error) {
		if strings.Contains(brief, "revisa") {
			if !strings.Contains(brief, "RESULT FROM") {
				return "", errors.New("sense resultats")
			}
			return "Revisat", nil
		}
		started.Done()
		done := make(chan struct{})
		go func() { started.Wait(); close(done) }()
		select { // A i B han de començar alhora
		case <-done:
			return "part", nil
		case <-time.After(2 * time.Second):
			return "", errors.New("no han treballat en paral·lel")
		}
	}
	f.install(t)
	id := gabinetStartHTTP(t, s, "fes-ho")
	st := gabinetWait(t, s, id)
	for _, w := range st.Workers {
		if w.State != "done" {
			t.Errorf("%s: %s %s", w.Role, w.State, w.Note)
		}
	}
}

func TestGabinetFailedWorkerAndMention(t *testing.T) {
	s := gabinetTestServer(t)
	f := &gabinetFake{plans: []string{gabinetTwoWorkers}, merges: []string{"Ho tens."}}
	f.work = func(_ context.Context, brief string) (string, error) {
		if strings.Contains(brief, "Busca dades") {
			return "", errors.New("proveïdor caigut")
		}
		return "Text escrit", nil
	}
	f.install(t)
	id := gabinetStartHTTP(t, s, "informe")
	st := gabinetWait(t, s, id)
	if st.Workers[0].State != "failed" || st.Workers[0].Note == "" || st.Workers[1].State != "done" || st.Run != "done" {
		t.Fatalf("un treballador caigut no atura els altres: %+v", st)
	}
	// @nom: només aquell treballador respon, pel camí normal de la rotllana.
	f.work = nil
	before := len(gabinetKinds(s, id))
	rec := postJSON(t, s.handleRotllanaChat, `{"rotllana":"`+id+`","message":"@`+st.Workers[1].Name+` fes-lo més curt"}`)
	if rec.Code != 200 {
		t.Fatalf("menció: %d %s", rec.Code, rec.Body.String())
	}
	got := gabinetKinds(s, id)[before:]
	if strings.Join(got, " ") != "user/ gab-2/worker" {
		t.Errorf("després de la menció: %v", got)
	}
	if last := f.briefs[len(f.briefs)-1]; !strings.Contains(last, "fes-lo més curt") {
		t.Errorf("el treballador no ha rebut l'encàrrec: %q", last)
	}
}

func TestGabinetAsksOnlyWhenNeededAndGoesOnAlone(t *testing.T) {
	s := gabinetTestServer(t)
	f := &gabinetFake{plans: []string{gabinetTwoWorkers}, merges: []string{"Primera versió.\nNEXT: la redacció ha de citar les fonts", "Versió amb fonts.\nASK: En quin format el vols? | PDF | Pàgina web"}}
	f.install(t)
	id := gabinetStartHTTP(t, s, "informe")
	st := gabinetWait(t, s, id)
	if st.Run != "waiting" || st.Round != 2 || !strings.Contains(st.Question, "format") {
		t.Fatalf("hauria de fer una segona volta sola i després preguntar: %+v", st)
	}
	rot, _ := s.rotllanaByID(id)
	h := s.gabinetHistory(rot)
	last := h[len(h)-1]
	if last.Kind != "question" || !strings.Contains(last.Content, "```choices\nPDF\nPàgina web\n```") {
		t.Errorf("pregunta: %+v", last)
	}
	for _, m := range h {
		if strings.Contains(m.Content, "NEXT:") || strings.Contains(m.Content, "ASK:") {
			t.Errorf("la línia de control no s'ha de veure: %q", m.Content)
		}
	}
}

func TestGabinetCanBeCancelled(t *testing.T) {
	s := gabinetTestServer(t)
	f := &gabinetFake{plans: []string{gabinetTwoWorkers}}
	started := make(chan struct{}, 2)
	f.work = func(ctx context.Context, _ string) (string, error) {
		started <- struct{}{}
		<-ctx.Done()
		return "", ctx.Err()
	}
	f.install(t)
	id := gabinetStartHTTP(t, s, "informe")
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("no ha començat")
	}
	// Mentre treballa, un altre missatge va al fil i a la cua (abans era 409).
	if rec := postJSON(t, s.handleGabinet, `{"rotllana":"`+id+`","message":"una altra"}`); rec.Code != 200 {
		t.Errorf("mentre treballa, un altre encàrrec va a la cua: %d %s", rec.Code, rec.Body.String())
	}
	if !s.cancelWindTurn("rotllana", id) {
		t.Fatal("el botó d'aturar no troba el torn")
	}
	// Aturar-la també descarta la cua: no torna a començar sola.
	if st := gabinetWait(t, s, id); st.Run != "cancelled" || st.Workers[0].State == "working" {
		t.Errorf("aturat: %+v", st)
	}
	if got := gabinetKinds(s, id); got[len(got)-1] == "gregal/gabinet-plan" {
		t.Errorf("després d'aturar, ha tornat a planificar: %v", got)
	}
}

// Un missatge que arriba mentre la colla treballa es respon en una volta nova quan acaba la primera.
func TestGabinetQueuesMessagesWhileWorking(t *testing.T) {
	s := gabinetTestServer(t)
	f := &gabinetFake{plans: []string{gabinetTwoWorkers, gabinetTwoWorkers}, merges: []string{"Primera.", "Segona."}}
	release := make(chan struct{})
	started := make(chan struct{}, 4)
	f.work = func(ctx context.Context, _ string) (string, error) {
		started <- struct{}{}
		select {
		case <-release:
			return "part", nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	f.install(t)
	id := gabinetStartHTTP(t, s, "informe")
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("no ha començat")
	}
	if rec := postJSON(t, s.handleGabinet, `{"rotllana":"`+id+`","message":"i afegeix-hi un gràfic"}`); rec.Code != 200 {
		t.Fatalf("a la cua: %d %s", rec.Code, rec.Body.String())
	}
	close(release)
	if st := gabinetWait(t, s, id); st.Run != "done" {
		t.Fatalf("estat final: %+v", st)
	}
	got := strings.Join(gabinetKinds(s, id), " ")
	if strings.Count(got, "gregal/gabinet-plan") != 2 || !strings.HasSuffix(got, "gregal/") {
		t.Fatalf("havia de fer dues voltes: %s", got)
	}
}

func TestGabinetStreamShowsWorkersLive(t *testing.T) {
	s := gabinetTestServer(t)
	f := &gabinetFake{plans: []string{gabinetTwoWorkers, gabinetTwoWorkers}, merges: []string{"Fet."}}
	f.install(t)
	id := gabinetStartHTTP(t, s, "informe")
	gabinetWait(t, s, id)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/winds/rotllana/stream", strings.NewReader(`{"rotllana":"`+id+`","message":"una altra volta"}`))
	s.handleRotllanaChatStream(rec, req)
	body := rec.Body.String()
	for _, want := range []string{"event: tempesta", `"angle":"gab-1"`, "speaker:gregal", "event: done", `"gabinet"`, `"kind":"worker"`} {
		if !strings.Contains(body, want) {
			t.Errorf("el flux no porta %q:\n%s", want, body)
		}
	}
	if strings.Contains(body, "speaker:gab-") {
		t.Error("els resultats dels treballadors arriben plegats amb l'historial, no com a tokens del cap")
	}
	if strings.Count(body, "una altra volta") > 1 {
		t.Error("el missatge de la persona no s'ha de tornar a emetre com a token")
	}
}
