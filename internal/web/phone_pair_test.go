package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPhonePairingRequiresMatchingLocalConfirmation(t *testing.T) {
	const pc = "127.0.0.1:48901"
	const address = "192.168.3.8:8097"
	for _, answer := range []string{"deny", "allow"} {
		t.Run(answer, func(t *testing.T) {
			p := &phonePairing{address: address, token: "fixture-key"}
			panel := p.panel(pc, "/private/")
			local := func(action, origin, number string) *httptest.ResponseRecorder {
				r := httptest.NewRequest("POST", "http://"+pc+"/private/"+action, nil)
				r.Header.Set("X-Gregal-Panel", "1")
				r.Header.Set("Origin", origin)
				r.Header.Set("X-Gregal-Number", number)
				w := httptest.NewRecorder()
				panel.ServeHTTP(w, r)
				if strings.Contains(w.Body.String(), p.token) {
					t.Fatal("panel exposed server key")
				}
				return w
			}
			origin := "http://" + pc
			if local("new", "http://example.org", "").Code != 403 {
				t.Fatal("foreign origin accepted")
			}
			w := local("new", origin, "")
			var result struct{ Rows []string }
			if json.Unmarshal(w.Body.Bytes(), &result) != nil || len(result.Rows) == 0 {
				t.Fatal("no QR")
			}
			ticket := p.ticket
			exchange := func() *httptest.ResponseRecorder {
				body := fmt.Sprintf(`{"ticket":"%s","number":"123456"}`, ticket)
				r := httptest.NewRequest("POST", "http://"+address+"/phone-pair", strings.NewReader(body))
				r.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()
				p.exchange(w, r)
				return w
			}
			p.expires = time.Now().Add(-time.Second)
			if exchange().Code != 403 {
				t.Fatal("expired ticket accepted")
			}
			local("new", origin, "")
			ticket = p.ticket
			done := make(chan *httptest.ResponseRecorder, 1)
			go func() { done <- exchange() }()
			deadline := time.Now().Add(2 * time.Second)
			for !strings.Contains(local("status", origin, "").Body.String(), "123456") {
				if time.Now().After(deadline) {
					t.Fatal("phone never appeared")
				}
				time.Sleep(time.Millisecond)
			}
			if local("allow", origin, "654321").Code != 409 {
				t.Fatal("wrong number accepted")
			}
			if exchange().Code != 403 {
				t.Fatal("ticket reused")
			}
			if local(answer, origin, "123456").Code != 200 {
				t.Fatal("operator could not decide")
			}
			select {
			case response := <-done:
				if strings.Contains(response.Body.String(), p.token) != (answer == "allow") {
					t.Fatal("incorrect access decision")
				}
			case <-time.After(time.Second):
				t.Fatal("no answer")
			}
			if exchange().Code != 403 {
				t.Fatal("ticket reused after decision")
			}
		})
	}
}

func TestPhonePairingDisabledByDefault(t *testing.T) {
	s := goalTestServer(t)
	s.SetToken("fixture")
	for _, address := range []string{"0.0.0.0:8097", "127.0.0.1:8097", "203.0.113.1:8097"} {
		if _, stop, err := s.StartPhonePanel(address, "ca"); err == nil {
			stop()
			t.Fatal("accepted", address)
		}
	}
	mux := s.Handler()
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/phone-pair", nil))
	if strings.Contains(w.Body.String(), "fixture") || s.phone != nil {
		t.Fatal("ordinary server offered pairing")
	}
}
