package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"gregal/internal/companion"
	"gregal/internal/skills"
)

func libraryResponse(t *testing.T, s *Server, path string, body any, status int) string {
	t.Helper()
	method := http.MethodGet
	var raw []byte
	if body != nil {
		method = http.MethodPost
		raw, _ = json.Marshal(body)
	}
	req := httptest.NewRequest(method, "/api/winds/library"+path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	w := &lockProbe{ResponseRecorder: httptest.NewRecorder()}
	s.handleWindLibrary(w, req)
	if w.Code != status || !w.unlocked {
		t.Fatalf("%s got %d (want %d), unlocked %t", path, w.Code, status, w.unlocked)
	}
	return w.Body.String()
}

func libraryDetail(t *testing.T, s *Server, id string) windLibraryItem {
	t.Helper()
	raw := libraryResponse(t, s, "?compact=1&item="+url.QueryEscape(id), nil, 200)
	var envelope struct{ Items []windLibraryItem }
	if json.Unmarshal([]byte(raw), &envelope) != nil || len(envelope.Items) != 1 || strings.Contains(raw, librarySecret) {
		t.Fatal("not a single compact detail")
	}
	d := envelope.Items[0]
	if d.ID != id || d.Revision == "" || d.SkillCount != 2 || len(d.Skills) != 2 || len(d.SkillKeys) != 2 || d.Memory == "" || d.Wind.Persona == "" {
		t.Fatalf("missing fields: %s", id)
	}
	return d
}

func TestWindLibraryCompactHTTP(t *testing.T) {
	s, _ := companionTestServer(t)
	a := makeLibraryWind(t, s, "Ada")
	b := makeLibraryWind(t, s, "Marina")
	snap, err := s.saveWindSnapshot(b, "archived")
	if err != nil {
		t.Fatal(err)
	}
	summary := libraryResponse(t, s, "?compact=1", nil, 200)
	legacy := libraryResponse(t, s, "", nil, 200)
	if len(legacy) < 400000 || len(summary) > len(legacy)/20 || !strings.Contains(legacy, librarySecret) || strings.Contains(legacy, "wind-skills") {
		t.Fatal("wrong summary or full response")
	}
	t.Logf("index=%d full=%d", len(summary), len(legacy))
	for _, private := range []string{"Persona-", "Històric", "Acta privada", librarySecret, "inventari", "wind-skills"} {
		if strings.Contains(summary, private) {
			t.Errorf("list leaked %q", private)
		}
	}
	for _, id := range []string{"active-" + a.ID, snap.ID} {
		d := libraryDetail(t, s, id)
		checkLibrarySingle(t, s, d)
	}
	libraryResponse(t, s, "?compact=1&skill=key", nil, 400)
	libraryResponse(t, s, "?compact=1&item=absent", nil, 404)
	libraryResponse(t, s, "?export=..%2Fnot-a-path", nil, 404)
}

func checkLibrarySingle(t *testing.T, s *Server, d windLibraryItem) {
	t.Helper()
	path := "?compact=1&item=" + d.ID + "&name=inventari&skill="
	raw := libraryResponse(t, s, path+d.SkillKeys[1], nil, 200)
	if !strings.Contains(raw, librarySecret+d.Wind.Name) || strings.Contains(raw, "ALTRE-TEXT") || strings.Contains(raw, "Persona-") {
		t.Fatal("single skill exposed other data")
	}
	libraryResponse(t, s, path+d.SkillKeys[0], nil, 409)
	out := libraryResponse(t, s, "?export="+d.ID, nil, 200)
	if !strings.Contains(out, librarySecret+d.Wind.Name) || strings.Count(out, librarySecret) != 1 || !strings.Contains(out, "ALTRE-TEXT") {
		t.Fatal("incorrect export")
	}
}

func TestWindLibraryPrivateSearchAndReview(t *testing.T) {
	s, _ := companionTestServer(t)
	a := makeLibraryWind(t, s, "Ada")
	b, err := s.winds.Save(companion.Wind{Name: "Iris"})
	if err != nil {
		t.Fatal(err)
	}
	for _, word := range []string{"avia", "historic", "Ada"} {
		raw := libraryResponse(t, s, "", libraryRequest{Action: "search", Query: word}, 200)
		if strings.TrimSpace(raw) != `{"matches":["active-ada"]}` {
			t.Errorf("%s matched %s", word, raw)
		}
	}
	libraryResponse(t, s, "", libraryRequest{Action: "search", Query: " "}, 400)
	d := libraryDetail(t, s, "active-"+a.ID)
	stale := "old"
	req := libraryRequest{Action: "assign", Source: d.ID, Target: b.ID, Knowledge: true, Review: d.Revision, TargetCreated: &stale}
	libraryResponse(t, s, "", req, 409)
	req.TargetCreated = &b.Created
	if err = s.saveWindSkill(a.ID, skills.Skill{Nom: "inventari", Titol: "Inventari", Descripcio: "Tancament", Cos: "CHANGED"}); err != nil {
		t.Fatal(err)
	}
	libraryResponse(t, s, "?compact=1&item="+d.ID+"&name=inventari&skill="+d.SkillKeys[1], nil, 409)
	libraryResponse(t, s, "", req, 409)
	if len(s.windSkills(b.ID)) != 0 {
		t.Fatal("stale transfer changed destination")
	}
	req.Review = libraryDetail(t, s, d.ID).Revision
	libraryResponse(t, s, "", req, 200)
	if got := s.windSkills(b.ID); len(got) != 2 || got[1].Cos != "CHANGED" {
		t.Fatal("not transferred")
	}
}

func TestWindLibraryLostAssignmentReceipt(t *testing.T) {
	s, _ := companionTestServer(t)
	source := makeLibraryWind(t, s, "Ada")
	target, err := s.winds.Save(companion.Wind{Name: "Iris", Persona: "Iris"})
	if err != nil {
		t.Fatal(err)
	}
	d := libraryDetail(t, s, "active-"+source.ID)
	req := libraryRequest{Action: "assign", Source: d.ID, Target: target.ID, Memory: true, Knowledge: true, Review: d.Revision}
	for attempt := 1; attempt <= 2; attempt++ {
		libraryResponse(t, s, "", req, 200)
		items, err := s.archiveViews(libraryRead{compact: true})
		if err != nil || len(items) != 1 || items[0].Wind.ID != target.ID || items[0].SkillCount != 0 {
			t.Fatalf("attempt %d: copies %d, error %v", attempt, len(items), err)
		}
	}
	got := libraryDetail(t, s, "active-"+target.ID)
	if got.Memory != d.Memory || got.Knowledge != d.Knowledge || strings.Join(got.SkillKeys, ",") != strings.Join(d.SkillKeys, ",") {
		t.Fatal("second request changed the applied information")
	}
}
