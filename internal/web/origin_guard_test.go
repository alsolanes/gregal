package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gregal/internal/mcp"
)

// guardaReq fa una petició contra el handler sencer amb el Host i les
// capçaleres que posaria un navegador.
func guardaReq(t *testing.T, s *Server, method, path, host string, hdr map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(`{"cmd":"echo no-hauria-de-córrer"}`))
	req.Host = host
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, req)
	return w
}

// Una pàgina d'un altre lloc no pot fer córrer ordres al backend local sense
// clau: és el POST «simple» (text/plain, sense preflight) que qualsevol web
// pot enviar a 127.0.0.1.
func TestForeignPageCannotReachTheLocalAPI(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	t.Setenv("GREGAL_PUBLIC_URL", "")
	t.Setenv("GREGAL_ALLOWED_HOSTS", "")
	s := testHubWithUsers(t).def
	const host = "127.0.0.1:8097"

	foreign := []map[string]string{
		{"Origin": "https://evil.example", "Sec-Fetch-Site": "cross-site", "Content-Type": "text/plain"},
		{"Origin": "https://evil.example", "Content-Type": "text/plain"}, // navegador sense Sec-Fetch-Site
		{"Origin": "null", "Sec-Fetch-Site": "cross-site"},               // pàgina aïllada (sandbox), fitxer local
		{"Origin": "null"}, //
		{"Origin": "http://localhost:3000", "Sec-Fetch-Site": "same-site"},       // una altra app local
		{"Origin": "http://127.0.0.1:3000"},                                      // mateix nom, un altre port
		{"Sec-Fetch-Site": "cross-site"},                                         // <img>, <form> GET: sense Origin
		{"Sec-Fetch-Site": "same-site"},                                          //
		{"Origin": "http://127.0.0.1:8097.evil.example"},                         // prefix enganyós
		{"Origin": "https://evil.example", "X-Forwarded-Host": "gregal.example"}, // el proxy diu un altre nom
		{"Origin": "file://", "Sec-Fetch-Site": "cross-site"},                    //
		{"Origin": "https://evil.example", "Sec-Fetch-Site": "cross-site", "Authorization": "Bearer x"},
	}
	for _, method := range []string{http.MethodPost, http.MethodGet} {
		for _, h := range foreign {
			path := "/api/exec"
			if method == http.MethodGet {
				path = "/api/state"
			}
			if w := guardaReq(t, s, method, path, host, h); w.Code != http.StatusForbidden {
				t.Errorf("%s %s amb %v: vull 403, tinc %d %s", method, path, h, w.Code, w.Body.String())
			}
		}
	}
}

// La web pròpia, l'extensió de Chrome i els clients que no són navegadors
// continuen entrant.
func TestOwnPageAndNativeClientsStillReachTheAPI(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	t.Setenv("GREGAL_PUBLIC_URL", "")
	t.Setenv("GREGAL_ALLOWED_HOSTS", "")
	s := testHubWithUsers(t).def
	own := []struct {
		host string
		hdr  map[string]string
	}{
		{"127.0.0.1:8097", nil}, // Android, TUI, VS Code, curl
		{"127.0.0.1:8097", map[string]string{"Origin": "http://127.0.0.1:8097", "Sec-Fetch-Site": "same-origin"}},
		{"127.0.0.1:8097", map[string]string{"Origin": "http://127.0.0.1:8097"}},
		{"localhost:8097", map[string]string{"Origin": "http://localhost:8097"}},
		{"LOCALHOST:8097", map[string]string{"Origin": "http://localhost:8097"}},
		{"[::1]:8097", map[string]string{"Origin": "http://[::1]:8097"}},
		{"gregal.localhost:8097", map[string]string{"Sec-Fetch-Site": "same-origin"}},
		{"127.0.0.1:8097", map[string]string{"Sec-Fetch-Site": "none"}}, // adreça escrita a mà, enllaç obert des d'una app
		{"127.0.0.1:8097", map[string]string{"Origin": "chrome-extension://abcdefghijklmnop", "Sec-Fetch-Site": "cross-site"}},
		{"127.0.0.1:8097", map[string]string{"Origin": "chrome-extension://abcdefghijklmnop", "Sec-Fetch-Site": "none"}},
	}
	for _, c := range own {
		if w := guardaReq(t, s, http.MethodGet, "/api/state", c.host, c.hdr); w.Code != http.StatusOK {
			t.Errorf("GET /api/state amb Host %q i %v: vull 200, tinc %d %s", c.host, c.hdr, w.Code, w.Body.String())
		}
	}
}

// DNS rebinding: la pàgina de l'atacant passa a ser «mateix origen» per al
// navegador, però el Host que arriba és el seu. Sense clau, només es respon
// als noms d'aquesta màquina, a qualsevol ruta.
func TestKeylessServerOnlyAnswersToItsOwnHostNames(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	t.Setenv("GREGAL_PUBLIC_URL", "")
	t.Setenv("GREGAL_ALLOWED_HOSTS", "")
	s := testHubWithUsers(t).def
	rebind := map[string]string{"Origin": "http://evil.example:8097", "Sec-Fetch-Site": "same-origin"}
	for _, path := range []string{"/api/exec", "/api/state", "/", "/app/md.js"} {
		for _, host := range []string{"evil.example:8097", "evil.example", "127.0.0.1.evil.example:8097", "localhost.evil.example", "192.168.1.20:8097", ""} {
			if w := guardaReq(t, s, http.MethodPost, path, host, rebind); w.Code != http.StatusForbidden {
				t.Errorf("POST %s amb Host %q: vull 403, tinc %d", path, host, w.Code)
			}
		}
	}

	// Darrere d'un proxy amb nom públic, l'administrador el declara.
	t.Setenv("GREGAL_PUBLIC_URL", "https://gregal.example")
	if w := guardaReq(t, s, http.MethodGet, "/api/state", "gregal.example", map[string]string{"Origin": "https://gregal.example", "Sec-Fetch-Site": "same-origin"}); w.Code != http.StatusOK {
		t.Errorf("host de GREGAL_PUBLIC_URL: vull 200, tinc %d %s", w.Code, w.Body.String())
	}
	if w := guardaReq(t, s, http.MethodGet, "/api/state", "evil.example", nil); w.Code != http.StatusForbidden {
		t.Errorf("un altre host amb GREGAL_PUBLIC_URL posat: vull 403, tinc %d", w.Code)
	}
	t.Setenv("GREGAL_PUBLIC_URL", "")
	t.Setenv("GREGAL_ALLOWED_HOSTS", "casa.example, altre.example:9000")
	for host, want := range map[string]int{"casa.example:8097": 200, "altre.example:9000": 200, "altre.example:8097": 403} {
		if w := guardaReq(t, s, http.MethodGet, "/api/state", host, nil); w.Code != want {
			t.Errorf("GREGAL_ALLOWED_HOSTS, Host %q: vull %d, tinc %d", host, want, w.Code)
		}
	}
}

// Amb clau el Host és lliure (s'hi entra per IP de la xarxa o per un nom
// públic), però l'origen es continua mirant: ni el login queda a l'abast
// d'una pàgina aliena.
func TestGuardWithAKeyChecksOriginButNotHost(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	t.Setenv("GREGAL_PUBLIC_URL", "")
	t.Setenv("GREGAL_ALLOWED_HOSTS", "")
	s := testHubWithUsers(t).def
	s.SetToken("clau-de-prova")
	auth := func(extra map[string]string) map[string]string {
		h := map[string]string{"Authorization": "Bearer clau-de-prova"}
		for k, v := range extra {
			h[k] = v
		}
		return h
	}
	ok := []struct {
		host string
		hdr  map[string]string
	}{
		{"192.168.1.20:8097", auth(nil)},
		{"192.168.1.20:8097", auth(map[string]string{"Origin": "http://192.168.1.20:8097"})}, // http de la xarxa: sense Sec-Fetch-Site
		{"gregal.example", auth(map[string]string{"Origin": "https://gregal.example", "Sec-Fetch-Site": "same-origin"})},
		{"gregal.example:443", auth(map[string]string{"Origin": "https://gregal.example"})},
		// Proxy que reescriu el Host: el navegador diu same-origin, o el proxy passa el nom de fora.
		{"127.0.0.1:8097", auth(map[string]string{"Origin": "https://gregal.example", "Sec-Fetch-Site": "same-origin"})},
		{"127.0.0.1:8097", auth(map[string]string{"Origin": "https://gregal.example", "X-Forwarded-Host": "gregal.example"})},
	}
	for _, c := range ok {
		if w := guardaReq(t, s, http.MethodGet, "/api/state", c.host, c.hdr); w.Code != http.StatusOK {
			t.Errorf("amb clau, Host %q i %v: vull 200, tinc %d %s", c.host, c.hdr, w.Code, w.Body.String())
		}
	}
	if w := guardaReq(t, s, http.MethodGet, "/api/state", "192.168.1.20:8097", nil); w.Code != http.StatusUnauthorized {
		t.Errorf("sense clau: vull 401, tinc %d", w.Code)
	}
	for _, path := range []string{"/api/login", "/api/state"} {
		if w := guardaReq(t, s, http.MethodPost, path, "gregal.example", auth(map[string]string{"Origin": "https://evil.example", "Sec-Fetch-Site": "cross-site"})); w.Code != http.StatusForbidden {
			t.Errorf("POST %s des d'un altre lloc: vull 403, tinc %d", path, w.Code)
		}
	}
}

// El retorn de l'OAuth ve del proveïdor i el websocket de l'extensió ja mira
// l'origen pel seu compte: la guarda no els toca. Les pàgines i els fitxers
// estàtics tampoc: s'hi arriba amb un enllaç des de qualsevol lloc.
func TestGuardLeavesCallbacksAndPagesAlone(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	t.Setenv("GREGAL_PUBLIC_URL", "")
	t.Setenv("GREGAL_ALLOWED_HOSTS", "")
	s := testHubWithUsers(t).def
	cross := map[string]string{"Sec-Fetch-Site": "cross-site", "Origin": "https://accounts.example"}
	for _, path := range []string{mcp.OAuthCallbackPath, "/", "/vents/", "/app/md.js"} {
		if w := guardaReq(t, s, http.MethodGet, path, "127.0.0.1:8097", cross); w.Code == http.StatusForbidden {
			t.Errorf("GET %s des d'un altre lloc: no ha de ser 403 (%s)", path, w.Body.String())
		}
	}
	// El websocket no es pot provar amb un ResponseRecorder (no és Hijacker).
	if !origenExempt(browserExtensionPath) || origenExempt(browserExtensionPath+"/status") {
		t.Error("només el websocket de l'extensió queda fora de la guarda, no el seu /status")
	}
	// El webhook de GitHub és servidor a servidor i porta la seva signatura.
	if !origenExempt(githubWebhookPath) {
		t.Error("el webhook de GitHub queda fora de la guarda d'origen")
	}
}

// Les webs amb nom d'un domini de publicació (<nom>.<domini>) arriben pel seu
// Host: un servidor sense clau les continua servint, però un altre nom no.
func TestKeylessGuardLetsNamedWebHostsThrough(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	t.Setenv("GREGAL_PUBLIC_URL", "")
	t.Setenv("GREGAL_ALLOWED_HOSTS", "")
	t.Setenv("GREGAL_PUBLISH_DOMAIN", "webs.example")
	h := testHubWithUsers(t)
	for host, want := range map[string]bool{
		"joc.webs.example":         true,
		"joc.preview.webs.example": true,
		"joc.lan.webs.example:80":  true,
		"webs.example.evil.test":   false,
		"evil.test":                false,
		"a.b.c.webs.example":       false,
	} {
		if got := h.hostPermes(host); got != want {
			t.Errorf("hostPermes(%q) = %v, vull %v", host, got, want)
		}
	}
	// I una petició a l'API pel nom d'una web no hi arriba mai: la serveix
	// webHosts com a web (i, si no existeix, 404), no el handler de l'API.
	if w := guardaReq(t, h.def, http.MethodPost, "/api/exec", "joc.webs.example", nil); w.Code == http.StatusOK {
		t.Errorf("POST /api/exec pel host d'una web: %d %s", w.Code, w.Body.String())
	}
}

// Amb identitat delegada (pot ser una galeta de sessió) la guarda és el que
// para el CSRF.
func TestIdentityHandlerRefusesForeignOrigins(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	t.Setenv("GREGAL_PUBLIC_URL", "")
	t.Setenv("GREGAL_ALLOWED_HOSTS", "")
	s := testHubWithUsers(t).def
	h := s.HandlerWithIdentity(func(*http.Request) (*User, error) { return &User{Name: "anna", Admin: true}, nil })
	do := func(hdr map[string]string) int {
		req := httptest.NewRequest(http.MethodGet, "/api/state", nil)
		req.Host = "intranet.example"
		for k, v := range hdr {
			req.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w.Code
	}
	if c := do(map[string]string{"Origin": "https://intranet.example", "Sec-Fetch-Site": "same-origin"}); c != http.StatusOK {
		t.Errorf("pàgina pròpia: vull 200, tinc %d", c)
	}
	if c := do(map[string]string{"Origin": "https://evil.example", "Sec-Fetch-Site": "cross-site"}); c != http.StatusForbidden {
		t.Errorf("pàgina aliena: vull 403, tinc %d", c)
	}
}
