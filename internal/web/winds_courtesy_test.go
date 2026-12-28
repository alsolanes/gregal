package web

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"gregal/internal/config"
	"gregal/internal/llm"
)

func TestWindCourtesy(t *testing.T) {
	for _, tc := range []struct {
		text string
		want bool
	}{
		{"Bon dia, com va?", true}, {"Hola!", true}, {"Thanks!", true}, {"Gràcies... fins ara!", true},
		{"", false}, {"?", false}, {"Hola! Pots tancar el mes?", false}, {"gràcies, desa-ho", false}, {"d'acord", false}, {"OK", false}, {"Hola\nRevisa això", false},
	} {
		if got := windCourtesy(tc.text); got != tc.want {
			t.Errorf("%q: courtesy = %t", tc.text, got)
		}
	}
	messages := []llm.Message{{Role: "user", Content: "Bon dia!"}, {Role: "assistant", Content: "Hola!"}, {Role: "user", Kind: "notice", Content: "un avís"}}
	if !lastWindCourtesy(messages) {
		t.Error("a background note is not a request")
	}
	messages[0].Images = []string{"photo"}
	if lastWindCourtesy(messages) {
		t.Error("don't ignore attachments")
	}
}

func TestWindCourtesySkipsAuxiliaryCalls(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	var turns, memory, titles atomic.Int32
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		turns.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Bon dia de part del Xaloc!\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
	}))
	defer model.Close()
	s := decisionServer(t, model)
	postJSON(t, s.handleWinds, `{"name":"Llevantada","color":"#C6EF9A","role":"Cuina i receptes"}`)
	waitBackground()
	oldLearn, oldTitle := windLearnLoop, petChatter
	t.Cleanup(func() { waitBackground(); windLearnLoop, petChatter = oldLearn, oldTitle })
	windLearnLoop = func(_ *Server, _ context.Context, _ *llm.Client, _ *config.Config, _ config.Provider, _ config.Role, _ []llm.Message) (string, error) {
		memory.Add(1)
		return "NONE", nil
	}
	petChatter = func(_ context.Context, _ *llm.Client, _ *config.Config, _ config.Provider, _ config.Role, _ []llm.Message) (string, error) {
		titles.Add(1)
		return "Títol", nil
	}
	send := func(text string) string {
		raw := windChat(t, s, text)
		waitBackground()
		for range 2 {
			s.handleWindThreads(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/winds/threads", nil))
			waitBackground()
		}
		return raw
	}
	first := send("Bon dia, com va?")
	if turns.Load() != 1 || memory.Load() != 0 || titles.Load() != 0 || !strings.Contains(first, "de part del Xaloc") || strings.Contains(first, `"suggest"`) {
		t.Fatalf("greeting calls %d, memory %d, titles %d: %s", turns.Load(), memory.Load(), titles.Load(), first)
	}
	second := send("Hola! M'agrada el pa amb tomàquet. Com puc fer-ne a casa?")
	if turns.Load() != 2 || memory.Load() != 1 || titles.Load() != 1 || !strings.Contains(second, `"suggest"`) {
		t.Fatalf("request calls %d, memory %d, titles %d: %s", turns.Load(), memory.Load(), titles.Load(), second)
	}
}
