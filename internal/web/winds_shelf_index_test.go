package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"gregal/internal/skills"
)

func shelfQueryTest(t *testing.T, s *Server, url, payload string, code int) string {
	t.Helper()
	verb := "GET"
	if payload != "" {
		verb = "POST"
	}
	r := httptest.NewRequest(verb, "/api/winds/shelf?"+url, strings.NewReader(payload))
	w := httptest.NewRecorder()
	s.handleShelf(w, r)
	if w.Code != code || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("%s %s got %d: %.120s", verb, url, w.Code, w.Body.String())
	}
	return w.Body.String()
}

func TestShelfCompactRoundTrip(t *testing.T) {
	s, id, _ := shelfTestServer(t, "- Nota de prova")
	small := skills.Skill{Nom: "curta", Descripcio: "Guia", Cos: "Una frase"}
	large := skills.Skill{Nom: "llarga", Titol: "Taller", Descripcio: "Protocol", Cos: "A" + strings.Repeat("🟢", 40000) + " facturació anual"}
	for _, sk := range []skills.Skill{small, large} {
		if err := s.saveWindSkill(id, sk); err != nil {
			t.Fatal(err)
		}
	}
	legacy := shelfQueryTest(t, s, "wind="+id, "", 200)
	out := shelfQueryTest(t, s, "wind="+id+"&compact=1", "", 200)
	if len(out) > 4096 || len(legacy) < len(large.Cos)*2 || strings.Contains(out, "facturació") || !utf8.ValidString(out) || strings.Contains(out, "�") {
		t.Fatalf("unbounded, malformed or incompatible response: %d compact %d legacy", len(out), len(legacy))
	}
	t.Logf("response %d bytes versus %d", len(out), len(legacy))
	n := checkShelfPreview(t, id, out, small, large)
	checkShelfEntry(t, s, id, small, large, n)
	w := httptest.NewRecorder()
	s.handleWindProfile(w, httptest.NewRequest("GET", "/api/winds/profile?wind="+id+"&compact=1", nil))
	if w.Code != 200 || strings.Contains(w.Body.String(), "Contingut canviat") || strings.Contains(w.Body.String(), "llarga.md") || !strings.Contains(w.Body.String(), "Taller") {
		t.Fatal("profile is not header-only")
	}
}

func checkShelfPreview(t *testing.T, id, out string, small, large skills.Skill) shelfNote {
	t.Helper()
	var b windShelf
	if json.Unmarshal([]byte(out), &b) != nil || len(b.Notes) != 3 || b.Notes[0].Text != "- Nota de prova" || b.Notes[1].Deferred || b.Notes[1].Text != small.Cos || b.Notes[1].Card.Cos != "" {
		t.Fatal("listing lost notes or small skill")
	}
	n := b.Notes[2]
	if !n.Deferred || n.Card.Cos != "" || n.Card.Font != "" || n.Card.Titol != large.Titol || n.ID != procedureKey(id, large) || !strings.HasSuffix(n.Text, "…") {
		t.Fatalf("invalid preview %.120s", n.Text)
	}
	return n
}
func checkShelfEntry(t *testing.T, s *Server, id string, small, large skills.Skill, n shelfNote) {
	t.Helper()
	path := "wind=" + id + "&entry=" + n.ID + "&name=" + large.Nom
	var body struct{ ID, Text string }
	if json.Unmarshal([]byte(shelfQueryTest(t, s, path, "", 200)), &body) != nil || body.ID != n.ID || body.Text != large.Cos {
		t.Fatal("could not load exact revision")
	}
	shelfQueryTest(t, s, strings.ReplaceAll(path, large.Nom, small.Nom), "", 409)
	shelfQueryTest(t, s, path+"&archive=1", "", 409)
	shelfQueryTest(t, s, strings.ReplaceAll(path, "wind="+id, "wind=absent"), "", 400)
	shelfQueryTest(t, s, strings.ReplaceAll(path, large.Nom, "..%2Fllarga"), "", 409)
	query := "{\"wind\":\"" + id + "\",\"text\":\"FACTURACIO ANUAL\"}"
	matches := shelfQueryTest(t, s, "search=1", query, 200)
	if strings.TrimSpace(matches) != "{\"IDs\":[\""+n.ID+"\"]}" {
		t.Fatalf("unexpected search response %.120s", matches)
	}
	shelfQueryTest(t, s, "search=1", "{\"wind\":\""+id+"\",\"action\":\"archive\",\"id\":\""+n.ID+"\",\"text\":\"anything\"}", 400)
	snapshot, err := s.shelfView(id, time.Now(), true)
	if err != nil || s.storeShelf(id, snapshot) == nil {
		t.Fatal("read-only view was saved")
	}
	checkArchivedEntry(t, s, id, path, query, matches, n.ID, large.Cos)
}
func checkArchivedEntry(t *testing.T, s *Server, id, path, query, matches, revision, original string) {
	t.Helper()
	var body struct{ ID, Text string }
	post := "{\"wind\":\"" + id + "\",\"action\":\"edit\",\"id\":\"" + revision + "\",\"text\":\"Contingut canviat\"}"
	changed := shelfQueryTest(t, s, "compact=1", post, 200)
	if strings.Contains(changed, "facturació") || !strings.Contains(changed, "Contingut canviat") {
		t.Fatal("compact edit leaked archive or stale data")
	}
	shelfQueryTest(t, s, path, "", 409)
	if json.Unmarshal([]byte(shelfQueryTest(t, s, path+"&archive=1", "", 200)), &body) != nil || body.ID != revision || body.Text != original {
		t.Fatal("archived text is not the previous version")
	}
	if shelfQueryTest(t, s, "search=1", query, 200) != matches {
		t.Fatal("did not find archived version")
	}
	shelfQueryTest(t, s, "compact=1", post, 409)
}

type lockProbe struct {
	*httptest.ResponseRecorder
	unlocked bool
}

func (p *lockProbe) Write(b []byte) (int, error) {
	if windLibraryMu.TryLock() {
		p.unlocked = true
		windLibraryMu.Unlock()
	}
	return p.ResponseRecorder.Write(b)
}
func TestShelfDoesNotLockOtherAccountsDuringTransmission(t *testing.T) {
	s, id, _ := shelfTestServer(t, "- Una nota")
	w := &lockProbe{ResponseRecorder: httptest.NewRecorder()}
	s.handleShelf(w, httptest.NewRequest(http.MethodGet, "/api/winds/shelf?wind="+id+"&compact=1", nil))
	if !w.unlocked || w.Code != 200 {
		t.Fatal("shelf response held windLibraryMu")
	}
}
