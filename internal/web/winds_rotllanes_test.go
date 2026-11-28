package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gregal/internal/config"

	"gregal/internal/llm"
)

// --- Rotllanes ---

// TestRotllanaLifecycle comprova el cicle: crear amb vents que existeixen,
// llistar, esborrar. Un vent esborrat surt dels membres.
func TestRotllanaLifecycle(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	// Dos vents.
	postJSON(t, s.handleWinds, `{"name":"Tramuntana","color":"#29ADFF","role":"sistema"}`)
	postJSON(t, s.handleWinds, `{"name":"Xaloc","color":"#FF9F00","role":"música"}`)

	rec := postJSON(t, s.handleRotllanes, `{"name":"Vesprada","members":["tramuntana","xaloc"]}`)
	if rec.Code != 200 {
		t.Fatalf("save: %d %s", rec.Code, rec.Body.String())
	}
	var saved struct {
		Rotllana Rotllana `json:"rotllana"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &saved); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(saved.Rotllana.ID, "vesprada-") || len(saved.Rotllana.Members) != 2 {
		t.Fatalf("rotllana mal desada: %+v", saved.Rotllana)
	}

	// Llistat.
	getList := func() string {
		g := httptest.NewRequest(http.MethodGet, "/api/winds/rotllanes", nil)
		b := httptest.NewRecorder()
		s.handleRotllanes(b, g)
		if b.Code != 200 {
			t.Fatalf("list: %d", b.Code)
		}
		return b.Body.String()
	}
	if first := getList(); !strings.Contains(first, "vesprada") {
		t.Errorf("no surt al llistat: %s", first)
	}

	// Un vent esborrat surt dels membres.
	req := httptest.NewRequest(http.MethodDelete, "/api/winds", strings.NewReader(`{"id":"xaloc"}`))
	body2 := httptest.NewRecorder()
	s.handleWinds(body2, req)
	if body2.Code != 200 {
		t.Fatalf("delete wind: %d", body2.Code)
	}
	if second := getList(); strings.Contains(second, "xaloc") {
		t.Errorf("el vent esborrat encara és membre: %s", second)
	}

	// Esborra la rotllana.
	req2 := httptest.NewRequest(http.MethodDelete, "/api/winds/rotllanes", strings.NewReader(`{"id":"`+saved.Rotllana.ID+`"}`))
	body3 := httptest.NewRecorder()
	s.handleRotllanes(body3, req2)
	if body3.Code != 200 {
		t.Fatalf("delete: %d", body3.Code)
	}
	if _, ok := s.rotllanaByID(saved.Rotllana.ID); ok {
		t.Error("la rotllana hauria de ser esborrada")
	}
}

// TestRotllanaChatTurns comprova que el xat de grup fa parlar el vent que toca
// (menys parlat recentment) i que cada resposta queda com "Nom: text".
func TestRotllanaChatTurns(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	postJSON(t, s.handleWinds, `{"name":"Mestral","color":"#29ADFF","role":"sistema"}`)
	postJSON(t, s.handleWinds, `{"name":"Marinada","color":"#A3E24E","role":"música"}`)
	created := postJSON(t, s.handleRotllanes, `{"name":"Capvespre","members":["mestral","marinada"]}`)
	var group struct {
		Rotllana Rotllana `json:"rotllana"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &group); err != nil {
		t.Fatal(err)
	}

	var gotSystem string
	saved := petChatter
	petChatter = func(ctx context.Context, client *llm.Client, cfg *config.Config, p config.Provider, role config.Role, msgs []llm.Message) (string, error) {
		gotSystem = msgs[0].Content
		return "endavant!", nil
	}
	t.Cleanup(func() { waitBackground(); petChatter = saved })

	rec := postJSON(t, s.handleRotllanaChat, `{"rotllana":"`+group.Rotllana.ID+`","message":"què hi ha de nou?"}`)
	if rec.Code != 200 {
		t.Fatalf("chat: %d %s", rec.Code, rec.Body.String())
	}
	// El system porta el roster del grup.
	for _, want := range []string{"Mestral", "Marinada", "GROUP CHAT"} {
		if !strings.Contains(gotSystem, want) {
			t.Errorf("system sense %q:\n%s", want, gotSystem)
		}
	}
	// El qui parla: mestral (primer, cap ha parlat).
	if !strings.Contains(rec.Body.String(), `"wind":"mestral"`) {
		t.Errorf("hauria de parlar mestral primer: %s", rec.Body.String())
	}
	// La història porta la identitat per speaker_id/speaker_name; el text
	// no porta prefix de nom (la UI ja mostra qui parla).
	if !strings.Contains(rec.Body.String(), `"speaker_id":"mestral"`) || !strings.Contains(rec.Body.String(), `"text":"endavant!"`) {
		t.Errorf("historial sense la identitat del vent: %s", rec.Body.String())
	}

	// Segon missatge: ara toca a Marinada (mestral ha parlat 1 cop).
	saved2 := petChatter
	petChatter = func(ctx context.Context, client *llm.Client, cfg *config.Config, p config.Provider, role config.Role, msgs []llm.Message) (string, error) {
		gotSystem = msgs[0].Content
		return "doncs jo afegiria…", nil
	}
	t.Cleanup(func() { waitBackground(); petChatter = saved2 })

	rec = postJSON(t, s.handleRotllanaChat, `{"rotllana":"`+group.Rotllana.ID+`","message":"i de música què?"}`)
	if rec.Code != 200 {
		t.Fatalf("chat2: %d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"wind":"marinada"`) {
		t.Errorf("hauria de parlar marinada (torn): %s", rec.Body.String())
	}

	// GET torna l'historial complet.
	get := httptest.NewRequest(http.MethodGet, "/api/winds/rotllana?rotlla="+group.Rotllana.ID, nil)
	body := httptest.NewRecorder()
	s.handleRotllanaChat(body, get)
	if body.Code != 200 {
		t.Fatalf("get: %d", body.Code)
	}
	for _, want := range []string{"què hi ha de nou?", `"speaker_name":"Mestral"`, `"text":"endavant!"`, `"speaker_name":"Marinada"`, `"text":"doncs jo afegiria…"`} {
		if !strings.Contains(body.Body.String(), want) {
			t.Errorf("historial sense %q: %s", want, body.Body.String())
		}
	}
}

// --- Cor del vent (veu proactiva) ---

// --- Proposta de persona amb IA ---

type windDescribed struct {
	Name, Role, Persona, Style, Color, Kit string
}

// --- Cervell del vent ---
