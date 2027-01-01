package web

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"time"

	"gregal/internal/agent"
	"gregal/internal/companion"
	"gregal/internal/llm"
)

func TestWindChatMenuPreservesDefinitions(t *testing.T) {
	all := agent.SpecsAll()
	active, def := chatToolSpecs(all)
	l := newWindToolLoader(def)
	l.project = "project guard"
	if len(def) == 0 || len(active) > 8 {
		t.Fatalf("base %d deferred %d", len(active), len(def))
	}
	// Preload the full menu through the same protocol used by the model.
	for name := range def {
		if !strings.Contains(active[len(active)-1].Description, name) {
			t.Fatalf("missing %s", name)
		}
		l.Load(`{"names":["` + name + `"]}`)
	}
	got := map[string]llm.ToolSpec{}
	for _, spec := range l.With(active) {
		got[spec.Name] = spec
	}
	for _, sp := range all {
		if !reflect.DeepEqual(got[sp.Name], sp) {
			t.Errorf("changed %q", sp.Name)
		}
	}
	// A restricted menu must not grow capabilities by loading a name.
	_, limited := chatToolSpecs([]llm.ToolSpec{specNamed("read", 1), specNamed("glob", 1)})
	locked := newWindToolLoader(limited)
	locked.With([]llm.ToolSpec{specNamed("read", 1)})
	if !strings.Contains(locked.Load(`{"names":["write"]}`), "unknown") {
		t.Fatal("write leaked through gate")
	}
	for _, direct := range []bool{false, true} {
		loader := newWindToolLoader(def)
		loader.project = "project guard"
		var text string
		if direct {
			var blocked bool
			text, blocked = loader.Needs("edit")
			if !blocked {
				t.Fatal("first direct edit must not run")
			}
		} else {
			text = loader.Load(`{"names":["edit","write"]}`)
		}
		if strings.Count(text, "project guard") != 1 {
			t.Fatal(text)
		}
	}
}

func TestWindChatMenuContext(t *testing.T) {
	s := goalTestServer(t)
	w := companion.Wind{ID: "vent", Name: "Vent", Persona: "Use my own voice."}
	build := func(q string, h []llm.Message) string {
		blocks, menu := windChatBlocks(windSystemBlocks(s, w, q, h, true, true), q, h)
		if !strings.Contains(menu.project, windProjectScope) {
			t.Fatal("lost project guidance")
		}
		return joinPromptBlocks(blocks) + menu.reference
	}
	base := build("Hola", nil)
	if strings.Contains(base, "DOCUMENTS:") || strings.Contains(base, "BUILDING websites") || strings.Contains(base, "gregal-recipe") {
		t.Fatal("specialist instructions leaked into ordinary chat")
	}
	for _, rule := range []string{w.Persona, windLanguageRule, windNewsRule, agent.ExternalContentRules, "load_tool", "remind"} {
		if !strings.Contains(base, rule) {
			t.Errorf("missing %q", rule)
		}
	}
	for _, tc := range []struct{ q, prior, marker string }{
		{"Fes un PDF", "", "DOCUMENTS:"}, {"Canvia el títol", "Crea un .pptx", "DOCUMENTS:"},
		{"Una recepta de sopa", "", "gregal-recipe"}, {"Ara per a tres", "Una recepta de pasta", "gregal-recipe"},
		{"Com funcionen les eines sota demanda de Gregal?", "", "gregal-context:"},
	} {
		got := build(tc.q, []llm.Message{{Role: "user", Content: tc.prior}})
		if !strings.Contains(got, tc.marker) {
			t.Errorf("missing %s for %s", tc.marker, tc.q)
		}
	}
	if strings.Contains(build("Busca als fitxers de text", nil), "gregal-recipe") {
		t.Fatal("file lookup loaded cards")
	}
	if windNeedsDocs("Us informem de la data", nil) {
		t.Error("false report match")
	}
	// Prompt templates and the tool menu should be stable on unrelated turns.
	if got := build("Bon dia", nil); got != base {
		t.Error("greetings should share their prefix")
	}
}

func TestWindAdaptiveEffort(t *testing.T) {
	const short = "Resumeix en una línia el cost desglossat."
	_, fresh := windChatBlocks(nil, short, nil)
	_, follow := windChatBlocks(nil, short, []llm.Message{{Role: "user", Content: "7 entrades a 12 €"}})
	if !fresh.simple || follow.simple {
		t.Fatal("automatic effort should not drop on a follow-up")
	}
	for _, q := range []string{"Bon dia!", "Calcula 7 × 12. Respon només amb el nombre, sense eines.", "Passa a majúscules: Gregal"} {
		if !simpleChat(q) {
			t.Error(q)
		}
	}
	for _, q := range []string{"Calcula 2+3*4", "Reescriu aquest missatge", "Retorna només un JSON amb una anàlisi de costos", "Compara dos plans"} {
		if simpleChat(q) {
			t.Error(q)
		}
	}
	ctx := context.WithValue(context.Background(), windChatMenuKey{}, windChatMenu{simple: true})
	if llm.AutoThinking(directChatThink(ctx, "hy4-flash", true)) {
		t.Error("mechanical step")
	}
	explicit := llm.WithThink(ctx, "high")
	if directChatThink(explicit, "hy4-flash", true) != explicit || directChatThink(ctx, "other", true) != ctx || directChatThink(ctx, "hy4-flash", false) != ctx {
		t.Error("explicit choice, other model or tool follow-up overridden")
	}
}

func TestChatPrefixAcrossLanguagesAndReferences(t *testing.T) {
	s := goalTestServer(t)
	w := companion.Wind{ID: "vent", Name: "Vent"}
	start := time.Unix(1800000000, 0)
	var saved, prev []llm.Message
	for i, tc := range []struct{ q, lang, ref string }{
		{"OK", "Catalan", ""},
		{"Compara els preus en dues frases sense taula", "Catalan", ""},
		{"Respon només amb el nombre", "Catalan", ""},
		{"Reply in English. What is the Gregal chat prompt?", "English", "gregal-context:"},
		{"A recipe for two", "English", "gregal-recipe"},
	} {
		blocks, menu := windChatBlocks(windSystemBlocks(s, w, tc.q, saved, true, true), tc.q, saved)
		sys, notes := splitWindContext(blocks)
		at := start.Add(time.Duration(i) * time.Minute)
		ctx := context.WithValue(t.Context(), windChatMenuKey{}, menu)
		ctx = context.WithValue(ctx, replyLanguageKey{}, tc.lang)
		prompt := windTurnMessagesCtx(joinPromptBlocks(sys), notes, saved, tc.q, at, 0)
		last := &prompt[len(prompt)-1]
		setTurnLanguage(ctx, last, tc.q)
		sent := applyReplyLanguage(ctx, chatReference(prompt, menu.reference, menu.recall))
		if !messagesPrefix(prev, sent) || sent[0].Content != prompt[0].Content {
			t.Fatalf("prefix changed at turn %d", i)
		}
		tail := sent[len(sent)-1].Content
		if !strings.HasSuffix(tail, "reply in "+tc.lang+"]") {
			t.Fatal(tail)
		}
		if tc.ref == "" && menu.reference != "" || tc.ref != "" && (strings.Count(tail, tc.ref) != 1 || strings.Contains(last.Content, tc.ref)) {
			t.Fatalf("turn %d: unexpected reference", i)
		}
		// Reference material is intentionally transient. Only the canonical
		// question and answer belong to the next turn.
		prev = prompt
		saved = append(saved, llm.Message{Role: "user", Content: tc.q, Ts: at.Unix(), ReplyLanguage: tc.lang}, llm.Message{Role: "assistant", Content: "42"})
	}
}

func TestChatStableToolOrderAndWork(t *testing.T) {
	all := []llm.ToolSpec{specNamed("web_search", 1), specNamed("read", 1), specNamed("grep", 1)}
	a, _ := chatToolSpecs(all)
	b, _ := chatToolSpecs([]llm.ToolSpec{all[2], all[1], all[0]})
	if !reflect.DeepEqual(a, b) || all[0].Name != "web_search" {
		t.Fatal("unstable tool order or mutated registry")
	}
	note := windWorkNote(&llm.MessageWork{Steps: []llm.WorkStep{{Tool: loadToolName, Args: "schema only"}, {Tool: "grep", Args: "pattern"}, {Tool: loadToolName, Failed: true}}})
	if strings.Contains(note, "schema only") || !strings.Contains(note, "failed") || !strings.Contains(note, "grep pattern") {
		t.Fatal(note)
	}
}
