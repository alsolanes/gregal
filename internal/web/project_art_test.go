package web

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/tools"
)

func TestProjectArtScope(t *testing.T) {
	for _, u := range []string{"http://127.0.0.1:8080/v1", "http://[::1]:8080/v1", "https://192.168.3.4/v1"} {
		if !localArtURL(u) {
			t.Error(u)
		}
	}
	for _, u := range []string{"https://192.168.bad.test", "https://127.evil.net", "http://example.org", "file:///tmp", "https://localhost@external.test", "https://127.0.0.1/?url=external"} {
		if localArtURL(u) {
			t.Error(u)
		}
	}
	for _, enabled := range []bool{false, true} {
		var art *projectArt
		if enabled {
			art = &projectArt{}
		}
		names := map[string]int{}
		for _, s := range visualTools([]llm.ToolSpec{imageToolSpec, {Name: "read_image"}}, art) {
			names[s.Name]++
		}
		if (names["local_art"] == 1) != enabled || names["image"] > 0 || names["screenshot"] != 1 || names["read_image"] != 1 {
			t.Fatal(names)
		}
	}
	s := goalTestServer(t)
	s.cfg.Roles = map[string]config.Role{"image": {Model: "off", Provider: "local"}}
	s.cfg.Providers = map[string]config.Provider{"local": {BaseURL: "http://localhost:9000/v1"}}
	if s.projectArt(t.TempDir()) != nil {
		t.Fatal("off ignored")
	}
}

func testProjectImageAPI(t *testing.T, hits *atomic.Int32) *httptest.Server {
	t.Helper()
	raw := strings.Split(testVisual(t, 120), ",")[1]

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		var q struct{ Size, Prompt, Model string }
		if r.URL.Path != "/v1/images/generations" || json.NewDecoder(r.Body).Decode(&q) != nil || q.Model != "flux2-klein-4b" || q.Prompt != "tower" || q.Size != "1024x576" {
			t.Error("unexpected request")
		}
		_, _ = fmt.Fprintf(w, `{"data":[{"b64_json":%q}]}`, raw)
	}))

}

func TestProjectArtFileAndJournal(t *testing.T) {
	var hits atomic.Int32
	api := testProjectImageAPI(t, &hits)
	defer api.Close()
	s := goalTestServer(t)
	s.cfg.Roles = map[string]config.Role{"image": {Model: "flux2-klein-4b", Provider: "local"}}
	s.cfg.Providers = map[string]config.Provider{"local": {BaseURL: api.URL + "/v1"}}
	ws := t.TempDir()
	a := s.projectArt(ws)
	call := func(path string) (string, []string) {
		return a.generate(context.Background(), fmt.Sprintf(`{"path":%q,"prompt":"tower","shape":"landscape"}`, path))
	}
	const path = "assets/tower.png"
	before := tools.Active.Seq()
	msg, imgs := call(path)
	if !strings.HasPrefix(msg, "Local artwork saved") || len(imgs) != 1 {
		t.Fatal(msg)
	}
	file := filepath.Join(ws, path)
	data, err := os.ReadFile(file)
	if err != nil || imageExt(data) != "png" || tools.Active.Seq() != before+1 {
		t.Fatal("missing asset/journal", err)
	}
	ev := tools.Active.Checkpoints()[before]
	if ev.Path != file || ev.Before != nil {
		t.Fatal("wrong journal entry")
	}
	for _, bad := range []string{path, "/tmp/no.png", "../no.png", "x/../../no.png", "x.png:foo.png", "x.gif", ".git/no.png", "assets/.env.png"} {
		if out, imgs := call(bad); !strings.HasPrefix(out, "ERROR:") || len(imgs) > 0 {
			t.Fatal("unsafe", bad)
		}
	}
	outside := t.TempDir()
	if os.Symlink(outside, filepath.Join(ws, "link")) == nil {
		if out, _ := call("link/x.png"); !strings.HasPrefix(out, "ERROR:") {
			t.Fatal("escaped")
		}
	}
	s.cfg.Roles["image"] = config.Role{Model: "off", Provider: "local"}
	if out, _ := call("disabled.png"); !strings.HasPrefix(out, "ERROR:") {
		t.Error("used an obsolete role")
	}
	if hits.Load() != 1 {
		t.Fatal("unexpected network", hits.Load())
	}
}

func TestProjectArtNoOutboundFallback(t *testing.T) {
	var external atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { external.Add(1) }))
	defer target.Close()
	var n atomic.Int32
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch n.Add(1) {
		case 1:
			http.Redirect(w, r, target.URL, http.StatusTemporaryRedirect)
		case 2:
			_, _ = fmt.Fprintf(w, `{"data":[{"url":%q}]}`, target.URL)
		case 3:
			_, _ = fmt.Fprint(w, `{"data":[{"b64_json":"iVBORw0KGgo="}]}`)
		default:
			http.Error(w, "private error", http.StatusBadRequest)
		}
	}))
	defer api.Close()
	s := goalTestServer(t)
	s.cfg.Roles = map[string]config.Role{"image": {Model: "flux2-klein-4b", Provider: "local"}}
	s.cfg.Providers = map[string]config.Provider{"local": {BaseURL: api.URL}}
	a := s.projectArt(t.TempDir())
	for range 5 {
		out, img := a.generate(context.Background(), `{"path":"tower.png","prompt":"tower"}`)
		if !strings.HasPrefix(out, "ERROR:") || strings.Contains(out, "private error") || img != nil {
			t.Fatal(out)
		}
	}
	if external.Load() != 0 || n.Load() != 4 {
		t.Fatal("request escaped or budget exceeded")
	}
}

func TestVisualActionPermissions(t *testing.T) {
	p := &agent.Policy{ProjectDir: t.TempDir(), Tools: map[string]string{}}
	args := `{"path":"asset.png","prompt":"landscape"}`
	for _, mode := range []string{agent.ModeChat, agent.ModeInspect, agent.ModePlan, agent.ModeGoal} {
		if d, _, _ := p.DecideAmbPersona(mode, "local_art", args); d != "deny" {
			t.Fatal(mode, d)
		}
	}
	for _, name := range []string{"image", "write", "local_art"} {
		p.Tools[name] = "deny"
		if d, _, _ := p.DecideAmbPersona(agent.ModeCode, "local_art", args); d != "deny" {
			t.Fatal(name, d)
		}
		delete(p.Tools, name)
	}
	for _, ask := range []bool{false, true} {
		p.AskEdits = ask
		w, _, _ := p.DecideAmbPersona(agent.ModeCode, "write", args)
		if d, _, _ := p.DecideAmbPersona(agent.ModeCode, "local_art", args); d != w {
			t.Fatal(d, w)
		}
	}
}

func TestProjectArtRetriesOnlyExplicitAcceleratorContention(t *testing.T) {
	var count atomic.Int32
	raw := strings.Split(testVisual(t, 96), ",")[1]
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch count.Add(1) {
		case 1, 4:
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = fmt.Fprint(w, `{"error":{"message":"Text generation in progress"}}`)
		case 2:
			_, _ = fmt.Fprintf(w, `{"data":[{"b64_json":%q}]}`, raw)
		default:
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = fmt.Fprint(w, `{"error":{"message":"Quota exceeded"}}`)
		}
	}))
	defer api.Close()
	s := goalTestServer(t)
	s.cfg.Roles = map[string]config.Role{"image": {Model: "flux2-klein-4b", Provider: "local"}}
	s.cfg.Providers = map[string]config.Provider{"local": {BaseURL: api.URL}}
	a := s.projectArt(t.TempDir())
	request := func(file string) string {
		msg, _ := a.generate(t.Context(), fmt.Sprintf(`{"path":%q,"prompt":"tower"}`, file))
		return msg
	}
	if msg := request("one.png"); !strings.HasPrefix(msg, "Local artwork saved") || count.Load() != 2 {
		t.Fatal(msg, count.Load())
	}
	if msg := request("two.png"); !strings.HasPrefix(msg, "ERROR:") || count.Load() != 3 {
		t.Fatal("retried quota error", msg, count.Load())
	}
	if msg := request("three.png"); !strings.Contains(msg, "busy") || count.Load() != 4 {
		t.Fatal("budget", msg, count.Load())
	}
	if msg := request("four.png"); !strings.Contains(msg, "budget") || count.Load() != 4 {
		t.Fatal("budget", msg, count.Load())
	}
}

func variationAPI(t *testing.T, count *atomic.Int32, edited chan<- []byte) *httptest.Server {
	t.Helper()
	raw := strings.Split(testVisual(t, 96), ",")[1]
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count.Add(1)
		if r.URL.Path == "/images/edits" {
			part, _, err := r.FormFile("image")
			if err != nil {
				t.Error(err)
				http.Error(w, "bad", 400)
				return
			}
			defer func() { _ = part.Close() }()
			data, err := io.ReadAll(part)
			if err != nil || r.FormValue("size") != "512x512" || r.FormValue("model") != "flux2-klein-4b" || r.FormValue("prompt") != "night" {
				t.Error("wrong variation", err)
			}
			select {
			case edited <- data:
			default:
				t.Error("duplicate edit")
			}
		} else if r.URL.Path != "/images/generations" {
			t.Error("unexpected request")
		}
		_, _ = fmt.Fprintf(w, `{"data":[{"b64_json":%q}]}`, raw)
	}))
}
func TestVisualVariationUsesOnlyGeneratedPixelsFromThisTurn(t *testing.T) {
	var count atomic.Int32
	edited := make(chan []byte, 1)
	api := variationAPI(t, &count, edited)
	defer api.Close()
	s := goalTestServer(t)
	s.cfg.Roles = map[string]config.Role{"image": {Model: "flux2-klein-4b", Provider: "local"}}
	s.cfg.Providers = map[string]config.Provider{"local": {BaseURL: api.URL}}
	ws := t.TempDir()
	a := s.projectArt(ws)
	if a.spec().Parameters["properties"].(map[string]any)["reference"] == nil || (&projectArt{}).spec().Parameters["properties"].(map[string]any)["reference"] != nil {
		t.Fatal("reference exposed to wrong tool")
	}
	msg, preview := a.generate(t.Context(), `{"path":"props/day.png","prompt":"day"}`)
	if len(preview) != 1 {
		t.Fatal(msg)
	}
	original, err := decodeImageB64(strings.Split(preview[0], ",")[1])
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(ws, "props", "day.png"), []byte("file replaced by user"), 0600); err != nil {
		t.Fatal(err)
	}
	ask := func(a *projectArt, shape, ref string) string {
		msg, _ := a.generate(t.Context(), fmt.Sprintf(`{"path":"props/night.png","prompt":"night","shape":%q,"reference":%q}`, shape, ref))
		return msg
	}
	if !strings.HasPrefix(ask(s.projectArt(ws), "square", "props/day.png"), "ERROR:") || !strings.HasPrefix(ask(a, "portrait", "props/day.png"), "ERROR:") || !strings.HasPrefix(ask(a, "square", "other.png"), "ERROR:") || count.Load() != 1 {
		t.Fatal("wrong turn, shape or path eligible")
	}
	if msg = ask(a, "square", "props/day.png"); !strings.HasPrefix(msg, "Local artwork saved") || count.Load() != 2 {
		t.Fatal(msg)
	}
	select {
	case uploaded := <-edited:
		if string(uploaded) != string(original) {
			t.Fatal("used bytes from disk")
		}
	default:
		t.Fatal("no edit")
	}
}

func TestProjectArtExplicitServer(t *testing.T) {
	s := goalTestServer(t)
	const domain = "https://art.example.test/v1"
	const model = "flux2-klein-4b"
	s.cfg.Roles = map[string]config.Role{"image": {Model: model, Provider: "box"}}
	s.cfg.Providers = map[string]config.Provider{}
	var yes, no = true, false
	ws := t.TempDir()
	provider := config.Provider{BaseURL: domain, Type: llm.ProviderLlamaCpp, APIKey: "test"}
	set := func(p config.Provider) *projectArt {
		s.cfg.Providers["box"] = p
		return s.projectArt(ws)
	}
	if set(provider) != nil {
		t.Fatal("unregistered HTTPS provider")
	}
	llm.RegisterProviderType(domain, llm.ProviderLlamaCpp)
	t.Cleanup(func() { llm.RegisterProviderType(domain, "") })
	art := set(provider)
	if art == nil || !art.variations {
		t.Fatal("configured authenticated Halogen missed")
	}
	for _, p := range []config.Provider{
		{BaseURL: domain, Type: llm.ProviderLlamaCpp},
		{BaseURL: domain, APIKey: "test"},
		{BaseURL: domain, Type: llm.ProviderLlamaCpp, APIKey: "test", Local: &no},
		{BaseURL: "http://127.0.0.1:8080/v1", Local: &no},
		{BaseURL: domain, Local: &yes, APIKey: "${MISSING}"},
		{BaseURL: "http://art.example.test/v1", Local: &yes, APIKey: "test"},
		{BaseURL: "https://localhost@art.example.test/v1", Local: &yes, APIKey: "test"},
		{BaseURL: domain + "?url=http://localhost", Local: &yes, APIKey: "test"},
		{BaseURL: domain + "#x", Local: &yes, APIKey: "test"},
	} {
		if set(p) != nil {
			t.Fatal("accepted ineligible endpoint")
		}
	}
	provider.Local = &no
	set(provider)
	if msg, _ := art.generate(t.Context(), `{"prompt":"harbour","path":"coast.png"}`); !strings.Contains(msg, "settings have changed") || art.attempts.Load() != 0 {
		t.Fatal("request after opt-out", msg)
	}
	provider.Type, provider.Local = "", &yes
	if set(provider) == nil {
		t.Fatal("explicit local flag ignored")
	}
	s.cfg.Roles["image"] = config.Role{Model: "another-image-model", Provider: "box"}
	if set(provider) != nil {
		t.Fatal("unrelated hosted model")
	}
}
