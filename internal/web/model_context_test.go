package web

import (
	"testing"
	"time"

	"gregal/internal/catalog"
	"gregal/internal/config"
)

func TestRemoteChosenModelUsesCatalogWindowOverStaleConfig(t *testing.T) {
	s := goalTestServer(t)
	catalog.Set(&catalog.Data{
		Fetched: time.Now(),
		Providers: map[string]catalog.Provider{
			"p": {
				API: "https://llm.example/v1",
				Models: map[string]catalog.Model{
					"deepseek-v4.1-flash": {Context: 1000000},
				},
			},
		},
	})
	t.Cleanup(catalog.Reset)
	s.cfg.Providers = map[string]config.Provider{
		"p": {BaseURL: "https://llm.example/v1"},
	}
	s.cfg.Roles["code"] = config.Role{
		Provider: "p", Model: "deepseek-v4.1-flash", ContextWindow: 122880,
	}
	s.modelOverride["code"] = "p/deepseek-v4.1-flash"

	_, got := s.roleRefFor("code")
	if got.ContextWindow != 0 {
		t.Fatalf("la finestra vella del config no ha de tapar el catàleg: %d", got.ContextWindow)
	}
}

func TestLocalProviderKeepsConfiguredWindow(t *testing.T) {
	s := goalTestServer(t)
	catalog.Set(&catalog.Data{
		Fetched: time.Now(),
		Providers: map[string]catalog.Provider{
			"p": {
				API: "http://127.0.0.1:8080/v1",
				Models: map[string]catalog.Model{
					"m": {Context: 262144},
				},
			},
		},
	})
	t.Cleanup(catalog.Reset)
	s.cfg.Providers = map[string]config.Provider{
		"p": {BaseURL: "http://127.0.0.1:8080/v1"},
	}
	s.cfg.Roles["code"] = config.Role{Provider: "p", Model: "m", ContextWindow: 32768}
	s.modelOverride["code"] = "p/m"

	_, got := s.roleRefFor("code")
	if got.ContextWindow != 32768 {
		t.Fatalf("un servidor local conserva la finestra configurada: %d", got.ContextWindow)
	}
}
