package web

import (
	"context"
	"encoding/json"
	"fmt"

	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gregal/internal/events"
	"gregal/internal/tools"
)

// B13 — on actua l'agent a l'ordinador. Sense navegador ni VM: les accions
// s'injecten pel mateix receptor que fan servir les eines (el Hub el
// connecta en crear-se) i el visor és el de B3 amb els seus dobles.

// fakeGitHubToken té la forma d'un token clàssic de GitHub perquè el redactor
// l'ha d'enxampar, però es munta en dos trossos: el literal no té la forma
// d'una clau i ni scripts/audit-public.cjs ni els escàners de secrets el
// prenen per filtrat (com fake() a internal/transcript).
const fakeGitHubToken = "ghp_" + "abcdefghijklmnopqrstuvwxyz0123456789"

func accioDe(scope, kind, target, text string) tools.ComputerAction {
	return tools.ComputerAction{
		Kind: kind, Owner: tools.BrowserOwnerKey(scope), X: 0.5, Y: 0.25,
		Rect: []float64{0.4, 0.2, 0.2, 0.1}, Target: target, Text: text,
		View: tools.ComputerView{W: 1000, H: 600}, Shot: []byte("JPEG-" + target), At: time.Now(),
	}
}

func TestComputerActionRegistreIPropietari(t *testing.T) {
	ambVisorHost(t)
	s, h := knowledgeTestServer(t)
	hub := s.Hub()
	carla, aleix := &User{Name: "carla"}, &User{Name: "aleix"}
	sc := hub.SessionFor(carla, "default")
	sa := hub.SessionFor(aleix, "vent-1")
	sc.mu.Lock()
	sc.active = &activeAgent{ID: 7}
	sc.todo = []tools.TodoItem{{Title: "Busca el vol", Status: "done"}, {Title: "Omple el formulari", Status: "working"}}
	sc.mu.Unlock()

	hub.recordComputerAction(sc.id, accioDe(sc.id, tools.ComputerType, "Notes", "clau "+fakeGitHubToken))
	masked := accioDe(sc.id, tools.ComputerType, "Contrasenya", tools.MaskedText)
	masked.Masked = true
	hub.recordComputerAction(sc.id, masked)
	hub.recordComputerAction(sa.id, accioDe(sa.id, tools.ComputerClick, "Reserva", ""))

	// Al registre: kind propi, l'usuari de la sessió, el torn i cap secret.
	evs, err := hub.eventStore.AfterMatch(0, 100, func(e events.Event) bool { return e.Kind == ComputerActionKind })
	if err != nil || len(evs) != 3 {
		t.Fatalf("events: %d %v", len(evs), err)
	}
	if evs[0].User != "carla" || evs[0].RunID != 7 || evs[2].User != "aleix" {
		t.Fatalf("usuari/torn: %+v", evs)
	}
	for _, e := range evs {
		raw, _ := json.Marshal(e)
		if strings.Contains(string(raw), fakeGitHubToken) || strings.Contains(string(raw), "JPEG-") {
			t.Fatalf("secret o captura a l'event: %s", raw)
		}
	}

	// API: la Carla veu les seues dues, amb el pas i la captura.
	code, out := apiAs(t, h, carla, "GET", "/api/ordinador/accions", "")
	acts, _ := out["actions"].([]any)
	if code != 200 || len(acts) != 2 || out["run"] != float64(7) {
		t.Fatalf("carla: %d %v", code, out)
	}
	first := acts[0].(map[string]any)
	if first["step"] != "2/2 · Omple el formulari" || !strings.Contains(fmt.Sprint(first["text"]), "[REDACTED]") {
		t.Fatalf("pas o redacció: %v", first)
	}
	second := acts[1].(map[string]any)
	if second["masked"] != true || second["text"] != tools.MaskedText {
		t.Fatalf("emmascarat: %v", second)
	}
	shotURL := fmt.Sprint(first["shotUrl"])
	if !strings.HasPrefix(shotURL, "/api/ordinador/accions/captura?id=") {
		t.Fatalf("shotUrl: %q", shotURL)
	}
	r := httptest.NewRequest("GET", shotURL, nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKeyUser{}, carla)))
	if w.Code != 200 || w.Body.String() != "JPEG-Notes" || w.Header().Get("Content-Type") != "image/jpeg" {
		t.Fatalf("captura: %d %q", w.Code, w.Body.String())
	}

	// Segona identitat: l'Aleix no veu res de la Carla, ni la captura.
	_, out = apiAs(t, h, aleix, "GET", "/api/ordinador/accions", "")
	acts, _ = out["actions"].([]any)
	if len(acts) != 1 || acts[0].(map[string]any)["target"] != "Reserva" {
		t.Fatalf("aleix: %v", out)
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKeyUser{}, aleix)))
	if w.Code != http.StatusNotFound {
		t.Fatalf("captura d'un altre: %d", w.Code)
	}
}
