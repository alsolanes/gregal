package agent

import "testing"

type memDurable map[string]bool

func (m memDurable) Has(sig string) bool { return m[sig] }
func (m memDurable) Add(sig string)      { m[sig] = true }

// Des del mòbil contra un servidor, el «sempre» es perdia en reiniciar o en
// obrir una altra conversa: amb un magatzem durable, el que s'ha permès hi
// queda i Clear (conversa nova) no l'esborra.
func TestRememberDurableSurvivesClear(t *testing.T) {
	store := memDurable{}
	r := NewRemember()
	r.SetDurable("web", func() Durable { return store })
	r.Allow("web", "bash\x00prefix:go build")
	if !store["bash\x00prefix:go build"] {
		t.Fatal("Allow must also write the durable store")
	}
	r.Clear("web")
	if !r.Allowed("web", "bash\x00prefix:go build") {
		t.Fatal("a durable permission must survive Clear (new conversation)")
	}
	// Una altra sessió (un Remember nou) amb el mateix magatzem: també.
	other := NewRemember()
	other.SetDurable("web", func() Durable { return store })
	if !other.Allowed("web", "bash\x00prefix:go build") {
		t.Fatal("a new session with the same project store must see it")
	}
	// Un altre àmbit no el veu.
	if other.Allowed("tui", "bash\x00prefix:go build") {
		t.Fatal("other scopes have no durable store")
	}
	// Sense projecte (la funció torna nil), només memòria.
	none := NewRemember()
	none.SetDurable("web", func() Durable { return nil })
	none.Allow("web", "x")
	if !none.Allowed("web", "x") {
		t.Fatal("memory still works without a durable store")
	}
}

// Les ordres que escriu el model gairebé sempre porten cd, 2>&1 i | tail:
// abans eren l'ordre exacta i «sempre» no tornava a coincidir mai.
