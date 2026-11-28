package tui

import (
	"testing"

	"gregal/internal/config"
)

func TestInitialRoleFollowsMode(t *testing.T) {
	cfg := &config.Config{Language: "ca",
		Mode: "code",
		Roles: map[string]config.Role{
			"chat":  {Provider: "p", Model: "chat"},
			"code":  {Provider: "p", Model: "code"},
			"think": {Provider: "p", Model: "think"},
		},
	}
	if got := initialRole(cfg); got != "code" {
		t.Fatalf("mode code ha d'arrencar amb code, no %q", got)
	}
	cfg.Mode = "inspect"
	if got := initialRole(cfg); got != "think" {
		t.Fatalf("mode inspect ha d'arrencar amb think, no %q", got)
	}
	delete(cfg.Roles, "code")
	delete(cfg.Roles, "think")
	if got := initialRole(cfg); got != "chat" {
		t.Fatalf("fallback sense code/think = %q", got)
	}
}
