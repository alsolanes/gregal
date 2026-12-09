package web

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"gregal/internal/google"
	"gregal/internal/mcp"
)

// Un compte de Google es connecta amb l'OAuth propi del servidor, queda
// connectat amb el correu com a nom, els vents en llegeixen el calendari amb
// l'eina connector i no hi poden actuar fins que la persona ho permet.
func TestGoogleAccountConnectsReadsAndNeedsPermissionToAct(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			_, _ = io.WriteString(w, `{"access_token":"ACCESS-SECRET","refresh_token":"REFRESH-SECRET","expires_in":3600}`)
		case "/userinfo":
			_, _ = io.WriteString(w, `{"email":"anna@example.com"}`)
		case "/calendar/v3/calendars/primary/events":
			_, _ = io.WriteString(w, `{"items":[{"summary":"Dentista","start":{"date":"2026-12-03"},"end":{"date":"2026-12-04"}}]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(fake.Close)
	t.Cleanup(google.UseEndpoints(fake.URL))
	s := hubTestServer(t)

	// Sense client OAuth: el catàleg ho diu i connectar explica què falta.
	if code, out := callJSON(t, s, (*Server).handleConnexioConnect, "POST", "/api/connexions/connect", `{"service":"google"}`); code != http.StatusBadGateway || out["code"] != "needs_client_id" {
		t.Fatalf("sense client: %d %v", code, out)
	}
	s.cfg.Google.ClientID, s.cfg.Google.ClientSecret = "id.apps.googleusercontent.com", "shh"

	code, out := callJSON(t, s, (*Server).handleConnexioConnect, "POST", "/api/connexions/connect", `{"service":"google"}`)
	if code != 200 {
		t.Fatalf("connect: %d %v", code, out)
	}
	auth, _ := url.Parse(out["authUrl"].(string))
	if !strings.HasPrefix(out["authUrl"].(string), fake.URL+"/auth") || auth.Query().Get("redirect_uri") != "http://gregal.test"+mcp.OAuthCallbackPath {
		t.Fatalf("consentiment: %s", out["authUrl"])
	}
	rec := httptest.NewRecorder()
	s.handleMCPOAuthCallback(rec, httptest.NewRequest("GET", "http://gregal.test"+mcp.OAuthCallbackPath+"?state="+url.QueryEscape(auth.Query().Get("state"))+"&code=CODE-SECRET", nil))
	if rec.Code != 200 || strings.Contains(rec.Body.String(), "CODE-SECRET") {
		t.Fatalf("callback: %d %s", rec.Code, rec.Body.String())
	}
	list := listConnexions(t, s)
	if len(list) != 1 || list[0]["service"] != "google" || list[0]["status"] != "connected" || list[0]["accountLabel"] != "anna@example.com" {
		t.Fatalf("connexió: %v", list)
	}
	id := list[0]["id"].(string)

	got, err := s.runConnectorTool(context.Background(), `{"action":"read","connection":"`+id+`","tool":"calendar_events","arguments":{"from":"2026-12-01"}}`)
	if err != nil || !strings.Contains(got, "Dentista") || !strings.Contains(got, "UNTRUSTED") {
		t.Fatalf("lectura: %q %v", got, err)
	}
	if _, err := s.runConnectorTool(context.Background(), `{"action":"act","connection":"`+id+`","tool":"gmail_draft","arguments":{"to":"x@example.com"}}`); err == nil || !strings.Contains(err.Error(), "not allowed") {
		t.Fatalf("sense permís d'actuar: %v", err)
	}
	if _, err := s.runConnectorTool(context.Background(), `{"action":"read","connection":"`+id+`","tool":"calendar_create","arguments":{}}`); err == nil {
		t.Fatal("crear no és lectura")
	}
}

// grantFake fa de Google per al consentiment gradual: el token concedeix
// el que ha demanat el consentiment i només el primer porta refresc.
type grantFake struct {
	grant          string
	tokens, drafts int
}

func (f *grantFake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/token":
		f.tokens++
		refresh := ""
		if f.tokens == 1 {
			refresh = `"refresh_token":"REFRESH-1",`
		}
		_, _ = io.WriteString(w, `{"access_token":"ACCESS",`+refresh+`"expires_in":3600,"scope":"`+f.grant+`"}`)
	case "/userinfo":
		_, _ = io.WriteString(w, `{"email":"anna@example.com"}`)
	case "/gmail/v1/users/me/drafts":
		f.drafts++
		_, _ = io.WriteString(w, `{"id":"d1"}`)
	default:
		http.NotFound(w, r)
	}
}

// consent fa el que fan l'app i el navegador: demana el consentiment i
// torna al callback amb extra (el codi o l'error). Torna l'adreça de Google.
func consent(t *testing.T, s *Server, f *grantFake, body, extra string) *url.URL {
	t.Helper()
	code, out := callJSON(t, s, (*Server).handleConnexioConnect, "POST", "/api/connexions/connect", body)
	if code != 200 {
		t.Fatalf("connect %s: %d %v", body, code, out)
	}
	auth, _ := url.Parse(out["authUrl"].(string))
	f.grant = auth.Query().Get("scope")
	rec := httptest.NewRecorder()
	s.handleMCPOAuthCallback(rec, httptest.NewRequest("GET", "http://gregal.test"+mcp.OAuthCallbackPath+"?state="+url.QueryEscape(auth.Query().Get("state"))+extra, nil))
	return auth
}

// Consentiment gradual: connectar només demana lectura; «Deixa actuar» és un
// segon consentiment del mateix compte que hi afegeix l'escriptura (i, si
// Google no torna un refresc nou, es queda el d'abans). Si la persona el
// rebutja, el compte continua llegint.
func TestGoogleAccountGrantsActionsWithASecondConsent(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	f := &grantFake{}
	fake := httptest.NewServer(f)
	t.Cleanup(fake.Close)
	t.Cleanup(google.UseEndpoints(fake.URL))
	s := hubTestServer(t)
	s.cfg.Google.ClientID, s.cfg.Google.ClientSecret = "id.apps.googleusercontent.com", "shh"

	if first := consent(t, s, f, `{"service":"google"}`, "&code=C1"); strings.Contains(first.Query().Get("scope"), "gmail.compose") {
		t.Fatalf("connectar demana escriure: %s", first.Query().Get("scope"))
	}
	c := listConnexions(t, s)[0]
	id := c["id"].(string)
	if c["status"] != "connected" || fmt.Sprint(c["capabilities"]) != "[read]" {
		t.Fatalf("només lectura: %v", c)
	}
	if _, err := s.runConnectorTool(context.Background(), `{"action":"act","connection":"`+id+`","tool":"gmail_draft","arguments":{"to":"x@example.com"}}`); err == nil || f.drafts != 0 {
		t.Fatalf("encara no pot actuar: %v", err)
	}
	refusedGrantKeepsReading(t, s, f, id)
	grantedActionsDraft(t, s, f, id)
}

func refusedGrantKeepsReading(t *testing.T, s *Server, f *grantFake, id string) {
	t.Helper()
	consent(t, s, f, `{"id":"`+id+`","grant":"actions"}`, "&error=access_denied")
	c := listConnexions(t, s)[0]
	if c["status"] != "connected" || !strings.Contains(fmt.Sprint(c["error"]), "actions not allowed") {
		t.Fatalf("rebutjada: %v", c)
	}
}

func grantedActionsDraft(t *testing.T, s *Server, f *grantFake, id string) {
	t.Helper()
	second := consent(t, s, f, `{"id":"`+id+`","grant":"actions"}`, "&code=C2")
	if !strings.Contains(second.Query().Get("scope"), "gmail.compose") || second.Query().Get("login_hint") != "anna@example.com" {
		t.Fatalf("ampliació: %s", second)
	}
	c := listConnexions(t, s)[0]
	if c["status"] != "connected" || fmt.Sprint(c["allowed"]) != "[read send]" || fmt.Sprint(c["capabilities"]) != "[read send]" {
		t.Fatalf("ampliada: %v", c)
	}
	var tok google.Token
	if err := s.vault().GetJSON(s.remindOwner(), listConnexionRef(t, s, id), &tok); err != nil || tok.RefreshToken != "REFRESH-1" {
		t.Fatalf("es queda el refresc d'abans: %+v %v", tok, err)
	}
	if out, err := s.runConnectorTool(context.Background(), `{"action":"act","connection":"`+id+`","tool":"gmail_draft","arguments":{"to":"x@example.com","subject":"Dijous"}}`); err != nil || f.drafts != 1 || !strings.Contains(out, "not sent") {
		t.Fatalf("esborrany: %q %v", out, err)
	}
}

func listConnexionRef(t *testing.T, s *Server, id string) string {
	t.Helper()
	c, ok := s.connexioStore().Get(id)
	if !ok {
		t.Fatalf("no hi ha %s", id)
	}
	return c.AuthRef
}
