package config

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
	"gregal/internal/llm"
)

// LocalSetup is an explicit, keyless first-run flow. Hosted presets and
// custom authenticated providers use their existing configuration paths.
type LocalSetup struct {
	URL      string        `json:"url"`
	Service  string        `json:"service"`
	Models   []LocalChoice `json:"models"`
	Protocol string        `json:"-"`
}

type LocalChoice struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Window int    `json:"window,omitempty"`
	Vision bool   `json:"vision,omitempty"`
}

func localAddress(service, address string) (LocalSetup, error) {
	var p LocalSetup
	p.Service = service
	switch service {
	case "ollama", "llamacpp", "lmstudio":
		preset, _ := ProveidorPerNom(service)
		p.Protocol = preset.Type
		if address == "" {
			address = preset.BaseURL
		}
	case "halogen":
		if address == "" {
			address = "http://127.0.0.1:8731/v1"
		}
	case "local":
	default:
		return p, errors.New("unknown local service")
	}
	// No general URL fetcher. Discovery only ever reads /v1/models on an
	// explicit local address, without credentials, redirects or a proxy.
	invalid := errors.New("use localhost or a private IP with http(s)://host:port/v1")
	u, err := url.Parse(strings.TrimSpace(address))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.RawPath != "" || len(address) > 300 || strings.Contains(address, "#") || strings.HasSuffix(u.Host, ":") {
		return p, invalid
	}
	if path := strings.TrimSuffix(u.Path, "/"); path != "" && path != "/v1" {
		return p, invalid
	}
	if port := u.Port(); port != "" {
		if n, e := strconv.ParseUint(port, 10, 16); e != nil || n == 0 {
			return p, invalid
		}
	}
	if !strings.EqualFold(u.Hostname(), "localhost") {
		ip, err := netip.ParseAddr(u.Hostname())
		if err != nil || ip.Zone() != "" || ip.Is4In6() || (!ip.IsLoopback() && !ip.IsPrivate()) {
			return p, invalid
		}
	}
	u.Path = "/v1"
	p.URL = u.String()
	return p, nil
}

func localProbeClient() *http.Client {
	return &http.Client{
		Transport:     &http.Transport{DisableKeepAlives: true},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// ProbeTools is opt-in. The model must come from the same private catalogue
// used for installation and the test cannot invoke any of Gregal's tools.
func (p LocalSetup) ProbeTools(ctx context.Context, model string) (llm.ToolCheck, error) {
	selected, err := p.Profile(model, "")
	if err != nil {
		return llm.ToolCheck{}, err
	}
	return llm.CheckToolCycle(ctx, localProbeClient(), selected.URL, selected.Model), nil
}

func ProbeLocal(ctx context.Context, service, address string) (LocalSetup, error) {
	p, err := localAddress(service, address)
	if err != nil {
		return p, err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.URL+"/models", nil)
	if err != nil {
		return p, err
	}
	client := localProbeClient()
	res, err := client.Do(req)
	if err != nil {
		return p, fmt.Errorf("cannot reach local service: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return p, fmt.Errorf("local catalogue HTTP %d", res.StatusCode)
	}
	var body struct {
		Data []map[string]any `json:"data"`
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, (4<<20)+1))
	if err != nil || len(raw) > 4<<20 || json.Unmarshal(raw, &body) != nil {
		return p, errors.New("invalid model catalogue")
	}
	seen := map[string]bool{}
	for _, d := range body.Data {
		m := llm.ClassifyModel(d)
		if !localID(m.ID) || seen[m.ID] {
			continue
		}
		if m.Kind != llm.ModelKindChat && m.Kind != llm.ModelKindImage {
			continue
		}
		seen[m.ID] = true
		p.Models = append(p.Models, LocalChoice{ID: m.ID, Kind: m.Kind, Window: m.Context, Vision: m.Vision})
	}
	slices.SortFunc(p.Models, func(a, b LocalChoice) int { return strings.Compare(a.ID, b.ID) })
	return p, nil
}

// ApplyLocal writes one validated snapshot. Do not mix an old cloud fallback,
// a previous provider's API key, or a stale generation limit into a local role.
// Callers serialize updates to the shared configuration before calling this.
func (c *Config) ApplyLocal(p LocalSetup, chat, image, path string) (string, error) {
	next, name, err := c.localSelection(p, chat, image)
	if err != nil {
		return "", err
	}
	if err = next.Save(path); err != nil {
		return "", err
	}
	c.Providers, c.Roles, c.rawKeys = next.Providers, next.Roles, next.rawKeys
	return name, nil
}

func (c *Config) localSelection(p LocalSetup, chat, image string) (*Config, string, error) {
	var chosen LocalChoice
	imageOK := image == ""
	for _, m := range p.Models {
		if m.Kind == llm.ModelKindChat && m.ID == chat {
			chosen = m
		}
		if m.Kind == llm.ModelKindImage && m.ID == image {
			imageOK = true
		}
	}
	if chosen.ID == "" || !imageOK {
		return nil, "", errors.New("choose an available chat model and a valid optional image model")
	}
	next := *c
	next.Providers = maps.Clone(c.Providers)
	next.Roles = maps.Clone(c.Roles)
	next.rawKeys = maps.Clone(c.rawKeys)
	local := true
	provider := Provider{BaseURL: p.URL, Type: p.Protocol, Local: &local}
	// Never reuse a name with an unrelated stored key, even after a provider
	// was removed. The next restart would otherwise send it to the new URL.
	keys := LoadAuth()
	name := p.Service
	for n := 2; ; n++ {
		existing, taken := next.Providers[name]
		if keys[name] == "" && next.rawKeys[name] == "" {
			if !taken {
				break
			}
			if strings.TrimSuffix(existing.BaseURL, "/") == p.URL && existing.Type == p.Protocol && existing.APIKey == "" && (existing.Local == nil || *existing.Local) {
				provider = existing
				break
			}
		}
		name = fmt.Sprintf("%s-%d", p.Service, n)
	}
	next.Providers[name] = provider
	next.SetRawKey(name, "")
	for _, key := range []string{"chat", "think", "code", "reviewer"} {
		r, ok := next.Roles[key]
		if !ok {
			continue
		}
		window := chosen.Window
		// Native runtimes negotiate their *loaded* context separately.
		if p.Protocol != "" || p.Service == "lmstudio" {
			window = 0
		}
		next.Roles[key] = r.ForLocalChat(key, name, chosen.ID, window)
	}
	if image != "" {
		next.Roles["image"] = Role{Provider: name, Model: image}
	} else if _, ok := next.Roles["image"]; !ok {
		next.Roles["image"] = Role{Model: "off"}
	}
	if err := next.Validate(); err != nil {
		return nil, "", err
	}
	return &next, name, nil
}

// CreateLocalConfig produces a portable, credential-free profile from the
// stock template. It never reads an existing config or replaces a user's file.
func CreateLocalConfig(path, lang string, p LocalSetup, chat, image string) error {
	var c Config
	if err := yaml.Unmarshal([]byte(defaultTemplate()), &c); err != nil {
		return err
	}
	c.Language = lang
	c.Providers = map[string]Provider{}
	next, _, err := c.localSelection(p, chat, image)
	if err != nil {
		return err
	}
	raw, err := yaml.Marshal(next)
	if err != nil {
		return err
	}
	return createPrivateFile(path, raw)
}

// ForLocalChat adapts context and sampling to a local chat model without
// changing the role's permissions, user config or any other conversation.
func (r Role) ForLocalChat(kind, name, id string, window int) Role {
	r.Provider, r.Model = name, id
	r.FallbackProvider, r.FallbackModel, r.Think, r.Prompt = "", "", "", ""
	r.Temperature = 0
	r.ContextWindow = 0
	if window >= 2048 && window <= 2_000_000 {
		r.ContextWindow = window
	}
	r.MaxTokens = 4096
	if kind == "code" || kind == "think" {
		r.MaxTokens = 8192
		if r.ContextWindow >= 65536 {
			r.MaxTokens = 16384
		}
	}
	if r.ContextWindow > 0 {
		r.MaxTokens = min(r.MaxTokens, r.ContextWindow/3)
	}
	return r
}
