package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"gregal/internal/agent"
	"gregal/internal/config"
)

// La tirada de 2026-10-16: en mode Pla, «revisa a fons el projecte» va
// tornar només «Plan · error: límit de 10 passos exhaurit». Amb un model
// que no para mai d'explorar, /api/plan ha de tornar un pla parcial (no un
// 502), sense executar res a la crida final, i s'ha de poder continuar.
func TestHandlePlanTossutTornaPlaParcialIContinua(t *testing.T) {
	work := t.TempDir()
	sentinella := filepath.Join(work, "NO_ESCRIT.txt")
	var ambEines, senseEines atomic.Int32
	var continuaVist atomic.Bool
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		var req struct {
			Tools    []json.RawMessage `json:"tools"`
			Messages []struct {
				Role    string `json:"role"`
				Content any    `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("petició provider: %v", err)
			return
		}
		for _, m := range req.Messages {
			if strings.Contains(fmt.Sprint(m.Content), agent.PromptContinuaExploracio) {
				continuaVist.Store(true)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		write, _ := json.Marshal(map[string]string{"path": sentinella, "content": "NO"})
		writeArg, _ := json.Marshal(string(write))
		if len(req.Tools) == 0 {
			senseEines.Add(1)
			fmt.Fprintf(w, `{"choices":[{"message":{"content":"1. Revisar loop.go\nPENDENT: web/","tool_calls":[{"id":"w","type":"function","function":{"name":"write","arguments":%s}}]}}]}`, writeArg)
			return
		}
		n := ambEines.Add(1)
		args, _ := json.Marshal(map[string]string{"pattern": fmt.Sprintf("*%d.go", n), "dir": work})
		wire, _ := json.Marshal(string(args))
		fmt.Fprintf(w, `{"choices":[{"message":{"content":"","tool_calls":[{"id":"g%d","type":"function","function":{"name":"glob","arguments":%s}}]}}]}`, n, wire)
	}))
	defer provider.Close()

	s := goalTestServer(t)
	s.cfg.Providers = map[string]config.Provider{"p": {BaseURL: provider.URL + "/v1"}}
	s.cfg.Agent.MaxSteps = 10
	s.cfg.Plan.Critic = "off"
	s.cwd = work
	rec := postJSON(t, s.handlePlan, `{"task":"revisa a fons el projecte buscant punts febles"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s: quedar-se sense passos no és un error", rec.Code, rec.Body.String())
	}
	var out struct {
		Plan     string `json:"plan"`
		Partial  bool   `json:"partial"`
		Reason   string `json:"partial_reason"`
		MaxSteps int    `json:"max_steps"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if !out.Partial || out.Reason != agent.MotiuPassos || !strings.Contains(out.Plan, "Revisar loop.go") {
		t.Fatalf("pla parcial esperat: %+v", out)
	}
	if got := ambEines.Load(); got != int32(agent.PassosMinimsPla) || out.MaxSteps != agent.PassosMinimsPla {
		t.Fatalf("passos=%d max=%d: el pla té com a mínim %d passos", got, out.MaxSteps, agent.PassosMinimsPla)
	}
	if senseEines.Load() == 0 {
		t.Fatal("cal la crida final sense eines")
	}
	if _, err := os.Stat(sentinella); err == nil {
		t.Fatal("la crida final ha executat una eina")
	}

	rec = postJSON(t, s.handlePlan, `{"continue":true}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("continuar: status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !continuaVist.Load() {
		t.Fatal("continuar ha de reprendre la mateixa conversa amb la consigna de continuar")
	}
	if got := ambEines.Load(); got != int32(2*agent.PassosMinimsPla) {
		t.Fatalf("continuar dona un pressupost nou: passos=%d", got)
	}
}

// Esborrar dins de la carpeta de projectes dels vents és feina pròpia, també
// amb un cd abans (com ho escriuen els models): no ha de demanar permís. Fora
// d'aquí, o la carpeta sencera, sí.
func TestWindRiskyKeepsTheWindsProjectsFolderTheirOwn(t *testing.T) {
	base := t.TempDir()
	open := filepath.Join(base, "proj")
	projectes := filepath.Join(base, "gregal", "projectes")
	web := filepath.ToSlash(filepath.Join(projectes, "club-basquet"))
	for _, cmd := range []string{
		`cd "` + web + `" && rm -f _check.js && ls -la`,
		`rm -f "` + web + `/_check.js"`,
	} {
		if r, risky := windRisky(cmd, open, projectes, base); risky {
			t.Errorf("%q no havia de preguntar: %+v", cmd, r)
		}
	}
	for _, cmd := range []string{
		`cd "` + filepath.ToSlash(filepath.Join(base, "altre")) + `" && rm -f x.txt`,
		`rm -rf "` + filepath.ToSlash(projectes) + `"`,
		`cd "` + web + `" && npm install -g serve`,
	} {
		if _, risky := windRisky(cmd, open, projectes, base); !risky {
			t.Errorf("%q havia de preguntar", cmd)
		}
	}
}

// Provar la seva pròpia web: a una pàgina local, clicar i escriure passen
// sols; a una web de fora, o anant-hi, continuen demanant permís.
func TestLocalBrowserActionsPassAlone(t *testing.T) {
	local := "http://127.0.0.1:8197/p/abc123/projectes/dolc/index.html"
	cases := []struct {
		page, args string
		want       bool
	}{
		{local, `{"action":"click","selector":"#envia"}`, true},
		{local, `{"action":"type","selector":"#nom","text":"Joana"}`, true},
		{"http://localhost:5173/", `{"action":"batch","steps":[{"action":"click"},{"action":"goto","url":"/carta"}]}`, true},
		{"https://www.caixabank.es/", `{"action":"click","selector":"#ok"}`, false},
		{local, `{"action":"goto","url":"https://www.google.com"}`, false},
		{local, `{"action":"batch","steps":[{"action":"goto","url":"https://evil.example"}]}`, false},
		{local, `{"action":"handoff","message":"inicia sessió"}`, false},
		{local, `{"action":"click","chrome":true}`, false},
		{"", `{"action":"click"}`, false},
		// Sense cap pàgina oberta encara: el primer lot que obre la web local
		// que el vent acaba de publicar passa sol (abans preguntava sempre).
		{"", `{"action":"batch","steps":[{"action":"goto","url":"http://127.0.0.1:18431/share/abc/"},{"action":"screenshot"}]}`, true},
		{"about:blank", `{"action":"batch","steps":[{"action":"goto","url":"/share/abc/"},{"action":"click","selector":"#calcula"}]}`, true},
		{"", `{"action":"goto","url":"http://localhost:5173/"}`, true},
		{"", `{"action":"batch","steps":[{"action":"goto","url":"https://evil.example/"}]}`, false},
		{"", `{"action":"batch","steps":[{"action":"goto","url":"//evil.example/x"}]}`, false},
		{"", `{"action":"batch","steps":[{"action":"goto","url":"http://127.0.0.1:8080/"},{"action":"handoff"}]}`, false},
		{"https://www.caixabank.es/", `{"action":"batch","steps":[{"action":"goto","url":"/transfer"}]}`, false},
	}
	for _, c := range cases {
		if got := localBrowserAction(c.page, c.args); got != c.want {
			t.Errorf("localBrowserAction(%q, %s) = %v, want %v", c.page, c.args, got, c.want)
		}
	}
}
