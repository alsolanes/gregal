package cli

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gregal/internal/config"
	"gregal/internal/llm"
)

func liniesText(ls []liniaDoctor) string {
	var b strings.Builder
	for _, l := range ls {
		b.WriteString(l.estat + " " + l.detall + "\n")
	}
	return b.String()
}

func TestDoctorLocalLlamaCpp(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/props" {
			fmt.Fprint(w, `{"default_generation_settings":{"n_ctx":8192,"params":{"context_shift":true}},"total_slots":1,"chat_template":"{{ messages }}"}`)
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()
	out := liniesText(checksLocal(context.Background(), "en", localTarget{nom: "local", base: srv.URL + "/v1"}))
	for _, want := range []string{
		"ok local: llama.cpp, n_ctx 8",
		"warn local: set `type: llamacpp`",
		"--no-context-shift",
		"Generic format",
		"below 16",
		"--cache-reuse 256", "-ctk q8_0", "--spec-type ngram-mod",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("falta %q a:\n%s", want, out)
		}
	}
}

func TestLocalTargetsNomésLocalsITipats(t *testing.T) {
	cfg := &config.Config{
		Providers: map[string]config.Provider{
			"ollama": {Type: "ollama", BaseURL: "http://gpu-box:11434/v1"},
			"local":  {BaseURL: "http://127.0.0.1:8080/v1"},
			"cloud":  {BaseURL: "https://api.openai.com/v1"},
			"ant":    {Type: "anthropic", BaseURL: "http://localhost:9999/v1"},
		},
		Roles: map[string]config.Role{
			"chat":  {Provider: "ollama", Model: "qwen3", FallbackProvider: "cloud", FallbackModel: "gpt"},
			"code":  {Provider: "local", Model: "q"},
			"other": {Provider: "ant", Model: "claude"},
		},
	}
	ts := localTargets(cfg)
	noms := map[string]bool{}
	for _, t := range ts {
		noms[t.nom] = true
	}
	if len(ts) != 2 || !noms["ollama"] || !noms["local"] {
		t.Fatalf("targets=%+v", ts)
	}
}

// El perfil local diu quin mostreig s'envia i avisa dels valors que al banc
// local van anar pitjor (think: no, think: auto, prompt: compact amb un
// model gran). `local:` del config mana sobre l'adreça.
func TestPerfilLocalDoctor(t *testing.T) {
	si, no := true, false
	cfg := &config.Config{
		Providers: map[string]config.Provider{
			"casa":  {BaseURL: "http://192.168.50.2:8080/v1"},
			"propi": {BaseURL: "https://llm.exemple.test/v1", Local: &si},
			"proxy": {BaseURL: "http://10.9.9.9:8080/v1", Local: &no},
			"cloud": {BaseURL: "https://api.openai.com/v1"},
		},
		Roles: map[string]config.Role{
			"code":     {Provider: "casa", Model: "qwen3.8-flash-next", Think: "auto", Prompt: "compact"},
			"chat":     {Provider: "propi", Model: "model-sense-perfil"},
			"reviewer": {Provider: "proxy", Model: "qwen3.8-flash-next"},
			"think":    {Provider: "cloud", Model: "gpt-4.1"},
		},
	}
	cfg.RegisterProviderTypes()
	defer func() {
		for _, p := range cfg.Providers {
			llm.RegisterLocal(p.BaseURL, nil)
		}
	}()
	out := liniesText(perfilLocal(cfg, "en"))
	for _, want := range []string{
		"info code (qwen3.8-flash-next): model card sampling sent for qwen3.8: temperature 1, top_p 0.95, top_k 20, min_p 0 (think: no → temperature 0.7, top_p 0.8, top_k 20, min_p 0, presence_penalty 1.5)",
		"warn code (qwen3.8-flash-next): think: auto",
		"warn code (qwen3.8-flash-next): prompt: compact",
		"info chat (model-sense-perfil): no sampling profile known",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("falta %q a:\n%s", want, out)
		}
	}
	if strings.Contains(out, "reviewer") || strings.Contains(out, "think (") {
		t.Errorf("local: false i els remots no tenen perfil local:\n%s", out)
	}

	r := cfg.Roles["code"]
	r.Think, r.Prompt = "no", ""
	cfg.Roles["code"] = r
	out = liniesText(perfilLocal(cfg, "en"))
	if !strings.Contains(out, "warn code (qwen3.8-flash-next): think: no") || strings.Contains(out, "compact") {
		t.Errorf("think: no ha d'avisar i sense compact no:\n%s", out)
	}

	ts := localTargets(cfg)
	var noms []string
	for _, x := range ts {
		noms = append(noms, x.nom)
	}
	if got := strings.Join(noms, ","); strings.Contains(got, "proxy") || !strings.Contains(got, "propi") || !strings.Contains(got, "casa") {
		t.Errorf("localTargets ha de seguir local: %v", noms)
	}
}
