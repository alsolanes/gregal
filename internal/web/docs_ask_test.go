package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"gregal/internal/config"
	"gregal/internal/gdocs"
)

func TestDocAskToolOnlyTouchesTheOpenDoc(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	st, err := gdocs.OpenAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	open, _ := st.Create("Obert", "Hola", gdocs.AuthorUser)
	other, _ := st.Create("Un altre", "Secret", gdocs.AuthorUser)

	// L'id d'una crida no compta: sempre és el document obert.
	action, out, err := docAskTool(st, "s", open.ID, `{"action":"read","id":"`+other.ID+`"}`)
	if err != nil || action != "read" || !strings.Contains(out, "Hola") || strings.Contains(out, "Secret") {
		t.Fatalf("%q %q %v", action, out, err)
	}
	for _, a := range []string{"create", "list", "image"} {
		if _, _, err := docAskTool(st, "s", open.ID, `{"action":"`+a+`","title":"x","image":"/etc/passwd"}`); err == nil {
			t.Fatalf("%s hauria de fallar", a)
		}
	}
	if _, _, err := docAskTool(st, "s", open.ID, `{"action":"insert","md":"## Nou"}`); err != nil {
		t.Fatal(err)
	}
	d, _ := st.Get(open.ID)
	if !strings.Contains(d.Markdown(), "## Nou") {
		t.Fatalf("no s'ha inserit: %s", d.Markdown())
	}
}

func TestDocAskEditsTheDocument(t *testing.T) {
	var calls atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		var req struct {
			Messages []struct {
				Role    string `json:"role"`
				Content any    `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		if calls.Add(1) == 1 {
			// El primer pas veu el document al missatge de sistema.
			if len(req.Messages) == 0 || !strings.Contains(req.Messages[0].Content.(string), "Primer esborrany") {
				t.Errorf("el sistema no porta el document: %+v", req.Messages)
			}
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"","tool_calls":[{"id":"c1","type":"function","function":{"name":"doc","arguments":"{\"action\":\"insert\",\"md\":\"## Conclusions\\n\\nTot a punt.\"}"}}]}}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"He afegit les conclusions."}}]}`))
	}))
	defer provider.Close()

	s := backlogServer(t)
	s.cfg.Providers = map[string]config.Provider{"p": {BaseURL: provider.URL + "/v1"}}
	st, _ := gdocs.Open(s.cwd)
	d, err := st.Create("Informe", "Primer esborrany", gdocs.AuthorUser)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/docs/"+d.ID+"/ask", strings.NewReader(`{"message":"Afegeix unes conclusions","history":[{"role":"user","text":"hola"},{"role":"assistant","text":"Hola!"}]}`))
	req.SetPathValue("id", d.ID)
	s.handleDocAsk(rec, req)
	body := rec.Body.String()
	if !strings.Contains(body, "event: tool") || !strings.Contains(body, `"changed":1`) || !strings.Contains(body, "He afegit les conclusions.") {
		t.Fatalf("SSE inesperat:\n%s", body)
	}
	d, _ = st.Get(d.ID)
	if !strings.Contains(d.Markdown(), "## Conclusions") {
		t.Fatalf("el document no ha canviat: %s", d.Markdown())
	}

	if !strings.Contains(body, "event: undo") || s.docUndo == nil {
		t.Fatal("missing undo point")
	}
	undo := func(token string) int {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/docs/"+d.ID+"/undo", strings.NewReader(`{"token":"`+token+`"}`))
		req.SetPathValue("id", d.ID)
		s.handleDocUndo(rec, req)
		return rec.Code
	}
	token := s.docUndo.token
	if undo("wrong") != 409 || undo(token) != 200 || undo(token) != 409 {
		t.Fatal("undo must be scoped and single-use")
	}
	restored, err := st.Get(d.ID)
	if err != nil || restored.Markdown() != "Primer esborrany" || restored.Version <= d.Version {
		t.Fatal("bad restore", restored, err)
	}

	// Sense missatge, 400; un document que no hi és, 404.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/docs/"+d.ID+"/ask", strings.NewReader(`{"message":"  "}`))
	req.SetPathValue("id", d.ID)
	s.handleDocAsk(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missatge buit: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/docs/zzz/ask", strings.NewReader(`{"message":"hola"}`))
	req.SetPathValue("id", "zzz")
	s.handleDocAsk(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("document que no hi és: %d", rec.Code)
	}
}

func TestDocsPhotoOrigins(t *testing.T) {
	for _, host := range []string{"upload.wikimedia.org", "thumb.wikimedia.org"} {
		if !docPhotoURL("https://" + host + "/wikipedia/commons/thumb/a/a1/img.jpg") {
			t.Fatal(host)
		}
	}
	for _, raw := range []string{"https://example.com/wikipedia/commons/example.png", "https://upload.wikimedia.org/other", "https://upload.wikimedia.org/wikipedia/commons/../example", "http://thumb.wikimedia.org/wikipedia/commons/a"} {
		if docPhotoURL(raw) {
			t.Fatal(raw)
		}
	}
}

func TestDocsUndoRespectsLaterEdits(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	st, err := gdocs.OpenAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	start, err := st.CreateSheet("Budget", "Costs", gdocs.AuthorUser)
	if err != nil {
		t.Fatal(err)
	}
	id := start.Blocks[0].ID
	changed, err := st.SetCells(start.ID, id, map[string]string{"A1": "9"}, gdocs.AuthorAgent, start.Version)
	if err != nil {
		t.Fatal(err)
	}
	manual, err := st.SetCells(start.ID, id, map[string]string{"B2": "23"}, gdocs.AuthorUser, changed.Version)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = st.RestoreEdit(start, changed.Version); err != gdocs.ErrNewerVersion {
		t.Fatal("stale restore", err)
	}
	current, _ := st.Get(start.ID)
	if current.Version != manual.Version || current.Blocks[0].Cells["B2"] != "23" {
		t.Fatal("lost edit")
	}
}

func TestDeckPaletteChangesAreLocalAndReversible(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	st, err := gdocs.OpenAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	d, err := st.CreateDeck("Estiu")
	if err != nil {
		t.Fatal(err)
	}
	ch, stop := st.Watch(d.ID)
	defer stop()
	if _, err = docTheme(st, d.ID, `{"style":"editorial","label":"Estiu a la mar","accent":"#ff5522","dark":"012345"}`); err != nil {
		t.Fatal(err)
	}
	first, _ := st.Get(d.ID)
	p := gdocs.ThemeOf(first.Theme)
	checkSummerPalette(t, first.Theme)
	select {
	case c := <-ch:
		if c.Op != "theme" || c.Theme != first.Theme {
			t.Fatal(c)
		}
	default:
		t.Fatal("no theme update")
	}
	if _, err = docTheme(st, d.ID, `{"accent":"invalid"}`); err == nil {
		t.Fatal("invalid color accepted")
	}
	if _, err = docTheme(st, d.ID, `{"accent":"#AA3300"}`); err != nil {
		t.Fatal(err)
	}
	second, _ := st.Get(d.ID)
	q := gdocs.ThemeOf(second.Theme)
	if q.Dark != p.Dark || q.Accent != "AA3300" || q.Label != p.Label || q.BodyFont != p.BodyFont {
		t.Fatal(q)
	}
	restored, err := st.RestoreEdit(first, second.Version)
	if err != nil || restored.Theme != first.Theme {
		t.Fatal("undo", err)
	}
}

func TestPhotoSubject(t *testing.T) {
	for _, c := range []struct {
		title, subject string
		want           bool
	}{
		{"Costa_Brava,_Catalunya.jpg", "Costa Brava", true},
		{"Panoràmica de Cadaqués", "cadaques", true},
		{"Coast of Malta", "Costa Brava", false},
		{"Malta", "Mal", false},
		{"Waves", "", true},
	} {
		if photoMatches(c.title, c.subject) != c.want {
			t.Error(c)
		}
	}
}

func checkSummerPalette(t *testing.T, name string) {
	t.Helper()
	p := gdocs.ThemeOf(name)
	if p.Label != "Estiu a la mar" || p.Accent != "FF5522" || p.Dark != "012345" || p.HeadingFont != "Georgia" {
		t.Fatalf("palette: %#v", p)
	}
}
