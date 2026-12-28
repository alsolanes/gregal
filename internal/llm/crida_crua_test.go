package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Una crida de Mistral tallada pel límit arriba crua com a text: no s'ha
// d'ensenyar, i s'ha de tornar a demanar sencera, no «continuar».
func TestCridaCruaTalladaEsTornaADemanar(t *testing.T) {
	var peticions []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		raw, _ := io.ReadAll(r.Body)
		peticions = append(peticions, string(raw))
		w.Header().Set("Content-Type", "text/event-stream")
		if len(peticions) == 1 {
			cru, _ := json.Marshal(`[TOOL_CALLS]write[ARGS]{"path": "a.html", "content": "<!doctype`)
			_, _ = fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Ara l'escric.\"}}]}\n\n")
			_, _ = fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%s},\"finish_reason\":\"length\"}]}\n\ndata: [DONE]\n\n", cru)
			return
		}
		_, _ = fmt.Fprint(w, `data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"c1","function":{"name":"write","arguments":"{\"path\":\"a.html\",\"content\":\"x\"}"}}]},"finish_reason":"tool_calls"}]}`+"\n\ndata: [DONE]\n\n")
	}))
	defer srv.Close()

	var vist strings.Builder
	specs := []ToolSpec{{Name: "write", Parameters: map[string]any{"type": "object"}}}
	text, calls, err := New().ChatStreamWithTools(context.Background(), srv.URL, "", "m",
		[]Message{{Role: "user", Content: "fes-ho"}}, 0, 8192, specs, func(s string) { vist.WriteString(s) }, nil)
	if err != nil || len(calls) != 1 || calls[0].ID != "c1" {
		t.Fatalf("calls=%+v err=%v", calls, err)
	}
	if text != "Ara l'escric." || vist.String() != text {
		t.Fatalf("text=%q vist=%q", text, vist.String())
	}
	if len(peticions) != 2 || !strings.Contains(peticions[1], "NOT executed") || strings.Contains(peticions[1], marcaCrida) {
		t.Fatalf("la crida s'ha de tornar a demanar: %v", peticions)
	}
}
