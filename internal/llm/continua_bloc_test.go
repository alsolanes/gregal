package llm

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

// El cas de la captura: una comparació d'auriculars tallada per max_tokens a
// mig JSON («…una») i GLM obre la continuació amb una tanca nova («```\nmica
// més…»). Enganxat tal qual, aquell ``` tancava el bloc a mitja paraula i la
// resta del JSON sortia com a text. La continuació s'ha d'enganxar sense la
// tanca, a la pantalla i al text que es desa.
func TestContinuacioDinsDUnBlocNoObreUnBlocNou(t *testing.T) {
	tros1 := "Aquí tens la comparació:\n\n```gregal-compare\n{\"title\":\"Auriculars\",\"items\":[{\"name\":\"A\",\"facts\":{\"Pes\":\"Una "
	tros2 := []string{"``", "`\nmica més de pes per disseny segellat\"}},{\"name\":\"B\",\"facts\":{\"Pes\":\"Lleuger\"}}]}\n```\n\nEl B pesa menys."}
	srv := nouServidorTall(t, func(w http.ResponseWriter, n int) {
		if n == 1 {
			sse(w, deltaText(tros1), fi("length"))
			return
		}
		sse(w, deltaText(tros2[0]), deltaText(tros2[1]), fi("stop"))
	})
	var pantalla strings.Builder
	out, _, err := New().ChatStreamWithTools(context.Background(), srv.URL, "", "m", []Message{{Role: "user", Content: "compara"}}, 0, 256, specsProva, func(s string) { pantalla.WriteString(s) }, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := tros1 + "mica més de pes per disseny segellat\"}},{\"name\":\"B\",\"facts\":{\"Pes\":\"Lleuger\"}}]}\n```\n\nEl B pesa menys."
	if out != want {
		t.Fatalf("out=%q\nwant=%q", out, want)
	}
	if pantalla.String() != out {
		t.Fatalf("pantalla=%q\nout=%q", pantalla.String(), out)
	}
	if !strings.Contains(srv.req(1).Messages[2].Content, "do not open a new one") {
		t.Fatalf("la consigna no avisa dels blocs: %q", srv.req(1).Messages[2].Content)
	}
}

func TestTalladaObertura(t *testing.T) {
	casos := []struct {
		acc, tros, want string
	}{
		// Tall a mitja línia: la tanca de la continuació és una obertura.
		{"```json\n{\"a\":\"un", "```\nmica\"}\n```", "mica\"}\n```"},
		{"```json\n{\"a\":\"un", " ```json\nmica\"}", "mica\"}"},
		// Tall a principi de línia: un ``` sol tanca el bloc i es queda.
		{"```go\nfunc main() {}\n", "```\n\nFet.", "```\n\nFet."},
		// Però amb llengua és una obertura, encara que sigui a principi de línia.
		{"```go\nfunc a() {}\n", "```go\nfunc b() {}\n```", "func b() {}\n```"},
		// El ``` en una línia pròpia després del contingut és el tancament.
		{"```json\n{\"a\":1}", "\n```\nFet.", "\n```\nFet."},
		// Res a veure amb una tanca.
		{"```json\n{\"a\":\"un", "a mica\"}", "a mica\"}"},
	}
	for _, c := range casos {
		if got := juntaTros(c.acc, c.tros); got != c.want {
			t.Errorf("juntaTros(%q, %q) = %q, volia %q", c.acc, c.tros, got, c.want)
		}
		// En directe, trossejat lletra a lletra, ha de donar el mateix.
		var b strings.Builder
		f := &filtreTros{acc: c.acc, out: func(s string) { b.WriteString(s) }}
		for _, r := range c.tros {
			f.token(string(r))
		}
		f.buida()
		if b.String() != c.want {
			t.Errorf("filtre(%q, %q) = %q, volia %q", c.acc, c.tros, b.String(), c.want)
		}
	}
	if blocObert("text\n```go\nx\n```\n") || !blocObert("```gregal-compare\n{\"a\":") {
		t.Fatal("blocObert")
	}
}
