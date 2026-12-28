package transcript

import (
	"regexp"
	"strings"
	"testing"

	"gregal/internal/agent"
	"gregal/internal/llm"
)

func call(id, name, args string) llm.ToolCall {
	var c llm.ToolCall
	c.ID, c.Type = id, "function"
	c.Function.Name, c.Function.Arguments = name, args
	return c
}

// conversa té tot el que una sessió real porta: system, mapa del projecte
// enganxat a la tasca, avisos interns, eines i resposta final.
func conversa() []llm.Message {
	mapa := agent.MarcaContext + " abc123] C:/Users/aleix/proj\nfitxers:\nsecret_dir/main.go\ninternal/zz_hidden.go\n"
	return []llm.Message{
		{Role: "system", Content: "SYSTEM PROMPT SECRET"},
		{Role: "user", Content: "Fix the <b>bug</b> in main.go\n\n" + mapa},
		{Role: "assistant", Content: "Let me look.", ToolCalls: []llm.ToolCall{call("c1", "read", `{"path":"main.go"}`), call("c2", "todowrite", `{"todos":[]}`)}},
		{Role: "tool", ToolCallID: "c1", Content: "package main\n// key " + fake("sk-proj-", "abcdefghijklmnopqrstuvwxyz0123") + "\n"},
		{Role: "tool", ToolCallID: "c2", Content: "ok"},
		{Role: "user", Content: agent.GuiaEinaText},
		{Role: "assistant", ToolCalls: []llm.ToolCall{call("c3", "bash", `{"command":"go test ./..."}`)}},
		{Role: "tool", ToolCallID: "c3", Content: strings.Repeat("x", 5000)},
		{Role: "assistant", Content: "Fixed it. ```go\nx := 1\n``` done <script>alert(1)</script>"},
		{Role: "user", Content: "thanks\n\n[hook context]\nsome hook said this"},
		{Role: "assistant", Content: "You're welcome."},
	}
}

func TestBuildAgrupaComLaUI(t *testing.T) {
	bl := Build(conversa())
	kinds := []Kind{}
	for _, b := range bl {
		kinds = append(kinds, b.Kind)
	}
	want := []Kind{KindUser, KindWork, KindAnswer, KindUser, KindAnswer}
	if len(kinds) != len(want) {
		t.Fatalf("blocs: %v", kinds)
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Fatalf("blocs: %v", kinds)
		}
	}
	if bl[0].Text != "Fix the <b>bug</b> in main.go" {
		t.Fatalf("usuari: %q", bl[0].Text)
	}
	if n := bl[1].ToolCount(); n != 2 {
		t.Fatalf("el grup ha de tenir read i bash (sense todowrite): %d", n)
	}
	if bl[3].Text != "thanks" {
		t.Fatalf("context de hook: %q", bl[3].Text)
	}
}

func TestExportSenseMapaNiContextIntern(t *testing.T) {
	for name, out := range map[string]string{
		"md":   Markdown(Meta{Title: "t"}, conversa(), Options{}),
		"html": HTML(Meta{Title: "t"}, conversa(), Options{}),
	} {
		for _, bad := range []string{agent.MarcaContext, "secret_dir/main.go", "zz_hidden", "SYSTEM PROMPT SECRET", "NOT executed", "[hook context]", "some hook said", "todowrite"} {
			if strings.Contains(out, bad) {
				t.Errorf("%s conté %q", name, bad)
			}
		}
	}
	// Sessions antigues: el mapa en català també fora.
	old := []llm.Message{{Role: "user", Content: "hola\n\n" + agent.MarcaContextCA + " x]\nfitxer_secret.go"}}
	if out := Markdown(Meta{}, old, Options{}); strings.Contains(out, "fitxer_secret") {
		t.Fatalf("mapa CA: %s", out)
	}
}

func TestHTMLAutocontingutIEscapat(t *testing.T) {
	out := HTML(Meta{Title: "<x> & y"}, conversa(), Options{Redact: true})
	if strings.Contains(out, "<script") {
		t.Fatal("hi ha un <script> sense escapar")
	}
	if !strings.Contains(out, "&lt;script&gt;alert(1)&lt;/script&gt;") || !strings.Contains(out, "<title>&lt;x&gt; &amp; y</title>") {
		t.Fatal("contingut sense escapar")
	}
	if !strings.Contains(out, "Content-Security-Policy") || !strings.Contains(out, "<style>") || !strings.Contains(out, "<details class=\"work\">") {
		t.Fatal("falten CSP, estil inline o grup plegat")
	}
	// Cap recurs extern: ni src=, ni href= cap a fora, ni @import.
	if regexp.MustCompile(`(?i)(src=|<link|@import|url\()`).MatchString(out) {
		t.Fatal("referència a un recurs extern")
	}
	if strings.Contains(out, "sk-proj-") || strings.Contains(out, "C:/Users/aleix") {
		t.Fatal("redact no aplicat")
	}
	// Amb renderitzador injectat, el text passa per ell.
	md := HTML(Meta{}, conversa(), Options{RenderMarkdown: func(s string) string { return "<p>R</p>" }})
	if !strings.Contains(md, "<div class=\"md\"><p>R</p></div>") {
		t.Fatal("RenderMarkdown ignorat")
	}
}

// Els avisos del motor no els ha escrit la persona: cap no surt a la conversa.
func TestCleanUserAmagaElsAvisosDelMotor(t *testing.T) {
	for _, g := range []string{agent.GuiaTodosPendents, agent.GuiaCanviSenseComprovar, agent.GuiaEdicioFallida, agent.DoomGuide} {
		if got := CleanUser(g + " i més text"); got != "" {
			t.Errorf("surt a la conversa: %q", got)
		}
	}
	if got := CleanUser("Arregla la web"); got != "Arregla la web" {
		t.Errorf("la petició = %q", got)
	}
}
