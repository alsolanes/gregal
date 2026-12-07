package llm

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// Agent headless (sense onToken ni onReason): no s'ha ensenyat res a ningú,
// així que un stream tallat sense [DONE] ni finish_reason es reintenta.
func TestStreamInterromputSeReintentaSenseCallbacks(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		if attempts.Add(1) == 1 {
			sseData(t, w, `{"choices":[{"delta":{"content":"a mitges"}}]}`)
			return
		}
		sseData(t, w, `{"choices":[{"delta":{"content":"sencer"},"finish_reason":"stop"}]}`)
	}))
	defer srv.Close()
	out, calls, err := New().ChatStreamWithTools(context.Background(), srv.URL, "", "m", nil, 0, 512, nil, nil, nil)
	if err != nil || out != "sencer" || len(calls) != 0 || attempts.Load() != 2 {
		t.Fatalf("out=%q calls=%v attempts=%d err=%v", out, calls, attempts.Load(), err)
	}
}

// "data:" sense espai és SSE vàlid, i qualsevol línia (comentaris inclosos)
// avisa l'observador que el servidor és viu.
func TestSSESenseEspaiIComentarisAvisenViu(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprint(w, ": ping\n\n")
		_, _ = fmt.Fprint(w, `data:{"choices":[{"delta":{"content":"hola"},"finish_reason":"stop"}]}`+"\n\n")
		_, _ = fmt.Fprint(w, "data:[DONE]\n\n")
	}))
	defer srv.Close()
	vius := 0
	ctx := WithStreamProgress(context.Background(), func(kind string, n int) {
		if kind == ProgressAlive && n == 0 {
			vius++
		}
	})
	out, _, err := New().ChatStreamWithTools(ctx, srv.URL, "", "m", nil, 0, 512, nil, nil, nil)
	if err != nil || out != "hola" {
		t.Fatalf("out=%q err=%v", out, err)
	}
	if vius != 3 { // el comentari, l'event i el [DONE]
		t.Fatalf("avisos de vida=%d, volia 3", vius)
	}
	vius = 0
	out, err = New().ChatStream(ctx, srv.URL, "", "m", nil, 0, 512, nil, nil)
	if err != nil || out != "hola" || vius != 3 {
		t.Fatalf("sense eines: out=%q vius=%d err=%v", out, vius, err)
	}
}

// Un error enmig del stream amb HTTP 200 surt com a error, no com a stream
// buit o interromput.
func TestErrorEnMigDelStreamEsPropaga(t *testing.T) {
	for nom, cos := range map[string]string{
		"objecte": `{"error":{"message":"quota exhausted","code":429}}`,
		"text":    `{"error":"overloaded"}`,
	} {
		t.Run(nom, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/event-stream")
				sseData(t, w, cos)
			}))
			defer srv.Close()
			want := "overloaded"
			if nom == "objecte" {
				want = "quota exhausted"
			}
			_, _, err := New().ChatStreamWithTools(context.Background(), srv.URL, "", "m", nil, 0, 512, nil, nil, nil)
			if err == nil || !strings.Contains(err.Error(), "stream error: "+want) {
				t.Fatalf("tools: err=%v", err)
			}
			var interrupted *StreamInterruptedError
			if errors.As(err, &interrupted) {
				t.Fatalf("no s'havia de tractar com a interrupció: %v", err)
			}
			_, err = New().ChatStream(context.Background(), srv.URL, "", "m", nil, 0, 512, nil, nil)
			if err == nil || !strings.Contains(err.Error(), "stream error: "+want) {
				t.Fatalf("plain: err=%v", err)
			}
		})
	}
}

// Una crida encara tallada després de totes les continuacions no és una
// resposta final: puja com a error i no s'executa.
func TestCridaTallatAlSostreEsError(t *testing.T) {
	srv := nouServidorTall(t, func(w http.ResponseWriter, n int) {
		sse(w, deltaCall("bad", "write", `{"path":"a.go","content":"package a\nfunc`), fi("length"))
	})
	out, calls, err := New().ChatStreamWithTools(context.Background(), srv.URL, "", "m", []Message{{Role: "user", Content: "fes-ho"}}, 0, 1000, specsProva, nil, nil)
	var ct *CallTruncatedError
	if !errors.As(err, &ct) || ct.Tool != "write" || ct.MaxTokens <= 0 || len(calls) != 0 {
		t.Fatalf("out=%q calls=%+v err=%v", out, calls, err)
	}
	if !strings.Contains(err.Error(), "the call to write was cut by the output limit") {
		t.Fatalf("missatge: %v", err)
	}
	if srv.n() != 2 {
		t.Fatalf("peticions=%d, volia 2 (original + un reintent)", srv.n())
	}
}

// Estil Llama 3.1: el cos de la funció és l'objecte d'arguments.
func TestRecoverFunctionAmbCosJSON(t *testing.T) {
	text, calls := RecoverCalls(`<function=read>{"path":"a.go",}</function>`, nil, tcSpecs)
	if len(calls) != 1 || calls[0].Function.Name != "read" || args(t, calls[0])["path"] != "a.go" || text != "" {
		t.Fatalf("text=%q calls=%+v", text, calls)
	}
}

// Una crida Qwen tallada per max_tokens a mig paràmetre no es recupera: el
// write s'executaria sense content.
func TestRecoverCridaQwenTalladaNoEsRecupera(t *testing.T) {
	specs := append([]ToolSpec{{Name: "write", Parameters: map[string]any{"type": "object"}}}, tcSpecs...)
	in := "<tool_call><function=write><parameter=path>a</parameter><parameter=content>a mitges..."
	text, calls := RecoverCalls(in, nil, specs)
	if len(calls) != 0 || text != in {
		t.Fatalf("no s'havia de recuperar: text=%q calls=%+v", text, calls)
	}
	// Tancada, sí.
	_, calls = RecoverCalls("<tool_call><function=write><parameter=path>a</parameter><parameter=content>x</parameter></function></tool_call>", nil, specs)
	if len(calls) != 1 || args(t, calls[0])["content"] != "x" {
		t.Fatalf("calls=%+v", calls)
	}
}

// Els ids sintètics no es repeteixen entre respostes d'un mateix procés.
func TestIDsSinteticsUnics(t *testing.T) {
	vist := map[string]bool{}
	for i := 0; i < 3; i++ {
		_, calls := RecoverCalls(`<tool_call>{"name":"read","arguments":{"path":"a"}}</tool_call>`, nil, tcSpecs)
		if len(calls) != 1 || !strings.HasPrefix(calls[0].ID, "txt-") || vist[calls[0].ID] {
			t.Fatalf("id repetit o sense prefix: %+v", calls)
		}
		vist[calls[0].ID] = true
	}
	id := idSintetic("dsml")
	if !strings.HasPrefix(id, "dsml-") || vist[id] {
		t.Fatalf("id=%q", id)
	}
}
