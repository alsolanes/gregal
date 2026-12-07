package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// Un proveïdor estricte com opencode zen rebutja amb 400 els camps que no
// coneix (enable_thinking, chat_template_kwargs) i accepta
// reasoning_effort. Amb think: no, la crida ha d'anar bé igualment, amb
// l'ordre que sí que entén, i la segona crida ja no ha d'enviar el que
// va rebutjar (una sola petició, no tres).
func TestCampsOpcionalsAmbProveidorEstricte(t *testing.T) {
	var peticions atomic.Int32
	var ultim map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		peticions.Add(1)
		b, _ := io.ReadAll(r.Body)
		var cos map[string]any
		_ = json.Unmarshal(b, &cos)
		for _, camp := range []string{"enable_thinking", "chat_template_kwargs"} {
			if _, hi := cos[camp]; hi {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(`{"error":{"param":"` + camp + `","type":"invalid_request_error","message":"Upstream request failed: [unknown_parameter] invalid request body: json: unknown field \"` + camp + `\""}}`))
				return
			}
		}
		ultim = cos
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}]}`))
	}))
	defer srv.Close()

	c := New()
	ctx := WithThink(context.Background(), "no")
	msgs := []Message{{Role: "user", Content: "hola"}}
	if _, err := c.Chat(ctx, srv.URL, "", "m", msgs, 0, 16); err != nil {
		t.Fatalf("un camp opcional no pot trencar la crida: %v", err)
	}
	if ultim["reasoning_effort"] != "none" {
		t.Fatalf("l'ordre que el proveïdor sí que entén ha d'arribar: %v", ultim)
	}
	peticions.Store(0)
	if _, err := c.Chat(ctx, srv.URL, "", "m", msgs, 0, 16); err != nil {
		t.Fatal(err)
	}
	if n := peticions.Load(); n != 1 {
		t.Fatalf("els camps rebutjats es recorden: %d peticions a la segona crida", n)
	}

	// Un altre endpoint no hereta el que ha rebutjat aquest.
	var rebut map[string]any
	permissiu := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &rebut)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}]}`))
	}))
	defer permissiu.Close()
	if _, err := c.Chat(ctx, permissiu.URL, "", "m", msgs, 0, 16); err != nil {
		t.Fatal(err)
	}
	if _, hi := rebut["chat_template_kwargs"]; !hi {
		t.Fatal("un proveïdor permissiu continua rebent chat_template_kwargs")
	}
}

// Un 400 que no és de camps (context massa llarg) torna tal qual, sense
// reintents ni camps apagats.
func TestCampsOpcionalsAltre400(t *testing.T) {
	var peticions atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		peticions.Add(1)
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":{"message":"This model's maximum context length is 4096 tokens"}}`))
	}))
	defer srv.Close()
	c := New()
	_, err := c.Chat(WithThink(context.Background(), "no"), srv.URL, "", "m", []Message{{Role: "user", Content: "x"}}, 0, 16)
	if err == nil {
		t.Fatal("un 400 de context s'ha de tornar")
	}
	if n := peticions.Load(); n != 1 {
		t.Fatalf("sense reintents per un 400 que no és de camps: %d", n)
	}
	if c.campOff(normBase(srv.URL), campEnableThinking) {
		t.Fatal("un 400 de context no apaga cap camp")
	}
}

func TestThinkReasoningEffortAndGLMForcedThinking(t *testing.T) {
	var requests []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(b, &body)
		requests = append(requests, body)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}]}`))
	}))
	defer srv.Close()

	c := New()
	msg := []Message{{Role: "user", Content: "x"}}
	for _, mode := range []string{"low", "medium", "high", "max"} {
		if _, err := c.Chat(WithThink(context.Background(), mode), srv.URL, "", "m", msg, 0, 16); err != nil {
			t.Fatal(err)
		}
		if got := requests[len(requests)-1]["reasoning_effort"]; got != mode {
			t.Fatalf("think:%s -> reasoning_effort=%v", mode, got)
		}
	}
	for _, mode := range []string{"", "default", "auto"} {
		ctx := context.Background()
		if mode != "" {
			ctx = WithThink(ctx, mode)
		}
		if _, err := c.Chat(ctx, srv.URL, "", "m", msg, 0, 16); err != nil {
			t.Fatal(err)
		}
		if _, ok := requests[len(requests)-1]["reasoning_effort"]; ok {
			t.Fatalf("think:%s ha d'ometre reasoning_effort: %v", mode, requests[len(requests)-1])
		}
	}

	// The same explicit effort is sent through the streaming-with-tools path.
	if _, _, err := c.ChatStreamWithTools(WithThink(context.Background(), "low"), srv.URL, "", "m", msg, 0, 16, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	if got := requests[len(requests)-1]["reasoning_effort"]; got != "low" {
		t.Fatalf("stream+tools reasoning_effort=%v", got)
	}

	// GLM receives its lowest supported effort on the first request and none
	// of the explicit disable-thinking fields.
	for _, model := range []string{"glm-5.3", "zai/glm-5.3-flash", "provider/glm-5.3-flashx"} {
		for _, mode := range []string{"no", "none"} {
			if _, err := c.Chat(WithThink(context.Background(), mode), srv.URL, "", model, msg, 0, 16); err != nil {
				t.Fatal(err)
			}
			got := requests[len(requests)-1]
			if got["reasoning_effort"] != "low" {
				t.Fatalf("%s should translate think:%s to low: %v", model, mode, got)
			}
			if _, ok := got["enable_thinking"]; ok {
				t.Fatalf("%s must omit enable_thinking on first attempt: %v", model, got)
			}
			if _, ok := got["chat_template_kwargs"]; ok {
				t.Fatalf("%s must omit chat_template_kwargs on first attempt: %v", model, got)
			}
		}
	}

	// Ordinary models retain the old no behavior and unrelated model names
	// are not treated as GLM forced-thinking variants.
	if _, err := c.Chat(WithThink(context.Background(), "no"), srv.URL, "", "glm-5.3-custom", msg, 0, 16); err != nil {
		t.Fatal(err)
	}
	got := requests[len(requests)-1]
	if got["reasoning_effort"] != "none" || got["enable_thinking"] != false {
		t.Fatalf("ordinary model no behavior changed: %v", got)
	}
	if kw, ok := got["chat_template_kwargs"].(map[string]any); !ok || kw["enable_thinking"] != false {
		t.Fatalf("ordinary model should retain template disable: %v", got)
	}
}

// Un model que no deixa apagar el raonament respon 400 sense dir quin camp:
// la crida «sense pensar» ha de cedir (treient tots els camps que ho
// demanen), recordar-ho, i no tocar res a qui no demana apagar-lo.
func TestPensarObligatoriCedeIEsRecorda(t *testing.T) {
	var peticions atomic.Int32
	var ultim map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		peticions.Add(1)
		b, _ := io.ReadAll(r.Body)
		var cos map[string]any
		_ = json.Unmarshal(b, &cos)
		_, ek := cos["enable_thinking"]
		_, ck := cos["chat_template_kwargs"]
		_, tk := cos["thinking"]
		if ek || ck || tk || cos["reasoning_effort"] == "none" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"message":"Upstream request failed: [unsupported_value] Thinking cannot be disabled for this model.","type":"server_error","param":null,"code":"upstream_error"}}`))
			return
		}
		ultim = cos
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}]}`))
	}))
	defer srv.Close()

	c := New()
	msgs := []Message{{Role: "user", Content: "hola"}}
	no := WithThink(context.Background(), "no")
	if _, err := c.Chat(no, srv.URL, "", "m", msgs, 0, 16); err != nil {
		t.Fatalf("la crida ha de cedir: %v", err)
	}
	if n := peticions.Load(); n < 2 {
		t.Fatalf("la primera crida ha de passar pel 400: %d peticions", n)
	}
	peticions.Store(0)
	if _, err := c.Chat(no, srv.URL, "", "m", msgs, 0, 16); err != nil {
		t.Fatal(err)
	}
	if n := peticions.Load(); n != 1 {
		t.Fatalf("la segona crida no ha de pagar el 400: %d peticions", n)
	}
	for _, camp := range []string{"enable_thinking", "chat_template_kwargs", "thinking", "reasoning_effort"} {
		if _, hi := ultim[camp]; hi {
			t.Fatalf("no ha de quedar cap ordre de no pensar: %s a %v", camp, ultim)
		}
	}

	// Qui no demana apagar el raonament rep el 400 tal qual, sense reintents.
	req := chatRequest{Model: "m", ReasoningEffort: "low"}
	if demanaNoPensar(req) {
		t.Fatal("un esforç «low» no és una ordre de no pensar")
	}
	if got := senseNoPensar(req); got.ReasoningEffort != "low" {
		t.Fatalf("senseNoPensar no ha de tocar un esforç «low»: %q", got.ReasoningEffort)
	}
	fals := false
	tots := senseNoPensar(chatRequest{EnableThinking: &fals, Thinking: &thinkingSwitch{Type: "disabled"},
		ChatTemplateKwargs: map[string]any{"enable_thinking": false}, ReasoningEffort: "none"})
	if demanaNoPensar(tots) || tots.ChatTemplateKwargs != nil {
		t.Fatalf("han de caure tots els camps: %+v", tots)
	}
}

func TestPensarObligatoriNoTocaUnAltre400(t *testing.T) {
	var peticions atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		peticions.Add(1)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"message":"Thinking cannot be disabled for this model."}}`))
	}))
	defer srv.Close()
	// Sense cap think a la petició no hi ha res a treure: el 400 torna tal qual.
	_, err := New().Chat(context.Background(), srv.URL, "", "m", []Message{{Role: "user", Content: "x"}}, 0, 16)
	if err == nil || peticions.Load() != 1 {
		t.Fatalf("el 400 s'ha de tornar sense reintents: err=%v peticions=%d", err, peticions.Load())
	}
}
