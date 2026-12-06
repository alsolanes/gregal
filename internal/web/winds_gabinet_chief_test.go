package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Una rotllana feta amb els teus vents pot tenir cap de gabinet i deixar de
// tenir-ne; mentrestant, el que hi escrius ho rep el cap.
func TestGabinetChiefJoinsAndLeavesAnyRotllana(t *testing.T) {
	s := gabinetTestServer(t)
	f := &gabinetFake{plans: []string{`{"mode":"answer","answer":"Sóc el cap: ho tinc."}`}}
	f.install(t)
	rot, err := s.saveRotllana(Rotllana{Name: "Sopar", Members: []string{"llevantada"}})
	if err != nil {
		t.Fatal(err)
	}
	if rec := postJSON(t, s.handleGabinet, `{"rotllana":"no-hi-és","chief":true}`); rec.Code != http.StatusNotFound {
		t.Fatalf("rotllana desconeguda: %d", rec.Code)
	}
	rec := postJSON(t, s.handleGabinet, `{"rotllana":"`+rot.ID+`","chief":true}`)
	var out struct {
		Rotllana Rotllana      `json:"rotllana"`
		Gabinet  *gabinetState `json:"gabinet"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || rec.Code != 200 {
		t.Fatalf("posa el cap: %d %s", rec.Code, rec.Body.String())
	}
	if out.Gabinet == nil || !containsString(out.Rotllana.Members, gregalWindID) || !containsString(out.Rotllana.Members, "llevantada") {
		t.Fatalf("el cap entra al fil i els vents s'hi queden: %+v", out)
	}
	chat := postJSON(t, s.handleRotllanaChat, `{"rotllana":"`+rot.ID+`","message":"organitza el sopar"}`)
	if chat.Code != 200 || !strings.Contains(chat.Body.String(), "Sóc el cap") {
		t.Fatalf("amb cap, respon el cap: %d %s", chat.Code, chat.Body.String())
	}
	if rec := postJSON(t, s.handleGabinet, `{"rotllana":"`+rot.ID+`","chief":false}`); rec.Code != 200 || strings.Contains(rec.Body.String(), `"gabinet"`) {
		t.Fatalf("treu el cap: %d %s", rec.Code, rec.Body.String())
	}
	get := httptest.NewRecorder()
	s.handleGabinet(get, httptest.NewRequest(http.MethodGet, "/api/winds/gabinet?rotllana="+rot.ID, nil))
	if get.Code != http.StatusNotFound {
		t.Fatalf("sense cap ja no és un fil del cap: %d", get.Code)
	}
	if _, ok := s.rotllanaByID(rot.ID); !ok || !strings.Contains(strings.Join(s.gabinetHistoryText(rot), "\n"), "Sóc el cap") {
		t.Fatal("la rotllana i el que s'hi va dir s'hi queden")
	}
}

func (s *Server) gabinetHistoryText(rot Rotllana) []string {
	var out []string
	for _, m := range s.gabinetHistory(rot) {
		out = append(out, m.Content)
	}
	return out
}
