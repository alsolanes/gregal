package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gregal/internal/companion"
	"gregal/internal/config"
	"gregal/internal/llm"
)

// --- Memòria: extracció de fets sobre l'usuari (sense cites) ---

func stubLearnLoop(t *testing.T, out string) {
	t.Helper()
	saved := windLearnLoop
	windLearnLoop = func(_ *Server, _ context.Context, _ *llm.Client, _ *config.Config, _ config.Provider, _ config.Role, _ []llm.Message) (string, error) {
		return out, nil
	}
	t.Cleanup(func() { waitBackground(); windLearnLoop = saved })
}

func mustWindID(t *testing.T, s *Server, id string) companion.Wind {
	t.Helper()
	w, ok := s.winds.ByID(id)
	if !ok {
		t.Fatalf("vent %s inexistent", id)
	}
	return w
}

// TestWindMemoryRevision: una edició manual posterior guanya a
// l'extracció vella (no ressuscita el que l'usuari ha esborrat).
func TestWindMemoryRevision(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	postJSON(t, s.handleWinds, `{"name":"Llevant","color":"#29ADFF","role":"sistema"}`)
	stubLearnLoop(t, "- Li agrada el te.")

	w := mustWindID(t, s, "llevant")
	rev := companion.WindMemoryRevision(s.windStateDir(), "llevant")
	if err := companion.ReplaceWindMemory(s.windStateDir(), "llevant", ""); err != nil {
		t.Fatal(err)
	}
	s.windMemoryLearnRevision(w, "m'agrada el te", "ok", rev)
	if mem := companion.LoadWindMemory(s.windStateDir(), "llevant"); mem != "" {
		t.Fatalf("l'edició manual havia de guanyar: %q", mem)
	}
}

// Un fet nou que en contradiu un d'antic el substitueix; sense cap fet nou no
// es treu res, digui el que digui el model.
func TestWindMemoryReplacesSupersededFacts(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	postJSON(t, s.handleWinds, `{"name":"Llevant","color":"#29ADFF","role":"sistema"}`)
	w := mustWindID(t, s, "llevant")
	dir := s.windStateDir()
	if err := companion.ReplaceWindMemory(dir, "llevant", "- El servidor té 64 GB de memòria.\n- Li agrada el te.\n"); err != nil {
		t.Fatal(err)
	}
	learn := func(out, said string) string {
		stubLearnLoop(t, out)
		s.windMemoryLearnRevision(w, said, "", companion.WindMemoryRevision(dir, "llevant"))
		return companion.LoadWindMemory(dir, "llevant")
	}
	if got := learn("REPLACES: 1, 2, 99", "hola"); !strings.Contains(got, "64 GB") || !strings.Contains(got, "te.") {
		t.Fatalf("no fact, no removal: %q", got)
	}
	got := learn("- El servidor té 128 GB de memòria.\nREPLACES: 1", "Ara el servidor té 128 GB de memòria")
	if got != "- Li agrada el te.\n- El servidor té 128 GB de memòria.\n" {
		t.Fatalf("superseded fact: %q", got)
	}
}

// TestWindMemoriaEndpoint: GET/PUT de la memòria (mòbil, escriptori, mà).
func TestWindMemoriaEndpoint(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	postJSON(t, s.handleWinds, `{"name":"Llevant","color":"#29ADFF","role":"sistema"}`)

	put := httptest.NewRequest(http.MethodPut, "/api/winds/memoria", strings.NewReader(`{"wind":"llevant","memoria":"- Li agrada el cava.\n"}`))
	putRec := httptest.NewRecorder()
	s.handleWindMemoria(putRec, put)
	if putRec.Code != 200 {
		t.Fatalf("put: %d %s", putRec.Code, putRec.Body.String())
	}
	get := httptest.NewRequest(http.MethodGet, "/api/winds/memoria?wind=llevant", nil)
	getRec := httptest.NewRecorder()
	s.handleWindMemoria(getRec, get)
	if getRec.Code != 200 || !strings.Contains(getRec.Body.String(), "cava") {
		t.Fatalf("get: %d %s", getRec.Code, getRec.Body.String())
	}
	bad := httptest.NewRequest(http.MethodGet, "/api/winds/memoria?wind=fantasma", nil)
	badRec := httptest.NewRecorder()
	s.handleWindMemoria(badRec, bad)
	if badRec.Code != 400 {
		t.Fatalf("fantasma: %d", badRec.Code)
	}
}

// --- Coneixements: CRUD d'skills per vent ---

func postConeixement(t *testing.T, s *Server, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPut, "/api/winds/coneixements", strings.NewReader(body))
	rec := httptest.NewRecorder()
	s.handleWindConeixements(rec, req)
	return rec
}

// TestWindsResum: tots els vents amb rol i índex de coneixements en un cop.
type resumVent struct {
	ID           string `json:"id"`
	Nom          string `json:"nom"`
	Rol          string `json:"rol"`
	Coneixements []struct {
		Nom        string `json:"nom"`
		Titol      string `json:"titol"`
		Descripcio string `json:"descripcio"`
	} `json:"coneixements"`
}

// TestWindConeixements: desar, llistar, llegir i esborrar un coneixement.
func TestWindConeixements(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	postJSON(t, s.handleWinds, `{"name":"Xaloc","color":"#FF9F00","role":"música"}`)

	rec := postConeixement(t, s, `{"wind":"xaloc","nom":"Sardanes","titol":"Sardanes","descripcio":"Dansa catalana en rotllana.","cos":"La sardana es balla en rotllana comptant curts i llargs."}`)
	if rec.Code != 200 {
		t.Fatalf("put: %d %s", rec.Code, rec.Body.String())
	}
	// Incomplet: 400.
	rec = postConeixement(t, s, `{"wind":"xaloc","nom":"Buit","descripcio":"res","cos":""}`)
	if rec.Code != 400 {
		t.Fatalf("incomplet: %d", rec.Code)
	}

	get := httptest.NewRequest(http.MethodGet, "/api/winds/coneixements?wind=xaloc", nil)
	getRec := httptest.NewRecorder()
	s.handleWindConeixements(getRec, get)
	if getRec.Code != 200 || !strings.Contains(getRec.Body.String(), "sardanes") {
		t.Fatalf("llistat: %d %s", getRec.Code, getRec.Body.String())
	}
	var list struct {
		Coneixements []struct {
			Nom        string `json:"nom"`
			Descripcio string `json:"descripcio"`
		} `json:"coneixements"`
	}
	if err := json.Unmarshal(getRec.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Coneixements) != 1 || list.Coneixements[0].Nom != "sardanes" {
		t.Fatalf("llistat: %+v", list)
	}

	one := httptest.NewRequest(http.MethodGet, "/api/winds/coneixement?wind=xaloc&nom=sardanes", nil)
	oneRec := httptest.NewRecorder()
	s.handleWindConeixement(oneRec, one)
	if oneRec.Code != 200 || !strings.Contains(oneRec.Body.String(), "curts i llargs") {
		t.Fatalf("cos: %d %s", oneRec.Code, oneRec.Body.String())
	}

	del := httptest.NewRequest(http.MethodDelete, "/api/winds/coneixements", strings.NewReader(`{"wind":"xaloc","nom":"sardanes"}`))
	delRec := httptest.NewRecorder()
	s.handleWindConeixements(delRec, del)
	if delRec.Code != 200 {
		t.Fatalf("delete: %d %s", delRec.Code, delRec.Body.String())
	}
	one2 := httptest.NewRequest(http.MethodGet, "/api/winds/coneixement?wind=xaloc&nom=sardanes", nil)
	one2Rec := httptest.NewRecorder()
	s.handleWindConeixement(one2Rec, one2)
	if one2Rec.Code != 404 {
		t.Fatalf("esborrat però encara hi és: %d", one2Rec.Code)
	}
}

// --- Local speaker selection ---

func makeRotllanaTrio(t *testing.T, s *Server) string {
	t.Helper()
	postJSON(t, s.handleWinds, `{"name":"Tramuntana","color":"#29ADFF","role":"sistema"}`)
	postJSON(t, s.handleWinds, `{"name":"Xaloc","color":"#FF9F00","role":"música"}`)
	postJSON(t, s.handleWinds, `{"name":"Llevant","color":"#00C2A8","role":"cuina"}`)
	rec := postJSON(t, s.handleRotllanes, `{"name":"Tria","members":["tramuntana","xaloc","llevant"]}`)
	var saved struct {
		Rotllana Rotllana `json:"rotllana"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &saved); err != nil {
		t.Fatal(err)
	}
	return saved.Rotllana.ID
}
