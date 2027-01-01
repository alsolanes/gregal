package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// servidorTall és un fake chat-completions que desa cada petició i respon
// amb el guió del torn n (1-based).
type servidorTall struct {
	*httptest.Server
	mu   sync.Mutex
	reqs []chatRequest
}

func nouServidorTall(t *testing.T, guio func(w http.ResponseWriter, n int)) *servidorTall {
	t.Helper()
	s := &servidorTall{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var req chatRequest
		_ = json.Unmarshal(raw, &req)
		s.mu.Lock()
		s.reqs = append(s.reqs, req)
		n := len(s.reqs)
		s.mu.Unlock()
		guio(w, n)
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *servidorTall) req(i int) chatRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.reqs[i]
}

func (s *servidorTall) n() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.reqs)
}

func sse(w http.ResponseWriter, deltas ...string) {
	w.Header().Set("Content-Type", "text/event-stream")
	for _, d := range deltas {
		fmt.Fprintf(w, "data: %s\n\n", d)
	}
	fmt.Fprint(w, "data: [DONE]\n\n")
}

func deltaText(s string) string {
	b, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"delta": map[string]string{"content": s}}}})
	return string(b)
}

func deltaCall(id, name, args string) string {
	b, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"delta": map[string]any{"tool_calls": []any{map[string]any{
		"index": 0, "id": id, "function": map[string]string{"name": name, "arguments": args},
	}}}}}})
	return string(b)
}

func fi(reason string) string {
	return `{"choices":[{"delta":{},"finish_reason":"` + reason + `"}]}`
}

// Text en directe tallat per length: el tros ja ensenyat es conserva, es
// demana una continuació amb el text com a missatge de l'assistent i el
// resultat és el text sencer, igual que el que s'ha pintat.
func TestTallTextEsContinuaSensePerdreRes(t *testing.T) {
	srv := nouServidorTall(t, func(w http.ResponseWriter, n int) {
		if n == 1 {
			sse(w, deltaText("Primera meitat, "), fi("length"))
			return
		}
		sse(w, deltaText("segona meitat."), fi("stop"))
	})
	var avisos []string
	ctx := WithRetryHook(context.Background(), func(attempt, total int, wait time.Duration, err error) {
		avisos = append(avisos, RetryNote(attempt, total, wait, err))
	})
	var pantalla strings.Builder
	msgs := []Message{{Role: "user", Content: "explica"}}
	out, calls, err := New().ChatStreamWithTools(ctx, srv.URL, "", "m", msgs, 0, 256, specsProva, func(s string) { pantalla.WriteString(s) }, nil)
	if err != nil || out != "Primera meitat, segona meitat." || len(calls) != 0 {
		t.Fatalf("out=%q calls=%v err=%v", out, calls, err)
	}
	if pantalla.String() != out {
		t.Fatalf("pantalla=%q out=%q", pantalla.String(), out)
	}
	if srv.n() != 2 {
		t.Fatalf("peticions=%d, volia 2", srv.n())
	}
	seg := srv.req(1).Messages
	if len(seg) != 3 || seg[1].Role != "assistant" || seg[1].Content != "Primera meitat, " || seg[2].Role != "user" || !strings.Contains(seg[2].Content, "Continue exactly") {
		t.Fatalf("la continuació no porta el tros i la indicació: %+v", seg)
	}
	if len(msgs) != 1 {
		t.Fatalf("l'historial del caller no s'ha de tocar: %+v", msgs)
	}
	if len(avisos) != 1 || !strings.Contains(avisos[0], "continuant 1/3") {
		t.Fatalf("avisos=%q", avisos)
	}
}

// Una crida d'eina tallada a mig JSON no s'executa mai: es descarta, el text
// que l'acompanyava es conserva, i es torna a demanar amb el doble de
// max_tokens i la indicació de partir la feina.
func TestTallCridaIncompletaNoSExecutaISeReintenta(t *testing.T) {
	for _, buffer := range []bool{false, true} {
		t.Run(fmt.Sprintf("buffer=%v", buffer), func(t *testing.T) {
			srv := nouServidorTall(t, func(w http.ResponseWriter, n int) {
				if n == 1 {
					sse(w, deltaText("Escric el fitxer."), deltaCall("bad", "write", `{"path":"a.go","content":"package a\nfunc`), fi("length"))
					return
				}
				sse(w, deltaCall("good", "write", `{"path":"a.go","content":"package a"}`), fi("tool_calls"))
			})
			ctx := context.Background()
			if buffer {
				ctx = WithRecoverTruncation(ctx)
			}
			var avisos []string
			ctx = WithRetryHook(ctx, func(attempt, total int, wait time.Duration, err error) {
				avisos = append(avisos, RetryNote(attempt, total, wait, err))
			})
			var pantalla strings.Builder
			out, calls, err := New().ChatStreamWithTools(ctx, srv.URL, "", "m", []Message{{Role: "user", Content: "fes-ho"}}, 0, 1000, specsProva, func(s string) { pantalla.WriteString(s) }, nil)
			if err != nil {
				t.Fatal(err)
			}
			if out != "Escric el fitxer." || pantalla.String() != out {
				t.Fatalf("out=%q pantalla=%q", out, pantalla.String())
			}
			if len(calls) != 1 || calls[0].ID != "good" {
				t.Fatalf("s'ha escapat una crida a mitges: %+v", calls)
			}
			if srv.n() != 2 || srv.req(0).MaxTokens != 1000 || srv.req(1).MaxTokens != 2000 {
				t.Fatalf("peticions=%d, pressupostos %d→%d", srv.n(), srv.req(0).MaxTokens, srv.req(1).MaxTokens)
			}
			seg := srv.req(1).Messages
			last := seg[len(seg)-1]
			if last.Role != "user" || !strings.Contains(last.Content, "`write`") || !strings.Contains(last.Content, "NOT executed") || !strings.Contains(last.Content, "smaller") {
				t.Fatalf("indicació de reintent=%+v", last)
			}
			for _, m := range seg {
				if len(m.ToolCalls) > 0 {
					t.Fatalf("la crida tallada no pot tornar a l'historial: %+v", m)
				}
			}
			if len(avisos) != 1 || !strings.Contains(avisos[0], "crida a write tallada") || !strings.Contains(avisos[0], "2000") {
				t.Fatalf("avisos=%q", avisos)
			}
		})
	}
}

// Un proxy que tanca la crida i diu finish_reason tool_calls tot i que el
// model ha gastat tot el pressupost: l'usage és l'única pista del tall. La
// crida (JSON vàlid però sense content) no s'executa i es torna a demanar
// partida i amb el doble de pressupost, com un length.
func TestTallPressupostExhauritSenseLengthNoExecutaCrides(t *testing.T) {
	srv := nouServidorTall(t, func(w http.ResponseWriter, n int) {
		if n == 1 {
			sse(w, deltaCall("bad", "write", `{"path":"web/index.html"}`), fi("tool_calls"),
				`{"choices":[],"usage":{"prompt_tokens":10,"completion_tokens":1000,"total_tokens":1010}}`)
			return
		}
		sse(w, deltaCall("good", "write", `{"path":"web/index.html","content":"<p>hola</p>"}`), fi("tool_calls"),
			`{"choices":[],"usage":{"prompt_tokens":10,"completion_tokens":30,"total_tokens":40}}`)
	})
	_, calls, err := New().ChatStreamWithTools(context.Background(), srv.URL, "", "m", []Message{{Role: "user", Content: "fes la web"}}, 0, 1000, specsProva, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(calls) != 1 || calls[0].ID != "good" {
		t.Fatalf("s'ha escapat la crida tallada: %+v", calls)
	}
	if srv.n() != 2 || srv.req(1).MaxTokens != 2000 {
		t.Fatalf("peticions=%d, pressupost del reintent %d", srv.n(), srv.req(srv.n()-1).MaxTokens)
	}
	seg := srv.req(1).Messages
	if last := seg[len(seg)-1]; last.Role != "user" || !strings.Contains(last.Content, "`write`") || !strings.Contains(last.Content, "NOT executed") {
		t.Fatalf("indicació de reintent=%+v", last)
	}
}

// El tall real de DeepSeek via zen: el pressupost se'l menja el pensament
// (el model hi redacta el fitxer sencer) i de la crida només arriba el path.
// El reintent diu que no redacti el fitxer pensant i que n'escrigui ja el
// primer tros i continuï amb append. Si el tall ve dels arguments (poc
// pensament), aquesta frase no hi és. Sempre es diu com continuar:
// append: true.
func TestTallRaonatDemanaNoRedactarElFitxerPensant(t *testing.T) {
	pensament := `{"choices":[{"delta":{"reasoning_content":"` + strings.Repeat("<div>esborrany</div>", 200) + `"}}]}`
	for _, cas := range []struct {
		nom     string
		primer  []string
		pensant bool
	}{
		{"raonat", []string{pensament, deltaCall("bad", "write", `{"path":"web/index.html"}`), fi("tool_calls"),
			`{"choices":[],"usage":{"prompt_tokens":10,"completion_tokens":1000,"total_tokens":1010}}`}, true},
		{"arguments", []string{deltaCall("bad", "write", `{"path":"web/index.html","content":"`+strings.Repeat("<p>x</p>", 400)), fi("length")}, false},
	} {
		t.Run(cas.nom, func(t *testing.T) {
			srv := nouServidorTall(t, func(w http.ResponseWriter, n int) {
				if n == 1 {
					sse(w, cas.primer...)
					return
				}
				sse(w, deltaCall("good", "write", `{"path":"web/index.html","content":"<p>hola</p>"}`), fi("tool_calls"))
			})
			_, calls, err := New().ChatStreamWithTools(context.Background(), srv.URL, "", "m", []Message{{Role: "user", Content: "fes la web"}}, 0, 1000, specsProva, nil, nil)
			if err != nil || len(calls) != 1 || calls[0].ID != "good" || srv.n() != 2 {
				t.Fatalf("calls=%+v n=%d err=%v", calls, srv.n(), err)
			}
			seg := srv.req(1).Messages
			last := seg[len(seg)-1].Content
			if !strings.Contains(last, "append: true") {
				t.Fatalf("el reintent no diu com continuar: %s", last)
			}
			if strings.Contains(last, "in your thinking") != cas.pensant {
				t.Fatalf("indicació sobre el pensament=%v, volia %v: %s", !cas.pensant, cas.pensant, last)
			}
		})
	}
}

// Un tall que se'l menja el pensament es reintenta pensant menys: el
// reasoning_effort del reintent baixa respecte del del rol (si el rol ja
// pensa poc, sense raonament). Un tall als arguments (poc pensament) el
// manté.
func TestTallRaonatReintentaAmbMenysRaonament(t *testing.T) {
	pensament := `{"choices":[{"delta":{"reasoning_content":"` + strings.Repeat("<div>esborrany</div>", 200) + `"}}]}`
	exhaurit := `{"choices":[],"usage":{"prompt_tokens":10,"completion_tokens":1000,"total_tokens":1010}}`
	for _, cas := range []struct {
		nom, rol, volia string
		primer          []string
	}{
		{"raonat high", "high", "low", []string{pensament, deltaCall("bad", "write", `{"path":"web/index.html"}`), fi("tool_calls"), exhaurit}},
		{"raonat low", "low", "none", []string{pensament, deltaCall("bad", "write", `{"path":"web/index.html"}`), fi("tool_calls"), exhaurit}},
		{"arguments", "high", "high", []string{deltaCall("bad", "write", `{"path":"web/index.html","content":"`+strings.Repeat("<p>x</p>", 400)), fi("length")}},
	} {
		t.Run(cas.nom, func(t *testing.T) {
			srv := nouServidorTall(t, func(w http.ResponseWriter, n int) {
				if n == 1 {
					sse(w, cas.primer...)
					return
				}
				sse(w, deltaCall("good", "write", `{"path":"web/index.html","content":"<p>hola</p>"}`), fi("tool_calls"))
			})
			ctx := WithThink(context.Background(), cas.rol)
			_, calls, err := New().ChatStreamWithTools(ctx, srv.URL, "", "m", []Message{{Role: "user", Content: "fes la web"}}, 0, 1000, specsProva, nil, nil)
			if err != nil || len(calls) != 1 || calls[0].ID != "good" || srv.n() != 2 {
				t.Fatalf("calls=%+v n=%d err=%v", calls, srv.n(), err)
			}
			if got := srv.req(0).ReasoningEffort; got != cas.rol {
				t.Fatalf("primer intent amb reasoning_effort %q, volia el del rol %q", got, cas.rol)
			}
			if got := srv.req(1).ReasoningEffort; got != cas.volia {
				t.Fatalf("reintent amb reasoning_effort %q, volia %q", got, cas.volia)
			}
		})
	}
}

// Via nativa Anthropic: stop_reason max_tokens amb un tool_use a mitges.
func TestTallAnthropicToolUseIncomplet(t *testing.T) {
	ns := newNativeServer(t, ProviderAnthropic, func(w http.ResponseWriter, n int, body map[string]any) {
		if n == 1 {
			writeSSE(w,
				map[string]any{"type": "message_start", "message": map[string]any{"usage": map[string]any{"input_tokens": 1}}},
				map[string]any{"type": "content_block_start", "index": 0, "content_block": map[string]any{"type": "text", "text": ""}},
				map[string]any{"type": "content_block_delta", "index": 0, "delta": map[string]any{"type": "text_delta", "text": "Faig servir glob."}},
				map[string]any{"type": "content_block_stop", "index": 0},
				map[string]any{"type": "content_block_start", "index": 1, "content_block": map[string]any{"type": "tool_use", "id": "toolu_bad", "name": "glob", "input": map[string]any{}}},
				map[string]any{"type": "content_block_delta", "index": 1, "delta": map[string]any{"type": "input_json_delta", "partial_json": `{"pattern":`}},
				map[string]any{"type": "message_delta", "delta": map[string]any{"stop_reason": "max_tokens"}},
				map[string]any{"type": "message_stop"},
			)
			return
		}
		writeSSE(w, antStreamToolTurn()...)
	})
	var pantalla strings.Builder
	out, calls, err := New().ChatStreamWithTools(context.Background(), ns.URL+"/v1", "k", "m", []Message{{Role: "user", Content: "hi"}}, 0, 100, specsProva, func(s string) { pantalla.WriteString(s) }, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out, "Faig servir glob.") || pantalla.String() != out {
		t.Fatalf("out=%q pantalla=%q", out, pantalla.String())
	}
	if len(calls) != 1 || calls[0].ID != "toolu_01" {
		t.Fatalf("calls=%+v", calls)
	}
	if mt, _ := ns.body(1)["max_tokens"].(float64); mt != 200 {
		t.Fatalf("max_tokens del reintent=%v, volia 200", ns.body(1)["max_tokens"])
	}
}

// Un intent lent no es reintenta amb el límit doblat: a un model local, el
// doble de tokens són minuts i la crida gegant es torna a tallar igual.
func TestTallCridaLentaNoDoblaElLimit(t *testing.T) {
	old := MaxDuradaReintentDoblat
	MaxDuradaReintentDoblat = time.Nanosecond
	defer func() { MaxDuradaReintentDoblat = old }()
	srv := nouServidorTall(t, func(w http.ResponseWriter, n int) {
		if n == 1 {
			time.Sleep(5 * time.Millisecond)
			sse(w, deltaCall("bad", "write", `{"path":"a.go","content":"package a\nfunc`), fi("length"))
			return
		}
		sse(w, deltaCall("good", "write", `{"path":"a.go","content":"package a"}`), fi("tool_calls"))
	})
	_, calls, err := New().ChatStreamWithTools(context.Background(), srv.URL, "", "m", []Message{{Role: "user", Content: "fes-ho"}}, 0, 1000, specsProva, nil, nil)
	if err != nil || len(calls) != 1 || calls[0].ID != "good" {
		t.Fatalf("calls=%+v err=%v", calls, err)
	}
	if srv.n() != 2 || srv.req(1).MaxTokens != 1000 {
		t.Fatalf("peticions=%d, pressupost del reintent %d, volia 1000", srv.n(), srv.req(1).MaxTokens)
	}
}

// Una crida que es torna a tallar després de la consigna de partir-la no es
// reintenta una tercera vegada: es lliura la nota i puja com a error
// (CallTruncatedError), perquè el bucle no la prengui per la resposta final.
func TestTallCridaTallada2CopsNoEsReintentaMes(t *testing.T) {
	srv := nouServidorTall(t, func(w http.ResponseWriter, n int) {
		sse(w, deltaCall("bad", "write", `{"path":"a.go","content":"package a\nfunc`), fi("length"))
	})
	out, calls, err := New().ChatStreamWithTools(context.Background(), srv.URL, "", "m", []Message{{Role: "user", Content: "fes-ho"}}, 0, 1000, specsProva, nil, nil)
	var ct *CallTruncatedError
	if !errors.As(err, &ct) {
		t.Fatalf("volia CallTruncatedError, err=%v", err)
	}
	if len(calls) != 0 || !strings.Contains(out, "no s'ha executat") {
		t.Fatalf("out=%q calls=%+v", out, calls)
	}
	if srv.n() != 2 {
		t.Fatalf("peticions=%d, volia 2 (original + un reintent)", srv.n())
	}
}

// Un pas d'agent sense límit al rol demana un límit explícit des del primer
// intent (el per defecte del servidor tallava cada fitxer llarg).
func TestPasAmbEinesSenseLimitDemanaLimitExplicit(t *testing.T) {
	limitsAcceptats = sync.Map{}
	srv := nouServidorTall(t, func(w http.ResponseWriter, n int) {
		sse(w, deltaCall("good", "write", `{"path":"index.html","content":"<html></html>"}`), fi("tool_calls"))
	})
	if _, _, err := New().ChatStreamWithTools(context.Background(), srv.URL, "", "m", []Message{{Role: "user", Content: "fes una web"}}, 0, 0, specsProva, nil, nil); err != nil {
		t.Fatal(err)
	}
	if srv.req(0).MaxTokens != PresupostSenseLimit {
		t.Fatalf("max_tokens = %d", srv.req(0).MaxTokens)
	}
	// Sense eines (un resum, un títol) no es toca: el servidor decideix.
	if _, err := New().Chat(context.Background(), srv.URL, "", "m", []Message{{Role: "user", Content: "hola"}}, 0, 0); err == nil && srv.req(1).MaxTokens != 0 {
		t.Fatalf("sense eines max_tokens = %d", srv.req(1).MaxTokens)
	}
}

// Sense clau (cap límit posat), un tall d'una crida es reintenta amb un límit
// explícit i la consigna de fer la crida sencera.
func TestTallSenseLimitReintentaAmbLimitExplicit(t *testing.T) {
	srv := nouServidorTall(t, func(w http.ResponseWriter, n int) {
		if n == 1 {
			sse(w, deltaCall("bad", "write", `{"path":"index.html","content":"<html>`), fi("length"))
			return
		}
		sse(w, deltaCall("good", "write", `{"path":"index.html","content":"<html></html>"}`), fi("tool_calls"))
	})
	c := New()
	_, calls, err := continuaTallat(context.Background(), []Message{{Role: "user", Content: "fes una web"}}, 0, true, nil, func(ctx context.Context, msgs []Message, budget int, onToken func(string)) (string, []ToolCall, error) {
		return c.chatStreamWithToolsOnce(ctx, srv.URL, "", "m", msgs, 0, budget, specsProva, onToken, nil)
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(calls) != 1 || calls[0].ID != "good" {
		t.Fatalf("calls=%+v", calls)
	}
	if srv.n() != 2 || srv.req(0).MaxTokens != 0 || srv.req(1).MaxTokens != PresupostSenseLimit {
		t.Fatalf("peticions=%d, pressupostos %d→%d", srv.n(), srv.req(0).MaxTokens, srv.req(1).MaxTokens)
	}
	seg := srv.req(1).Messages
	if last := seg[len(seg)-1]; !strings.Contains(last.Content, "complete") || strings.Contains(last.Content, "smaller") {
		t.Fatalf("la consigna ha de demanar la crida sencera: %q", last.Content)
	}
}

// Si el proveïdor rebutja el límit posat i diu el seu màxim (DeepSeek), es
// torna a provar amb aquest màxim i es recorda per a les crides següents.
func TestLimitPosatRebutjatBaixaAlMaximIRecorda(t *testing.T) {
	limitsAcceptats = sync.Map{}
	srv := nouServidorTall(t, func(w http.ResponseWriter, n int) {
		if n == 1 {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"message":"Invalid max_tokens value, the valid range of max_tokens is [1, 8192]"}}`))
			return
		}
		sse(w, deltaCall("good", "write", `{"path":"a.txt","content":"abc"}`), fi("tool_calls"))
	})
	for i := 0; i < 2; i++ {
		_, calls, err := New().ChatStreamWithTools(context.Background(), srv.URL, "", "m", []Message{{Role: "user", Content: "fes-ho"}}, 0, 0, specsProva, nil, nil)
		if err != nil || len(calls) != 1 {
			t.Fatalf("crida %d: %v %+v", i, err, calls)
		}
	}
	if srv.n() != 3 || srv.req(0).MaxTokens != PresupostSenseLimit || srv.req(1).MaxTokens != 8192 || srv.req(2).MaxTokens != 8192 {
		t.Fatalf("peticions=%d: %d, %d, %d", srv.n(), srv.req(0).MaxTokens, srv.req(1).MaxTokens, srv.req(2).MaxTokens)
	}
}

// Una clau dolenta no és el proveïdor rebutjant el pressupost de sortida: no
// es repeteix la crida ni es recorda cap límit per a les següents.
func TestErrorQueNoEsDelLimitNoElDesactiva(t *testing.T) {
	limitsAcceptats = sync.Map{}
	srv := nouServidorTall(t, func(w http.ResponseWriter, n int) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"message":"invalid api key"}}`))
	})
	_, _, err := New().ChatStreamWithTools(context.Background(), srv.URL, "", "m", []Message{{Role: "user", Content: "fes-ho"}}, 0, 0, specsProva, nil, nil)
	if err == nil {
		t.Fatal("volia l'error del proveïdor")
	}
	if srv.n() != 1 {
		t.Fatalf("la crida s'ha repetit: %d peticions", srv.n())
	}
	recordats := 0
	limitsAcceptats.Range(func(_, _ any) bool { recordats++; return true })
	if recordats != 0 {
		t.Fatalf("s'ha recordat un límit per un error que no en parlava (%d)", recordats)
	}
}

// Un pas que raona té l'espai que queda a la finestra, no només el max_tokens
// de la resposta. Sense raonament, o si el proveïdor el rebutja, mana el rol.
func TestPasQueRaonaTeEspaiPerPensar(t *testing.T) {
	limitsAcceptats = sync.Map{}
	refusa := false
	srv := nouServidorTall(t, func(w http.ResponseWriter, n int) {
		if refusa {
			refusa = false
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"message":"bad request"}}`))
			return
		}
		sse(w, deltaCall("good", "write", `{"path":"a.txt","content":"abc"}`), fi("tool_calls"))
	})
	demana := func(think string) int {
		t.Helper()
		ctx := WithReasoningRoom(WithThink(context.Background(), think), 60000)
		if _, _, err := New().ChatStreamWithTools(ctx, srv.URL, "", "m", []Message{{Role: "user", Content: "fes un joc"}}, 0, 16384, specsProva, nil, nil); err != nil {
			t.Fatal(err)
		}
		return srv.req(srv.n() - 1).MaxTokens
	}
	if got := demana("auto"); got != 60000 {
		t.Fatalf("raonant: max_tokens = %d", got)
	}
	if got := demana("no"); got != 16384 {
		t.Fatalf("sense raonar: max_tokens = %d", got)
	}
	refusa = true
	if got := demana("auto"); got != 16384 {
		t.Fatalf("després d'un rebuig: max_tokens = %d", got)
	}
	if got := demana("auto"); got != 16384 {
		t.Fatalf("el rebuig s'ha de recordar: max_tokens = %d", got)
	}
}

func TestLargeShellRetryDoesNotDouble(t *testing.T) {
	prompt, budget := reintent(&LengthError{}, "bash", 16384, 0)
	if budget != 16384 || !strings.Contains(prompt, "one short command") {
		t.Fatal(prompt, budget)
	}
	_, budget = reintent(&LengthError{}, "write", 4096, 0)
	if budget != 8192 {
		t.Fatal("file retry", budget)
	}
}
