package web

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gregal/internal/llm"
)

// Dos torns alhora: la web que ha fet l'altre vent també és nova, però
// aquesta resposta només porta la targeta de la que ha escrit aquest torn.
func TestWindWebCardsOnlyForTheWebsThisTurnWrote(t *testing.T) {
	proj, repo := projectesTest(t)
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	s.mu.Lock()
	s.cwd = repo
	s.mu.Unlock()
	start := time.Now()
	for _, d := range []string{"escacs", "cafe-port", "rius"} {
		p := filepath.Join(proj, d, "index.html")
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		_ = os.WriteFile(p, []byte("<p>"+d), 0o644)
	}
	call := func(name, args string) llm.ToolCall {
		var c llm.ToolCall
		c.Function.Name, c.Function.Arguments = name, args
		return c
	}
	hist := []llm.Message{{Role: "assistant", ToolCalls: []llm.ToolCall{
		call("read", `{"path":"`+filepath.ToSlash(filepath.Join(proj, "rius", "index.html"))+`"}`),
		call("write", `{"path":"`+filepath.ToSlash(filepath.Join(proj, "escacs", "index.html"))+`","content":"<p>escacs"}`),
	}}}
	got := s.windWebCards(start, "Fet.", hist)
	if strings.Count(got, "```gregal-web") != 1 || !strings.Contains(got, "projectes/escacs/index.html") {
		t.Fatalf("només la targeta d'escacs:\n%s", got)
	}
	// Una ruta relativa (escrita des de la carpeta de projectes) o feta amb bash també compta.
	rel := []llm.Message{{Role: "assistant", ToolCalls: []llm.ToolCall{
		call("edit", `{"path":"cafe-port/index.html","old":"a","new":"b"}`),
		call("bash", `{"command":"cat > rius/index.html <<'X'\n<p>rius\nX"}`),
	}}}
	got = s.windWebCards(start, "Fet.", rel)
	if strings.Count(got, "```gregal-web") != 2 || strings.Contains(got, "escacs") {
		t.Fatalf("cafè i rius, no escacs:\n%s", got)
	}
	// Un torn que no ha escrit res no porta cap targeta.
	if none := s.windWebCards(start, "Fet.", nil); none != "" {
		t.Fatalf("cap targeta sense escriptures:\n%s", none)
	}
}

// Una app engegada amb l'eina app i una web amb nom publicada surten com a
// targetes; la prèvia privada, una app que no arrenca i un torn que ja porta
// la seva targeta, no.
func TestWindWebCardsForAppsAndNamedWebs(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	id := strings.Repeat("ab", 20)
	call := func(cid, name, args string) llm.ToolCall {
		var c llm.ToolCall
		c.ID, c.Function.Name, c.Function.Arguments = cid, name, args
		return c
	}
	hist := []llm.Message{
		{Role: "assistant", ToolCalls: []llm.ToolCall{
			call("c1", "app", `{"action":"start","name":"escacs"}`),
			call("c2", "publish", `{"name":"aliments","title":"Aliments de temporada"}`),
			call("c3", "publish", `{"name":"esborrany","preview":true}`),
		}},
		{Role: "tool", ToolCallID: "c1", Content: `App "escacs" is running.` + "\nLink (works on the phone too): http://10.0.0.2:8097/apps/" + id + "/\nFolder: x"},
		{Role: "tool", ToolCallID: "c2", Content: "Publicat a /w/aliments/ · versió 1\nLink: https://aliments.example.org/"},
		{Role: "tool", ToolCallID: "c3", Content: "Publicat\nPrivate preview (owner only): x"},
	}
	got := s.windWebCards(time.Now(), "Fet.", hist)
	if strings.Count(got, "```gregal-web") != 2 || !strings.Contains(got, `"url":"/apps/`+id+`/"`) || !strings.Contains(got, `"url":"/w/aliments/"`) || !strings.Contains(got, "Aliments de temporada") {
		t.Fatalf("l'app i la web amb nom:\n%s", got)
	}
	if strings.Contains(got, "esborrany") {
		t.Fatalf("la prèvia privada no:\n%s", got)
	}
	down := []llm.Message{
		{Role: "assistant", ToolCalls: []llm.ToolCall{call("d1", "app", `{"action":"start"}`)}},
		{Role: "tool", ToolCallID: "d1", Content: `App "escacs" did NOT come up (status: crashed). /apps/` + id + "/"},
	}
	if none := s.windWebCards(time.Now(), "Fet.", down); none != "" {
		t.Fatalf("una app que no arrenca no porta targeta:\n%s", none)
	}
	if none := s.windWebCards(time.Now(), "```gregal-web\n{}\n```", hist); none != "" {
		t.Fatalf("la resposta ja porta la seva targeta:\n%s", none)
	}
}
