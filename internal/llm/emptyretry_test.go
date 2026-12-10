package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Un stream que el proveïdor tanca sense res (finish_reason "") ja no acaba
// el torn: es torna a demanar i la tasca continua. Era el cas real d'una
// tasca llarga que es quedava a mitges amb «resposta buida».
func TestRespostaBuidaEsTornaADemanar(t *testing.T) {
	var crides int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&crides, 1)
		w.Header().Set("Content-Type", "text/event-stream")
		if n <= 2 {
			_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
			return
		}
		_, _ = fmt.Fprint(w, `data: {"choices":[{"delta":{"content":"fet"}}]}`+"\n\n")
		_, _ = fmt.Fprint(w, `data: {"choices":[{"delta":{},"finish_reason":"stop"}]}`+"\n\n")
		_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()

	var avisos int32
	ctx := WithRetryHook(context.Background(), func(attempt, total int, wait time.Duration, err error) { atomic.AddInt32(&avisos, 1) })
	var tokens strings.Builder
	out, err := New().ChatStream(ctx, srv.URL, "", "m", []Message{{Role: "user", Content: "hola"}}, 0.7, 1024, func(s string) { tokens.WriteString(s) }, nil)
	if err != nil || out != "fet" {
		t.Fatalf("out=%q err=%v", out, err)
	}
	if tokens.String() != "fet" {
		t.Fatalf("la pantalla ha de coincidir amb el retorn: %q", tokens.String())
	}
	if c := atomic.LoadInt32(&crides); c != 3 {
		t.Fatalf("crides=%d, volia 3", c)
	}
	if a := atomic.LoadInt32(&avisos); a != 2 {
		t.Fatalf("cada reintent s'ha d'avisar: %d", a)
	}
}

// Si continua buida, es rendeix amb el mateix error de sempre després dels
// reintents (i no en fa cap més).
func TestRespostaBuidaPersistentFalla(t *testing.T) {
	var crides int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&crides, 1)
		_, _ = fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":""},"finish_reason":""}]}`)
	}))
	defer srv.Close()

	_, _, err := New().ChatWithTools(context.Background(), srv.URL, "", "m", []Message{{Role: "user", Content: "hola"}}, 0.7, 1024, nil)
	if err == nil || !strings.Contains(err.Error(), "resposta buida") {
		t.Fatalf("err=%v", err)
	}
	if c := atomic.LoadInt32(&crides); c != int32(MaxEmptyRetries+1) {
		t.Fatalf("crides=%d, volia %d", c, MaxEmptyRetries+1)
	}
}

// esperesBuida canvia l'espera dels reintents per un registre (cap test no
// dorm de debò) i posa els valors de producció, que TestMain escurça.
func esperesBuida(t *testing.T, primera, sostre time.Duration) *[]time.Duration {
	t.Helper()
	espera, w, m := esperaBuida, EmptyRetryWait, EmptyRetryMaxWait
	t.Cleanup(func() { esperaBuida, EmptyRetryWait, EmptyRetryMaxWait = espera, w, m })
	EmptyRetryWait, EmptyRetryMaxWait = primera, sostre
	var esperes []time.Duration
	esperaBuida = func(ctx context.Context, d time.Duration) error {
		esperes = append(esperes, d)
		return ctx.Err()
	}
	return &esperes
}

func ambConsigna(msgs []Message) bool {
	return len(msgs) > 0 && msgs[len(msgs)-1].Role == "user" && msgs[len(msgs)-1].Content == promptBuida
}

// Els reintents d'una resposta buida eren tres peticions idèntiques amb
// 2+4+8 s d'espera. Ara el primer és igual i curt, els següents porten la
// consigna d'escriure ja (només a la petició, mai a la conversa de qui
// crida), i entre tots no s'espera més de 4 s. L'error final és el de sempre.
func TestRespostaBuidaReintentsCurtsIAmbConsigna(t *testing.T) {
	esperes := esperesBuida(t, 500*time.Millisecond, 4*time.Second)
	var mu sync.Mutex
	var peticions [][]Message
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages []Message `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		mu.Lock()
		peticions = append(peticions, req.Messages)
		mu.Unlock()
		// Només pensament: ni text ni crida.
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprint(w, `data: {"choices":[{"delta":{"reasoning_content":"hi penso"}}]}`+"\n\n")
		_, _ = fmt.Fprint(w, `data: {"choices":[{"delta":{},"finish_reason":"stop"}]}`+"\n\n")
		_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()

	hist := []Message{{Role: "system", Content: "sys"}, {Role: "user", Content: "hola"}}
	_, _, err := New().ChatStreamWithTools(context.Background(), srv.URL, "", "m", hist, 0.7, 1024, specsProva, nil, nil)
	var buida *EmptyReplyError
	if !errors.As(err, &buida) {
		t.Fatalf("l'error ha de continuar sent *EmptyReplyError: %v", err)
	}
	if len(peticions) != MaxEmptyRetries+1 {
		t.Fatalf("peticions=%d, volia %d", len(peticions), MaxEmptyRetries+1)
	}
	for i, p := range peticions {
		// Les dues primeres són la conversa tal qual; les altres, la
		// conversa i la consigna al final.
		n, vol := len(hist), i >= 2
		if vol {
			n++
		}
		if ambConsigna(p) != vol || len(p) != n || p[1].Content != "hola" {
			t.Fatalf("petició %d: consigna=%v (volia %v), %d missatges (volia %d): %+v", i, ambConsigna(p), vol, len(p), n, p)
		}
	}
	if len(hist) != 2 || hist[1].Content != "hola" {
		t.Fatalf("la conversa de qui crida no es toca: %+v", hist)
	}
	if len(*esperes) != MaxEmptyRetries || (*esperes)[0] > time.Second {
		t.Fatalf("esperes=%v: una per reintent i la primera d'un segon com a molt", *esperes)
	}
	var total time.Duration
	for _, d := range *esperes {
		total += d
	}
	if total > 4*time.Second {
		t.Fatalf("esperes=%v: %v en total, el sostre són 4 s", *esperes, total)
	}
}

// El cas que la consigna arregla: el model es queda pensant amb la petició
// tal qual i respon quan se li diu que escrigui.
func TestRespostaBuidaLaConsignaLaDesencalla(t *testing.T) {
	esperesBuida(t, 500*time.Millisecond, 4*time.Second)
	var crides int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&crides, 1)
		var req struct {
			Messages []Message `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "text/event-stream")
		if ambConsigna(req.Messages) {
			_, _ = fmt.Fprint(w, `data: {"choices":[{"delta":{"content":"fet"}}]}`+"\n\n")
		} else {
			_, _ = fmt.Fprint(w, `data: {"choices":[{"delta":{"reasoning_content":"hi penso"}}]}`+"\n\n")
		}
		_, _ = fmt.Fprint(w, `data: {"choices":[{"delta":{},"finish_reason":"stop"}]}`+"\n\n")
		_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()

	var tokens strings.Builder
	out, err := New().ChatStream(context.Background(), srv.URL, "", "m", []Message{{Role: "user", Content: "hola"}}, 0.7, 1024, func(s string) { tokens.WriteString(s) }, nil)
	if err != nil || out != "fet" || tokens.String() != "fet" {
		t.Fatalf("out=%q tokens=%q err=%v", out, tokens.String(), err)
	}
	if c := atomic.LoadInt32(&crides); c != 3 {
		t.Fatalf("crides=%d, volia 3 (original, igual, amb consigna)", c)
	}
}

// El sostre talla les esperes encara que la primera sigui llarga.
func TestRespostaBuidaSostreDEspera(t *testing.T) {
	esperes := esperesBuida(t, 3*time.Second, 4*time.Second)
	do := reintentaBuida(func(ctx context.Context, msgs []Message, budget int, onToken func(string)) (string, []ToolCall, error) {
		return "", nil, &EmptyReplyError{Finish: "stop"}
	})
	if _, _, err := do(context.Background(), []Message{{Role: "user", Content: "x"}}, 0, nil); err == nil {
		t.Fatal("volia l'error de resposta buida")
	}
	if e := *esperes; len(e) != 3 || e[0] != 3*time.Second || e[1] != time.Second || e[2] != 0 {
		t.Fatalf("esperes=%v, volia [3s 1s 0s]", e)
	}
}

// Un servidor que rebutja la petició amb la consigna (plantilles que no
// admeten dos missatges d'usuari seguits): es deixa de posar, es continua
// amb la petició de sempre i l'error que queda és el de resposta buida, no
// el del rebuig.
func TestRespostaBuidaConsignaRebutjada(t *testing.T) {
	esperesBuida(t, time.Millisecond, time.Second)
	var vistes []bool
	do := reintentaBuida(func(ctx context.Context, msgs []Message, budget int, onToken func(string)) (string, []ToolCall, error) {
		vistes = append(vistes, ambConsigna(msgs))
		if ambConsigna(msgs) {
			return "", nil, errors.New("provider x: HTTP 500: Conversation roles must alternate user/assistant")
		}
		return "", nil, &EmptyReplyError{Finish: "stop", Reasoned: 12}
	})
	_, _, err := do(context.Background(), []Message{{Role: "user", Content: "x"}}, 0, func(string) {})
	var buida *EmptyReplyError
	if !errors.As(err, &buida) || buida.Reasoned != 12 {
		t.Fatalf("err=%v, volia la resposta buida", err)
	}
	if fmt.Sprint(vistes) != "[false false true false]" {
		t.Fatalf("peticions amb consigna: %v", vistes)
	}
}

// Si l'intent amb la consigna falla després d'haver ensenyat text, no es
// torna a demanar res (es repetiria a la pantalla): puja el seu error.
func TestRespostaBuidaConsignaFallaAmbTextEnsenyat(t *testing.T) {
	esperesBuida(t, time.Millisecond, time.Second)
	crides := 0
	tall := errors.New("connexió tallada")
	do := reintentaBuida(func(ctx context.Context, msgs []Message, budget int, onToken func(string)) (string, []ToolCall, error) {
		crides++
		if ambConsigna(msgs) {
			onToken("mig ")
			return "", nil, tall
		}
		return "", nil, &EmptyReplyError{Finish: "stop"}
	})
	var tokens strings.Builder
	_, _, err := do(context.Background(), []Message{{Role: "user", Content: "x"}}, 0, func(s string) { tokens.WriteString(s) })
	if !errors.Is(err, tall) || crides != 3 || tokens.String() != "mig " {
		t.Fatalf("err=%v crides=%d tokens=%q", err, crides, tokens.String())
	}
}

// Una cancel·lació durant l'espera la talla de seguida (amb l'espera de
// debò, no la dels tests) i no es fa cap petició més.
func TestRespostaBuidaEsperaCancellable(t *testing.T) {
	w, m := EmptyRetryWait, EmptyRetryMaxWait
	t.Cleanup(func() { EmptyRetryWait, EmptyRetryMaxWait = w, m })
	EmptyRetryWait, EmptyRetryMaxWait = time.Minute, time.Hour
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// El hook s'avisa just abans d'esperar.
	ctx = WithRetryHook(ctx, func(attempt, total int, wait time.Duration, err error) { cancel() })
	crides := 0
	do := reintentaBuida(func(ctx context.Context, msgs []Message, budget int, onToken func(string)) (string, []ToolCall, error) {
		crides++
		return "", nil, &EmptyReplyError{Finish: "stop"}
	})
	inici := time.Now()
	_, _, err := do(ctx, []Message{{Role: "user", Content: "x"}}, 0, nil)
	var buida *EmptyReplyError
	if !errors.As(err, &buida) || crides != 1 {
		t.Fatalf("err=%v crides=%d", err, crides)
	}
	if d := time.Since(inici); d > 5*time.Second {
		t.Fatalf("l'espera no s'ha tallat: %v", d)
	}
}
