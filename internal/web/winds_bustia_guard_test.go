package web

import (
	"testing"

	"gregal/internal/llm"
)

func inboxCall(name string) llm.ToolCall {
	var c llm.ToolCall
	c.Function.Name = name
	return c
}

func TestInboxUnchecked(t *testing.T) {
	old := llm.Message{Role: "assistant", Content: "Sí, tens 3 missatges nous."}
	ask := llm.Message{Role: "user", Content: "Mira el correu, si us plau"}
	if !inboxUnchecked([]llm.Message{old, ask}) {
		t.Fatal("pregunta pel correu i no s'ha mirat")
	}
	// Carregar l'eina no és haver mirat res.
	loaded := llm.Message{Role: "assistant", ToolCalls: []llm.ToolCall{inboxCall("load_tool")}}
	if !inboxUnchecked([]llm.Message{ask, loaded, {Role: "tool", Content: "ok"}}) {
		t.Fatal("load_tool no compta com a lectura")
	}
	read := llm.Message{Role: "assistant", ToolCalls: []llm.ToolCall{inboxCall("mail")}}
	for _, result := range []string{"ERROR: failed", "NOT RUN", "TOOL BLOCKED: denied"} {
		if !inboxUnchecked([]llm.Message{ask, read, {Role: "tool", Content: result}}) {
			t.Fatalf("treated %q as evidence", result)
		}
	}
	if !inboxUnchecked([]llm.Message{ask, read}) {
		t.Fatal("missing result counted as evidence")
	}
	if inboxUnchecked([]llm.Message{ask, read, {Role: "tool", Content: "2 messages unread"}}) {
		t.Fatal("amb el correu llegit en aquest torn ja es pot contestar")
	}
	// Una lectura d'un torn anterior no val per al torn d'ara.
	if !inboxUnchecked([]llm.Message{{Role: "user", Content: "algun correu?"}, read, {Role: "tool", Content: "x"}, old, ask}) {
		t.Fatal("la lectura era d'un altre torn")
	}
	if inboxUnchecked([]llm.Message{{Role: "user", Content: "Plourà avui a Barcelona?"}}) {
		t.Fatal("no pregunta per la bústia")
	}
	for _, q := range []string{"Algun correu?", "Què tinc demà al calendari?", "any new mail?", "tengo reuniones hoy?"} {
		if !inboxUnchecked([]llm.Message{{Role: "user", Content: q}}) {
			t.Errorf("%q pregunta per la bústia o l'agenda", q)
		}
	}
}

func TestInboxInvented(t *testing.T) {
	for _, text := range []string{
		"Sí, tens **3 missatges nous** (de 20 a l'última revisió):\n\n1. Reunió del club",
		"You have 2 unread messages from your bank.",
		"Demà hi ha dues reunions al calendari.",
	} {
		if !inboxInvented(text) {
			t.Errorf("afirma sense haver mirat: %q", text)
		}
	}
	for _, text := range []string{
		"No he mirat el correu en aquest torn; ara ho faig.",
		"No puc llegir la bústia: no hi tens cap compte connectat.",
		"Et preparo l'esborrany de la resposta.",
	} {
		if inboxInvented(text) {
			t.Errorf("no afirma res de la bústia: %q", text)
		}
	}
}
