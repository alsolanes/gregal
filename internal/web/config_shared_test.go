package web

import (
	"maps"
	"sync"
	"testing"
)

func TestAmbClauISenseClauNoTocaElMapaOriginal(t *testing.T) {
	orig := map[string]int{"a": 1}
	amb := ambClau(orig, "b", 2)
	sense := senseClau(orig, "a")
	if !maps.Equal(orig, map[string]int{"a": 1}) {
		t.Fatalf("l'original ha canviat: %v", orig)
	}
	if !maps.Equal(amb, map[string]int{"a": 1, "b": 2}) || len(sense) != 0 {
		t.Fatalf("amb=%v sense=%v", amb, sense)
	}
	if m := ambClau[string, int](nil, "x", 1); m["x"] != 1 {
		t.Fatalf("des d'un mapa nil: %v", m)
	}
}

// Dues sessions del mateix Hub comparteixen la config. Abans cada una hi
// escrivia sota el seu s.mu i el runtime de Go aturava el procés amb
// «concurrent map writes» o «concurrent map iteration and map write». Ara
// canvien rols i proveïdors alhora mentre una tercera llegeix els mapes, i
// no es perd cap canvi.
func TestSessionsCanvienLaConfigAlhora(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	def := goalTestServer(t) // una config que Save accepta
	a, b := def.Hub().Session("a"), def.Hub().Session("b")
	if a.cfg != b.cfg {
		t.Fatal("les sessions ja no comparteixen la config: aquest test no prova res")
	}
	const n = 40
	stop := make(chan struct{})
	var lectors sync.WaitGroup
	lectors.Add(1)
	go func() {
		defer lectors.Done()
		for {
			select {
			case <-stop:
				return
			default:
			}
			roles, providers := modelMaps(def.cfg)
			for range roles {
			}
			for range providers {
			}
		}
	}()
	var wg sync.WaitGroup
	for i, s := range []*Server{a, b} {
		wg.Add(1)
		go func(i int, s *Server) {
			defer wg.Done()
			role := []string{"chat", "code"}[i]
			for j := range n {
				if _, err := s.providerAction("long_run", "", "", "", role, "", "", j%2 == 0, 0, 0); err != nil {
					t.Error(err)
					return
				}
				if _, err := s.providerAction("url", "p", "http://x/"+role, "", "", "", "", false, 0, 0); err != nil {
					t.Error(err)
					return
				}
			}
		}(i, s)
	}
	wg.Wait()
	close(stop)
	lectors.Wait()
	// L'última volta (j = n-1, senar) deixa els dos rols sense tirades llargues.
	for _, role := range []string{"chat", "code"} {
		r := def.cfg.Roles[role]
		if r.LongRun == nil || *r.LongRun {
			t.Errorf("%s: s'ha perdut l'últim canvi: %+v", role, r.LongRun)
		}
	}
}
