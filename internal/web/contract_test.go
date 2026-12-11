package web

import (
	"os"
	"strings"
	"sync"
	"testing"
)

// El contracte HTTP s'ha de poder llegir sense mirar el codi: cada ruta
// /api registrada ha de sortir a docs/api-contract.md. Fins a la 1.0 el
// document anava per darrere del servidor; aquest test ho impedeix.
func TestContracteAPIDocumentat(t *testing.T) {
	s := hubTestServer(t)
	routes := s.Hub().APIRoutes()
	if len(routes) < 20 {
		t.Fatalf("només %d rutes registrades: el mux no s'ha construït", len(routes))
	}
	raw, err := os.ReadFile("../../docs/api-contract.md")
	if err != nil {
		t.Fatalf("no puc llegir el contracte: %v", err)
	}
	doc := string(raw)
	var falten []string
	for _, r := range routes {
		if !strings.Contains(doc, r) {
			falten = append(falten, r)
		}
	}
	if len(falten) > 0 {
		t.Fatalf("rutes sense documentar a docs/api-contract.md: %s", strings.Join(falten, ", "))
	}
}

// I a l'inrevés: el document no ha de prometre rutes que no existeixen.
func TestContracteSenseRutesInventades(t *testing.T) {
	s := hubTestServer(t)
	viva := map[string]bool{}
	for _, r := range s.Hub().APIRoutes() {
		viva[r] = true
	}
	raw, _ := os.ReadFile("../../docs/api-contract.md")
	doc := string(raw)
	for _, tok := range strings.Fields(strings.ReplaceAll(doc, "`", " ")) {
		tok = strings.Trim(tok, ",.;:()|")
		if !strings.HasPrefix(tok, "/api/") || strings.ContainsAny(tok, "{?*") {
			continue
		}
		if !viva[tok] {
			t.Errorf("el contracte documenta %s, que no existeix", tok)
		}
	}
}

// Les rutes dels jocs es documenten a alsolanes/gregal-jocs
// (docs/api-contract.md): aquí no n'hi ha cap.
func TestContracteSenseJocs(t *testing.T) {
	raw, err := os.ReadFile("../../docs/api-contract.md")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "/api/arena") || strings.Contains(string(raw), "/api/football") {
		t.Fatal("les rutes dels jocs van al contracte de gregal-jocs, no al de Gregal")
	}
}

// Dos hubs que construeixen el router alhora tenen cadascun les seves rutes
// (abans compartien una variable global i se la buidaven l'un a l'altre).
func TestRutesPerHubSenseEstatGlobal(t *testing.T) {
	a, b := hubTestServer(t).Hub(), hubTestServer(t).Hub()
	want := len(a.APIRoutes())
	var wg sync.WaitGroup
	got := make([]int, 8)
	for i := range got {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			h := a
			if i%2 == 1 {
				h = b
			}
			got[i] = len(h.APIRoutes())
		}(i)
	}
	wg.Wait()
	for i, n := range got {
		if n != want {
			t.Fatalf("construcció %d: %d rutes, n'esperava %d", i, n, want)
		}
	}
}
