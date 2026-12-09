package web

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"rsc.io/qr"
)

// L'enllaç d'invitació porta el servidor i el codi, i el QR és el mateix enllaç.
func TestInvitationLinkCarriesServerAndCodeAndQR(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	t.Setenv("GREGAL_ACCOUNTS_DIR", t.TempDir()+"/accounts")
	t.Setenv("GREGAL_PUBLIC_URL", "")
	h := testHubWithUsers(t)
	s := h.def
	s.SetToken("admin-secret")
	invite := func(body string) map[string]any {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/server/invitations", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer admin-secret")
		req.Host = "192.168.1.20:8097"
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, req)
		if w.Code != 200 {
			t.Fatalf("invitation: %d %s", w.Code, w.Body.String())
		}
		var out map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}

	// L'adreça per on el client veu el servidor.
	out := invite(`{"server":"https://gregal.example.org/"}`)
	code, _ := out["code"].(string)
	if len(code) != 32 {
		t.Fatalf("code: %v", out)
	}
	if out["link"] != "https://gregal.example.org/invite#"+code {
		t.Fatalf("link: %v", out["link"])
	}
	rows, _ := out["qr"].([]any)
	want, err := qr.Encode("https://gregal.example.org/invite#"+code, qr.M)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != want.Size {
		t.Fatalf("qr: %d rows, want %d", len(rows), want.Size)
	}
	for y, r := range rows {
		row, _ := r.(string)
		for x := 0; x < want.Size; x++ {
			if (row[x] == '1') != want.Black(x, y) {
				t.Fatalf("qr module %d,%d differs", x, y)
			}
		}
	}
	// Sense adreça del client, la de la petició; una adreça estranya no s'hi posa.
	if l := invite(``)["link"].(string); !strings.HasPrefix(l, "http://192.168.1.20:8097/invite#") {
		t.Fatalf("request link: %s", l)
	}
	if l := invite(`{"server":"https://carla@evil.example/x?y"}`)["link"].(string); !strings.HasPrefix(l, "http://192.168.1.20:8097/invite#") {
		t.Fatalf("a bad server must not be used: %s", l)
	}
	// Amb adreça pública, aquesta mana.
	t.Setenv("GREGAL_PUBLIC_URL", "https://gregal.example.org")
	if l := invite(`{"server":"http://192.168.1.20:8097"}`)["link"].(string); !strings.HasPrefix(l, "https://gregal.example.org/invite#") {
		t.Fatalf("public link: %s", l)
	}
	// El codi de l'enllaç continua sent d'un sol ús i desat només com a hash.
	reg := func(c string) int {
		req := httptest.NewRequest(http.MethodPost, "/api/register", strings.NewReader(`{"code":"`+c+`","name":"carla","password":"12345678"}`))
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, req)
		return w.Code
	}
	if c := reg(code); c != 200 {
		t.Fatalf("register with the link's code: %d", c)
	}
	if c := reg(code); c == 200 {
		t.Fatal("an invitation code works only once")
	}
}

// La pàgina de l'enllaç s'obre sense token i no porta cap codi: el codi és al fragment.
func TestInvitePageOpensWithoutTokenAndHasNoCode(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	t.Setenv("GREGAL_ACCOUNTS_DIR", t.TempDir()+"/accounts")
	h := testHubWithUsers(t)
	s := h.def
	s.SetToken("admin-secret")
	req := httptest.NewRequest(http.MethodGet, "/invite", nil)
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("/invite: %d", w.Code)
	}
	body, _ := io.ReadAll(w.Body)
	page := string(body)
	for _, want := range []string{"intent://invite?", "scheme=gregal", "/api/register", "location.hash", "releases/latest"} {
		if !strings.Contains(page, want) {
			t.Fatalf("the invite page lacks %q", want)
		}
	}
	if !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") || w.Header().Get("Referrer-Policy") != "no-referrer" {
		t.Fatalf("headers: %v", w.Header())
	}
}
