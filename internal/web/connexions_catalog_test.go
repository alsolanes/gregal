package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/config"
	"gregal/internal/mcp"
)

func TestCatalogEntriesAreValidRemoteServers(t *testing.T) {
	seen := map[string]bool{}
	cats := map[string]bool{"productivity": true, "design": true, "dev": true, "business": true}
	featured := 0
	for _, e := range connectorCatalog {
		if seen[e.ID] || e.ID == "" || strings.ContainsAny(e.ID, " /\\:") {
			t.Errorf("id buit, repetit o no vàlid com a nom de servidor: %q", e.ID)
		}
		seen[e.ID] = true
		if u, err := url.Parse(e.URL); err != nil || u.Scheme != "https" || u.Host == "" {
			t.Errorf("%s: cal una URL https: %q", e.ID, e.URL)
		}
		if err := config.ValidaMCP(e.ID, config.MCPServerCfg{URL: e.URL, Transport: e.Transport}); err != nil {
			t.Errorf("%s: %v", e.ID, err)
		}
		if e.Name == "" || e.CA == "" || e.EN == "" || !cats[e.Category] || !strings.HasPrefix(e.Color, "#") || len(e.Color) != 7 {
			t.Errorf("%s: falten nom, descripcions, categoria o color: %+v", e.ID, e)
		}
		if e.Featured {
			featured++
		}
	}
	if featured < 4 || featured > 8 {
		t.Errorf("destacats: %d (entre 4 i 8, com una primera fila)", featured)
	}
}

// useCatalog posa al catàleg una entrada que apunta al proveïdor fals.
func useCatalog(t *testing.T, f *fakeProvider) {
	t.Helper()
	old := connectorCatalog
	connectorCatalog = []catalogEntry{{ID: "notes", Name: "Notes", URL: f.srv.URL + "/mcp", Category: "productivity", Featured: true,
		CA: "Notes", EN: "Notes", Color: "#123456"}}
	t.Cleanup(func() { connectorCatalog = old })
}

func directoryOf(t *testing.T, s *Server, r *http.Request) map[string]any {
	t.Helper()
	rec := httptest.NewRecorder()
	if r == nil {
		r = httptest.NewRequest("GET", "http://gregal.test/api/connexions", nil)
	}
	s.handleConnexions(rec, r)
	var out struct {
		Directory []map[string]any `json:"directory"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || len(out.Directory) != 1 {
		t.Fatalf("directory: %v %s", err, rec.Body.String())
	}
	return out.Directory[0]
}

func TestCatalogAddsTheServerAndConnectsTheAccountInOneTap(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	f := newFakeProvider(t)
	useCatalog(t, f)
	s := hubTestServer(t)
	// Una configuració completa, perquè es pugui desar com la de debò.
	p := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(p, []byte(config.DefaultYAML()), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, _, err := config.Load(p)
	if err != nil {
		t.Fatal(err)
	}
	s.cfg, s.cfgPath = cfg, p
	s.mcp = mcp.NewManager(map[string]mcp.Server{}, mcp.Options{Store: mcp.NewTokenStore(filepath.Join(t.TempDir(), "mcp.json")), NoRegister: true})

	d := directoryOf(t, s, nil)
	if d["configured"] != false || d["added"] != false || d["canAdd"] != true || d["ca"] != "Notes" || d["featured"] != true {
		t.Fatalf("abans d'afegir-lo: %v", d)
	}
	if strings.Contains(d["host"].(string), "/") {
		t.Fatalf("host sense camí: %v", d["host"])
	}

	conn, _ := connectAccount(t, s, f, `{"service":"mcp","catalog":"notes"}`, "anna@example.org")
	if conn["provider"] != "notes" {
		t.Fatalf("el compte va al servidor del catàleg: %v", conn)
	}
	// Desat al config.yaml, com si l'hagués afegit l'administrador.
	if sc, ok := s.cfg.MCP["notes"]; !ok || sc.URL != f.srv.URL+"/mcp" {
		t.Fatalf("config: %+v", s.cfg.MCP)
	}
	if b, err := os.ReadFile(s.cfgPath); err != nil || !strings.Contains(string(b), f.srv.URL+"/mcp") {
		t.Fatalf("config.yaml sense el servidor: %v", err)
	}
	d = directoryOf(t, s, nil)
	if d["configured"] != true || d["added"] != true || d["provider"] != "notes" {
		t.Fatalf("després d'afegir-lo: %v", d)
	}

	// Un segon compte del mateix servei no torna a afegir el servidor.
	connectAccount(t, s, f, `{"service":"mcp","catalog":"notes"}`, "bernat@example.org")
	if len(s.cfg.MCP) != 1 {
		t.Fatalf("servidors: %v", s.cfg.MCP)
	}
}

func TestCatalogNeedsTheAdministratorToAddANewServer(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	f := newFakeProvider(t)
	useCatalog(t, f)
	s := hubTestServer(t)
	s.mcp = mcp.NewManager(map[string]mcp.Server{}, mcp.Options{Store: mcp.NewTokenStore(filepath.Join(t.TempDir(), "mcp.json")), NoRegister: true})
	asCarla := func(r *http.Request) *http.Request {
		return r.WithContext(context.WithValue(r.Context(), ctxKeyUser{}, &User{Name: "carla"}))
	}

	d := directoryOf(t, s, asCarla(httptest.NewRequest("GET", "http://gregal.test/api/connexions", nil)))
	if d["canAdd"] != false {
		t.Fatalf("una persona que no és l'administradora no pot afegir servidors: %v", d)
	}
	rec := httptest.NewRecorder()
	s.handleConnexioConnect(rec, asCarla(httptest.NewRequest("POST", "http://gregal.test/api/connexions/connect", strings.NewReader(`{"service":"mcp","catalog":"notes"}`))))
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	if rec.Code != http.StatusForbidden || out["code"] != "needs_admin" || !strings.Contains(out["error"].(string), "Notes") {
		t.Fatalf("sense administrador: %d %v", rec.Code, out)
	}
	if len(s.cfg.MCP) != 0 {
		t.Fatalf("no s'ha d'haver desat res: %v", s.cfg.MCP)
	}

	if code, out := callJSON(t, s, (*Server).handleConnexioConnect, "POST", "/api/connexions/connect", `{"service":"mcp","catalog":"no-existeix"}`); code != http.StatusBadRequest {
		t.Fatalf("entrada desconeguda: %d %v", code, out)
	}
}

func TestCatalogRecognisesAServerTheAdministratorAlreadyNamed(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	f := newFakeProvider(t)
	useCatalog(t, f)
	s := hubTestServer(t)
	// L'administrador ja el tenia com a «wiki».
	s.mcp = mcp.NewManager(map[string]mcp.Server{"wiki": {URL: f.srv.URL + "/mcp"}}, mcp.Options{Store: mcp.NewTokenStore(filepath.Join(t.TempDir(), "mcp.json")), NoRegister: true})
	d := directoryOf(t, s, nil)
	if d["configured"] != true || d["provider"] != "wiki" {
		t.Fatalf("el mateix servidor amb un altre nom: %v", d)
	}
	conn, _ := connectAccount(t, s, f, `{"service":"mcp","catalog":"notes"}`, "anna@example.org")
	if conn["provider"] != "wiki" || len(s.cfg.MCP) != 0 {
		t.Fatalf("ha de fer servir el que ja hi és: %v %v", conn, s.cfg.MCP)
	}
}

func TestSameEndpointIgnoresTheTrailingSlashAndHostCase(t *testing.T) {
	if !sameEndpoint("https://MCP.Example.org/mcp/", "https://mcp.example.org/mcp") {
		t.Fatal("barra final i majúscules al host")
	}
	if sameEndpoint("https://mcp.example.org/a", "https://mcp.example.org/b") {
		t.Fatal("camins diferents són servidors diferents")
	}
}
