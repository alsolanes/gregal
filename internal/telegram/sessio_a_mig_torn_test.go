package telegram

import (
	"context"
	"testing"

	"gregal/internal/llm"
)

// Amb un torn en marxa, canviar de sessió, reanomenar-la o buidar-la no ha
// de tocar res: el torn, en acabar, desa la seva conversa amb el nom que hi
// hagi llavors, i sense aquesta barrera escrivia sobre una altra sessió.
func TestOrdresDeSessioNoToquenResAMigTorn(t *testing.T) {
	tg, model := newFakeTG(t), newFakeLLM(t)
	bot, _, _ := testBot(t, tg, model, nil)
	const xat = 1234567
	st := bot.state(xat)
	st.mu.Lock()
	st.name, st.busy = "feina-a", true
	st.convo = []llm.Message{{Role: "user", Content: "una tasca llarga"}}
	st.mu.Unlock()

	ctx := context.Background()
	bot.newSession(ctx, xat, st, "feina-b")
	bot.useSession(ctx, xat, st, "feina-b")
	bot.renameSession(ctx, xat, st, "feina-c")
	bot.clearSession(ctx, xat, st)

	st.mu.Lock()
	defer st.mu.Unlock()
	if st.name != "feina-a" || len(st.convo) != 1 {
		t.Fatalf("la sessió ha canviat a mig torn: nom %q, %d missatges", st.name, len(st.convo))
	}
}
