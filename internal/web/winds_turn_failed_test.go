package web

import (
	"context"
	"errors"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gregal/internal/config"
	"gregal/internal/llm"
)

func TestWindTurnFailureAwayOnlyNotifiesAboutSavedErrors(t *testing.T) {
	s := decisionServer(t, decisionModel(t))
	orig := windLoopStream
	t.Cleanup(func() { waitBackground(); windLoopStream = orig })
	hist := windHistory(s, "xaloc")
	cause := errors.New("upstream timeout at https://private.invalid")
	remove := false
	windLoopStream = func(s *Server, ctx context.Context, brief string, emit func(string, string), _ ...*routedRole) (exploracio, error) {
		if remove {
			wind, _ := s.winds.ByID("xaloc")
			if err := s.clearWindHistory(wind, hist); err != nil {
				t.Fatal(err)
			}
		}
		return exploracio{}, cause
	}
	send := func(detached bool) {
		req := httptest.NewRequest("POST", "/api/winds/chat/stream", strings.NewReader(`{"wind":"xaloc","message":"digues bon dia"}`))
		if detached {
			ctx, cancel := context.WithCancel(req.Context())
			cancel()
			req = req.WithContext(ctx)
		}
		s.handleWindChatStream(httptest.NewRecorder(), req)
	}
	size := len(loadNovetats(s))
	send(false)
	if len(loadNovetats(s)) != size {
		t.Fatal("notified the connected client twice")
	}
	send(true)
	all := loadNovetats(s)
	if len(all) != size+1 {
		t.Fatalf("missing detached failure: %d -> %d", size, len(all))
	}
	n := all[len(all)-1]
	hist.mu.RLock()
	rows := append([]llm.Message(nil), hist.messages...)
	hist.mu.RUnlock()
	if n.Wind != "xaloc" || n.Source != replySource || n.Session != hist.name || !savedWindReply(rows, n.MessageID) ||
		rows[len(rows)-1].Kind != turnErrorKind || strings.Contains(n.Text, "private.invalid") {
		t.Fatalf("notice=%+v rows=%+v", n, rows)
	}
	cause = context.Canceled
	send(true)
	remove = true
	cause = errors.New("failed after clearing the chat")
	send(true)
	if len(loadNovetats(s)) != size+1 {
		t.Fatal("notification for an absent or stopped turn")
	}
}

func TestWindResumeFailureSettlesAndNotifiesSameThread(t *testing.T) {
	shortLive(t)
	s := decisionServer(t, decisionModel(t))
	windChat(t, s, "ESBORRA "+filepath.Join(t.TempDir(), "example"))
	pend := pendingWindAsks(s)
	if len(pend) != 1 {
		t.Fatalf("pending: %+v", pend)
	}
	req := pend[0]
	original := windResumeLoop
	t.Cleanup(func() { waitBackground(); windResumeLoop = original })
	windResumeLoop = func(_ *Server, _ context.Context, _ config.Provider, _ config.Role, _ func(string, string), _ []llm.Message) (exploracio, error) {
		return exploracio{}, errors.New("provider timeout https://private.invalid")
	}
	if w := answerWindAsk(t, s, `{"key":"`+req.Key+`","approve":true}`); w.Code != 200 {
		t.Fatal(w.Code)
	}
	waitRun(t, s, req.RunID)
	hist := windHistoryFor(s, req.Thread)
	hist.mu.RLock()
	defer hist.mu.RUnlock()
	if len(hist.messages) != 3 || hist.messages[1].ID != req.MessageID || hist.messages[1].Kind != windProgressKind ||
		hist.messages[2].Kind != turnErrorKind || strings.Contains(hist.messages[2].Content, "private.invalid") {
		t.Fatalf("unexpected messages: %+v", hist.messages)
	}
	for _, n := range loadNovetats(s) {
		if n.MessageID == hist.messages[2].ID && n.Session == req.Thread && n.Wind == req.Wind && n.Source == "feina:decisio" {
			return
		}
	}
	t.Fatal("resumed turn did not link the error")
}

func TestEncarrecFailedSaveNeverNotifiesOrClearsTheCheckpoint(t *testing.T) {
	s := decisionServer(t, decisionModel(t))
	wind, _ := s.winds.ByID("xaloc")
	rec := &windEncarrecRec{ID: "enc-testpost", Thread: "company-xaloc", Wind: wind.ID, Owner: s.remindOwner(), State: encRunning,
		Hist: []llm.Message{{Role: "user", Content: "work"}}}
	run := encarrecRun{s: s, e: &windEncarrec{s: s, r: rec}, wind: wind, hist: &windHistoryEntry{name: rec.Thread, deleted: true}}
	size := len(loadNovetats(s))
	if done, err := run.end(encDone, "", "done", nil); !done || err == nil {
		t.Fatal("lost save error")
	}
	after := run.e.snapshot()
	if after.State != encFailed || after.MessageID != "" || len(after.Hist) == 0 || len(loadNovetats(s)) != size {
		t.Fatalf("failed delivery: %+v", after)
	}
}

func TestEncarrecNoHandoffWhenThreadCleared(t *testing.T) {
	s := decisionServer(t, decisionModel(t))
	wind, _ := s.winds.ByID("xaloc")
	hist := windHistory(s, wind.ID)
	orig := windLoopStream
	t.Cleanup(func() { waitBackground(); windLoopStream = orig })
	var id string
	windLoopStream = func(_ *Server, ctx context.Context, _ string, _ func(string, string), _ ...*routedRole) (exploracio, error) {
		e := windEncarrecOf(ctx)
		if e == nil {
			t.Fatal("no live task")
		}
		id = e.id()
		if err := s.clearWindHistory(wind, hist); err != nil {
			t.Fatal(err)
		}
		return exploracio{esgotat: true, parcial: true}, nil
	}
	size := len(loadNovetats(s))
	raw := windChat(t, s, "Fes-me una app")
	if id == "" || strings.Contains(raw, "\"background\"") || !strings.Contains(raw, "event: error") ||
		s.loadEncarrec(id) != nil || s.runningEncarrecFor(wind.ID) != nil || len(loadNovetats(s)) != size {
		t.Fatalf("unsaved task was queued: %q, %s", id, raw)
	}
	if got := threadText(s); got != "" {
		t.Fatalf("cleared thread came back: %s", got)
	}
}

func TestWindDecisionAfterClearingAndRestartCannotResume(t *testing.T) {
	shortLive(t)
	tracker := recordTools(t)
	s := decisionServer(t, decisionModel(t))
	wind, _ := s.winds.ByID("xaloc")
	windChat(t, s, "ESBORRA "+filepath.Join(t.TempDir(), "example"))
	pend := pendingWindAsks(s)
	if len(pend) != 1 || pend[0].MessageID == "" {
		t.Fatalf("pending: %+v", pend)
	}
	if err := s.clearWindHistory(wind, windHistory(s, wind.ID)); err != nil {
		t.Fatal(err)
	}
	s = restartServer(t, s)
	if w := answerWindAsk(t, s, `{"key":"`+pend[0].ID+`","approve":true}`); w.Code != 409 {
		t.Fatalf("stale answer: %d", w.Code)
	}
	if len(pendingWindAsks(s)) != 0 || len(tracker.commands()) > 0 || threadText(s) != "" {
		t.Fatal("abandoned action was resumed")
	}
}

func TestEncarrecCannotResumeFromUnrelatedOrAppliedDecision(t *testing.T) {
	shortLive(t)
	tracker := recordTools(t)
	s := decisionServer(t, decisionModel(t))
	windChat(t, s, "Fes-me una app i abans ESBORRA "+filepath.Join(t.TempDir(), "example"))
	pend := pendingWindAsks(s)
	if len(pend) != 1 {
		t.Fatalf("pending: %+v", pend)
	}
	dr := s.decisionRec(pend[0].ID)
	task := s.loadEncarrec(dr.Resume.Encarrec)
	if task == nil || task.State != encWaiting {
		t.Fatal("no waiting task")
	}
	for _, bad := range []string{"", "d-missing", dr.ID} {
		if run := s.startEncarrecRun(t.Context(), task.ID, bad); run != nil {
			run.unregister()
			run.doneTurn()
			t.Fatalf("invalid decision: %q", bad)
		}
	}
	dr.State = "approved"
	dr.Answer = &windAnswer{Approve: true}
	if err := s.withDecisions(func(st *decisionDir) error { return st.save(dr) }); err != nil {
		t.Fatal(err)
	}
	if s.encarrecDecision(task, dr.ID) == nil {
		t.Fatal("valid decision lost")
	}
	different := *task
	different.Workspace += "other"
	if s.encarrecDecision(&different, dr.ID) != nil {
		t.Fatal("different workspace accepted")
	}
	different = *task
	different.ID += "-other"
	if s.encarrecDecision(&different, dr.ID) != nil {
		t.Fatal("different task accepted")
	}
	if err := s.claimWindAnswers([]string{dr.ID}); err != nil {
		t.Fatal(err)
	}
	if s.encarrecDecision(task, dr.ID) != nil || len(tracker.commands()) != 0 {
		t.Fatal("decision replayed")
	}
}

// Un torn que falla deixa al fil el teu missatge, el que el vent ja havia
// escrit i l'avís (kind error, fora del prompt); «Torna-ho a provar» amb el
// mateix text substitueix l'intent fallat en lloc de duplicar-lo.
func TestWindTurnFailureKeepsMessageAndRetryReplacesIt(t *testing.T) {
	s := remindTestServer(t)
	old := windLoopStream
	defer func() { waitBackground(); windLoopStream = old }()
	hist := windHistory(s, "xaloc")
	hist.mu.Lock()
	hist.messages = nil
	hist.mu.Unlock()

	windLoopStream = func(s *Server, ctx context.Context, brief string, emit func(kind, text string), _ ...*routedRole) (exploracio, error) {
		emit("token", "Miro els fitxers.")
		emit("phase", "bash")
		return exploracio{}, errors.New("el stream del model s'ha interromput")
	}
	rec := httptest.NewRecorder()
	s.handleWindChatStream(rec, httptest.NewRequest("POST", "/api/winds/chat/stream", strings.NewReader(`{"wind":"xaloc","message":"ordena la carpeta"}`)))
	if raw := rec.Body.String(); !strings.Contains(raw, "event: error") || strings.Contains(raw, "event: done") {
		t.Fatalf("volia error i cap done:\n%s", raw)
	}
	hist.mu.RLock()
	got := append([]llm.Message(nil), hist.messages...)
	hist.mu.RUnlock()
	if len(got) != 3 || got[0].Role != "user" || got[0].Content != "ordena la carpeta" ||
		got[1].Content != "Miro els fitxers." || got[2].Kind != turnErrorKind {
		t.Fatalf("fil després de l'error = %+v", got)
	}
	rows := petHistoryJSON(got)
	if rows[1]["kind"] != windProgressKind {
		t.Fatalf("cal separar la nota de seguiment de la resposta: %+v", rows[1])
	}
	if rows[2]["kind"] != turnErrorKind {
		t.Fatalf("l'avís ha d'arribar a les apps amb kind error: %+v", rows[2])
	}
	for _, m := range windChatTurns(got, 0) {
		if strings.Contains(m.Content, "No he pogut acabar") || strings.Contains(m.Content, "couldn't finish") {
			t.Fatalf("l'avís d'error no ha d'entrar al prompt: %+v", m)
		}
	}

	// Torna-ho a provar: mateix text, ara funciona.
	windLoopStream = func(s *Server, ctx context.Context, brief string, emit func(kind, text string), _ ...*routedRole) (exploracio, error) {
		return exploracio{text: "Fet."}, nil
	}
	rec = httptest.NewRecorder()
	s.handleWindChatStream(rec, httptest.NewRequest("POST", "/api/winds/chat/stream", strings.NewReader(`{"wind":"xaloc","message":"ordena la carpeta"}`)))
	if !strings.Contains(rec.Body.String(), "event: done") {
		t.Fatalf("el segon intent havia d'acabar:\n%s", rec.Body.String())
	}
	hist.mu.RLock()
	got = append([]llm.Message(nil), hist.messages...)
	hist.mu.RUnlock()
	users := 0
	for _, m := range got {
		if m.Role == "user" && m.Content == "ordena la carpeta" {
			users++
		}
		if m.Kind == turnErrorKind {
			t.Fatalf("l'avís de l'intent fallat havia de marxar: %+v", got)
		}
	}
	if users != 1 || got[len(got)-1].Content != "Fet." {
		t.Fatalf("després de reintentar, un sol missatge i la resposta: %+v", got)
	}
}

// Aturar un torn tampoc no fa desaparèixer el teu missatge (sense avís d'error).
func TestWindTurnStoppedKeepsMessage(t *testing.T) {
	s := remindTestServer(t)
	old := windLoopStream
	defer func() { waitBackground(); windLoopStream = old }()
	hist := windHistory(s, "xaloc")
	hist.mu.Lock()
	hist.messages = nil
	hist.mu.Unlock()
	windLoopStream = func(s *Server, ctx context.Context, brief string, emit func(kind, text string), _ ...*routedRole) (exploracio, error) {
		return exploracio{}, context.Canceled
	}
	rec := httptest.NewRecorder()
	s.handleWindChatStream(rec, httptest.NewRequest("POST", "/api/winds/chat/stream", strings.NewReader(`{"wind":"xaloc","message":"para quan vulguis"}`)))
	hist.mu.RLock()
	defer hist.mu.RUnlock()
	if len(hist.messages) != 1 || hist.messages[0].Content != "para quan vulguis" {
		t.Fatalf("fil després d'aturar = %+v", hist.messages)
	}
}

func TestStoppedWindRetryAndLiveHistoryAgree(t *testing.T) {
	key := conversationHistoryKey{kind: "wind", id: t.Name()}
	before := []llm.Message{{Role: "assistant", Content: "Hola"}}
	stopped := windFailedTurnHistory(before, "Comprova la web", false, time.Unix(60, 0), nil, nil, "")
	retry := llm.Message{Role: "user", Content: "Comprova la web", Ts: 80}
	if got := trimFailedRetry(stopped, " Comprova la web "); len(got) != 1 {
		t.Fatalf("repeated prompt %#v", got)
	}
	_, end := trackWindTurn(key, retry, turnKey{})
	defer end()
	live, busy := withWindInflight(key, stopped)
	if !busy || len(live) != 2 || live[1].Ts != retry.Ts || stopped[1].Ts != 60 {
		t.Fatalf("reconnected during retry %#v", live)
	}
	for _, change := range []llm.Message{
		{Role: "user", Kind: "steer", Content: retry.Content},
		{Role: "user", Content: "Una altra cosa"},
		{Role: "assistant", Content: retry.Content},
		{Role: "user", SpeakerID: "other", Content: retry.Content},
		{Role: "user", Content: retry.Content, Images: []string{"a.jpg"}},
	} {
		h := append([]llm.Message(nil), stopped...)
		h = append(h, change)
		if got := trimFailedRetry(h, retry.Content); len(got) != len(h) {
			t.Errorf("removed a distinct message %#v", change)
		}
	}
}

func TestTrimFailedRetry(t *testing.T) {
	failed := []llm.Message{
		{Role: "user", Content: "abans"}, {Role: "assistant", Content: "ok"},
		{Role: "user", Content: "fes-ho"}, {Role: "assistant", Content: "començo"},
		{Role: "assistant", Kind: turnErrorKind, Content: "No he pogut acabar"},
	}
	if got := trimFailedRetry(failed, " fes-ho "); len(got) != 2 {
		t.Fatalf("el reintent havia de treure l'intent fallat: %+v", got)
	}
	if got := trimFailedRetry(failed, "una altra cosa"); len(got) != len(failed) {
		t.Fatalf("un missatge diferent no toca res: %+v", got)
	}
	ok := failed[:4]
	if got := trimFailedRetry(ok, "fes-ho"); len(got) != 4 {
		t.Fatalf("sense avís d'error no es toca res: %+v", got)
	}
}

// Un torn que espera el lloc darrere d'un altre al mateix vent ja compta com
// a «treballant»: el mòbil que ha perdut el flux no el dona per fallat.
func TestWindTurnQueuedCountsAsBusy(t *testing.T) {
	s := remindTestServer(t)
	if s.windTurnBusy("wind", "cua-prova") {
		t.Fatal("cap torn: no hauria d'estar ocupat")
	}
	unqueue := s.windTurnQueued("wind", "cua-prova")
	if !s.windTurnBusy("wind", "cua-prova") {
		t.Fatal("un torn en cua ha de comptar com a ocupat")
	}
	unqueue()
	unqueue() // idempotent
	if s.windTurnBusy("wind", "cua-prova") {
		t.Fatal("després de desmarcar, lliure")
	}

	// De punta a punta: mentre el primer torn treballa, el segon espera i
	// /api/winds/chat diu busy fins que tots dos han acabat.
	old := windLoopStream
	defer func() { waitBackground(); windLoopStream = old }()
	release := make(chan struct{})
	started := make(chan struct{}, 2)
	windLoopStream = func(s *Server, ctx context.Context, brief string, emit func(kind, text string), _ ...*routedRole) (exploracio, error) {
		started <- struct{}{}
		<-release
		return exploracio{text: "fet"}, nil
	}
	go s.handleWindChatStream(httptest.NewRecorder(), httptest.NewRequest("POST", "/api/winds/chat/stream", strings.NewReader(`{"wind":"xaloc","message":"primer"}`)))
	<-started
	second := make(chan struct{})
	go func() {
		s.handleWindChatStream(httptest.NewRecorder(), httptest.NewRequest("POST", "/api/winds/chat/stream", strings.NewReader(`{"wind":"xaloc","message":"segon"}`)))
		close(second)
	}()
	time.Sleep(100 * time.Millisecond) // el segon ja espera el lloc
	release <- struct{}{}              // acaba el primer
	// Entre que acaba el primer i comença el segon, el vent no queda lliure.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case <-started:
			close(release)
			<-second
			return
		default:
		}
		if !s.windTurnBusy("wind", "xaloc") {
			t.Fatal("amb un torn en cua, el vent no pot semblar lliure")
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("el segon torn no ha començat")
}

// L'avís d'un torn fallit diu què ha passat en una frase i en la llengua de
// l'app; l'error cru (URL del proveïdor, text de Go) no arriba mai al fil.
func TestWindTurnFailedNoteIsReadableAndLeaksNothing(t *testing.T) {
	s := remindTestServer(t)
	cru := errors.New(`provider https://api.example.com/v1: Post "https://api.example.com/v1/chat/completions": dial tcp: lookup api.example.com: no such host`)
	note := s.windTurnFailedNote(cru)
	for _, mal := range []string{"https://", "example.com", "dial tcp", "provider https"} {
		if strings.Contains(note, mal) {
			t.Fatalf("l'avís filtra %q: %s", mal, note)
		}
	}
	if !strings.Contains(note, "connexió") && !strings.Contains(note, "connection") {
		t.Fatalf("l'avís no diu què ha passat: %s", note)
	}
	// Un error que no es reconeix no s'ensenya: frase genèrica i prou.
	rar := s.windTurnFailedNote(errors.New("panic: runtime error: index out of range [3] with length 2"))
	if strings.Contains(rar, "panic") || strings.Contains(rar, "index out of range") {
		t.Fatalf("un error desconegut ha arribat cru a l'avís: %s", rar)
	}
}
