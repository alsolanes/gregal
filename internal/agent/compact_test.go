package agent

import (
	"context"

	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gregal/internal/llm"
)

func TestNeedsCompact(t *testing.T) {
	if !NeedsCompact(25000, 32768) {
		t.Fatal("25K de 32K ha de compactar")
	}
	if NeedsCompact(10000, 32768) {
		t.Fatal("10K de 32K no ha de compactar")
	}
	if !NeedsCompact(25000, 0) {
		t.Fatal("finestra 0 usa el defecte 32K")
	}
	if WindowOf(0) != DefaultWindow || WindowOf(131072) != 131072 {
		t.Fatal("WindowOf")
	}
}

// La reserva de resposta descompta max_tokens de la finestra, però mai més
// d'un quart: un max_tokens desproporcionat no ha de deixar el prompt a zero.
func TestPromptBudget(t *testing.T) {
	if got := PromptBudget(32768, 0); got != 32768 {
		t.Fatalf("sense max_tokens el pressupost és la finestra: %d", got)
	}
	if got := PromptBudget(32768, 8192); got != 32768-8192 {
		t.Fatalf("ha de reservar 8192: %d", got)
	}
	// max_tokens enorme: la reserva es limita a window/4.
	if got := PromptBudget(32768, 999999); got != 32768-8192 {
		t.Fatalf("la reserva es limita a un quart: %d", got)
	}
	// Finestra no declarada → defecte sa.
	if got := PromptBudget(0, 1024); got != DefaultWindow-1024 {
		t.Fatalf("finestra 0 usa el defecte: %d", got)
	}
}

func TestSummarizeAmbServidor(t *testing.T) {
	var gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b strings.Builder
		buf := make([]byte, 4096)
		for {
			n, err := r.Body.Read(buf)
			if n > 0 {
				b.Write(buf[:n])
			}
			if err != nil {
				break
			}
		}
		gotBody = b.String()
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"RESUM FET"}}]}`))
	}))
	defer srv.Close()
	c := llm.New()
	convo := []llm.Message{
		{Role: "user", Content: "fes X"},
		{Role: "assistant", Content: "fet", ToolCalls: []llm.ToolCall{{ID: "1", Function: struct {
			Name      string `json:"name"`
			Arguments string `json:"arguments"`
		}{Name: "write", Arguments: `{"path":"a"}`}}}},
	}
	out, err := Summarize(context.Background(), c, llm.Target{BaseURL: srv.URL, Model: "m"}, nil, convo, "ca")
	if err != nil {
		t.Fatal(err)
	}
	if out != "RESUM FET" {
		t.Fatalf("out=%q", out)
	}
	if !strings.Contains(gotBody, "fes X") || !strings.Contains(gotBody, "write") {
		t.Fatalf("el prompt ha de dur conversa + eines: %.120s", gotBody)
	}
	// El resum s'escriu en la llengua de la sessió (aquí, ca).
	if !strings.Contains(gotBody, "Respon sempre a l'usuari en català") {
		t.Fatalf("el resum ha de demanar la llengua de la sessió: %.400s", gotBody)
	}
}
