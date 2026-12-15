package web

import (
	"testing"

	"gregal/internal/llm"
	"gregal/internal/session"
)

func TestThreadSubtitleCountsRequestsAndUsesOnlyLatestSafeCardName(t *testing.T) {
	card := func(title string) string {
		return webCardsMarkdown([]webCard{{Title: title, Path: "index.html", URL: "/p/00000000000000000000/index.html"}})
	}
	msgs := []llm.Message{
		{Role: "user", Content: "Fes un joc"},
		{Role: "assistant", Content: "Fet." + card("Tresors")},
		{Role: "user", Content: "Canvia el títol"},
		{Role: "user", Kind: "steer", Content: "I la pista"},
		{Role: "assistant", Content: "Fet." + card("Els sis tresors del mar")},
		{Role: "assistant", Kind: "memory", Content: card("Nota")},
		{Role: "assistant", Content: card("C:\\usuaris\\privat")},
		{Role: "assistant", Content: card("/p/00000000000000000000/index.html")},
		{Role: "assistant", Content: "```gregal-web\n{bad json"},
		{Role: "user", Content: "Molt bé" + card("No és una targeta de Gregal")},
	}
	if n, label := threadSubtitle(msgs); n != 3 || label != "Els sis tresors del mar" {
		t.Fatalf("got %d requests, label %q", n, label)
	}
	if n, label := threadSubtitle(msgs[5:]); n != 1 || label != "" {
		t.Fatalf("unsafe value in the inbox (%d, %q)", n, label)
	}
}

// Les converses d'encàrrec desades abans de c3b8a10f porten l'etiqueta per al
// model al primer missatge: en llegir-les es mostren com «Encàrrec de Gregal: …».
func TestWindThreadTitleOldHandoffPrefix(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	s.cfg.Language = "ca"
	postJSON(t, s.handleWinds, `{"name":"Ponent","color":"#7FB3E0","role":"El temps"}`)
	w, _ := s.winds.ByID(windIDByName(t, s, "Ponent"))
	name := s.windSessionName(w.ID)
	if _, err := session.SaveSession(s.sessDir(), session.Session{Name: name, Title: name, Convo: []llm.Message{
		{Role: "user", Content: "[Task handed over by the main agent] Fes un joc de la serp"},
		{Role: "assistant", Content: "Fet."},
	}}); err != nil {
		t.Fatal(err)
	}
	if got := threadTitle(s, name); got != "Encàrrec de Gregal: Fes un joc de la serp" {
		t.Fatalf("títol: %q", got)
	}
	h := windHistoryFor(s, name)
	h.mu.RLock()
	shown := h.messages[0].Content
	h.mu.RUnlock()
	if shown != "Encàrrec de Gregal: Fes un joc de la serp" {
		t.Fatalf("historial: %q", shown)
	}
}
