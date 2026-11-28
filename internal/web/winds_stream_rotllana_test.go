package web

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"sync"

	"testing"
	"time"

	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/session"
)

// rotllanaStreamFixture prepares three members; the request names Tramuntana
// and Xaloc explicitly. Voices run in parallel, so the stub identifies each
// voice by its brief («Now only YOU, <name>»). Plain fallback and the joint
// answer go through petChatter.
func rotllanaStreamFixture(t *testing.T, loop func(who string, ctx context.Context, emit func(kind, text string)) (exploracio, error), plain func(ctx context.Context, msgs []llm.Message) (string, error)) (*Server, string) {
	t.Helper()
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	id := makeRotllanaTrio(t, s)
	savedLoop, savedChatter := rotllanaVoiceLoopStream, petChatter
	rotllanaVoiceLoopStream = func(_ *Server, ctx context.Context, brief string, emit func(kind, text string), _ ...*routedRole) (exploracio, error) {
		return loop(voiceOf(brief), ctx, emit)
	}
	petChatter = func(ctx context.Context, _ *llm.Client, _ *config.Config, _ config.Provider, _ config.Role, msgs []llm.Message) (string, error) {
		return plain(ctx, msgs)
	}
	t.Cleanup(func() { waitBackground(); rotllanaVoiceLoopStream, petChatter = savedLoop, savedChatter })
	return s, id
}

// voiceOf: quin membre parla segons el seu encàrrec.
func voiceOf(brief string) string {
	for _, who := range []string{"Tramuntana", "Xaloc", "Llevant"} {
		if strings.Contains(brief, "Now only YOU, "+who) {
			return who
		}
	}
	return ""
}

// isJointAnswer: la crida que tanca el grup (rotllanaSummary).
func isJointAnswer(msgs []llm.Message) bool {
	return len(msgs) > 0 && strings.Contains(msgs[0].Content, "Close this debate")
}

// Un grup amb dues veus: parlen alhora (cadascuna en lectura i amb el seu
// encàrrec), les veus queden plegades i el que porta el fil en fa SEMPRE una
// resposta conjunta, que és la resposta del torn. Abans la segona veu només
// podia revisar la primera i la conjunta calia demanar-la amb «debateu».
func TestRotllanaGroupAnswersTogetherAndMerges(t *testing.T) {
	var mu sync.Mutex
	seen := map[string]bool{}
	running, maxRunning := 0, 0
	release := make(chan struct{})
	s, id := rotllanaStreamFixture(t, func(who string, ctx context.Context, _ func(string, string)) (exploracio, error) {
		mu.Lock()
		seen[who] = true
		running++
		if running > maxRunning {
			maxRunning = running
		}
		if running == 2 {
			close(release)
		}
		mu.Unlock()
		<-release
		if scope, _ := ctx.Value(interactiveWindKey{}).(windTurnScope); scope.mode != "inspect" {
			t.Errorf("%s: les veus en paral·lel van en lectura, mode=%q", who, scope.mode)
		}
		if who == "Xaloc" {
			return exploracio{text: "Risc: falta una prova de càrrega."}, nil
		}
		return exploracio{text: "Proposta quars-193."}, nil
	}, func(_ context.Context, msgs []llm.Message) (string, error) {
		if !isJointAnswer(msgs) {
			return "", errors.New("unexpected plain call")
		}
		if !strings.Contains(msgs[1].Content, "quars-193") || !strings.Contains(msgs[1].Content, "prova de càrrega") {
			t.Errorf("la resposta conjunta necessita les dues veus:\n%s", msgs[1].Content)
		}
		return "Decisió: quars-193, però primer la prova de càrrega.", nil
	})
	raw := postRotllanaStream(s, id, "quina opció és millor?")
	if maxRunning != 2 || !seen["Tramuntana"] || !seen["Xaloc"] {
		t.Fatalf("les dues veus havien de treballar alhora: max=%d seen=%v", maxRunning, seen)
	}
	if !strings.Contains(raw, "event: tempesta") || !strings.Contains(raw, "event: done") || !strings.Contains(raw, "Decisió: quars-193") {
		t.Fatalf("resposta:\n%s", raw)
	}
	disk, err := session.Load(s.sessDir(), "rotllana-"+id)
	if err != nil || len(disk.Convo) != 4 {
		t.Fatalf("missatge, dues veus i la conjunta: %+v %v", disk, err)
	}
	if disk.Convo[1].Kind != "debate" || disk.Convo[2].Kind != "debate" || disk.Convo[3].Kind != "" || !strings.Contains(disk.Convo[3].Content, "Decisió") {
		t.Fatalf("les veus plegades i la conjunta al final: %+v", disk.Convo)
	}
}

// Aturar el grup mentre les veus treballen: no hi ha done i no es desa res.
func TestRotllanaStreamGroupIsCancellable(t *testing.T) {
	started := make(chan struct{}, 2)
	s, id := rotllanaStreamFixture(t, func(_ string, ctx context.Context, _ func(string, string)) (exploracio, error) {
		started <- struct{}{}
		<-ctx.Done()
		return exploracio{}, ctx.Err()
	}, func(ctx context.Context, _ []llm.Message) (string, error) { return "", ctx.Err() })
	done := make(chan string, 1)
	go func() { done <- postRotllanaStream(s, id, "fem una web") }()
	for i := 0; i < 2; i++ {
		select {
		case <-started:
		case <-time.After(5 * time.Second):
			t.Fatal("les veus no han començat")
		}
	}
	rec := postJSON(t, s.handleWindCancel, `{"rotllana":"`+id+`"}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"aturat":true`) {
		t.Fatalf("cancel: %s", rec.Body.String())
	}
	select {
	case raw := <-done:
		if !strings.Contains(raw, `"cancelat":true`) || strings.Contains(raw, "event: done") {
			t.Fatalf("cancel stream: %s", raw)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("el grup no s'ha aturat")
	}
}

func postRotllanaStream(s *Server, id, message string) string {
	return postRotllanaStreamMessage(s, id, "@Tramuntana @Xaloc "+message)
}

func postRotllanaStreamMessage(s *Server, id, message string) string {
	req := httptest.NewRequest("POST", "/api/winds/rotllana/stream", strings.NewReader(`{"rotllana":"`+id+`","message":"`+message+`"}`))
	rec := httptest.NewRecorder()
	s.handleRotllanaChatStream(rec, req)
	return rec.Body.String()
}
