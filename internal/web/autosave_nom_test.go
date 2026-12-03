package web

import (
	"path/filepath"
	"sync"
	"testing"

	"gregal/internal/llm"
)

// Dues pestanyes que desen la primera vegada alhora han de deixar dues
// converses: abans podien rebre el mateix nom (mateix mil·lisegon) i la
// segona sobreescrivia la primera.
func TestAutosaveDuesConversesNovesAlhora(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	a, b := hubTestServer(t), hubTestServer(t)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i, s := range []*Server{a, b} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.mu.Lock()
			defer s.mu.Unlock()
			s.convo = []llm.Message{{Role: "user", Content: []string{"primera", "segona"}[i]}}
			<-start
			s.autosaveLocked()
		}()
	}
	close(start)
	wg.Wait()
	if a.convoFile == "" || a.convoFile == b.convoFile {
		t.Fatalf("noms: %q i %q", a.convoFile, b.convoFile)
	}
	files, _ := filepath.Glob(filepath.Join(a.sessDir(), "*.json"))
	if len(files) != 2 {
		t.Fatalf("%d converses desades, n'esperava 2: %v", len(files), files)
	}
}
