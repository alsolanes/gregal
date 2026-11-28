package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/llm"
)

// convoLlarga fabrica una conversa que segur que passa del llindar.
func convoLlarga(missatges int) []llm.Message {
	gruix := strings.Repeat("línia de feina amb prou text per omplir context. ", 200)
	out := make([]llm.Message, 0, missatges)
	for i := 0; i < missatges; i++ {
		rol := "user"
		if i%2 == 1 {
			rol = "assistant"
		}
		out = append(out, llm.Message{Role: rol, Content: gruix})
	}
	return out
}

func servidorAmbResumidor(t *testing.T, resum string, trucades *atomic.Int32) *Server {
	t.Helper()
	prov := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		trucades.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"choices":[{"message":{"content":"` + resum + `"}}]}`))
	}))
	t.Cleanup(prov.Close)
	s := goalTestServer(t)
	s.cfg.Providers = map[string]config.Provider{"p": {BaseURL: prov.URL + "/v1"}}
	return s
}

// El TUI compactava sol des del principi; la finestra, que és on es passen
// les hores, no compactava mai. Una sessió llarga creixia fins que el model
// retallava el context pel seu compte —sense dir-ho— o petava.
func TestLaFinestraCompactaSolaQuanLaConversaNoHiCap(t *testing.T) {
	var trucades atomic.Int32
	s := servidorAmbResumidor(t, "Resum dens del que portàvem.", &trucades)
	s.convo = convoLlarga(40)
	p, role := s.roleRef()

	s.compactaSiCal(context.Background(), p, role, nil)

	// Amb una conversa tan llarga, el resum és jeràrquic: diverses crides
	// (map) i una de combinació (reduce). El que importa és que es faci.
	if trucades.Load() < 1 {
		t.Fatalf("calia demanar un resum al model, i no s'ha fet cap crida")
	}
	if len(s.convo) != 5 {
		t.Errorf("després de compactar han de quedar el resum i els 4 darrers missatges, en queden %d", len(s.convo))
	}
	if s.compacted == "" {
		t.Error("el resum no s'ha desat")
	}
	// El resum va al davant de la conversa com a missatge marcat, no al
	// system prompt: compactar no ha de canviar el prefix estable.
	if len(s.convo) == 0 || !agent.EsResum(s.convo[0]) || !strings.Contains(s.convo[0].Content, "Resum dens del que portàvem.") {
		t.Error("el resum no arriba a la conversa: el torn següent oblidaria tot el que s'ha fet")
	}
	if strings.Contains(s.sysPrompt(), "Resum dens del que portàvem.") {
		t.Error("el resum no ha d'anar al system prompt")
	}
	// Una segona compactació no l'acumula: el resum nou substitueix el vell.
	s.convo = append(s.convo, convoLlarga(40)...)
	s.compactaSiCal(context.Background(), p, role, nil)
	n := 0
	for _, m := range s.convo {
		if agent.EsResum(m) {
			n++
		}
	}
	if n != 1 {
		t.Errorf("hi ha d'haver un sol resum a la conversa, n'hi ha %d", n)
	}
}

// Si el resum falla, val més continuar amb la conversa llarga que perdre el
// torn: el model encara pot respondre, i si no, l'error serà seu i visible.
func TestSiElResumFallaElTornContinua(t *testing.T) {
	prov := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", 500)
	}))
	defer prov.Close()
	s := goalTestServer(t)
	s.cfg.Providers = map[string]config.Provider{"p": {BaseURL: prov.URL + "/v1"}}
	s.convo = convoLlarga(40)
	p, role := s.roleRef()

	s.compactaSiCal(context.Background(), p, role, nil)

	if len(s.convo) != 40 {
		t.Errorf("amb el resum fallat la conversa s'ha de quedar sencera, i en queden %d", len(s.convo))
	}
	if s.compacted != "" {
		t.Errorf("s'ha desat un resum que no existeix: %q", s.compacted)
	}
}
