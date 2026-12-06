package web

import (
	"encoding/json"
	"os"
	"testing"
)

func gabinetTestServer(t *testing.T) *Server {
	t.Helper()
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	postJSON(t, s.handleWinds, `{"name":"Llevantada","color":"#F6C7A1","role":"cuina i receptes"}`)
	return s
}

func TestGabinetMention(t *testing.T) {
	st := gabinetState{Workers: []gabinetWorker{{ID: "gab-1", Name: "Ratxa", Role: "Recerca"}, {ID: "gab-2", Name: "Brisa", Role: "Redacció"}}}
	for _, c := range []struct{ msg, id, rest string }{
		{"@ratxa busca-ho millor", "gab-1", "busca-ho millor"},
		{"@Redacció: més curt", "gab-2", "més curt"},
		{"@redaccio més curt", "gab-2", "més curt"},
		{"@Ratxament no", "", "@Ratxament no"},
		{"hola @Brisa", "", "hola @Brisa"},
	} {
		w, rest := gabinetMention(st, c.msg)
		got := ""
		if w != nil {
			got = w.ID
		}
		if got != c.id || rest != c.rest {
			t.Errorf("%q → %q %q, want %q %q", c.msg, got, rest, c.id, c.rest)
		}
	}
}

func TestGabinetStatePersistsAndRestartIsInterrupted(t *testing.T) {
	s := gabinetTestServer(t)
	if _, err := gabinetUpdate(s, "fil-1", true, func(st *gabinetState) {
		st.Lang, st.Run = "ca", "working"
		st.Workers = []gabinetWorker{{ID: "gab-1", Name: "Ratxa", Role: "Recerca", State: "working", Step: "web_search"}}
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(gabinetPath(s, "fil-1")); err != nil {
		t.Fatal(err)
	}
	gabinetStates.Delete(gabinetPath(s, "fil-1")) // com un reinici
	st, ok := gabinetLoad(s, "fil-1")
	if w := st.worker("gab-1"); !ok || st.Run != "interrupted" || w == nil || w.State != "idle" || w.Step != "" || st.worker("gab-9") != nil {
		t.Fatalf("després del reinici: %v %+v", ok, st)
	}
	if ids := s.gabinetIDs(); len(ids) != 1 || ids[0] != "fil-1" {
		t.Errorf("llista: %v", ids)
	}
	if _, ok := gabinetLoad(s, "un-altre"); ok {
		t.Error("un fil sense estat no és gabinet")
	}
}

func TestGabinetGetEndpoint(t *testing.T) {
	s := gabinetTestServer(t)
	s.ensureGregalWind()
	created := postJSON(t, s.handleRotllanes, `{"name":"Feina","members":["gregal"]}`)
	var group struct {
		Rotllana Rotllana `json:"rotllana"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &group); err != nil || group.Rotllana.ID == "" {
		t.Fatalf("rotllana amb Gregal: %s", created.Body.String())
	}
	id := group.Rotllana.ID
	if code := getJSON(t, s.handleGabinet, "/api/winds/gabinet?rotllana="+id, nil); code != 404 {
		t.Errorf("una rotllana normal no és gabinet: %d", code)
	}
	if _, err := gabinetUpdate(s, id, true, func(st *gabinetState) { st.Lang, st.Run = "ca", "done" }); err != nil {
		t.Fatal(err)
	}
	var out struct {
		Gabinet gabinetState `json:"gabinet"`
		History []any        `json:"history"`
	}
	if code := getJSON(t, s.handleGabinet, "/api/winds/gabinet?rotllana="+id, &out); code != 200 || out.Gabinet.Run != "done" {
		t.Fatalf("get: %d %+v", code, out)
	}
	var list struct {
		Gabinets []string `json:"gabinets"`
	}
	getJSON(t, s.handleGabinet, "/api/winds/gabinet", &list)
	if len(list.Gabinets) != 1 || list.Gabinets[0] != id {
		t.Errorf("llista: %v", list.Gabinets)
	}
}
