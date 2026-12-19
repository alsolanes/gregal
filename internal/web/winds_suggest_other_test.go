package web

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"gregal/internal/companion"
	"gregal/internal/llm"
)

func fakeSuggestModel(t *testing.T, reply string, err error) *[][]llm.Message {
	t.Helper()
	var mu sync.Mutex
	var calls [][]llm.Message
	old := windSuggestOtherLoop
	windSuggestOtherLoop = func(_ *Server, _ context.Context, msgs []llm.Message) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		calls = append(calls, msgs)
		return reply, err
	}
	t.Cleanup(func() { windSuggestOtherLoop = old })
	return &calls
}

func askSuggestOther(t *testing.T, s *Server, key string) map[string]string {
	t.Helper()
	rec := httptest.NewRecorder()
	s.handleWindSuggestOther(rec, httptest.NewRequest("GET", "/api/winds/suggest-other?key="+key, nil))
	var out map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("resposta: %v: %s", err, rec.Body.String())
	}
	return out
}

func suggestTestWinds(t *testing.T) (*Server, companion.Wind) {
	t.Helper()
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	postJSON(t, s.handleWinds, `{"name":"Xaloc","color":"#EFC69A","role":"Música"}`)
	postJSON(t, s.handleWinds, `{"name":"Lluerna","color":"#9AC6EF","role":"Estadística i regressions"}`)
	postJSON(t, s.handleWinds, `{"name":"Llevantada","color":"#C6EF9A","role":"Cuina i receptes"}`)
	for _, w := range mustWinds(s) {
		if w.Name == "Xaloc" {
			return s, w
		}
	}
	t.Fatal("no s'ha creat el vent")
	return nil, companion.Wind{}
}

// El model del vent tria amb la conversa sencera, i la pregunta va al final
// d'un prefix que és el del torn següent (la caché ja el té).
func TestWindSuggestOtherAsksTheModelWithTheConversation(t *testing.T) {
	s, xaloc := suggestTestWinds(t)
	var cook string
	for _, w := range mustWinds(s) {
		if w.Name == "Llevantada" {
			cook = w.ID
		}
	}
	calls := fakeSuggestModel(t, "`"+cook+"`", nil)
	history := []llm.Message{
		{Role: "user", Content: "Fes-me un pa de fajol sense blat"},
		{Role: "assistant", Content: "Aquí tens la recepta del pa de fajol."},
		{Role: "user", Content: "I amb ou, com estaria?"},
		{Role: "assistant", Content: "Amb l'ou et sortirà més daurat."},
	}
	key := s.offerWindSuggest(xaloc, history)
	if key == "" {
		t.Fatal("amb altres vents hi ha d'haver clau")
	}
	if got := askSuggestOther(t, s, key); got["wind"] != cook {
		t.Fatalf("havia de proposar la Llevantada (%s): %v", cook, got)
	}
	// Una segona pregunta amb la mateixa clau no torna a cridar el model.
	askSuggestOther(t, s, key)
	if len(*calls) != 1 {
		t.Fatalf("crides al model: %d", len(*calls))
	}
	msgs := (*calls)[0]
	if msgs[0].Role != "system" {
		t.Fatalf("ha de començar pel system del vent: %+v", msgs[0])
	}
	last := msgs[len(msgs)-1]
	if last.Role != "user" || !strings.Contains(last.Content, "Estadística i regressions") || !strings.Contains(last.Content, "Cuina i receptes") || strings.Contains(last.Content, "Música") {
		t.Fatalf("la pregunta va al final, amb els altres vents i sense ell mateix:\n%s", last.Content)
	}
	if prev := msgs[len(msgs)-2]; prev.Role != "assistant" || !strings.Contains(prev.Content, "més daurat") {
		t.Fatalf("just abans de la pregunta hi ha d'haver la resposta del torn: %+v", prev)
	}
}

func TestWindSuggestOtherNoneUnknownAndErrors(t *testing.T) {
	s, xaloc := suggestTestWinds(t)
	hist := []llm.Message{{Role: "user", Content: "hola"}, {Role: "assistant", Content: "hola!"}}

	fakeSuggestModel(t, "NONE", nil)
	if got := askSuggestOther(t, s, s.offerWindSuggest(xaloc, hist)); got["wind"] != "" || got["error"] != "" {
		t.Fatalf("NONE: %v", got)
	}
	fakeSuggestModel(t, "w-que-no-existeix", nil)
	if got := askSuggestOther(t, s, s.offerWindSuggest(xaloc, hist)); got["wind"] != "" {
		t.Fatalf("un id inventat no es proposa: %v", got)
	}
	fakeSuggestModel(t, "Crec que la Lluerna.\nLluerna", nil)
	if got := askSuggestOther(t, s, s.offerWindSuggest(xaloc, hist)); got["wind"] == "" {
		t.Fatalf("pel nom a l'última línia també: %v", got)
	}
	fakeSuggestModel(t, "", errors.New("caigut"))
	if got := askSuggestOther(t, s, s.offerWindSuggest(xaloc, hist)); got["wind"] != "" || got["error"] == "" {
		t.Fatalf("si el model falla, l'app ho ha de saber per fer la tria per paraules: %v", got)
	}
	// Una clau d'un altre servidor (o caducada) no respon res.
	other, _ := companionTestServer(t)
	fakeSuggestModel(t, "NONE", nil)
	if got := askSuggestOther(t, other, s.offerWindSuggest(xaloc, hist)); got["wind"] != "" || got["error"] != "" {
		t.Fatalf("clau d'un altre: %v", got)
	}
}

func TestWindSuggestOtherNeedsSomeoneElse(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	postJSON(t, s.handleWinds, `{"name":"Xaloc","color":"#EFC69A","role":"Música"}`)
	ws := mustWinds(s)
	if len(ws) != 1 {
		t.Fatalf("vents: %+v", ws)
	}
	if key := s.offerWindSuggest(ws[0], nil); key != "" {
		t.Fatal("sense cap altre vent no hi ha res a proposar")
	}
}

// Un torn acabat porta la clau al «done»; l'app la fa servir per preguntar.
func TestWindChatTurnCarriesSuggestKey(t *testing.T) {
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Amb l'ou et sortirà més daurat.\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
	}))
	defer model.Close()
	s := decisionServer(t, model)
	postJSON(t, s.handleWinds, `{"name":"Llevantada","color":"#C6EF9A","role":"Cuina i receptes"}`)
	raw := windChat(t, s, "I amb ou, com estaria el pa?")
	i := strings.LastIndex(raw, "event: done")
	if i < 0 {
		t.Fatalf("sense done:\n%s", raw)
	}
	var done struct {
		Suggest string `json:"suggest"`
	}
	data := raw[i:]
	data = data[strings.Index(data, "data: ")+len("data: "):]
	data, _, _ = strings.Cut(data, "\n")
	if err := json.Unmarshal([]byte(data), &done); err != nil || done.Suggest == "" {
		t.Fatalf("el done ha de portar suggest (%v):\n%s", err, data)
	}
	fakeSuggestModel(t, "NONE", nil)
	if got := askSuggestOther(t, s, done.Suggest); got["error"] != "" {
		t.Fatalf("la clau del torn ha de servir: %v", got)
	}
}
