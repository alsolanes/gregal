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
