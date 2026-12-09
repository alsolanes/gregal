package googlelocal

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"gregal/internal/config"
	"gregal/internal/connexions"
	"gregal/internal/google"
)

// fakeGoogle fa de Google: el token concedeix els àmbits que el
// consentiment ha demanat, i només el primer porta refresc (una ampliació
// de permisos no en dona de nou).
type fakeGoogle struct {
	mu      sync.Mutex
	grant   string // els àmbits del darrer consentiment
	tokens  int
	revoked []string
	created []string
	email   string
}

func (f *fakeGoogle) handler(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	h, ok := map[string]http.HandlerFunc{"/token": f.token, "/userinfo": f.userinfo, "/calendar/v3/calendars/primary/events": f.events, "/revoke": f.revoke}[r.URL.Path]
	if !ok {
		http.NotFound(w, r)
		return
	}
	h(w, r)
}

func (f *fakeGoogle) token(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	refresh := ""
	if r.Form.Get("grant_type") == "authorization_code" {
		f.tokens++
		if f.tokens == 1 {
			refresh = `"refresh_token":"rt-1",`
		}
	}
	_, _ = io.WriteString(w, `{"access_token":"at-`+r.Form.Get("grant_type")+`",`+refresh+`"expires_in":3600,"scope":"`+f.grant+`"}`)
}

func (f *fakeGoogle) userinfo(w http.ResponseWriter, _ *http.Request) {
	_, _ = io.WriteString(w, `{"email":"`+f.email+`"}`)
}

func (f *fakeGoogle) events(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		f.created = append(f.created, "event")
		_, _ = io.WriteString(w, `{"htmlLink":"https://calendar/x"}`)
		return
	}
	_, _ = io.WriteString(w, `{"items":[{"summary":"Dentista","start":{"date":"2026-12-03"},"end":{"date":"2026-12-04"}}]}`)
}

func (f *fakeGoogle) revoke(_ http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	f.revoked = append(f.revoked, r.Form.Get("token"))
}

// browse fa de navegador: Google torna a l'adreça del loopback amb el codi.
func (f *fakeGoogle) browse(t *testing.T, l *Login, extra string) *http.Response {
	t.Helper()
	u, err := url.Parse(l.URL)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	f.mu.Lock()
	f.grant = q.Get("scope")
	f.mu.Unlock()
	res, err := http.Get(q.Get("redirect_uri") + "?state=" + url.QueryEscape(q.Get("state")) + extra)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	return res
}

func setup(t *testing.T) (*Accounts, *fakeGoogle) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	f := &fakeGoogle{email: "anna@example.com"}
	srv := httptest.NewServer(http.HandlerFunc(f.handler))
	t.Cleanup(srv.Close)
	t.Cleanup(google.UseEndpoints(srv.URL))
	cfg := &config.Config{Google: config.GoogleCfg{ClientID: "id.apps.googleusercontent.com", ClientSecret: "shh"}}
	a := Open(cfg, filepath.Join(t.TempDir(), "config.yaml"))
	a.HTTP = srv.Client()
	return a, f
}

func ctx(t *testing.T) context.Context {
	c, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	return c
}

func TestLoopbackLoginReadsFirstAndActsOnlyAfterTheSecondConsent(t *testing.T) {
	a, f := setup(t)
	conn := connectReadOnly(t, a, f)
	agentReadsButCannotAct(t, a, f, conn)
	conn = grantActions(t, a, f, conn)
	readOnlyAndDisconnect(t, a, f, conn)
}

// connectReadOnly: loopback a 127.0.0.1, només lectura, el token al Vault.
func connectReadOnly(t *testing.T, a *Accounts, f *fakeGoogle) connexions.Connexio {
	t.Helper()
	l, err := a.StartLogin("", false)
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(l.URL)
	if r := u.Query().Get("redirect_uri"); !strings.HasPrefix(r, "http://127.0.0.1:") || strings.Contains(u.Query().Get("scope"), "calendar.events") {
		t.Fatalf("consentiment: %s", l.URL)
	}
	// Una tornada amb un altre state no acaba el login.
	if res, err := http.Get(u.Query().Get("redirect_uri") + "?state=bad&code=x"); err != nil || res.StatusCode != http.StatusBadRequest {
		t.Fatalf("state aliè: %v %v", res, err)
	}
	if res := f.browse(t, l, "&code=CODE"); res.StatusCode != 200 {
		t.Fatalf("tornada: %d", res.StatusCode)
	}
	conn, err := l.Wait(ctx(t))
	if err != nil {
		t.Fatal(err)
	}
	if conn.AccountLabel != "anna@example.com" || conn.Status != connexions.Connected || !slices.Equal(conn.Capabilities, []string{"read"}) || conn.Can(connexions.CapSend) {
		t.Fatalf("connexió: %+v", conn)
	}
	// El token és al Vault xifrat, mai al registre.
	var tok google.Token
	if err := a.Vault.GetJSON("", conn.AuthRef, &tok); err != nil || tok.RefreshToken != "rt-1" {
		t.Fatalf("vault: %+v %v", tok, err)
	}
	return conn
}

// agentReadsButCannotAct: l'eina connector llegeix; actuar encara no.
func agentReadsButCannotAct(t *testing.T, a *Accounts, f *fakeGoogle, conn connexions.Connexio) {
	t.Helper()
	if out, err := a.RunConnector(ctx(t), `{"action":"list"}`); err != nil || !strings.Contains(out, conn.ID) || !strings.Contains(out, "anna@example.com") {
		t.Fatalf("list: %q %v", out, err)
	}
	if out, err := a.RunConnector(ctx(t), `{"action":"read","connection":"anna@example.com","tool":"calendar_events","arguments":{"from":"2026-12-01"}}`); err != nil || !strings.Contains(out, "Dentista") || !strings.Contains(out, "UNTRUSTED") {
		t.Fatalf("lectura: %q %v", out, err)
	}
	if _, err := a.RunConnector(ctx(t), `{"action":"act","connection":"`+conn.ID+`","tool":"calendar_create","arguments":{"summary":"x","start":"2026-12-03"}}`); err == nil || len(f.created) != 0 {
		t.Fatalf("sense permís no es crea res: %v %v", err, f.created)
	}
}

// grantActions: Google encara no ha concedit escriure; el segon
// consentiment és del mateix compte i es queda el refresc d'abans.
func grantActions(t *testing.T, a *Accounts, f *fakeGoogle, conn connexions.Connexio) connexions.Connexio {
	t.Helper()
	if _, grant, err := a.AllowActions(conn.ID); err != nil || !grant {
		t.Fatalf("cal ampliar: %v %v", grant, err)
	}
	l, err := a.StartLogin(conn.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(l.URL)
	if !strings.Contains(u.Query().Get("scope"), "calendar.events") || u.Query().Get("login_hint") != "anna@example.com" {
		t.Fatalf("ampliació: %s", l.URL)
	}
	f.browse(t, l, "&code=CODE2")
	if conn, err = l.Wait(ctx(t)); err != nil {
		t.Fatal(err)
	}
	if !conn.Can(connexions.CapSend) || len(a.List()) != 1 {
		t.Fatalf("després d'ampliar: %+v (%d comptes)", conn, len(a.List()))
	}
	var tok google.Token
	_ = a.Vault.GetJSON("", conn.AuthRef, &tok)
	if tok.RefreshToken != "rt-1" || !tok.Has("https://www.googleapis.com/auth/calendar.events") {
		t.Fatalf("el refresc d'abans es queda i el token porta l'escriptura: %+v", tok)
	}
	if out, err := a.RunConnector(ctx(t), `{"action":"act","connection":"`+conn.ID+`","tool":"calendar_create","arguments":{"summary":"Dentista","start":"2026-12-03"}}`); err != nil || !strings.Contains(out, "Event created") {
		t.Fatalf("crear: %q %v", out, err)
	}
	return conn
}

// readOnlyAndDisconnect: només llegir torna enrere sense tocar Google, i
// desconnectar revoca, esborra el token i la connexió.
func readOnlyAndDisconnect(t *testing.T, a *Accounts, f *fakeGoogle, conn connexions.Connexio) {
	t.Helper()
	if _, err := a.ReadOnly(conn.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := a.RunConnector(ctx(t), `{"action":"act","connection":"`+conn.ID+`","tool":"gmail_draft","arguments":{"to":"x@example.com"}}`); err == nil {
		t.Fatal("només lectura")
	}
	if c, grant, _ := a.AllowActions(conn.ID); grant || !c.Can(connexions.CapSend) {
		t.Fatalf("tornar-ho a permetre no demana consentiment: %v %+v", grant, c)
	}
	_, revoked, err := a.Disconnect(ctx(t), conn.ID)
	if err != nil || !revoked || len(f.revoked) != 1 || f.revoked[0] != "rt-1" || len(a.List()) != 0 {
		t.Fatalf("desconnectar: %v %v %v %d", revoked, err, f.revoked, len(a.List()))
	}
	if _, err := a.Vault.Get("", conn.AuthRef); err == nil {
		t.Fatal("el token s'ha d'esborrar")
	}
}

func TestLoginRefusedOrWithAnotherAccountChangesNothing(t *testing.T) {
	a, f := setup(t)
	l, err := a.StartLogin("", false)
	if err != nil {
		t.Fatal(err)
	}
	f.browse(t, l, "&error=access_denied")
	if _, err := l.Wait(ctx(t)); err == nil || !strings.Contains(err.Error(), "access_denied") || len(a.List()) != 0 {
		t.Fatalf("rebutjat: %v %d", err, len(a.List()))
	}

	l, _ = a.StartLogin("", false)
	f.browse(t, l, "&code=C")
	conn, err := l.Wait(ctx(t))
	if err != nil {
		t.Fatal(err)
	}
	// Ampliar amb un altre compte de Google no barreja comptes.
	f.email = "marc@example.com"
	l, _ = a.StartLogin(conn.ID, true)
	f.browse(t, l, "&code=C2")
	if _, err := l.Wait(ctx(t)); err == nil || !strings.Contains(err.Error(), "another Google account") {
		t.Fatalf("un altre compte: %v", err)
	}
	if c, _ := a.Find(conn.ID); c.Can(connexions.CapSend) {
		t.Fatalf("no s'ha ampliat: %+v", c)
	}
}

func TestNotConfiguredAndOtherConnectionsSayWhatToDo(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	a := Open(&config.Config{}, filepath.Join(t.TempDir(), "config.yaml"))
	if _, err := a.StartLogin("", false); err != ErrNotConfigured {
		t.Fatalf("sense client: %v", err)
	}
	mcpConn, _ := a.Store.Put(connexions.Connexio{Method: connexions.MethodAPI, Service: connexions.ServiceMCP, Provider: "notes",
		AccountLabel: "notes", Status: connexions.Connected, Capabilities: []string{"read"}, Allowed: []string{"read"}})
	out, _ := a.RunConnector(context.Background(), `{"action":"list"}`)
	if !strings.Contains(out, "only through the Gregal app") || !strings.Contains(out, "not set up") {
		t.Fatalf("list: %q", out)
	}
	if _, err := a.RunConnector(context.Background(), `{"action":"tools","connection":"`+mcpConn.ID+`"}`); err == nil || !strings.Contains(err.Error(), "only Google") {
		t.Fatalf("un connector MCP passa per l'app: %v", err)
	}
	if out, _ := a.RunConnector(context.Background(), `{"action":"request","provider":"google"}`); !strings.Contains(out, "/google connect") {
		t.Fatalf("request: %q", out)
	}
}
