package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// El cas real, tal com va sortir al TUI (barres doblades): el model, sense
// esquema de tools a la petició, va escriure la crida com a text i l'usuari
// la va veure impresa.
const dsmlReal = "Va, deixa'm fer una ullada al projecte.\n\n" +
	"<｜｜DSML｜｜ calls> <｜｜DSML｜｜ invoke name=\"glob\"> <｜｜DSML｜｜ parameter name=\"pattern\" " +
	"string=\"true\">**/*</｜｜DSML｜｜ parameter> </｜｜DSML｜｜ invoke> </｜｜DSML｜｜ calls>"

func TestParseDSMLCasReal(t *testing.T) {
	clean, calls := parseDSML(dsmlReal)
	if clean != "Va, deixa'm fer una ullada al projecte." {
		t.Fatalf("text visible=%q", clean)
	}
	if len(calls) != 1 || calls[0].Function.Name != "glob" || calls[0].Type != "function" || calls[0].ID == "" {
		t.Fatalf("calls=%+v", calls)
	}
	if calls[0].Function.Arguments != `{"pattern":"**/*"}` {
		t.Fatalf("arguments=%s", calls[0].Function.Arguments)
	}
}

// La via streaming no porta eines: el markup no s'imprimeix mai; es treu del
// text i l'error diu quina eina volia cridar.
func TestChatStreamDSMLNoSImprimeix(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		// El markup arriba a trossos, com passa de debò.
		for _, chunk := range []string{"Va, deixa'm fer una ullada al projecte.\n\n", "<｜｜DSML｜｜ calls> <｜｜DSML｜｜ invoke name=\"glob\">",
			" <｜｜DSML｜｜ parameter name=\"pattern\" string=\"true\">**/*</｜｜DSML｜｜ parameter>", " </｜｜DSML｜｜ invoke> </｜｜DSML｜｜ calls>"} {
			b, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"delta": map[string]string{"content": chunk}}}})
			fmt.Fprintf(w, "data: %s\n\n", b)
		}
		fmt.Fprint(w, `data: {"choices":[{"delta":{},"finish_reason":"stop"}]}`+"\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()

	out, err := New().ChatStream(context.Background(), srv.URL, "", "m",
		[]Message{{Role: "user", Content: "revisa"}}, 0.7, 4096, nil, nil)
	if strings.Contains(out, "DSML") {
		t.Fatalf("el markup no pot arribar a l'usuari: %q", out)
	}
	if out != "Va, deixa'm fer una ullada al projecte." {
		t.Fatalf("text visible=%q", out)
	}
	if err == nil || !strings.Contains(err.Error(), "glob") || !strings.Contains(err.Error(), "no porta eines") {
		t.Fatalf("l'error ha de dir quina eina i per què: %v", err)
	}
}

// Amb eines, un proxy que filtra DSML dins de content en comptes de
// tool_calls no ha de trencar el loop: es recupera com a crida normal.
func TestChatWithToolsRecuperaDSML(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		b, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{
			"message":       map[string]any{"role": "assistant", "content": dsmlReal},
			"finish_reason": "stop"}}})
		w.Write(b)
	}))
	defer srv.Close()

	content, calls, err := New().ChatWithTools(context.Background(), srv.URL, "", "m",
		[]Message{{Role: "user", Content: "revisa"}}, 0.4, 4096, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(content, "DSML") || len(calls) != 1 || calls[0].Function.Name != "glob" {
		t.Fatalf("content=%q calls=%+v", content, calls)
	}
}
