package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"gregal/internal/llm"
)

// La llista de qui treballa inclou els torns que no ha començat qui pregunta: un fil qualsevol del vent amb un torn a
// mig fer, el torn directe del vent i el d'una rotllana.
func TestWindsWorkingSeesEveryTurn(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	postJSON(t, s.handleWinds, `{"name":"Mestral","color":"#7FB3E0","role":"El temps"}`)
	postJSON(t, s.handleWinds, `{"name":"Llebeig","color":"#E0B37F","role":"Les compres"}`)
	mestral, llebeig := windIDByName(t, s, "Mestral"), windIDByName(t, s, "Llebeig")

	got := func() windsWorkingReply {
		rec := httptest.NewRecorder()
		s.handleWindsWorking(rec, httptest.NewRequest(http.MethodGet, "/api/winds/working", nil))
		var out windsWorkingReply
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("JSON: %v (%s)", err, rec.Body.String())
		}
		return out
	}
	if g := got(); len(g.Winds) != 0 || len(g.Rotllanes) != 0 {
		t.Fatalf("ningú no treballa i diu %+v", g)
	}

	done := windInflightBegin(historyKey(s, "wind", "company-"+mestral+"-s1765400000"), llm.Message{Role: "user", Content: "hola"}, turnKey{})
	if g := got(); len(g.Winds) != 1 || g.Winds[0] != mestral {
		t.Fatalf("un fil secundari a mig torn: %+v", g)
	}
	done()

	created := postJSON(t, s.handleRotllanes, `{"name":"Casa","members":["`+mestral+`","`+llebeig+`"]}`)
	var group struct {
		Rotllana Rotllana `json:"rotllana"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &group); err != nil || group.Rotllana.ID == "" {
		t.Fatalf("rotllana: %s", created.Body.String())
	}
	_, end := s.beginWindTurn("wind", llebeig, context.Background())
	_, endRot := s.beginWindTurn("rotllana", group.Rotllana.ID, context.Background())
	if g := got(); len(g.Winds) != 1 || g.Winds[0] != llebeig || len(g.Rotllanes) != 1 || g.Rotllanes[0] != group.Rotllana.ID {
		t.Fatalf("torn directe i del grup: %+v", g)
	}
	end()
	endRot()
	if g := got(); len(g.Winds) != 0 || len(g.Rotllanes) != 0 {
		t.Fatalf("en acabar: %+v", g)
	}
}
