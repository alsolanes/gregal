package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"gregal/internal/config"
	"gregal/internal/gdocs"
)

func TestRephraseProtectsLiterals(t *testing.T) {
	for _, test := range []struct {
		a, b string
		ok   bool
	}{
		{"Costa 134,50 € i és a les 12:45.", "A les 12:45 per 134,50 €.", true},
		{"https://gregal.test/contacte", "Vegeu https://gregal.test/contacte.", true},
		{"Demà a les 18.00 h", "Demà a les 19.00 h", false},
		{"Anna@centre.cat", "anna@centre.cat", false},
		{"-15%", "+15%", false},
		{"Dimecres", "Dimecres 3", false},
		{"12 €", "12 $", false},
		{"Falta el 23", "Falta el 23 o el 23", false},
	} {
		if sameDetails(test.a, test.b) != test.ok {
			t.Fatal(test)
		}
	}
}

func TestDocRephraseSelectedOnly(t *testing.T) {
	s := backlogServer(t)
	st, _ := gdocs.Open(s.cwd)
	const original = "El tren surt a las 9 h."
	d, err := st.Create("Títol privat", original+"\n\nCodi privat AXZ", gdocs.AuthorUser)
	if err != nil {
		t.Fatal(err)
	}
	var count atomic.Int32
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var q struct {
			Tools    json.RawMessage `json:"tools"`
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
		}
		if json.NewDecoder(r.Body).Decode(&q) != nil || len(q.Messages) != 2 || len(q.Tools) > 0 ||
			strings.Contains(q.Messages[1].Content, "privat") || !strings.Contains(q.Messages[1].Content, original) {
			t.Errorf("wrong input: %+v", q)
		}
		text := "El tren surt a les 9 h."
		switch count.Add(1) {
		case 2:
			text = "El tren surt a les 10 h."
		case 3:
			if _, err := st.Replace(d.ID, d.Blocks[0].ID, "El tren ha sortit.", gdocs.AuthorUser, 1); err != nil {
				t.Error(err)
			}
		}
		if _, err := fmt.Fprintf(w, `{"choices":[{"message":{"content":%q,"role":"assistant"},"finish_reason":"stop"}]}`, text); err != nil {
			t.Error(err)
		}
	}))
	defer mock.Close()
	s.cfg.Providers["p"] = config.Provider{BaseURL: mock.URL + "/v1"}
	p, role, _ := s.sideRoleRef()
	target := docModelKey(p, role)
	post := func(key, quote, style string, want int) string {
		t.Helper()
		body := fmt.Sprintf(`{"target":%q,"block":%q,"base_version":1,"style":%q,"quote":%q}`, key, d.Blocks[0].ID, style, quote)
		rec := docReq(s, (*Server).handleDocRephrase, "POST", "/api/docs/x/rephrase", body, d.ID)
		if rec.Code != want {
			t.Fatalf("wanted %d got %d: %s", want, rec.Code, rec.Body.String())
		}
		return rec.Body.String()
	}
	post("other", original, "correct", 409)
	post(target, "Codi privat AXZ", "short", 409)
	post(target, original, "write", 400)
	if count.Load() != 0 {
		t.Fatal("failed validation must not call the model")
	}
	if out := post(target, original, "correct", 200); !strings.Contains(out, "a les 9 h.") {
		t.Fatal(out)
	}
	post(target, original, "formal", 422)
	if d, e := st.Get(d.ID); e != nil || d.Version != 1 || d.Blocks[0].MD != original || d.PendingSuggestions() != 0 {
		t.Fatal(e, d)
	}
	post(target, original, "short", 409)
	if count.Load() != 3 {
		t.Fatal(count.Load())
	}
}
