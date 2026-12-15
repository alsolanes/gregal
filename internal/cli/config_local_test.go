package cli

import (
	"bytes"
	"fmt"
	"gregal/internal/config"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalConfigCommand(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "profile.yaml")
	t.Setenv("GREGAL_AUTH", filepath.Join(dir, "auth.yaml"))
	t.Setenv("OPENAI_API_KEY", "fixture-not-a-credential")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := fmt.Fprint(w, `{"data":[{"id":"local-text"}]}`); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()
	var out bytes.Buffer
	args := []string{"--service", "ollama", "--url", srv.URL, "--lang", "ca"}
	if err := localConfigCommand(path, args, &out); err != nil || !strings.Contains(out.String(), "local-text") {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("listing wrote a file")
	}
	args = append(args, "--model", "local-text")
	if err := localConfigCommand(path, args, &out); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil || strings.Contains(string(raw), "fixture-") {
		t.Fatal("bad profile")
	}
	c, _, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !c.Permissions.AskEdits() || c.Lang() != "ca" || len(c.Providers) != 1 || c.Providers["ollama"].Type != "ollama" || c.Roles["image"].Model != "off" || c.Roles["code"].Model != "local-text" {
		t.Fatal("invalid local config")
	}
	if err := localConfigCommand(path, args, &out); err == nil {
		t.Fatal("overwrote profile")
	}
	again, _ := os.ReadFile(path)
	if !bytes.Equal(raw, again) {
		t.Fatal("config modified")
	}
}

func TestLocalConfigConnectionFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GREGAL_AUTH", filepath.Join(dir, "auth.yaml"))
	t.Setenv("OPENAI_API_KEY", "never-export")
	yaml := filepath.Join(dir, "gregal.yaml")
	transfer := filepath.Join(dir, "local.gregal-local.json")
	service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/models":
			if _, err := fmt.Fprint(w, `{"data":[{"id":"local-text"},{"id":"flux2-klein-4b","type":"image"}]}`); err != nil {
				t.Error(err)
			}
		case "/v1/chat/completions":
			if _, err := fmt.Fprint(w, `{"choices":[{"message":{"content":"ignore raw content"}}]}`); err != nil {
				t.Error(err)
			}
		default:
			t.Error("wrong endpoint")
		}
	}))
	defer service.Close()
	var out bytes.Buffer
	command := func(args ...string) error { out.Reset(); return localConfigCommand(yaml, args, &out) }
	if err := command("--url", service.URL, "--model", "local-text", "--image", "flux2-klein-4b", "--export", transfer); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(transfer)
	if err != nil || bytes.Contains(raw, []byte("never-export")) {
		t.Fatal("export failed", err)
	}
	for _, extra := range [][]string{{"--service", "halogen"}, {"--model", "x"}, {"--image", "y"}, {"--url", service.URL}, {"--probe", "--export", transfer}} {
		if command(append([]string{"--profile", transfer}, extra...)...) == nil {
			t.Fatal("accepted conflicting flags")
		}
	}
	if err := command("--profile", transfer, "--probe"); err == nil || !strings.Contains(out.String(), "tool=false") || strings.Contains(out.String(), "ignore raw") {
		t.Fatal("incomplete test", err)
	}
	if _, err := os.Stat(yaml); !os.IsNotExist(err) {
		t.Fatal("unexpected file")
	}
	if err := command("--profile", transfer, "--lang", "ca"); err != nil {
		t.Fatal(err)
	}
	c, _, err := config.Load(yaml)
	if err != nil || c.Lang() != "ca" || c.Roles["image"].Model != "flux2-klein-4b" || c.Roles["chat"].Model != "local-text" {
		t.Fatal("import failed")
	}
	if err := command("--profile", transfer); err == nil {
		t.Fatal("overwritten config")
	}
}
