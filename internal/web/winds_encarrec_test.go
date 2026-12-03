package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"gregal/internal/llm"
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
			Messages []struct {
				Role    string `json:"role"`
				Content any    `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "text/event-stream")
		final := func(text string) {
			b, _ := json.Marshal(text)
			_, _ = fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%s},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n", b)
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

// shortEncarrec: torns de 2 passos i una sola ronda, perquè la feina no hi càpiga.
func shortEncarrec(t *testing.T) {
	t.Helper()
	oldSteps, oldCont, oldStuck, oldWait := windTurnSteps, windAutoContinues, encarrecStuckLegs, encarrecRetryWait
	windTurnSteps, windAutoContinues, encarrecStuckLegs, encarrecRetryWait = 2, 0, 100, time.Millisecond
	t.Cleanup(func() {
		waitBackground()
		windTurnSteps, windAutoContinues, encarrecStuckLegs, encarrecRetryWait = oldSteps, oldCont, oldStuck, oldWait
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
	if !strings.Contains(raw, `"background"`) || strings.Contains(raw, `"parcial":true`) {
		t.Fatalf("el torn havia de passar a segon pla:\n%s", raw)
	}
	rec := waitEncarrec(t, s, true)
	if rec.State != encDone || rec.Legs < 2 || rec.Hist != nil {
		t.Fatalf("encàrrec: %+v", rec)
	}
	if n := len(tools.commands()); n != 5 {
		t.Fatalf("crides fetes: %d, volia 5", n)
	}
	thread := threadText(s)
	if strings.Count(thread, "PASSOS=5") != 1 {
		t.Fatalf("el missatge de la persona ha de sortir un cop:\n%s", thread)
	}
	if !strings.Contains(thread, s.tr("segueixo treballant-hi en segon pla", "carrying on in the background")) || !strings.Contains(thread, "Llest: l'app ja funciona.") {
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
	if strings.Contains(raw, `"background"`) || !strings.Contains(raw, "Llest") {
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
	if !strings.Contains(threadText(s), s.tr("M'he encallat", "I'm stuck")) {
		t.Fatalf("ho ha de dir al fil:\n%s", threadText(s))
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
	if th := threadText(s); !strings.Contains(th, "necessito la clau") || strings.Contains(th, "BLOCKED:") {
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
	if p := e.takePending(); len(p) != 1 || p[0] != "posa-hi també un botó de reiniciar" {
		t.Fatalf("el missatge ha d'arribar a l'encàrrec: %q", p)
	}
	if !strings.Contains(threadText(s), "user: posa-hi també un botó de reiniciar") {
		t.Fatalf("el missatge queda al fil:\n%s", threadText(s))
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
	if !strings.Contains(raw, `"waiting"`) {
		t.Fatalf("el torn s'havia d'aparcar:\n%s", raw)
	}
	if rec := waitEncarrec(t, s, false); rec.State != encWaiting {
		t.Fatalf("l'encàrrec espera la decisió: %+v", rec)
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
