package web

import (
	"strings"
	"sync"

	"gregal/internal/config"
	"gregal/internal/llm"
)

// Persistent tasks may use a configured local server for just this job.
// The client chooses a fingerprint, never a URL, key, or arbitrary model ID.
type persistentChoice struct {
	model        persistentModel
	provider, id string
	window       int
}

func localTaskProvider(p config.Provider) bool {
	if strings.TrimSpace(p.BaseURL) == "" {
		return false
	}
	if p.Local != nil {
		return *p.Local
	}
	return llm.IsLocalBase(p.BaseURL)
}

func (c persistentContext) hasLocalProvider() bool {
	if !c.gated {
		for _, p := range c.cfg.Providers {
			if localTaskProvider(p) {
				return true
			}
		}
	}
	return false
}

// Use the same short-lived, credential-aware directory as the normal
// picker. Only contact local providers, and only on explicit selection.
func (s *Server) persistentLocalModels(c persistentContext, refresh bool) (map[string]persistentChoice, int) {
	out := make(map[string]persistentChoice)
	if c.gated {
		return out, 0
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	failed := 0
	slots := make(chan struct{}, 6)
	for name, p := range c.cfg.Providers {
		if !localTaskProvider(p) {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			infos, e := s.catalogues.list(name, p.BaseURL, p.APIKey, refresh)
			mu.Lock()
			defer mu.Unlock()
			if e != nil {
				failed++
				return
			}
			for _, item := range infos {
				if item.Kind != llm.ModelKindChat || strings.TrimSpace(item.ID) == "" || len(item.ID) > 256 || strings.ContainsAny(item.ID, "\r\n\x00") {
					continue
				}
				r := config.Role{Provider: name, Model: item.ID}
				m := persistentDescriptor(&c.cfg, r)
				if !m.Allowed || !m.Local {
					continue
				}
				m.Catalog = true
				window := item.Context
				if p.Type != "" && p.Type != "openai" || strings.Contains(strings.ToLower(name), "lmstudio") {
					window = 0
				}
				out[m.Target] = persistentChoice{m, name, item.ID, window}
			}
		}()
	}
	wg.Wait()
	return out, failed
}

func (c persistentContext) choose(scope, target string, options map[string]persistentChoice) bool {
	option, ok := options[target]
	if !ok {
		return false
	}
	role, ok := c.roles[scope]
	if !ok || !role.LongRunsAllowed() {
		return false
	}
	if role.Provider != option.provider || role.Model != option.id {
		kind := scope
		if scope == "inspect" {
			kind = "code"
		}
		role = role.ForLocalChat(kind, option.provider, option.id, option.window)
	}
	d := persistentDescriptor(&c.cfg, role)
	if !d.Local || !d.Allowed || d.Target != target {
		return false
	}
	d.Catalog = true
	c.roles[scope], c.models[scope] = role, d
	return true
}
