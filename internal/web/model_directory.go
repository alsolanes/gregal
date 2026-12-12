package web

import (
	"crypto/sha256"
	"sync"
	"time"

	"gregal/internal/llm"
)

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
