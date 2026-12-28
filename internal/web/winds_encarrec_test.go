package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"gregal/internal/agent"
	"gregal/internal/llm"
	"gregal/internal/tools"
)

// Encàrrecs (winds_encarrec.go): una feina que no hi cap en un torn continua
// en segon pla, sobreviu a un reinici sense repetir crides a mitges, s'atura
// si s'encalla i rep el que la persona escriu mentrestant.

var encarrecStepsRe = regexp.MustCompile(`PASSOS=(\d+)`)

func encTC(id, name, args string) llm.ToolCall {
	c := llm.ToolCall{ID: id, Type: "function"}
	c.Function.Name, c.Function.Arguments = name, args
	return c
}

// encarrecModel és un proveïdor fals: crida l'eina read fins que l'historial
// té PASSOS=N resultats d'eina i llavors acaba. Amb SEMPRE no acaba mai, amb
// BLOQUEJA respon BLOCKED: i si veu una crida interrompuda, acaba dient-ho.
func encarrecModel(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages []encMsg `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "text/event-stream")
		final := func(text string) {
			b, _ := json.Marshal(text)
			_, _ = fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%s},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n", b)
		}
		if edits(w, req.Messages) {
			return
		}
		if n := len(req.Messages); n > 0 && strings.Contains(fmt.Sprint(req.Messages[n-1].Content), "[TASK CLOSING]") {
			// L'avís final és una crida sense flux (ChatFO).
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": "La web ja és feta a projectes/app; no he pogut provar el joc amb clics."}, "finish_reason": "stop"}}})
			return
		}
		tools, want, always := 0, 0, false
		for _, m := range req.Messages {
			c := fmt.Sprint(m.Content)
			if m.Role == "tool" {
				tools++
				if strings.Contains(c, "INTERRUPTED") {
					final("Reprès després del reinici: ho he comprovat i ja està.")
					return
				}
			}
			if m.Role == "user" {
				if strings.Contains(c, "BLOQUEJA") {
					final("BLOCKED: necessito la clau de la botiga.")
					return
				}
				if mm := encarrecStepsRe.FindStringSubmatch(c); mm != nil {
					want, _ = strconv.Atoi(mm[1])
				}
				always = always || strings.Contains(c, "SEMPRE")
			}
		}
		if !always && tools >= want {
			// PASSOS only reads files. Do not have this fixture invent a working app.
			if tools > 0 {
				final("He llegit els fitxers.")
				return
			}
			final("Llest: l'app ja funciona.")
			return
		}
		args, _ := json.Marshal(map[string]string{"path": fmt.Sprintf("fitxer-%d.txt", tools)})
		wire, _ := json.Marshal(string(args))
		_, _ = fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"c%d\",\"function\":{\"name\":\"read\",\"arguments\":%s}}]},\"finish_reason\":\"tool_calls\"}]}\n\ndata: [DONE]\n\n", tools, wire)
	}))
	t.Cleanup(srv.Close)
	return srv
}

type encMsg = struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

// edits és el mode EDITA del model fals: escriu app.go i diu que ja està.
// Amb FALLA hi passa un test abans; si li diuen que ha fallat, el torna a
// passar (tret que digui NOPROVA) i acaba.
func edits(w http.ResponseWriter, msgs []encMsg) bool {
	tools, edita, prova, noprova, sentBack := 0, false, false, false, false
	poll := false
	polls := 0
	for _, m := range msgs {
		c := fmt.Sprint(m.Content)
		switch m.Role {
		case "tool":
			tools++
		case "user":
			edita = edita || strings.Contains(c, "EDITA")
			prova = prova || strings.Contains(c, "FALLA")
			noprova = noprova || strings.Contains(c, "NOPROVA")
			sentBack = sentBack || strings.Contains(c, encarrecCheckPrompt)
			poll = poll || strings.Contains(c, encarrecPollPrompt)
			polls += strings.Count(c, encarrecPollPrompt)
		}
	}
	if !edita {
		return false
	}
	call := func(name string, args map[string]string) {
		a, _ := json.Marshal(args)
		wire, _ := json.Marshal(string(a))
		_, _ = fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"e%d\",\"function\":{\"name\":%q,\"arguments\":%s}}]},\"finish_reason\":\"tool_calls\"}]}\n\ndata: [DONE]\n\n", tools, name, wire)
	}
	switch {
	case tools == 0:
		call("write", map[string]string{"path": "app.go", "content": "package main\n"})
	case poll && tools == 2:
		call("bash_output", map[string]string{"id": "p5"})
	case polls == 2 && tools == 4:
		call("bash_output", map[string]string{"id": "p6"})
	case prova && tools == 1, sentBack && !noprova && (tools == 2 || poll && tools == 3):
		call("bash", map[string]string{"command": "go test ./..."})
	default:
		b, _ := json.Marshal("Llest: l'app ja funciona.")
		_, _ = fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%s},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n", b)
	}
	return true
}

// shortEncarrec: torns de 2 passos i una sola ronda, perquè la feina no hi càpiga.
func shortEncarrec(t *testing.T) {
	t.Helper()
	oldSteps, oldCont, oldStuck, oldWait := windTurnSteps, encarrecLegSteps, encarrecStuckLegs, encarrecRetryWait
	windTurnSteps, encarrecLegSteps, encarrecStuckLegs, encarrecRetryWait = 2, 2, 100, time.Millisecond
	t.Cleanup(func() {
		waitBackground()
		windTurnSteps, encarrecLegSteps, encarrecStuckLegs, encarrecRetryWait = oldSteps, oldCont, oldStuck, oldWait
	})
}

func waitEncarrec(t *testing.T, s *Server, terminal bool) *windEncarrecRec {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if list := s.listEncarrecs(); len(list) > 0 && (!terminal || encarrecTerminal(list[0].State)) {
			if terminal {
				// L'avís i el fil es desen just abans de tancar el run.
				time.Sleep(50 * time.Millisecond)
			}
			return list[0]
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("l'encàrrec no ha arribat on calia: %+v", s.listEncarrecs())
	return nil
}

func TestEncarrecCarriesOnInTheBackgroundUntilDone(t *testing.T) {
	shortEncarrec(t)
	tools := recordTools(t)
	s := decisionServer(t, encarrecModel(t))

	raw := windChat(t, s, "Fes-me una app per comptar passos PASSOS=5")
	if !strings.Contains(raw, `"background"`) || !strings.Contains(raw, `"kind":"pending"`) || strings.Contains(raw, `"parcial":true`) {
		t.Fatalf("el torn havia de passar a segon pla:\n%s", raw)
	}
	rec := waitEncarrec(t, s, true)
	if rec.State != encDone || rec.Legs < 2 || rec.Hist != nil {
		t.Fatalf("encàrrec: %+v", rec)
	}
	if n := len(tools.commands()); n != 5 {
		t.Fatalf("crides fetes: %d, volia 5", n)
	}
	hist := windHistory(s, "xaloc")
	hist.mu.Lock()
	for _, msg := range hist.messages {
		if msg.Kind == windPendingKind {
			t.Errorf("finished job left a pending message %q", msg.ID)
		}
	}
	hist.mu.Unlock()
	thread := threadText(s)
	if strings.Count(thread, "PASSOS=5") != 1 {
		t.Fatalf("el missatge de la persona ha de sortir un cop:\n%s", thread)
	}
	if !strings.Contains(strings.ToLower(thread), s.tr("segueixo treballant-hi en segon pla", "carrying on in the background")) || !strings.Contains(thread, "He llegit els fitxers.") {
		t.Fatalf("el fil ha de dir que continua i acabar amb la resposta:\n%s", thread)
	}
	if strings.Contains(thread, "TASK MODE") {
		t.Fatalf("la guia de l'encàrrec no és conversa:\n%s", thread)
	}
}

func TestEncarrecFinishedLiveLeavesNothingBehind(t *testing.T) {
	shortEncarrec(t)
	recordTools(t)
	s := decisionServer(t, encarrecModel(t))
	raw := windChat(t, s, "Fes-me una web de receptes PASSOS=1")
	if strings.Contains(raw, `"background"`) || !strings.Contains(raw, "He llegit els fitxers.") {
		t.Fatalf("hi cabia en directe:\n%s", raw)
	}
	if list := s.listEncarrecs(); len(list) != 0 {
		t.Fatalf("un encàrrec acabat en directe no es guarda: %+v", list)
	}
}

func TestEncarrecResumesAfterRestartWithoutRepeatingCalls(t *testing.T) {
	shortEncarrec(t)
	tools := recordTools(t)
	s := decisionServer(t, encarrecModel(t))
	hist := windHistory(s, "xaloc")
	s.Hub()
	rec := &windEncarrecRec{
		ID: "enc-test-restart", Owner: s.remindOwner(), Session: s.id, Wind: "xaloc", Thread: hist.name,
		Goal: "Fes-me una app", Origin: "app", State: encRunning, Created: time.Now().UTC(),
		Hist: []llm.Message{
			{Role: "system", Content: "sys"},
			{Role: "user", Content: "Fes-me una app"},
			{Role: "assistant", ToolCalls: []llm.ToolCall{encTC("c9", "bash", `{"command":"rm -rf build"}`)}},
		},
	}
	if err := s.saveEncarrec(rec); err != nil {
		t.Fatal(err)
	}

	s = restartServer(t, s)
	s.recoverEncarrecs()
	got := waitEncarrec(t, s, true)
	if got.State != encDone {
		t.Fatalf("encàrrec reprès: %+v", got)
	}
	if cmds := tools.commands(); len(cmds) != 0 {
		t.Fatalf("una crida a mitges no es repeteix a cegues: %q", cmds)
	}
	thread := threadText(s)
	if !strings.Contains(thread, "Reprès després del reinici") || !strings.Contains(thread, "user: Fes-me una app") {
		t.Fatalf("el fil ha de tenir la petició i la resposta:\n%s", thread)
	}
}

func TestEncarrecStopsWhenStuck(t *testing.T) {
	shortEncarrec(t)
	encarrecStuckLegs = 2
	recordTools(t)
	s := decisionServer(t, encarrecModel(t))
	windChat(t, s, "Fes-me una app SEMPRE")
	rec := waitEncarrec(t, s, true)
	if rec.State != encBlocked || rec.Reason != "stuck" {
		t.Fatalf("s'havia d'aturar encallat: %+v", rec)
	}
	// L'avís l'escriu el vent: què ha fet i què no, i per què para.
	if th := threadText(s); !strings.Contains(th, "La web ja és feta") || !strings.Contains(th, s.tr("He parat aquí", "I stopped here")) {
		t.Fatalf("ho ha de dir al fil, amb el que ha fet:\n%s", th)
	}
}

func TestEncarrecBlockedAnswerIsReportedAsBlocked(t *testing.T) {
	shortEncarrec(t)
	recordTools(t)
	s := decisionServer(t, encarrecModel(t))
	hist := windHistory(s, "xaloc")
	s.Hub()
	rec := &windEncarrecRec{ID: "enc-test-blocked", Owner: s.remindOwner(), Session: s.id, Wind: "xaloc", Thread: hist.name,
		Goal: "Fes-me una botiga BLOQUEJA", Origin: "app", State: encRunning, Created: time.Now().UTC(),
		Hist: []llm.Message{{Role: "system", Content: "sys"}, {Role: "user", Content: "Fes-me una botiga BLOQUEJA"}}}
	if err := s.saveEncarrec(rec); err != nil {
		t.Fatal(err)
	}
	s.submitEncarrec(rec.ID, "")
	got := waitEncarrec(t, s, true)
	if got.State != encBlocked || got.MessageID == "" {
		t.Fatalf("encàrrec: %+v", got)
	}
	if th := threadText(s); !strings.Contains(th, "Necessito la clau") || strings.Contains(th, "BLOCKED:") {
		t.Fatalf("el fil diu què necessita, sense la marca:\n%s", th)
	}
}

func TestMessageToABusyWindReachesItsTask(t *testing.T) {
	s := decisionServer(t, encarrecModel(t))
	hist := windHistory(s, "xaloc")
	e := &windEncarrec{s: s, r: &windEncarrecRec{ID: "enc-test-steer", Wind: "xaloc", Thread: hist.name, Goal: "Fes-me una app", State: encRunning}}
	key := encarrecLiveKey(s, "xaloc")
	windEncarrecsLive.Store(key, e)
	t.Cleanup(func() { windEncarrecsLive.Delete(key) })

	raw := windChat(t, s, "posa-hi també un botó de reiniciar")
	if !strings.Contains(raw, s.tr("Apuntat", "Noted")) || !strings.Contains(raw, `"background"`) {
		t.Fatalf("resposta: %s", raw)
	}
	if p := e.snapshot().Pending; len(p) != 1 || p[0] != "posa-hi també un botó de reiniciar" {
		t.Fatalf("el missatge ha d'arribar a l'encàrrec: %q", p)
	}
	if !strings.Contains(threadText(s), "user: posa-hi també un botó de reiniciar") {
		t.Fatalf("el missatge queda al fil:\n%s", threadText(s))
	}
}

// Amb l'encàrrec en marxa, una pregunta rep una resposta de debò al moment i
// també arriba a la feina.
func TestQuestionDuringATaskIsAnsweredNow(t *testing.T) {
	const answer = "Estic passant els tests; ja he canviat el títol."
	var asked atomic.Value
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		asked.Store(string(body))
		_, _ = fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}]}`, answer)
	}))
	defer model.Close()
	s := decisionServer(t, model)
	hist := windHistory(s, "xaloc")
	past := []llm.Message{{Role: "system", Content: "s"}, {Role: "user", Content: "Canvia el títol de la web"}, {Role: "assistant", Content: "Títol canviat; ara els tests."}}
	past = append(past,
		llm.Message{Role: "system", Content: "private-profile"},
		llm.Message{Role: "user", Content: "private-previous"},
		llm.Message{Role: "assistant", ToolCalls: []llm.ToolCall{encTC("sk", "skill", `{"name":"private-procedure"}`)}},
		llm.Message{Role: "tool", ToolCallID: "sk", Name: "skill", Content: procedureIntro + "SKILL private-procedure\n\n" + procedureBody},
		llm.Message{Role: "tool", Name: "read", Content: strings.Repeat("private-result", 1000)},
	)
	e := &windEncarrec{s: s, r: &windEncarrecRec{ID: "enc-test-ask", Wind: "xaloc", Thread: hist.name, Goal: "Canvia el títol", State: encRunning, Hist: past}}
	key := encarrecLiveKey(s, "xaloc")
	windEncarrecsLive.Store(key, e)
	t.Cleanup(func() { windEncarrecsLive.Delete(key) })

	raw := windChat(t, s, "Com va?")
	if !strings.Contains(raw, answer) || !strings.Contains(raw, `"background"`) || !strings.Contains(threadText(s), answer) {
		t.Fatalf("resposta: %s", raw)
	}
	if sent, _ := asked.Load().(string); !strings.Contains(sent, "Títol canviat; ara els tests.") || strings.Contains(sent, `"tools"`) {
		t.Fatalf("ha de respondre amb el que sap de la feina i sense eines: %s", sent)
	} else if strings.Contains(sent, "private-") || strings.Contains(sent, procedureBody) {
		t.Fatal("side model saw the private task history")
	}
	asked.Store("")
	if ack := s.encarrecSideReply(t.Context(), e.snapshot(), "No publiquis res."); ack != "" || asked.Load() != "" {
		t.Fatal("a direct correction should not wait for a side model")
	}
	if p := e.snapshot().Pending; len(p) != 1 || p[0] != "Com va?" {
		t.Fatalf("la feina també l'ha de rebre: %q", p)
	}
}

func TestEncarrecLegPromptMarksPendingCallsInterrupted(t *testing.T) {
	h := []llm.Message{{Role: "system", Content: "s"}, {Role: "user", Content: "u"},
		{Role: "assistant", ToolCalls: []llm.ToolCall{{ID: "a"}, {ID: "b"}}}}
	got := encarrecLegPrompt(h, []string{"canvia el color"})
	if len(got) != 6 || got[3].Role != "tool" || got[4].ToolCallID != "b" || !strings.Contains(got[3].Content, "INTERRUPTED") {
		t.Fatalf("prompt: %+v", got)
	}
	if got[5].Role != "user" || got[5].Content != "canvia el color" {
		t.Fatalf("el que ha escrit la persona va al final: %+v", got[5])
	}
	if again := encarrecLegPrompt(got[:5], nil); again[len(again)-1].Content != encarrecContinuePrompt {
		t.Fatalf("sense res de nou, l'ordre de continuar: %+v", again[len(again)-1])
	}
	if len(h) != 3 {
		t.Fatal("no ha de tocar l'historial desat")
	}
}

func TestEncarrecArtifactsFindsFreshInstallables(t *testing.T) {
	root := t.TempDir()
	since := time.Now().Add(-time.Minute)
	write := func(rel string, mod time.Time) string {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("apk"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, mod, mod); err != nil {
			t.Fatal(err)
		}
		return p
	}
	fresh := write(filepath.Join("app", "build", "outputs", "apk", "debug", "app-debug.apk"), time.Now())
	write("old.apk", since.Add(-time.Hour))
	write(filepath.Join("node_modules", "x", "y.apk"), time.Now())
	write("notes.txt", time.Now())
	got := encarrecArtifacts(root, since)
	if len(got) != 1 || got[0] != fresh {
		t.Fatalf("instal·lables: %q", got)
	}
}

func TestSentFilesReachTheWindShelf(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	s := remindTestServer(t)
	id := strings.Repeat("ab", 12)
	dir := filepath.Join(s.fitxersDir(), id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "passos.apk"), []byte("apk"), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx := s.withWindSteerKey(context.Background(), "wind", "xaloc")
	s.noteWindOutput(ctx, "send_file", `{"path":"/tmp/passos.apk"}`, "Enviat. Copia aquesta línia a la resposta, sense canviar-la: [passos.apk](http://gregal.local/f/"+id+"/passos.apk) (3 B)")
	rec := httptest.NewRecorder()
	s.handleWindOutputs(rec, httptest.NewRequest("GET", "/api/winds/outputs?wind=xaloc", nil))
	if !strings.Contains(rec.Body.String(), `"url":"/f/`+id+`/passos.apk"`) || !strings.Contains(rec.Body.String(), `"kind":"file"`) {
		t.Fatalf("prestatge: %s", rec.Body)
	}
}

func TestEncarrecWaitingForApprovalCarriesOnWhenAnswered(t *testing.T) {
	shortEncarrec(t)
	shortLive(t)
	tools := recordTools(t)
	s := decisionServer(t, decisionModel(t))
	victim := filepath.Join(t.TempDir(), "vell")

	raw := windChat(t, s, "Fes-me una app i abans ESBORRA "+victim)
	if !strings.Contains(raw, `"waiting"`) || !strings.Contains(raw, `"kind":"pending"`) {
		t.Fatalf("el torn s'havia d'aparcar:\n%s", raw)
	}
	if rec := waitEncarrec(t, s, false); rec.State != encWaiting {
		t.Fatalf("l'encàrrec espera la decisió: %+v", rec)
	} else if rec.Steps == 0 || rec.Legs == 0 {
		// Abans l'encàrrec aparcat quedava a 0 passos i 0 trams (A/B del 9-12).
		t.Fatalf("l'encàrrec aparcat ha perdut els passos del torn: steps=%d legs=%d", rec.Steps, rec.Legs)
	}
	d := pendingWindAsks(s)[0]
	if rec := answerWindAsk(t, s, `{"key":"`+d.ID+`","approve":true}`); rec.Code != 200 {
		t.Fatalf("respondre: %d %s", rec.Code, rec.Body)
	}
	rec := waitEncarrec(t, s, true)
	if rec.State != encDone {
		t.Fatalf("l'encàrrec continua i acaba: %+v", rec)
	}
	if got := tools.commands(); len(got) != 1 || got[0] != "rm -rf "+victim {
		t.Fatalf("efecte aplicat un sol cop: %q", got)
	}
	if !strings.Contains(threadText(s), "Fet: esborrat rm -rf "+victim) {
		t.Fatalf("el resultat arriba al fil:\n%s", threadText(s))
	}
}

// failFirstTest fa que la primera passada dels tests falli.
func failFirstTest(t *testing.T) *toolRecorder {
	rec := recordTools(t)
	run := windToolExec
	var tests atomic.Int32
	windToolExec = func(ctx context.Context, session, dir, name, args string) (string, []string, error) {
		out, imgs, err := run(ctx, session, dir, name, args)
		if strings.Contains(args, "go test") && tests.Add(1) == 1 {
			return "FAIL", nil, errors.New("exit status 1")
		}
		return out, imgs, err
	}
	return rec
}

// Un canvi que el model no ha volgut provar no obliga a passar a segon pla: la
// resposta és seva i arriba al moment.
func TestEncarrecEndsLiveAfterAnEdit(t *testing.T) {
	shortEncarrec(t)
	tools := recordTools(t)
	s := decisionServer(t, encarrecModel(t))
	raw := windChat(t, s, "Fes-me una app de notes EDITA")
	if strings.Contains(raw, `"background"`) || !strings.Contains(raw, "Llest: l'app ja funciona.") || len(tools.commands()) != 1 {
		t.Fatalf("%q\n%s", tools.commands(), raw)
	}
}

func TestEncarrecDoesNotFinishWithAFailingTest(t *testing.T) {
	shortEncarrec(t)
	tools := failFirstTest(t)
	s := decisionServer(t, encarrecModel(t))

	raw := windChat(t, s, "Fes-me una app de notes EDITA FALLA")
	if !strings.Contains(raw, `"background"`) {
		t.Fatalf("ha volgut acabar amb un test fallit:\n%s", raw)
	}
	rec := waitEncarrec(t, s, true)
	if rec.State != encDone {
		t.Fatalf("encàrrec: %+v", rec)
	}
	if got := tools.commands(); len(got) != 3 || got[2] != "go test ./..." {
		t.Fatalf("havia de tornar-lo a passar: %q", got)
	}
	if !strings.Contains(threadText(s), "Llest: l'app ja funciona.") {
		t.Fatalf("la resposta final arriba al fil:\n%s", threadText(s))
	}
}

// Stop after one targeted repair. Never tell the user that an unchecked
// result is verified, including transient tokens in the foreground stream.
func TestEncarrecPausesAfterOneReminderOfAFailedTest(t *testing.T) {
	shortEncarrec(t)
	tools := failFirstTest(t)
	s := decisionServer(t, encarrecModel(t))

	raw := windChat(t, s, "Fes-me una app de notes EDITA FALLA NOPROVA")
	rec := waitEncarrec(t, s, true)
	if rec.State != encBlocked || rec.Reason != "tests" || rec.Checks != 1 || !encarrecResumable(rec) || !outstandingWindTests(agent.ToolOutcomes(rec.Hist)) ||
		strings.Contains(raw+threadText(s), "Llest: l'app ja funciona.") || !strings.Contains(threadText(s), s.windTestsPending()) {
		t.Fatalf("unsafe final answer: state=%s reason=%s checks=%d\n%s\n%s", rec.State, rec.Reason, rec.Checks, threadText(s), raw)
	}
	if got := tools.commands(); len(got) != 2 {
		t.Fatalf("crides: %q", got)
	}
}

func mockDetachedTest(status string, tests, polls *atomic.Int32) {
	run := windToolExec
	windToolExec = func(ctx context.Context, session, dir, name, args string) (string, []string, error) {
		out, imgs, err := run(ctx, session, dir, name, args)
		if name == "bash" && strings.Contains(args, "go test") && tests.Add(1) == 1 {
			return "ok first\n[Still running after 12s (no output for 10 seconds), so it was moved to the background as p5: it keeps running and nothing was lost.]", nil, nil
		}
		if name == "bash_output" && strings.Contains(args, "p5") {
			polls.Add(1)
			return "(waited 1s: the process finished)\n[p5] " + status + " · go test ./... · 1 línies\nok first", nil, nil
		}
		return out, imgs, err
	}
}

func TestEncarrecWaitsForDetachedRepair(t *testing.T) {
	for _, tc := range []struct{ status, state, reason string }{
		{"ACABAT (codi 0)", encDone, ""},
		{"EN MARXA", encBlocked, awaitingTest},
		{"ACABAT (codi 1)", encBlocked, "tests"},
	} {
		t.Run(tc.status, func(t *testing.T) {
			shortEncarrec(t)
			recorder := recordTools(t)
			var tests, polls atomic.Int32
			mockDetachedTest("ACABAT (codi 1)", &tests, &polls)
			first := windToolExec
			windToolExec = func(ctx context.Context, session, dir, name, args string) (string, []string, error) {
				out, imgs, err := first(ctx, session, dir, name, args)
				if name == "bash" && strings.Contains(args, "go test") && tests.Load() == 2 {
					return "[Still running after 12s (no output for 10 seconds), so it was moved to the background as p6: it keeps running and nothing was lost.]", nil, nil
				}
				if name == "bash_output" && strings.Contains(args, "p6") {
					polls.Add(1)
					return "[p6] " + tc.status + " · go test ./... · 1 línies\nchecked", nil, nil
				}
				return out, imgs, err
			}
			s := decisionServer(t, encarrecModel(t))
			raw := windChat(t, s, "Fes-me una app de notes EDITA FALLA")
			rec := waitEncarrec(t, s, true)
			if rec.State != tc.state || rec.Reason != tc.reason || rec.Checks != 1 || tests.Load() != 2 || polls.Load() != 2 {
				t.Fatalf("state=%s reason=%s checks=%d runs=%d polls=%d tools=%q",
					rec.State, rec.Reason, rec.Checks, tests.Load(), polls.Load(), recorder.commands())
			}
			if strings.Contains(raw, "Llest:") || rec.State == encBlocked && strings.Contains(threadText(s), "Llest:") {
				t.Fatal("sent a premature completion")
			}
		})
	}
}

func TestEncarrecRecognizesDetachedCompletionAcrossLegs(t *testing.T) {
	prior := []llm.Message{
		{Role: "assistant", ToolCalls: []llm.ToolCall{encTC("t", "bash_background", `{"command":"go test ./..."}`)}},
		{Role: "tool", ToolCallID: "t", Content: "engegat en segon pla amb id p7 (go test ./...). Llegeix-ne la sortida amb bash_output."},
	}
	for _, tc := range []struct {
		status   string
		progress bool
	}{
		{"[p7] ACABAT (codi 0) · go test ./... · 1 línies\nok", true},
		{"[p7] ACABAT (codi 1) · go test ./... · 1 línies\nfail", false},
		{"[p7] EN MARXA · go test ./... · 1 línies", false},
		{"[p8] ACABAT (codi 0) · go test ./... · 1 línies", false},
		{"[p7] ACABAT (codi 0) · go vet ./... · 1 línies", false},
	} {
		fresh := []llm.Message{
			{Role: "assistant", ToolCalls: []llm.ToolCall{encTC("p", "bash_output", `{"id":"p7"}`)}},
			{Role: "tool", ToolCallID: "p", Content: tc.status},
		}
		if got := encarrecProgress(prior, fresh); got != tc.progress {
			t.Errorf("%s: progress %v want %v", tc.status, got, tc.progress)
		}
		if encarrecProgress(append(prior, fresh...), fresh) {
			t.Errorf("repeated status counted as progress: %s", tc.status)
		}
	}
}

func TestEncarrecWaitsForDetachedTest(t *testing.T) {
	for _, tc := range []struct {
		name, status, state, reason string
		repairs                     int
	}{
		{"in progress", "EN MARXA", encBlocked, awaitingTest, 0},
		{"successful", "ACABAT (codi 0)", encDone, "", 0},
		{"fails then passes", "ACABAT (codi 1)", encDone, "", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shortEncarrec(t)
			recorder := recordTools(t)
			var tests, polls atomic.Int32
			mockDetachedTest(tc.status, &tests, &polls)
			s := decisionServer(t, encarrecModel(t))
			raw := windChat(t, s, "Fes-me una app de notes EDITA FALLA")
			rec := waitEncarrec(t, s, true)
			if rec.State != tc.state || rec.Reason != tc.reason || rec.Checks != tc.repairs || !rec.Polled ||
				polls.Load() != 1 || int(tests.Load()) != tc.repairs+1 || strings.Contains(raw, "Llest: l'app ja funciona.") {
				t.Fatalf("state=%s reason=%s checks=%d polled=%t, %d polls, %d tests, %q, stream %.540s, thread %.650s", rec.State, rec.Reason, rec.Checks, rec.Polled, polls.Load(), tests.Load(), recorder.commands(), raw, threadText(s))
			}
			if rec.State == encBlocked && (!encarrecResumable(rec) || strings.Contains(threadText(s), "Llest: l'app ja funciona.") || !strings.Contains(threadText(s), s.windTestPause(awaitingTest))) {
				t.Fatalf("incorrect pending test reply: %s", threadText(s))
			}
		})
	}
}

func TestEncarrecOutstandingTests(t *testing.T) {
	msg := func(calls ...llm.ToolCall) llm.Message { return llm.Message{Role: "assistant", ToolCalls: calls} }
	code := encTC("1", "write", `{"path":"src/app.go","content":"x"}`)
	build := encTC("3", "bash", `{"command":"go build ./..."}`)
	ok := func(c llm.ToolCall) llm.Message { return agent.ToolMsg(c, "ok") }
	gradle := encTC("10", "bash", `{"command":"cd android && timeout 1200 ./gradlew :app:testDebugUnitTest"}`)
	py := encTC("11", "bash", `{"command":"python taller/test_calc.py"}`)
	js := encTC("12", "bash", `{"command":"node ./test.js"}`)
	npm := encTC("13", "bash", `{"command":"set -e\ncd app\nnpm test\nnode cli.js 'a"}`)
	npm2 := encTC("14", "bash", `{"command":"cd app && npm test -- --silent && node cli.js a"}`)
	fail := agent.ToolMsg(py, "ERROR: exit status 1")
	bad := agent.ToolMsg(gradle, "4 tests completed, 1 failed")
	cases := []struct {
		name string
		h    []llm.Message
		want bool
	}{
		{"direct Python", []llm.Message{msg(code), ok(code), msg(py), agent.ToolMsg(py, "(sense sortida)")}, false},
		{"direct node", []llm.Message{msg(code), ok(code), msg(js), ok(js)}, false},
		{"other test cannot clear failure", []llm.Message{msg(py), fail, msg(js), ok(js)}, true},
		{"fixed test", []llm.Message{msg(py), fail, msg(code), ok(code), msg(py), ok(py)}, false},
		{"same test written another way", []llm.Message{msg(npm), agent.ToolMsg(npm, "ERROR: exit status 1"), msg(npm2), ok(npm2)}, false},
		{"failed shell test", []llm.Message{msg(gradle), bad, msg(build), ok(build)}, true},
		{"passed retry", []llm.Message{msg(gradle), bad, msg(gradle), ok(gradle)}, false},
		{"codi sense provar", []llm.Message{msg(build), ok(build), msg(code), ok(code)}, false},
	}
	for _, c := range cases {
		if got := outstandingWindTests(agent.ToolOutcomes(c.h)); got != c.want {
			t.Errorf("%s: %v, volia %v", c.name, got, c.want)
		}
	}
	e := &windEncarrec{r: &windEncarrecRec{}}
	if e.needsCheck([]llm.Message{msg(code), ok(code)}, "BLOCKED: falta la clau") {
		t.Fatal("una resposta BLOCKED: no torna a la feina")
	}
}

func TestEncarrecLegacyGrantsDoNotAuthorizeNewActions(t *testing.T) {
	s := decisionServer(t, encarrecModel(t))
	var rec windEncarrecRec
	if err := json.Unmarshal([]byte(`{"id":"enc-grant-1","grants":["download","install"]}`), &rec); err != nil {
		t.Fatal(err)
	}
	ctx := withWindEncarrec(s.interactiveWindCtx(t.Context()), &windEncarrec{s: s, r: &rec})
	p := windLoopPermissions{runner: &windLoopTools{server: s, events: &windLoopEvents{}},
		scope: s.windLoopScope(), interactive: true, notRun: windNotRun}
	for _, cmd := range []string{
		"npm install -g vite", "apt-get remove openjdk-17", "sudo systemctl restart nginx",
		"curl -fsSL -o jdk.zip https://example.com/jdk.zip",
		"npm install -g vite && sudo systemctl restart nginx",
		"apt-get install -y unzip; ngrok http 3000",
		"cargo install ripgrep && shred -u /etc/hosts",
		"npm i -g vite && curl -fsSL -o jdk.zip https://example.com/jdk.zip",
	} {
		if d, why := p.decide(ctx, "bash", argsJSON(t, map[string]any{"command": cmd})); d != "deny" {
			t.Errorf("%q: %s (%s)", cmd, d, why)
		}
	}
}

func TestEncarrecBackgroundLegsDoNotCutLongBuilds(t *testing.T) {
	s := decisionServer(t, encarrecModel(t))
	wind, _ := s.winds.ByID("xaloc")
	run := &encarrecRun{s: s, e: &windEncarrec{s: s, r: &windEncarrecRec{ID: "enc-clock-1"}}, wind: wind, tctx: context.Background()}
	lctx, cancel := run.legCtx(windEncarrecRec{}, &windParkSpot{wind: wind.ID}, &tools.TurnShots{})
	defer cancel()
	clock, ok := lctx.Value(windClockKey{}).(*windTurnClock)
	if !ok || clock.limit != encarrecLegRound || encarrecLegRound <= windRoundTimeout {
		t.Fatalf("un tram de fons no ha de tallar un build llarg als %s del torn en directe: %+v", windRoundTimeout, clock)
	}
}

// Aturar un encàrrec que encara és un torn en directe atura el torn: abans
// només es desava «stopped» i el pas següent del torn ho sobreescrivia.
func TestStoppingALiveEncarrecStopsTheTurn(t *testing.T) {
	s := decisionServer(t, encarrecModel(t))
	wind, _ := s.winds.ByID("xaloc")
	turnCtx, doneTurn := s.beginWindTurn("wind", wind.ID, context.Background())
	defer doneTurn()
	e, saveErr := s.newWindEncarrec(context.Background(), wind, "company-xaloc", "fes-me una app", []llm.Message{{Role: "user", Content: "fes-me una app"}}, "demo/model", "high", false)
	if saveErr != nil {
		t.Fatal(saveErr)
	}
	if e.r.Model != "demo/model" || e.r.Think != "high" {
		t.Fatal("missing turn settings")
	}
	body := strings.NewReader(`{"id":"` + e.id() + `","action":"stop"}`)
	rec := httptest.NewRecorder()
	s.handleWindEncarrecs(rec, httptest.NewRequest("POST", "/api/winds/encarrecs", body))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"stopped"`) {
		t.Fatalf("stop: %d %s", rec.Code, rec.Body.String())
	}
	select {
	case <-turnCtx.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("el torn en directe de l'encàrrec continua")
	}
}

// Un encàrrec bloquejat conserva el punt segur i «Reprèn» el continua des
// d'allà, amb el pressupost sencer; un d'acabat no es pot reprendre.
func TestBlockedEncarrecResumesFromItsSafePoint(t *testing.T) {
	shortEncarrec(t)
	recordTools(t)
	s := decisionServer(t, encarrecModel(t))
	hist := windHistory(s, "xaloc")
	s.Hub()
	rec := &windEncarrecRec{ID: "enc-test-resume", Owner: s.remindOwner(), Session: s.id, Wind: "xaloc", Thread: hist.name,
		Goal: "Fes-me una app PASSOS=1", Origin: "app", State: encBlocked, Reason: "budget", Steps: 400, Committed: true,
		Created: time.Now().UTC(), Hist: []llm.Message{{Role: "system", Content: "sys"}, {Role: "user", Content: "Fes-me una app PASSOS=1"}}}
	if err := s.saveEncarrec(rec); err != nil {
		t.Fatal(err)
	}
	post := func(action string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		s.handleWindEncarrecs(w, httptest.NewRequest("POST", "/api/winds/encarrecs", strings.NewReader(`{"id":"`+rec.ID+`","action":"`+action+`"}`)))
		return w
	}
	list := httptest.NewRecorder()
	s.handleWindEncarrecs(list, httptest.NewRequest("GET", "/api/winds/encarrecs?wind=xaloc", nil))
	if !strings.Contains(list.Body.String(), `"resumable":true`) {
		t.Fatalf("un de bloquejat amb punt segur es pot reprendre: %s", list.Body.String())
	}
	if w := post("resume"); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"running"`) {
		t.Fatalf("resume: %d %s", w.Code, w.Body.String())
	}
	got := waitEncarrec(t, s, true)
	if got.State != encDone || got.Hist != nil || got.Steps >= 400 {
		t.Fatalf("havia de continuar fins acabar, amb el pressupost sencer: %+v", got)
	}
	if !strings.Contains(threadText(s), "He llegit els fitxers.") {
		t.Fatalf("la resposta final va al fil:\n%s", threadText(s))
	}
	if w := post("resume"); w.Code != http.StatusConflict {
		t.Fatalf("un d'acabat no es reprèn: %d %s", w.Code, w.Body.String())
	}
}

// An ordinary turn stops at its budget. Only a requested job can continue.
func TestLongChatReturnsPartialWithoutBackgroundWork(t *testing.T) {
	shortEncarrec(t)
	tools := recordTools(t)
	s := decisionServer(t, encarrecModel(t))
	raw := windChat(t, s, "Ara posa-hi una secció de menús setmanals PASSOS=7")
	if strings.Contains(raw, `"background"`) || len(s.listEncarrecs()) != 0 ||
		!strings.Contains(raw, `"outcome":"partial"`) || !strings.Contains(raw, `"parcial":true`) || len(tools.commands()) != windTurnSteps {
		t.Fatalf("expected a bounded, resumable turn: %s", raw)
	}
}

// Un torn curt que no és una feina no deixa cap encàrrec.
func TestShortChatTurnLeavesNoEncarrec(t *testing.T) {
	shortEncarrec(t)
	recordTools(t)
	s := decisionServer(t, encarrecModel(t))
	raw := windChat(t, s, "Ara posa-hi una secció de menús setmanals PASSOS=1")
	if strings.Contains(raw, `"background"`) || !strings.Contains(raw, "He llegit els fitxers.") {
		t.Fatalf("hi cabia en directe:\n%s", raw)
	}
	if list := s.listEncarrecs(); len(list) != 0 {
		t.Fatalf("un torn curt no deixa encàrrec: %+v", list)
	}
}

func TestWindConfirmingConcreteChangeRequiresAction(t *testing.T) {
	prev := []llm.Message{{Role: "assistant", Content: "Hi ha quatre opcions. Vols que apliqui aquests quatre canvis i et torni a publicar la mostra?"}}
	for _, msg := range []string{"Sí", "Si, anirem fent modificacions", "Fes-ho"} {
		if acceptedWindChange(msg, prev) == "" {
			t.Errorf("missed %q", msg)
		}
	}
	for _, msg := range []string{"Sí, però no publiquis", "No", "Quins canvis?", "Sí, explica-ho"} {
		if acceptedWindChange(msg, prev) != "" {
			t.Errorf("treated %q as permission", msg)
		}
	}
	if acceptedWindChange("Sí", []llm.Message{{Role: "assistant", Content: "Vols un exemple?"}}) != "" {
		t.Fatal("unrelated followup")
	}
	if !windClaimsWork("Fet: la versió ja és publicada. Vols veure-la?") {
		t.Fatal("missed a completion followed by a question")
	}
	poll := encTC("poll", "bash_output", `{"id":"job"}`)
	if windActionEvidence([]llm.Message{{Role: "assistant", ToolCalls: []llm.ToolCall{poll}}, agent.ToolMsg(poll, "[job] EN MARXA · build")}) {
		t.Fatal("unfinished process counted as completion")
	}
	call := encTC("a", "bash", `{"command":"go test ./..."}`)
	for _, out := range []string{"TOOL NOT RUN: declined", agent.DoomGuide, "INTERRUPTED: restart", "TOOL BLOCKED: no", "ERROR: exit 1"} {
		if windActionEvidence([]llm.Message{{Role: "assistant", ToolCalls: []llm.ToolCall{call}}, agent.ToolMsg(call, out)}) {
			t.Errorf("not evidence: %q", out)
		}
	}
}

func TestWindCannotStreamWorkClaimWithoutAction(t *testing.T) {
	s := decisionServer(t, encarrecModel(t))
	raw := windChat(t, s, "Fes-me una app de notes")
	if strings.Contains(raw, "Llest:") || !strings.Contains(raw, s.windMissingAction()) || !strings.Contains(raw, `"outcome":"needs_user"`) {
		t.Fatalf("unverified claim: %.600s", raw)
	}
}

func TestWindRecoversFailedTestOnce(t *testing.T) {
	s := decisionServer(t, encarrecModel(t))
	call := encTC("t", "bash", `{"command":"cd android && timeout 1200 ./gradlew :app:testDebugUnitTest --tests Swipe"}`)
	h := []llm.Message{{Role: "assistant", ToolCalls: []llm.ToolCall{call}}, agent.ToolMsg(call, "4 tests completed, 1 failed")}
	e := &windEncarrec{s: s, r: &windEncarrecRec{ID: "enc-test-recovery", State: encRunning, Hist: h}}
	if !e.recoverFailedTest() || e.recoverFailedTest() || len(e.snapshot().Pending) != 1 {
		t.Fatal("expected a single repair attempt")
	}
	for _, tc := range []struct {
		dir, name string
		missing   bool
	}{{"cd android && ", "Other", true}, {"", "Swipe", true}, {"cd android && ", "Swipe", false}} {
		retry := encTC("t2", "bash", fmt.Sprintf(`{"command":"%s./gradlew :app:testDebugUnitTest --tests %s"}`, tc.dir, tc.name))
		round := append(h, llm.Message{Role: "assistant", ToolCalls: []llm.ToolCall{retry}}, agent.ToolMsg(retry, "BUILD SUCCESSFUL"))
		if outstandingWindTests(agent.ToolOutcomes(round)) != tc.missing {
			t.Errorf("verification for %q %s", tc.dir, tc.name)
		}
	}
}

// El pas que corre quan s'acaba el temps del torn en directe s'acaba, i el
// tram de fons continua amb el que el model ja havia pensat.
func TestEncarrecHandoffKeepsTheStepAndItsReasoning(t *testing.T) {
	shortEncarrec(t)
	windTurnSteps, encarrecLegSteps = 20, 20
	withFastWindClock(t, 2*time.Second)
	recordTools(t)
	var mu sync.Mutex
	var kept []bool
	designs := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(body), `"stream":true`) {
			_, _ = io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}]}`)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		if !strings.Contains(string(body), `"role":"tool"`) {
			mu.Lock()
			designs++
			mu.Unlock()
			time.Sleep(2500 * time.Millisecond) // més que la ronda, menys que el tall
			_, _ = io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"reasoning_content\":\"EL-DISSENY\"}}]}\n\ndata: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"c0\",\"function\":{\"name\":\"read\",\"arguments\":\"{\\\"path\\\":\\\"a.txt\\\"}\"}}]},\"finish_reason\":\"tool_calls\"}]}\n\ndata: [DONE]\n\n")
			return
		}
		mu.Lock()
		kept = append(kept, strings.Contains(string(body), "EL-DISSENY"))
		mu.Unlock()
		_, _ = io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"He llegit el fitxer.\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
	}))
	t.Cleanup(srv.Close)
	s := decisionServer(t, srv)

	raw := windChat(t, s, "Fes-me una app per comptar passos")
	if !strings.Contains(raw, `"kind":"pending"`) {
		t.Fatalf("el torn havia de passar a segon pla:\n%s", raw)
	}
	if rec := waitEncarrec(t, s, true); rec.State != encDone {
		t.Fatalf("encàrrec: %+v", rec)
	}
	mu.Lock()
	defer mu.Unlock()
	if designs != 1 || len(kept) != 1 || !kept[0] {
		t.Fatalf("el pas s'ha perdut o s'ha tornat a pensar: %d dissenys, %v", designs, kept)
	}
}

func TestEncarrecLostProcessAfterRestart(t *testing.T) {
	check := encTC("t", "bash_background", `{"command":"go test ./internal/web"}`)
	lost := encTC("t", "bash_output", `{"id":"p42"}`)
	other := encTC("t", "bash", `{"command":"go test ./internal/agent"}`)
	same := encTC("t", "bash", `{"command":"go test ./internal/web"}`)
	var h []llm.Message
	record := func(c llm.ToolCall, out string) {
		h = append(h, llm.Message{Role: "assistant", ToolCalls: []llm.ToolCall{c}}, agent.ToolMsg(c, out))
	}
	record(check, "engegat en segon pla amb id p42 (go test ./internal/web). Llegeix-ne la sortida amb bash_output.")
	record(lost, `ERROR: procés "p42" desconegut`)
	record(other, "ok")
	record(same, "TOOL DENIED")
	if issue := windTestIssue(agent.ToolOutcomes(h)); issue != awaitingTest {
		t.Fatalf("missing test status: %q", issue)
	}
	record(same, "ok")
	if issue := windTestIssue(agent.ToolOutcomes(h)); issue != "" {
		t.Fatalf("fresh run did not resolve lost process: %q", issue)
	}
}
