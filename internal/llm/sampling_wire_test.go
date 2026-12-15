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
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}]}`))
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

// `local:` del config mana sobre l'adreça: un llama-server propi amb domini
// rep el perfil, i una adreça de LAN marcada com a remota no.
func TestRegisterLocalMana(t *testing.T) {
	pub, lan := "https://llm.exemple.test/v1", "http://192.168.7.7:8080/v1"
	si, no := true, false
	RegisterLocal(pub, &si)
	RegisterLocal(lan, &no)
	defer RegisterLocal(pub, nil)
	defer RegisterLocal(lan, nil)
	if !IsLocalBase(pub+"/") || IsLocalBase(lan) {
		t.Fatal("la tria del config ha de manar sobre l'adreça")
	}
	if r := applyProfile(normBase(pub), chatRequest{Model: "qwen3.8-flash"}); r.TopK != 20 {
		t.Fatalf("local: true ha d'aplicar el perfil: %+v", r)
	}
	if r := applyProfile(normBase(lan), chatRequest{Model: "qwen3.8-flash"}); r.TopK != 0 {
		t.Fatalf("local: false no l'ha d'aplicar: %+v", r)
	}
	RegisterLocal(lan, nil)
	if !IsLocalBase(lan) {
		t.Fatal("sense tria, l'adreça de LAN torna a ser local")
	}
}

func TestLocalExtractionSamplingIsScoped(t *testing.T) {
	off := false
	q := chatRequest{Model: "halogen-qwen3.8-flash-next", EnableThinking: &off, Messages: []Message{{Role: "user", Content: "one word", ExactOutput: true}}}
	const local = "http://127.0.0.1:8000/v1"
	got := applyProfile(local, q)
	if got.Temperature != .1 || got.TopK != 1 || got.PresencePenalty == nil || *got.PresencePenalty != 0 {
		t.Fatalf("profile=%+v", got)
	}
	if remote := applyProfile("https://example.org", q); remote.TopK != 0 {
		t.Fatal("local decoding applied outside local server")
	}
	q.Tools = []any{"read"}
	if tools := applyProfile(local, q); tools.TopK != 20 || tools.Temperature != .7 {
		t.Fatal("changed normal tool selection")
	}
	q.Tools = nil
	q.EnableThinking = nil
	if thinking := applyProfile(local, q); thinking.Temperature != 1 || thinking.TopK != 20 {
		t.Fatal("changed reasoning")
	}
}
