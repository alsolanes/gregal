package web

import (
	"crypto/sha256"
	"net/http"
	"strings"
	"sync"
	"time"

	"gregal/internal/config"
	"gregal/internal/llm"
)

// Keep credential presence separate from a local endpoint that needs no key.
func keylessLocal(p config.Provider) bool {
	if strings.TrimSpace(p.APIKey) != "" || strings.TrimSpace(p.BaseURL) == "" {
		return false
	}
	if p.Local != nil {
		return *p.Local
	}
	return llm.IsLocalBase(p.BaseURL)
}

// Only catalogues are shared. Roles and selections are read on every request.
type modelDirectory struct {
	mu      sync.Mutex
	entries map[string]*catalogueEntry
}

type catalogueEntry struct {
	base    string
	key     [32]byte
	done    chan struct{}
	expires time.Time
	infos   []llm.ModelInfo
	err     error
}

func (d *modelDirectory) list(name, base, key string, refresh bool) ([]llm.ModelInfo, error) {
	digest := sha256.Sum256([]byte(key))
	d.mu.Lock()
	if d.entries == nil {
		d.entries = make(map[string]*catalogueEntry)
	}
	if e := d.entries[name]; e != nil && e.base == base && e.key == digest &&
		(e.expires.IsZero() || (!refresh && time.Now().Before(e.expires))) {
		d.mu.Unlock()
		<-e.done
		return e.infos, e.err
	}
	e := &catalogueEntry{base: base, key: digest, done: make(chan struct{})}
	d.entries[name] = e
	d.mu.Unlock()

	e.infos, e.err = fetchModelInfo(base, key)
	d.mu.Lock()
	e.expires = time.Now().Add(20 * time.Second)
	if e.err != nil {
		e.expires = time.Now().Add(3 * time.Second)
	}
	close(e.done)
	d.mu.Unlock()
	return e.infos, e.err
}

// Explicit selections must be confirmed by the provider, even if a recent
// catalogue was used to populate the picker.
func (s *Server) validateChatModel(w http.ResponseWriter, providerName string, provider config.Provider, modelName string) bool {
	infos, err := s.catalogues.list(providerName, provider.BaseURL, provider.APIKey, true)
	if err != nil {
		http.Error(w, "no puc validar els models del provider: "+err.Error(), http.StatusBadGateway)
		return false
	}
	kind := modelKindIn(infos, modelName)
	if kind == "" {
		http.Error(w, "model no disponible al provider", http.StatusBadRequest)
		return false
	}
	// El model de la feina (i el dels vents) és de xat: un model d'imatges
	// o d'embeddings triat aquí fallaria al primer torn.
	if kind != llm.ModelKindChat {
		http.Error(w, s.notChatModel(modelName, kind), http.StatusBadRequest)
		return false
	}
	return true
}
