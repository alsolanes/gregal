package llm

import (
	"encoding/json"
	"testing"
)

func TestProfileFamilies(t *testing.T) {
	cases := map[string]string{
		"Qwen3-Coder-30B-A3B-Instruct": "qwen3-coder",
		"qwen2.5-coder:7b":             "qwen2.5-coder",
		"qwen3:8b":                     "qwen3",
		"deepseek-r1:14b":              "deepseek-r1",
		"gpt-oss-20b":                  "gpt-oss",
		"devstral-small-2507":          "devstral",
		"gemma3:27b":                   "gemma",
		"llama3.1:8b":                  "llama",
		"some-unknown-model":           "",
	}
	for m, want := range cases {
		if got := ProfileFor(m).Family; got != want {
			t.Errorf("%s: %q, volia %q", m, got, want)
		}
	}
}

func TestMistralNanoProfileAndCompact(t *testing.T) {
	m := "mistral-5-nano-local"
	if got := ProfileFor(m).Family; got != "mistral-5-nano" {
		t.Fatalf("family = %q", got)
	}
	r := applyProfile("http://127.0.0.1:8087/v1", chatRequest{Model: m})
	if r.Temperature != 1 || r.TopP == nil || *r.TopP != 1 || r.MinP == nil || *r.MinP != 0.005 {
		t.Fatalf("profile = %+v", r)
	}
	r = applyProfile("http://127.0.0.1:8087/v1", chatRequest{Model: m, Temperature: 0.2})
	if r.Temperature != 0.2 {
		t.Fatalf("role temperature must win: %+v", r)
	}
	if !CompactFor("http://127.0.0.1:8087/v1", m, 122880) {
		t.Fatal("local Mistral Nano must use the compact harness by default")
	}
	if CompactFor("http://127.0.0.1:8087/v1", "mistral-5-nano-local-prime", 122880) != true {
		t.Fatal("prime variant must use the compact harness by default")
	}
	if CompactFor("https://api.mistral.ai/v1", m, 122880) {
		t.Fatal("remote Mistral Nano must not be compact by default")
	}
	if ProfileFor("devstral-small-2507").Temperature != 0.15 {
		t.Fatal("generic Mistral profile changed")
	}
}

func TestApplyProfileOnlyLocal(t *testing.T) {
	r := applyProfile("http://127.0.0.1:8080/v1", chatRequest{Model: "qwen3:8b"})
	if r.Temperature != 0.6 || r.TopK != 20 || r.TopP == nil || r.PresencePenalty == nil {
		t.Fatalf("local qwen3: %+v", r)
	}
	r = applyProfile("https://opencode.ai/zen/go/v1", chatRequest{Model: "qwen3:8b"})
	if r.Temperature != 0 || r.TopK != 0 {
		t.Fatalf("remot no s'ha de tocar: %+v", r)
	}
	r = applyProfile("http://localhost:1234/v1", chatRequest{Model: "devstral", Temperature: 0.4})
	if r.Temperature != 0.4 {
		t.Fatal("la temperatura del rol mana")
	}
}

// Qwen3.8 a un llama-server propi amb adreça pública: el perfil s'hi aplica,
// amb el mostreig de la model card segons si raona, i la temperatura mana.
func TestQwen38ProfileSelfHosted(t *testing.T) {
	base := "https://llm.exemple.cat/v1"
	RegisterProviderType(base, "llamacpp")
	defer RegisterProviderType(base, "")
	r := applyProfile(normBase(base), chatRequest{Model: "halogen-qwen3.8-flash-next", Temperature: 0.4})
	if r.Temperature != 1.0 || r.TopP == nil || *r.TopP != 0.95 || r.TopK != 20 || r.PresencePenalty != nil {
		t.Fatalf("raonant: %+v", r)
	}
	off := false
	r = applyProfile(normBase(base), chatRequest{Model: "halogen-qwen3.8-flash-next", Temperature: 0.4, EnableThinking: &off})
	if r.Temperature != 0.7 || *r.TopP != 0.8 || r.PresencePenalty == nil || *r.PresencePenalty != 1.5 {
		t.Fatalf("sense raonar: %+v", r)
	}
	// Un proveïdor remot normal continua sense tocar.
	r = applyProfile("https://opencode.ai/zen/go/v1", chatRequest{Model: "qwen3.8-flash"})
	if r.Temperature != 0 || r.TopK != 0 {
		t.Fatalf("remot: %+v", r)
	}
}

func TestThinkingOff(t *testing.T) {
	f := false
	for _, r := range []chatRequest{{EnableThinking: &f}, {ChatTemplateKwargs: map[string]any{"enable_thinking": false}}, {ReasoningEffort: "none"}} {
		if !thinkingOff(r) {
			t.Errorf("hauria de ser off: %+v", r)
		}
	}
	if thinkingOff(chatRequest{ReasoningEffort: "low"}) {
		t.Error("low no és off")
	}
}

// DeepSeek declara els encerts de cache com a prompt_cache_hit_tokens.
func TestUsageDeepSeekCacheHits(t *testing.T) {
	var u Usage
	if err := json.Unmarshal([]byte(`{"prompt_tokens":1000,"prompt_cache_hit_tokens":800,"prompt_cache_miss_tokens":200}`), &u); err != nil {
		t.Fatal(err)
	}
	if u.PromptTokensDetails.CachedTokens != 800 {
		t.Fatalf("cached = %d", u.PromptTokensDetails.CachedTokens)
	}
	if err := json.Unmarshal([]byte(`{"prompt_tokens":10,"prompt_tokens_details":{"cached_tokens":4},"prompt_cache_hit_tokens":9}`), &u); err != nil || u.PromptTokensDetails.CachedTokens != 4 {
		t.Fatalf("el camp estàndard mana: %+v %v", u, err)
	}
}

// L'error de reasoning_content parla del «thinking mode»: no és el camp thinking rebutjat.
func TestThinkingFieldNotBlamedForRoundTrip(t *testing.T) {
	req := chatRequest{Thinking: &thinkingSwitch{Type: "disabled"}}
	if got := campsRebutjats(`The reasoning_content in the thinking mode must be passed back to the API`, req); len(got) != 0 {
		t.Fatalf("%v", got)
	}
	if got := campsRebutjats(`unknown field "thinking"`, req); len(got) != 1 || got[0] != campThinking {
		t.Fatalf("%v", got)
	}
}

func TestQwen4Sampling(t *testing.T) {
	base := "http://127.0.0.1:8731/v1"
	req := chatRequest{Model: "halogen-qwen4-35b-a3b"}
	a := applyProfile(base, req)
	if a.Temperature != 1 || *a.TopP != .95 || a.TopK != 20 || *a.MinP != 0 || *a.RepetitionPenalty != 1 {
		t.Fatal(a)
	}
	off := false
	req.EnableThinking = &off
	a = applyProfile(base, req)
	if a.Temperature != .7 || *a.TopP != .8 || *a.PresencePenalty != 1.5 {
		t.Fatal(a)
	}
	req.Temperature = .3
	if applyProfile(base, req).Temperature != .3 {
		t.Fatal("override ignored")
	}
}
