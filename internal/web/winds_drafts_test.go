package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gregal/internal/companion"
)

func TestWindDraftHasAccountAndCreationScope(t *testing.T) {
	s, _ := companionTestServer(t)
	w, err := s.winds.Save(companion.Wind{Name: "Iris", Persona: "PROFILE-PRIVATE"})
	if err != nil {
		t.Fatal(err)
	}
	get := func(u *User) string {
		t.Helper()
		r := httptest.NewRequest(http.MethodGet, "/api/winds", nil)
		if u != nil {
			r = r.WithContext(context.WithValue(r.Context(), ctxKeyUser{}, u))
		}
		rec := httptest.NewRecorder()
		s.handleWinds(rec, r)
		var data struct {
			DraftScope string
			Winds      []struct{ ID, Created string }
		}
		if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &data) != nil || strings.Contains(rec.Body.String(), "PRIVATE") {
			t.Fatal("roster must not include private data")
		}
		for _, row := range data.Winds {
			if row.ID == w.ID && row.Created != "" && row.Created == w.Created {
				return data.DraftScope
			}
		}
		t.Fatal("missing creation time")
		return ""
	}
	user := &User{Name: "OWNER-PRIVATE-a", Home: "/home/PRIVATE-a"}
	a := get(user)
	if get(nil) != "local" || a == "" || a == "local" || a != get(user) || a == get(&User{Name: "OWNER-PRIVATE-b", Home: user.Home}) {
		t.Fatal("unstable account boundary")
	}
}
