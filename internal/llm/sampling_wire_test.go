package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// El mostreig del perfil ha d'arribar al servidor. applyProfile omplia
// chatRequest, però marshalChatRequest només copiava la temperatura: un
// Qwen3.8 local anava amb el top_k, el min_p i el presence_penalty del
// servidor, no amb els de la model card.
func TestMostreigDelPerfilArribaAlCable(t *testing.T) {
	var cos map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		cos = nil
		_ = json.Unmarshal(b, &cos)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}]}`))
	}))
	defer srv.Close()

	c := New()
	msgs := []Message{{Role: "user", Content: "hola"}}
	if _, err := c.Chat(context.Background(), srv.URL, "", "qwen3.8-flash", msgs, 0, 16); err != nil {
		t.Fatal(err)
	}
	if cos["temperature"] != 1.0 || cos["top_p"] != 0.95 || cos["top_k"] != 20.0 || cos["min_p"] != 0.0 {
		t.Fatalf("raonant, el mostreig de la model card ha de sortir: %v", cos)
	}
	if _, hi := cos["presence_penalty"]; hi {
		t.Fatalf("raonant no hi ha presence_penalty: %v", cos)
	}

	if _, err := c.Chat(WithThink(context.Background(), "no"), srv.URL, "", "qwen3.8-flash", msgs, 0, 16); err != nil {
		t.Fatal(err)
	}
	if cos["temperature"] != 0.7 || cos["top_p"] != 0.8 || cos["presence_penalty"] != 1.5 {
		t.Fatalf("sense raonar, el mostreig de no pensar ha de sortir: %v", cos)
	}

	// Un model sense perfil no rep cap camp de mostreig.
	if _, err := c.Chat(context.Background(), srv.URL, "", "model-desconegut", msgs, 0, 16); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"top_p", "top_k", "min_p", "presence_penalty", "repetition_penalty", "repeat_penalty"} {
		if _, hi := cos[k]; hi {
			t.Fatalf("%s no s'ha d'enviar sense perfil: %v", k, cos)
		}
	}
}
