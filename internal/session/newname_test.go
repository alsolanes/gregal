package session

import (
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"testing"
	"time"

	"gregal/internal/llm"
)

// Dues converses noves desades alhora han de quedar com a dos fitxers. Abans
// NewName només distingia mil·lisegons: si totes dues el demanaven dins el
// mateix, rebien el mateix nom i la segona sobreescrivia la primera. Es
// repeteix unes quantes rondes perquè la coincidència no depengui de la sort.
func TestDuesConversesNovesAlhoraNoEsTrepitgen(t *testing.T) {
	for ronda := 0; ronda < 50; ronda++ {
		dir := t.TempDir()
		var wg sync.WaitGroup
		start := make(chan struct{})
		for i := 0; i < 2; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				if _, err := SaveSession(dir, Session{
					Name:  NewName(),
					Convo: []llm.Message{{Role: "user", Content: "hola"}},
				}); err != nil {
					t.Error(err)
				}
			}()
		}
		close(start)
		wg.Wait()
		files, _ := filepath.Glob(filepath.Join(dir, "*.json"))
		if len(files) != 2 {
			t.Fatalf("ronda %d: %d converses desades, n'esperava 2: %v", ronda, len(files), files)
		}
	}
}

// El format dels noms no canvia, i un nom que ja té fitxer (desat per un
// altre procés, o amb el rellotge enrere) no es torna a donar.
func TestNewNameInSaltaElsQueJaExisteixen(t *testing.T) {
	format := regexp.MustCompile(`^sessio-\d{8}-\d{6}-\d{3}$`)
	dir := t.TempDir()
	// Ocupa els noms dels propers mil·lisegons, com si un altre procés
	// hagués desat converses just ara.
	seguent := NewName()
	if !format.MatchString(seguent) {
		t.Fatalf("format nou: %q", seguent)
	}
	ocupats := map[string]bool{}
	newNameMu.Lock()
	t0 := newNameLast
	newNameMu.Unlock()
	for i := 1; i <= 5; i++ {
		n := nameAt(t0.Add(time.Duration(i) * time.Millisecond))
		ocupats[n] = true
		if err := os.WriteFile(filepath.Join(dir, n+".json"), []byte("{}"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	got := NewNameIn(dir)
	if !format.MatchString(got) {
		t.Fatalf("format nou: %q", got)
	}
	if ocupats[got] {
		t.Fatalf("NewNameIn ha donat %q, que ja té fitxer", got)
	}
}
