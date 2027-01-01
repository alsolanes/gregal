package web

import (
	"strings"
	"testing"

	"gregal/internal/companion"
	"gregal/internal/config"
	"gregal/internal/llm"
)

func TestWindCompactBlocksOmitDocsUnlessNeeded(t *testing.T) {
	s := goalTestServer(t)
	w := companion.Wind{ID: "prova", Name: "Prova", Role: "Cuina"}
	full := joinPromptBlocks(windChatSystemBlocks(s, w, "Hola", nil))
	compact := joinPromptBlocks(windChatSystemBlocks(s, w, "Hola", nil, true))
	if !strings.Contains(full, "DOCUMENTS:") {
		t.Fatal("full prompt must carry the documents block")
	}
	if strings.Contains(compact, "DOCUMENTS:") || len(compact) >= len(full) {
		t.Fatalf("compact prompt should omit docs for a chat: %d vs %d", len(compact), len(full))
	}
	withDoc := joinPromptBlocks(windChatSystemBlocks(s, w, "Fes-me un PDF amb la carta", nil, true))
	if !strings.Contains(withDoc, "DOCUMENTS:") {
		t.Fatal("compact prompt must keep docs when the message asks for a document")
	}
	prev := []llm.Message{{Role: "user", Content: "Crea un .pptx de vendes"}}
	fromHist := joinPromptBlocks(windChatSystemBlocks(s, w, "Ara posa-hi una gràfica", prev, true))
	if !strings.Contains(fromHist, "DOCUMENTS:") {
		t.Fatal("compact prompt must keep docs when earlier turns mention a document")
	}
}

func TestWindCompactDeferralsKeepCore(t *testing.T) {
	active, deferred := deferWindSpecs(windSpecs(), true)
	has := map[string]bool{}
	for _, sp := range active {
		has[sp.Name] = true
	}
	for _, want := range []string{"read", "write", "edit", "patch", "bash", "web_search", "web_fetch", "question", loadToolName} {
		if !has[want] {
			t.Errorf("compact wind core is missing %q", want)
		}
	}
	for _, deferredName := range []string{"remind", "memory", "web_images", "send_file"} {
		if has[deferredName] {
			t.Errorf("%q should be deferred in the compact wind menu", deferredName)
		}
		if _, ok := deferred[deferredName]; !ok {
			t.Errorf("%q must remain available through load_tool", deferredName)
		}
	}
}

func TestWindCompactHistoryRoom(t *testing.T) {
	cfg := &config.Config{Providers: map[string]config.Provider{"crucible": {BaseURL: "http://127.0.0.1:8087/v1"}}}
	role := config.Role{Provider: "crucible", Model: "mistral-5-nano-local", ContextWindow: 122880}
	if got := windHistoryRoom(cfg, role); got != 16000 {
		t.Fatalf("compact Vents history room: %d, want 16000", got)
	}
	role.Prompt = "full"
	if got := windHistoryRoom(cfg, role); got <= 16000 {
		t.Fatalf("prompt full must keep the larger window: %d", got)
	}
}

func TestWindThinkForMistralNanoNoThink(t *testing.T) {
	local := config.Provider{BaseURL: "http://127.0.0.1:8087/v1"}
	role := config.Role{Model: "mistral-5-nano-local"}
	if got := windThinkFor(role, local); got != "no" {
		t.Fatalf("Mistral Nano local without think: %q, want no", got)
	}
	role.Think = "auto"
	if got := windThinkFor(role, local); got != "no" {
		t.Fatalf("Mistral Nano local in auto: %q, want no", got)
	}
	role.Think = "high"
	if got := windThinkFor(role, local); got != "high" {
		t.Fatalf("explicit role think must win: %q", got)
	}
	role = config.Role{Model: "mistral-5-nano-local"}
	if got := windThinkFor(role, config.Provider{BaseURL: "https://api.mistral.ai/v1"}); got != "" {
		t.Fatalf("remote Mistral must keep model default: %q", got)
	}
	role = config.Role{Model: "qwen4"}
	if got := windThinkFor(role, local); got != "" {
		t.Fatalf("other local models must not get Mistral's no-think default: %q", got)
	}
}
