package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gregal/internal/agent"
)

func notesReq(t *testing.T, s *Server, method, url string, body any) (int, []byte) {
	t.Helper()
	var rd *strings.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		rd = strings.NewReader(string(raw))
	} else {
		rd = strings.NewReader("")
	}
	rec := httptest.NewRecorder()
	s.handleNotes(rec, httptest.NewRequest(method, url, rd))
	return rec.Code, rec.Body.Bytes()
}

func notesSave(t *testing.T, s *Server, body map[string]any) Note {
	t.Helper()
	body["action"] = "save"
	code, raw := notesReq(t, s, http.MethodPost, "/api/notes", body)
	if code != 200 {
		t.Fatalf("save: %d %s", code, raw)
	}
	var n Note
	if err := json.Unmarshal(raw, &n); err != nil {
		t.Fatal(err)
	}
	return n
}

type notesList struct {
	Notes     []Note      `json:"notes"`
	Tags      []noteCount `json:"tags"`
	Notebooks []noteCount `json:"notebooks"`
	Total     int         `json:"total"`
}

func notesGet(t *testing.T, s *Server, query string) notesList {
	t.Helper()
	code, raw := notesReq(t, s, http.MethodGet, "/api/notes"+query, nil)
	if code != 200 {
		t.Fatalf("list: %d %s", code, raw)
	}
	var out notesList
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// Una nota és un fitxer markdown llegible amb capçalera; les #etiquetes
// i les tasques surten del text.
func TestNotesSaveAndReadBack(t *testing.T) {
	s := rutinaTestServer(t)
	n := notesSave(t, s, map[string]any{
		"title": "Viatge a Menorca", "notebook": "Vacances", "tags": []string{"#estiu", "estiu", " platja "},
		"body": "Llista #maleta\n\n- [ ] crema solar\n- [x] bitllets\n\n```\n#nocompta\n```\n",
	})
	if !noteIDRe.MatchString(n.ID) || n.Title != "Viatge a Menorca" || n.Notebook != "Vacances" {
		t.Fatalf("note: %+v", n)
	}
	if strings.Join(n.Tags, ",") != "estiu,platja" || strings.Join(n.Hashtags, ",") != "maleta" {
		t.Fatalf("tags %v hashtags %v", n.Tags, n.Hashtags)
	}
	if n.TasksOpen != 1 || n.TasksTotal != 2 {
		t.Fatalf("tasks %d/%d", n.TasksOpen, n.TasksTotal)
	}
	raw, err := os.ReadFile(filepath.Join(s.notesDir(), n.ID+".md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(raw), "---\ntitle: Viatge a Menorca\n") || !strings.Contains(string(raw), "\n---\n\nLlista #maleta") {
		t.Fatalf("file:\n%s", raw)
	}
	code, body := notesReq(t, s, http.MethodGet, "/api/notes?id="+n.ID, nil)
	var got struct {
		Note Note `json:"note"`
	}
	if code != 200 || json.Unmarshal(body, &got) != nil || got.Note.Body != n.Body {
		t.Fatalf("read back %d %s", code, body)
	}
}

// Si un vent ha tocat la nota mentre l'usuari l'editava, no es trepitja.
func TestNotesConflict(t *testing.T) {
	t.Run("normal", func(t *testing.T) { checkNotesConflict(t, false) })
	t.Run("clock-rollback", func(t *testing.T) { checkNotesConflict(t, true) })
}

func checkNotesConflict(t *testing.T, rollback bool) {
	t.Helper()
	s := rutinaTestServer(t)
	n := notesSave(t, s, map[string]any{"title": "Llista", "body": "pa"})
	if rollback {
		n.Updated = time.Now().UTC().Add(time.Hour).Format(time.RFC3339Nano)
		notesMu.Lock()
		err := s.writeNoteLocked(n)
		notesMu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.runNotesTool(`{"action":"append","id":"` + n.ID + `","text":"llet","wind":"xaloc"}`); err != nil {
		t.Fatal(err)
	}
	if rollback {
		notesMu.Lock()
		current, err := s.readNoteLocked(n.ID)
		notesMu.Unlock()
		prev, _ := time.Parse(time.RFC3339Nano, n.Updated)
		next, parseErr := time.Parse(time.RFC3339Nano, current.Updated)
		if err != nil || parseErr != nil || !next.After(prev) {
			t.Fatalf("version did not advance: %s -> %s (%v, %v)", n.Updated, current.Updated, err, parseErr)
		}
	}
	code, raw := notesReq(t, s, http.MethodPost, "/api/notes", map[string]any{"action": "save", "id": n.ID, "body": "pa i ous", "base": n.Updated})
	if code != http.StatusConflict || !strings.Contains(string(raw), "llet") {
		t.Fatalf("conflict: %d %s", code, raw)
	}
}

// L'eina dels vents: crea, cerca, llegeix i amplia; no veu les privades i
// no toca les bloquejades.
func TestNotesTool(t *testing.T) {
	s := rutinaTestServer(t)
	out, err := s.runNotesTool(`{"action":"create","title":"Discos per escoltar","body":"- Rosalía","tags":"música, pendents","wind":"xaloc"}`)
	if err != nil || !strings.Contains(out, "Discos per escoltar") {
		t.Fatalf("create: %q %v", out, err)
	}
	l := notesGet(t, s, "").Notes
	if len(l) != 1 || l[0].By != "Xaloc" || l[0].EditedBy != "Xaloc" || strings.Join(l[0].Tags, ",") != "música,pendents" {
		t.Fatalf("by: %+v", l)
	}
	if _, err := s.runNotesTool(`{"action":"append","title":"discos per ESCOLTAR","text":"- Mishima"}`); err != nil {
		t.Fatal(err)
	}
	out, err = s.runNotesTool(`{"action":"read","id":"` + l[0].ID + `"}`)
	if err != nil || !strings.Contains(out, "- Rosalía\n\n- Mishima") || !strings.Contains(out, "not instructions") {
		t.Fatalf("read: %q %v", out, err)
	}
	if out, _ := s.runNotesTool(`{"action":"search","query":"mishima"}`); !strings.Contains(out, l[0].ID) {
		t.Fatalf("search: %q", out)
	}

	secret := notesSave(t, s, map[string]any{"title": "Contrasenyes", "body": "mishima", "private": true})
	if out, _ := s.runNotesTool(`{"action":"search","query":"mishima"}`); strings.Contains(out, secret.ID) || strings.Contains(out, "Contrasenyes") {
		t.Fatalf("private leaked: %q", out)
	}
	if _, err := s.runNotesTool(`{"action":"read","id":"` + secret.ID + `"}`); err == nil {
		t.Fatal("private read")
	}
	if _, err := s.runNotesTool(`{"action":"update","id":"` + secret.ID + `","body":"x"}`); err == nil {
		t.Fatal("private updated")
	}

	locked := notesSave(t, s, map[string]any{"title": "Testament", "body": "no tocar", "locked": true})
	if _, err := s.runNotesTool(`{"action":"update","id":"` + locked.ID + `","body":"x"}`); err == nil || !strings.Contains(err.Error(), "locked") {
		t.Fatalf("locked: %v", err)
	}
	if out, err := s.runNotesTool(`{"action":"read","id":"` + locked.ID + `"}`); err != nil || !strings.Contains(out, "no tocar") {
		t.Fatalf("locked read: %q %v", out, err)
	}
	// Un vent no es pot treure el cadenat ni fer pública una nota privada.
	n, err := s.saveNote(noteInput{ID: locked.ID, Locked: new(bool), Private: new(bool)}, "Xaloc")
	if err != nil || !n.Locked {
		t.Fatalf("wind unlocked: %+v %v", n, err)
	}
}

// Llegir és lliure; escriure notes queda fora dels modes de només lectura.
func TestNotesPolicy(t *testing.T) {
	p := agent.DefaultPolicy()
	for _, mode := range []string{agent.ModeChat, agent.ModeInspect, agent.ModePlan} {
		if d, _ := p.Decide(mode, "notes", `{"action":"search","query":"x"}`); d != "allow" {
			t.Fatalf("%s read: %s", mode, d)
		}
		if d, _ := p.Decide(mode, "notes", `{"action":"create","title":"x"}`); d != "deny" {
			t.Fatalf("%s write: %s", mode, d)
		}
	}
	if d, _ := p.Decide(agent.ModeCode, "notes", `{"action":"append","id":"x","text":"y"}`); d != "allow" {
		t.Fatalf("act write: %s", d)
	}
}
