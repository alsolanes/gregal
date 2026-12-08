package web

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"gregal/internal/config"
)

// oneCallModel: un proveïdor fals que demana una sola crida d'eina i, amb el
// resultat, respon «Fet». Desa totes les peticions que rep (el context que
// veuria el model) per poder-hi buscar el que no hi ha de ser.
func oneCallModel(t *testing.T, tool string, args map[string]any) (*httptest.Server, func() string) {
	t.Helper()
	var mu sync.Mutex
	var seen strings.Builder
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		seen.Write(body)
		mu.Unlock()
		var req struct {
			Messages []struct {
				Role string `json:"role"`
			} `json:"messages"`
		}
		_ = json.Unmarshal(body, &req)
		w.Header().Set("Content-Type", "text/event-stream")
		if n := len(req.Messages); n > 0 && req.Messages[n-1].Role == "tool" {
			_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Fet\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
			return
		}
		a, _ := json.Marshal(args)
		wire, _ := json.Marshal(string(a))
		_, _ = fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"c1\",\"function\":{\"name\":%q,\"arguments\":%s}}]},\"finish_reason\":\"tool_calls\"}]}\n\ndata: [DONE]\n\n", tool, wire)
	}))
	t.Cleanup(srv.Close)
	return srv, func() string { mu.Lock(); defer mu.Unlock(); return seen.String() }
}

// gateServer: un servidor amb poders de servidor (com el de l'usuari), la
// carpeta de projectes en una carpeta temporal i les eines de shell falses.
func gateServer(t *testing.T, tool string, args map[string]any) (*Server, func() string, *[]string) {
	t.Helper()
	shortLive(t)
	data := t.TempDir()
	t.Setenv("GREGAL_DATA_DIR", data)
	t.Setenv("GREGAL_PROJECTES", filepath.Join(t.TempDir(), "projectes"))
	// El que el torn deixa en segon pla (aprendre, desar l'encàrrec) acaba
	// abans que s'esborrin les carpetes: a Windows, un fitxer a mig escriure
	// feia fallar la neteja del TempDir.
	t.Cleanup(waitBackground)
	if err := setServerPowers(true); err != nil {
		t.Fatal(err)
	}
	model, seen := oneCallModel(t, tool, args)
	s := decisionServer(t, model)
	s.cfg.Permissions = config.PermissionsCfg{Access: config.AccessAsk, Tools: map[string]string{"write": "ask", "edit": "ask"}}
	ran := &[]string{}
	var mu sync.Mutex
	old := windToolExec
	windToolExec = func(_ context.Context, _, _, name, argsJSON string) (string, []string, error) {
		mu.Lock()
		*ran = append(*ran, name+" "+argsJSON)
		mu.Unlock()
		return "ok", nil, nil
	}
	t.Cleanup(func() { windToolExec = old })
	// Un torn que escriu sense provar-ho passa a segon pla (encàrrec) a la
	// cua del hub: s'atura i s'espera abans que s'esborrin les carpetes.
	t.Cleanup(func() { drainEncarrecs(s) })
	return s, seen, ran
}

func drainEncarrecs(s *Server) {
	for _, rec := range s.listEncarrecs() {
		for _, r := range s.Hub().Queue().ListSession("encarrec:" + rec.ID) {
			s.Hub().Queue().Cancel(r.ID)
			select {
			case <-s.Hub().Queue().Done(r.ID):
			case <-time.After(5 * time.Second):
			}
		}
	}
	waitBackground()
}

// Posar un servei a internet és decisió de la persona, també amb poders de
// servidor: l'eina tunnel i els túnels fets amb la shell (a la prova amb
// Qwen, «ssh -R … localhost.run» passava sense preguntar).
func TestWindPublicTunnelsAlwaysAsk(t *testing.T) {
	for name, call := range map[string]struct {
		tool string
		args map[string]any
	}{
		"eina tunnel": {"tunnel", map[string]any{"action": "start", "target": "3000"}},
		"ssh -R":      {"bash", map[string]any{"command": "ssh -o StrictHostKeyChecking=no -R 80:localhost:3000 nokey@localhost.run"}},
		"localtunnel": {"bash", map[string]any{"command": "npx localtunnel --port 3000"}},
	} {
		t.Run(name, func(t *testing.T) {
			s, _, ran := gateServer(t, call.tool, call.args)
			raw := windChat(t, s, "Posa-ho en un túnel temporal")
			if !strings.Contains(raw, "event: approve_request") || !strings.Contains(raw, `"kind":"public"`) {
				t.Fatalf("havia de preguntar com a «public»:\n%s", raw)
			}
			if len(*ran) != 0 {
				t.Fatalf("no s'ha d'executar abans del sí: %v", *ran)
			}
		})
	}
}

// Escriure al projecte amb «Demana abans de canviar» i tancar un túnel són
// feina normal: cap pregunta.
func TestWindProjectWorkDoesNotAsk(t *testing.T) {
	pd := filepath.Join(t.TempDir(), "projectes")
	for name, call := range map[string]struct {
		tool string
		args func() map[string]any
	}{
		"escriure al projecte": {"write", func() map[string]any {
			return map[string]any{"path": filepath.Join(pd, "web", "index.html"), "content": "<h1>hola</h1>"}
		}},
		"tancar un túnel": {"tunnel", func() map[string]any { return map[string]any{"action": "stop", "name": "web"} }},
	} {
		t.Run(name, func(t *testing.T) {
			s, _, _ := gateServer(t, call.tool, call.args())
			t.Setenv("GREGAL_PROJECTES", pd)
			raw := windChat(t, s, "Fes-ho")
			if strings.Contains(raw, "event: approve_request") {
				t.Fatalf("no havia de preguntar:\n%s", raw)
			}
		})
	}
}

// Sudo de cap a peus pel bucle del vent: la targeta segura, la contrasenya
// per l'entrada estàndard, i cap rastre al flux, a l'historial del fil ni en
// cap petició al model.
func TestWindSudoThroughTheTurnNeverReachesTheModel(t *testing.T) {
	const pw = "Turn-sudo-pass-5521"
	fakeSudoOnPath(t, pw)
	s, seen, ran := gateServer(t, "bash", map[string]any{"command": "sudo apt-get install -y ffmpeg"})
	done := make(chan string, 1)
	go func() { done <- windChat(t, s, "Instal·la ffmpeg al sistema") }()
	card := pendingAsk(t, s, "secret")
	if !strings.Contains(card.Query, "sudo apt-get install -y ffmpeg") {
		t.Fatalf("la targeta ha de dir l'ordre exacta: %q", card.Query)
	}
	answerAsk(t, s, `{"key":"`+card.Key+`","approve":true,"secret":"`+pw+`"}`)
	var raw string
	select {
	case raw = <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("el torn no acaba")
	}
	if len(*ran) != 0 {
		t.Fatalf("sudo no passa pel camí normal de la shell: %v", *ran)
	}
	if !strings.Contains(seen(), "ROOT-OK") {
		t.Fatalf("el model havia de rebre la sortida de l'ordre:\n%s", seen())
	}
	hist := windHistory(s, "xaloc")
	hist.mu.RLock()
	saved, _ := json.Marshal(hist.messages)
	hist.mu.RUnlock()
	for where, text := range map[string]string{"el flux": raw, "el model": seen(), "l'historial": string(saved)} {
		if strings.Contains(text, pw) {
			t.Fatalf("la contrasenya de sudo és a %s", where)
		}
	}
}
