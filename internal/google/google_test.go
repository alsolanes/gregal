package google

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

var testCfg = Config{ClientID: "id.apps.googleusercontent.com", ClientSecret: "shh"}

func TestBeginAsksForOfflineAccessWithPKCE(t *testing.T) {
	if _, _, err := Begin(Config{}, "http://x/cb", BeginOpts{}); err != ErrNotConfigured {
		t.Fatalf("sense client: %v", err)
	}
	u, p, err := Begin(testCfg, "http://127.0.0.1:8097/api/mcp/oauth/callback", BeginOpts{})
	if err != nil {
		t.Fatal(err)
	}
	q, _ := url.ParseQuery(strings.SplitN(u, "?", 2)[1])
	for k, want := range map[string]string{"client_id": testCfg.ClientID, "access_type": "offline", "prompt": "consent",
		"code_challenge_method": "S256", "state": p.State, "redirect_uri": p.Redirect, "include_granted_scopes": "true"} {
		if q.Get(k) != want {
			t.Errorf("%s = %q, vull %q", k, q.Get(k), want)
		}
	}
	if q.Get("code_challenge") == "" || q.Get("code_challenge") == p.Verifier {
		t.Error("el challenge és el hash del verifier, mai el verifier")
	}
	// Consentiment gradual: en connectar, només lectura.
	scope := q.Get("scope")
	for _, want := range []string{"calendar.readonly", "gmail.readonly", "drive.readonly", "contacts.readonly"} {
		if !strings.Contains(scope, want) {
			t.Errorf("en connectar falta %s: %s", want, scope)
		}
	}
	if strings.Contains(scope, "gmail.compose") || strings.Contains(scope, "calendar.events") || p.Actions {
		t.Errorf("en connectar no es demana escriure: %s", scope)
	}
	// Permetre accions amplia el mateix compte amb els àmbits d'escriptura.
	u, p, _ = Begin(testCfg, "http://127.0.0.1:5000/", BeginOpts{Actions: true, LoginHint: "anna@example.com"})
	q, _ = url.ParseQuery(strings.SplitN(u, "?", 2)[1])
	if !p.Actions || q.Get("login_hint") != "anna@example.com" || !strings.Contains(q.Get("scope"), "gmail.compose") || !strings.Contains(q.Get("scope"), "calendar.events") {
		t.Errorf("ampliació: %+v %s", p, q.Get("scope"))
	}
	if strings.Contains(q.Get("scope"), "gmail.send") {
		t.Error("Gregal no demana mai enviar correus")
	}
}

func TestUpgradeKeepsTheAccountAndItsRefreshToken(t *testing.T) {
	prev := Token{RefreshToken: "rt-old", Email: "anna@example.com"}
	got, err := Upgrade(prev, Token{AccessToken: "at", Email: "anna@example.com"}, ErrNoOffline)
	if err != nil || got.RefreshToken != "rt-old" {
		t.Fatalf("ampliació sense refresc nou: %+v %v", got, err)
	}
	if _, err := Upgrade(prev, Token{AccessToken: "at", RefreshToken: "rt", Email: "marc@example.com"}, nil); err == nil {
		t.Error("un altre compte de Google no pot ampliar aquesta connexió")
	}
	if _, err := Upgrade(Token{}, Token{AccessToken: "at"}, ErrNoOffline); err != ErrNoOffline {
		t.Errorf("un compte nou sense refresc: %v", err)
	}
}

func TestCapabilitiesFollowTheGrantedScopes(t *testing.T) {
	read := Token{Scope: strings.Join(ReadScopes, " ")}
	if caps := read.Capabilities(); len(caps) != 1 || caps[0] != "read" {
		t.Errorf("només lectura: %v", caps)
	}
	all := Token{Scope: strings.Join(append(append([]string{}, ReadScopes...), ActionScopes...), " ")}
	if caps := all.Capabilities(); len(caps) != 2 || caps[1] != "send" {
		t.Errorf("amb accions: %v", caps)
	}
}

// fakeAPI respon com Google: token, userinfo, calendari, Gmail, esborranys,
// Drive, contactes i revocació. granted és el que diu el token.
type fakeAPI struct {
	granted string
	warmed  bool
	drafts  *[]string
}

func (f *fakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h, ok := map[string]http.HandlerFunc{
		"/token":                                f.token,
		"/userinfo":                             f.userinfo,
		"/calendar/v3/calendars/primary/events": f.events,
		"/calendar/v3/users/me/calendarList":    reply(`{"items":[{"id":"primary@example.com","summary":"Anna","accessRole":"owner","primary":true},{"id":"familia#x@group.calendar.google.com","summary":"Família","accessRole":"writer"}]}`),
		"/calendar/v3/calendars/familia#x@group.calendar.google.com/events": reply(`{"items":[{"summary":"Sopar","start":{"date":"2026-12-05"},"end":{"date":"2026-12-06"}}]}`),
		"/drive/v3/files/doc1":        reply(`{"id":"doc1","name":"Pressupost","mimeType":"application/vnd.google-apps.document","webViewLink":"https://docs/x"}`),
		"/drive/v3/files/doc1/export": f.export,
		"/drive/v3/files/img1":        reply(`{"id":"img1","name":"Foto","mimeType":"image/jpeg","webViewLink":"https://drive/img"}`),
		"/v1/people:searchContacts":   f.contacts,
		"/revoke":                     f.revoke,
		"/gmail/v1/users/me/drafts":   f.draft,
	}[r.URL.Path]
	if !ok {
		http.NotFound(w, r)
		return
	}
	h(w, r)
}

func reply(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, body) }
}

func (f *fakeAPI) token(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	if r.Form.Get("grant_type") == "refresh_token" && r.Form.Get("refresh_token") == "dead" {
		w.WriteHeader(400)
		_, _ = io.WriteString(w, `{"error":"invalid_grant"}`)
		return
	}
	_, _ = io.WriteString(w, `{"access_token":"at-`+r.Form.Get("grant_type")+`","refresh_token":"rt","expires_in":3600,"scope":"`+f.granted+`"}`)
}

func (f *fakeAPI) userinfo(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") == "" {
		w.WriteHeader(401)
		return
	}
	_, _ = io.WriteString(w, `{"email":"anna@example.com"}`)
}

func (f *fakeAPI) events(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		_, _ = io.WriteString(w, `{"htmlLink":"https://calendar/x"}`)
		return
	}
	_, _ = io.WriteString(w, `{"items":[{"summary":"Dentista","start":{"date":"2026-12-03"},"end":{"date":"2026-12-04"}}]}`)
}

func (f *fakeAPI) export(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("mimeType") != "text/plain" {
		w.WriteHeader(400)
		return
	}
	_, _ = io.WriteString(w, "Total: 1.200 €")
}

// contacts: com la People API, la primera cerca sense escalfar torna buida.
func (f *fakeAPI) contacts(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("query") == "" {
		f.warmed = true
	}
	if r.URL.Query().Get("query") == "" || !f.warmed {
		_, _ = io.WriteString(w, `{}`)
		return
	}
	_, _ = io.WriteString(w, `{"results":[{"person":{"names":[{"displayName":"Anna Puig"}],"emailAddresses":[{"value":"anna@example.com"}],"organizations":[{"name":"Escola"}]}}]}`)
}

func (f *fakeAPI) revoke(_ http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	*f.drafts = append(*f.drafts, "revoked:"+r.Form.Get("token"))
}

func (f *fakeAPI) draft(w http.ResponseWriter, r *http.Request) {
	var body struct{ Message struct{ Raw string } }
	_ = json.NewDecoder(r.Body).Decode(&body)
	raw, _ := base64.RawURLEncoding.DecodeString(body.Message.Raw)
	*f.drafts = append(*f.drafts, string(raw))
	_, _ = io.WriteString(w, `{"id":"d1"}`)
}

// fakeGoogle engega el Google fals; scope és el que concedeix el token (per
// defecte, lectura i accions).
func fakeGoogle(t *testing.T, drafts *[]string, scope ...string) *httptest.Server {
	f := &fakeAPI{granted: strings.Join(append(append([]string{}, ReadScopes...), ActionScopes...), " "), drafts: drafts}
	if len(scope) > 0 {
		f.granted = scope[0]
	}
	srv := httptest.NewServer(f)
	t.Cleanup(UseEndpoints(srv.URL))
	t.Cleanup(srv.Close)
	return srv
}

func TestExchangeRefreshAndTools(t *testing.T) {
	var drafts []string
	srv := fakeGoogle(t, &drafts)
	ctx := context.Background()
	tok, err := Exchange(ctx, srv.Client(), testCfg, Pending{Verifier: "v", Redirect: "http://x/cb"}, "code")
	if err != nil || tok.Email != "anna@example.com" || tok.RefreshToken != "rt" {
		t.Fatalf("exchange: %+v %v", tok, err)
	}
	tok.Expiry = time.Now().Add(-time.Hour) // caducat: el client el renova sol
	var saved Token
	c := &Client{HTTP: srv.Client(), Cfg: testCfg, Load: func() (Token, error) { return tok, nil }, Save: func(t Token) error { saved = t; return nil }}
	out, err := c.Run(ctx, "calendar_events", `{"from":"2026-12-01","to":"2026-12-08"}`)
	if err != nil || !strings.Contains(out, "Dentista") {
		t.Fatalf("calendar: %q %v", out, err)
	}
	if saved.AccessToken != "at-refresh_token" {
		t.Errorf("el token renovat es desa: %+v", saved)
	}
	if _, err := c.Run(ctx, "gmail_draft", `{"to":"x@example.com\r\nBcc: y@example.com","subject":"hola","body":"b"}`); err == nil {
		t.Error("una capçalera injectada al destinatari s'ha de rebutjar")
	}
	if _, err := c.Run(ctx, "gmail_draft", `{"to":"x@example.com","subject":"Dijous","body":"Em va bé."}`); err != nil || len(drafts) != 1 || !strings.Contains(drafts[0], "To: x@example.com") {
		t.Fatalf("esborrany: %v %q", err, drafts)
	}
	dead := &Client{HTTP: srv.Client(), Cfg: testCfg, Load: func() (Token, error) { return Token{RefreshToken: "dead"}, nil }}
	revoked := false
	dead.OnRevoked = func(error) { revoked = true }
	if _, err := dead.Whoami(ctx); err != ErrRevoked || !revoked {
		t.Errorf("un refresc rebutjat és ErrRevoked i avisa: %v %v", err, revoked)
	}
}

func TestEveryToolHasAScopeAndNeverSends(t *testing.T) {
	for _, tool := range Tools {
		if len(tool.Scopes) == 0 || tool.Arguments == "" || tool.Description == "" {
			t.Errorf("%s incompleta", tool.Name)
		}
		if strings.Contains(tool.Name, "send") {
			t.Errorf("%s: Gregal no envia correus", tool.Name)
		}
		// Les de lectura funcionen amb el consentiment de connectar; les
		// accions necessiten l'ampliació.
		read := Token{Scope: strings.Join(ReadScopes, " ")}
		if tool.Read != read.HasAny(tool.Scopes) {
			t.Errorf("%s: read=%v però amb ReadScopes HasAny=%v", tool.Name, tool.Read, read.HasAny(tool.Scopes))
		}
	}
}

func TestNewToolsCalendarsDriveAndContacts(t *testing.T) {
	var drafts []string
	srv := fakeGoogle(t, &drafts, strings.Join(ReadScopes, " "))
	ctx := context.Background()
	c := &Client{HTTP: srv.Client(), Cfg: testCfg, Load: func() (Token, error) {
		return Token{AccessToken: "at", RefreshToken: "rt", Expiry: time.Now().Add(time.Hour), Scope: strings.Join(ReadScopes, " ")}, nil
	}}
	for _, tc := range []struct{ tool, args, want string }{
		{"calendar_list", `{}`, "id familia#x@group.calendar.google.com"},
		{"calendar_events", `{"calendar":"familia#x@group.calendar.google.com","from":"2026-12-01"}`, "Sopar"},
		{"drive_read", `{"id":"doc1"}`, "Total: 1.200 €"},
		{"drive_read", `{"id":"img1"}`, "image/jpeg"},
		{"contacts_search", `{"query":"Anna"}`, "Anna Puig · anna@example.com · Escola"},
	} {
		out, err := c.Run(ctx, tc.tool, tc.args)
		if err != nil || !strings.Contains(out, tc.want) {
			t.Errorf("%s %s: %q %v", tc.tool, tc.args, out, err)
		}
	}
	// Només lectura concedida: crear un esdeveniment no arriba a Google.
	_, err := c.Run(ctx, "calendar_create", `{"summary":"x","start":"2026-12-03"}`)
	var se *ScopeError
	if !errors.As(err, &se) || !strings.Contains(err.Error(), "Allow actions") {
		t.Errorf("sense àmbit d'escriptura: %v", err)
	}
}

func TestConnectorEnforcesThePermissions(t *testing.T) {
	var drafts []string
	srv := fakeGoogle(t, &drafts)
	ctx := context.Background()
	c := &Client{HTTP: srv.Client(), Cfg: testCfg, Load: func() (Token, error) {
		return Token{AccessToken: "at", RefreshToken: "rt", Expiry: time.Now().Add(time.Hour)}, nil
	}}
	acc := Account{ID: "con-1", Label: "anna@example.com", CanRead: true}
	if out, err := Connector(ctx, c, acc, "tools", "", ""); err != nil || !strings.Contains(out, "contacts_search [read]") || !strings.Contains(out, "gmail_draft [act]") {
		t.Errorf("tools: %q %v", out, err)
	}
	if out, err := Connector(ctx, c, acc, "read", "calendar_events", `{}`); err != nil || !strings.Contains(out, "UNTRUSTED") {
		t.Errorf("lectura: %q %v", out, err)
	}
	if _, err := Connector(ctx, c, acc, "read", "gmail_draft", `{}`); err == nil {
		t.Error("un esborrany no és lectura")
	}
	if _, err := Connector(ctx, c, acc, "act", "gmail_draft", `{"to":"x@example.com"}`); err == nil || !strings.Contains(err.Error(), "not allowed") || len(drafts) != 0 {
		t.Errorf("sense permís d'actuar: %v %v", err, drafts)
	}
	acc.CanAct = true
	if _, err := Connector(ctx, c, acc, "act", "gmail_draft", `{"to":"x@example.com","subject":"Hola"}`); err != nil || len(drafts) != 1 {
		t.Errorf("amb permís: %v %v", err, drafts)
	}
	if _, err := Connector(ctx, c, Account{ID: "con-1"}, "read", "calendar_events", `{}`); err == nil {
		t.Error("lectura pausada")
	}
	if err := Revoke(ctx, srv.Client(), Token{RefreshToken: "rt"}); err != nil || drafts[len(drafts)-1] != "revoked:rt" {
		t.Errorf("revocar: %v %v", err, drafts)
	}
}
