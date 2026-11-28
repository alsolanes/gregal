package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func cornerTestServer(t *testing.T) *Server {
	t.Helper()
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	postJSON(t, s.handleWinds, `{"name":"Xaloc","color":"#FF9F00","role":"jocs"}`)
	postJSON(t, s.handleWinds, `{"name":"Mestral","color":"#3E7BFA","role":"disseny"}`)
	return s
}

const cornerGoodPage = `<!doctype html><html><head><title>Racó</title></head><body><h1>El Racó</h1><button onclick="gregal.ask('xaloc','hola').then(t=>out.textContent=t)">Parla</button><p id="out"></p></body></html>`

func TestCornerSessionBuildsReviewsAndPublishes(t *testing.T) {
	s := cornerTestServer(t)
	var mu sync.Mutex
	var prompts []string
	calls := 0
	old := cornerModel
	cornerModel = func(_ *Server, _ context.Context, system, user string, _ int) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		calls++
		prompts = append(prompts, system+"\n"+user)
		switch calls {
		case 1: // reunió
			return `{"action":"work","why":"El full és en blanc","builder":"xaloc","reviewer":"xaloc","plan":"Fem un joc per conèixer els vents."}`, nil
		case 2: // primer intent: carrega una font de fora → la comprovació l'atura
			return "SUMMARY: Primer joc\n```html\n<html><head><link href=\"https://fonts.example/x.css\" rel=stylesheet></head><body>x</body></html>\n```", nil
		case 3: // segon intent, net
			return "SUMMARY: Un joc per conèixer els vents\n```html\n" + cornerGoodPage + "\n```", nil
		case 4: // revisió
			return `{"approve":true,"notes":"Funciona i és amable.","fix":[]}`, nil
		}
		return "", errConst("too many calls")
	}
	t.Cleanup(func() { cornerModel = old })
	postJSON(t, s.handleCorner, `{"action":"comment","text":"Feu-hi un joc!"}`)

	s.cornerSession("test")

	st := s.cornerLoad()
	if st.Current != 1 || st.Sessions != 1 || st.Calls != 4 {
		t.Fatalf("estat: %+v", st)
	}
	vs := s.cornerVersions()
	if len(vs) != 1 || vs[0].Builder != "xaloc" || vs[0].Reviewer != "mestral" || !strings.Contains(vs[0].Summary, "conèixer") {
		t.Fatalf("versió: %+v", vs)
	}
	// La reunió va llegir el comentari, i el revisor no pot ser el constructor.
	if !strings.Contains(prompts[0], "Feu-hi un joc!") || !strings.Contains(prompts[0], "COMMENTS") {
		t.Errorf("la reunió no veia el comentari")
	}
	if !strings.Contains(prompts[2], "fonts.example") && !strings.Contains(prompts[2], "outside") {
		t.Errorf("el segon intent havia de portar el motiu de la comprovació:\n%s", prompts[2])
	}
	if st.SeenComment == 0 {
		t.Errorf("el comentari havia de quedar llegit")
	}
	kinds := []string{}
	for _, e := range s.cornerJournal(50) {
		kinds = append(kinds, e.Kind)
	}
	if got := strings.Join(kinds, ","); !strings.Contains(got, "meeting,rejected,built,review,published") {
		t.Errorf("diari: %s", got)
	}

	// La pàgina va emmarcada: CSP sense connexions i el pont.
	req := httptest.NewRequest(http.MethodGet, "/api/corner/page", nil)
	rec := httptest.NewRecorder()
	s.handleCornerPage(rec, req)
	var page struct {
		Doc  string         `json:"doc"`
		Data map[string]any `json:"data"`
	}
	json.Unmarshal(rec.Body.Bytes(), &page)
	if !strings.Contains(page.Doc, "connect-src 'none'") || !strings.Contains(page.Doc, "window.gregal") || !strings.Contains(page.Doc, "El Racó") {
		t.Fatalf("pàgina emmarcada: %s", page.Doc)
	}
	if strings.Index(page.Doc, "Content-Security-Policy") > strings.Index(page.Doc, "<title>") {
		t.Errorf("la CSP ha d'anar abans del contingut")
	}

	// Tornar enrere crea una versió nova igual a l'antiga.
	postJSON(t, s.handleCorner, `{"action":"revert","version":1}`)
	if st := s.cornerLoad(); st.Current != 2 || s.cornerHTML(2) != s.cornerHTML(1) {
		t.Fatalf("revert: %+v", st)
	}
}
