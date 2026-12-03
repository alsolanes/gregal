package web

import (
	"testing"

	"gregal/internal/llm"
)

// El torn de Gregal ha d'avisar igual que un vent: si l'app és fora, el mòbil
// ho ha de saber. La novetat és el camí que ja porta push, sondeig i dedupe.
func TestRecordTornAcabat(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := remindTestServer(t)
	s.recordTornAcabat("  He mirat els bitllets: el més barat surt a les 7:15.  ", "2026-12-03-bitllets")

	got := getNovetats(t, s, 0)
	if len(got) != 1 {
		t.Fatalf("novetats = %d, calia 1", len(got))
	}
	n := got[0]
	if n.Source != "torn" || n.Wind != gregalWindID || n.Name != "Gregal" {
		t.Fatalf("novetat del torn = %+v", n)
	}
	// Tocar l'avís ha d'obrir aquesta conversa de Codi, no el xat de Gregal.
	if n.Conversation != "2026-12-03-bitllets" {
		t.Fatalf("conversation = %q", n.Conversation)
	}
	if n.Text != "He mirat els bitllets: el més barat surt a les 7:15." {
		t.Fatalf("text = %q (calia sense espais als caps)", n.Text)
	}
	if n.Quiet {
		t.Fatal("quiet: el torn que has demanat ha de sonar")
	}
	if n.ID == "" || n.Ts <= 0 {
		t.Fatalf("id/ts buits: %+v", n)
	}
	// Un torn no és una targeta per decidir: no ha d'omplir la safata «Avui».
	if n.Card != "" {
		t.Fatalf("card = %q, el torn no n'ha de portar", n.Card)
	}
}

// Un vent que espera el teu permís avisa amb el seu nom i el seu fil: abans
// sortia com a «Gregal» i el mòbil obria el xat de Gregal.
func TestRecordTornNecessitaPortaAlVent(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := remindTestServer(t)
	id := s.recordTornNecessita(s.windLloc("marinada"), "go build")
	if id == "" {
		t.Fatal("cap avís")
	}
	got := getNovetats(t, s, 0)
	if len(got) != 1 || got[0].Wind != "marinada" || got[0].Name == "Gregal" || got[0].Conversation != "" {
		t.Fatalf("avís del vent = %+v", got)
	}
	// El vent Gregal (o cap) continua sent Gregal.
	if l := s.windLloc(gregalWindID); l.Wind != "" {
		t.Fatalf("Gregal no és un altre vent: %+v", l)
	}
}

// Una aprovació del primer torn d'una conversa nova: la conversa encara no
// s'havia desat, però l'avís ja ha de saber on porta.
func TestConversaDesadaDesaSiCal(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := remindTestServer(t)
	if got := s.conversaDesada(); got != "" {
		t.Fatalf("sense missatges no hi ha conversa: %q", got)
	}
	s.mu.Lock()
	s.convo = append(s.convo, llm.Message{Role: "user", Content: "fes una app"})
	s.mu.Unlock()
	name := s.conversaDesada()
	if name == "" {
		t.Fatal("la conversa amb missatges s'ha de desar i tenir nom")
	}
	if again := s.conversaDesada(); again != name {
		t.Fatalf("el nom ha de ser estable: %q vs %q", name, again)
	}
}
