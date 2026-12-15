package config

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestLocalSetupRejectsExternalAddresses(t *testing.T) {
	for _, base := range []string{"https://example.com/v1", "http://127.0.0.1.invalid", "http://169.254.169.254", "http://localhost:9000/private", "http://127.0.0.1/v1?key=x", "http://x@localhost", "http://[::]", "ftp://127.0.0.1", "http://[::1]/%2e%2e"} {
		if _, err := localAddress("local", base); err == nil {
			t.Errorf("%q accepted", base)
		}
	}
	for _, base := range []string{"http://[::1]:8000", "http://10.1.1.4/v1", "https://192.168.9.4:8000/v1/", "http://localhost:1234"} {
		if p, err := localAddress("local", base); err != nil || !strings.HasSuffix(p.URL, "/v1") {
			t.Errorf("%q: %v", base, err)
		}
	}
}

func TestLocalSetupNoRedirectOrCredentials(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" || r.Header.Get("Authorization") != "" {
			t.Error("wrong request")
		}
		http.Redirect(w, r, "/other", http.StatusFound)
	}))
	defer srv.Close()
	if _, err := ProbeLocal(t.Context(), "local", srv.URL); err == nil {
		t.Fatal("redirect accepted")
	}
}

func TestLocalSetupSelectsOnlyAvailableModels(t *testing.T) {
	t.Setenv("GREGAL_AUTH", filepath.Join(t.TempDir(), "auth.yaml"))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := fmt.Fprint(w, `{"data":[{"id":"local-text","context_length":65536},{"id":"emb","type":"embedding"},{"id":"flux2-klein-4b","type":"image"},{"id":"local-text"}]}`); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()
	p, err := ProbeLocal(t.Context(), "halogen", srv.URL)
	if err != nil || len(p.Models) != 2 {
		t.Fatalf("%v %v", p, err)
	}
	var c Config
	if err := yaml.Unmarshal([]byte(DefaultYAML()), &c); err != nil {
		t.Fatal(err)
	}
	c.Providers["halogen"] = Provider{BaseURL: "https://custom.invalid", APIKey: "private"}
	c.Roles["vision"] = Role{Provider: "halogen", Model: "my-vision"}
	role := c.Roles["code"]
	role.FallbackProvider, role.FallbackModel = "openai", "fallback"
	c.Roles["code"] = role
	save := filepath.Join(t.TempDir(), "config.yaml")
	if _, err := c.ApplyLocal(p, "flux2-klein-4b", "", save); err == nil {
		t.Fatal("image used for chat")
	}
	if _, err := c.ApplyLocal(p, "local-text", "unknown", save); err == nil {
		t.Fatal("unconfirmed image model")
	}
	if _, err := c.ApplyLocal(p, "local-text", "", t.TempDir()); err == nil || c.Roles["code"].Provider != "openai" {
		t.Fatal("failed save changed the live model")
	}
	name, err := c.ApplyLocal(p, "local-text", "flux2-klein-4b", save)
	if err != nil {
		t.Fatal(err)
	}
	if name != "halogen-2" || c.Providers["halogen"].APIKey != "private" || c.Providers[name].APIKey != "" || c.Roles["vision"].Model != "my-vision" || c.Roles["image"].Model != "flux2-klein-4b" {
		t.Fatal("overwritten settings")
	}
	for _, key := range []string{"chat", "think", "code", "reviewer"} {
		r := c.Roles[key]
		if r.Provider != name || r.Model != "local-text" || r.FallbackProvider != "" || r.FallbackModel != "" || r.ContextWindow != 65536 {
			t.Errorf("role %s %+v", key, r)
		}
	}
	if c.Roles["code"].MaxTokens != 16384 {
		t.Fatal("code output limit ignored")
	}
	raw, err := os.ReadFile(save)
	if err != nil || strings.Contains(string(raw), "private") {
		t.Fatal("credentials in config")
	}
}
