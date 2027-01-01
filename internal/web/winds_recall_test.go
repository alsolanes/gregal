package web

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gregal/internal/agent"
	"gregal/internal/companion"
	"gregal/internal/llm"
)

func selectiveRecallFixture(t *testing.T) (*Server, companion.Wind) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	t.Setenv("GREGAL_MEMORY", filepath.Join(t.TempDir(), "memory.md"))
	w := companion.Wind{ID: "marinada", Name: "Marinada"}
	mem := "- Em dic Ona.\n- No comparteixis dades.\n- Al·lèrgia als ous.\n- Tramuntana groc <!-- id=12345678 -->\n- Tramuntana verd <!-- conflict=12345678 -->\n- Tramuntana gris <!-- stale -->\n"
	for i := range 220 {
		mem += fmt.Sprintf("- El projecte M%03d genera informes separats per dia i grup.\n", i)
	}
	mem += "- Tramuntana sala Coral\n"
	if err := os.WriteFile(s.personalMemoryPath(), []byte(mem), 0600); err != nil {
		t.Fatal(err)
	}
	if err := companion.ReplaceWindMemory(s.windStateDir(), w.ID, "- TRAMUNTANA sala Coral\n- Taller ceràmica F72D"); err != nil {
		t.Fatal(err)
	}
	expired := "- Tramuntana caducat"
	if err := companion.ReplaceWindBrain(s.windStateDir(), w.ID, expired+"\n- Tramuntana biblioteca L032"); err != nil {
		t.Fatal(err)
	}
	marks, _ := json.Marshal(shelfDisk{Marks: map[string]shelfMark{respHash(w.ID, "", expired): {Kind: "temporary", Due: 1}}})
	path := s.shelfPath(w.ID)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, marks, 0600); err != nil {
		t.Fatal(err)
	}
	return s, w
}

func checkProfileAccess(t *testing.T, s *Server, w companion.Wind, m windChatMenu) {
	m.windID = w.ID
	ctx := context.WithValue(t.Context(), windChatMenuKey{}, m)
	args := `{"name":"saved-profile"}`
	for _, bad := range []context.Context{ctx, agent.WithSkillsDirs(ctx, s.windSkillsDir("other")), agent.WithSkillsDirs(t.Context(), s.windSkillsDir(w.ID))} {
		if _, ok := s.windKnowledgeTool(bad, "skill", args); ok {
			t.Fatal("cross-wind profile read")
		}
	}
	ctx = agent.WithSkillsDirs(ctx, s.windSkillsDir(w.ID))
	out, _, err := s.runWindWorkspaceTool(ctx, t.TempDir(), "skill", args)
	if err != nil || !strings.Contains(out, "F72D") || !strings.Contains(out, "M219") || strings.Contains(out, "groc") || strings.Contains(out, "verd") || strings.Contains(out, "gris") {
		t.Fatal("profile scope", err)
	}

}

func checkFollowupRecall(t *testing.T, s *Server, w companion.Wind, get func(string) (string, windChatMenu)) {
	_, other := get("Què diu el projecte M219?")
	if !strings.Contains(other.recall, "M219") || strings.Contains(other.recall, "M218") {
		t.Fatal(other.recall)
	}
	_, next := s.chatRecall(w.ID, "I a quina hora?", []llm.Message{{Role: "user", Content: "Taller de ceramica"}})
	if !strings.Contains(next, "F72D") {
		t.Fatal(next)
	}

}

func TestChatSelectiveRecall(t *testing.T) {
	s, w := selectiveRecallFixture(t)
	prev := []llm.Message{{Role: "user", Content: "Hola"}, {Role: "assistant", Content: "Hola!"}}
	get := func(q string) (string, windChatMenu) {
		b, m := windChatBlocks(windSystemBlocks(s, w, q, prev, true, true), q, prev)
		return joinPromptBlocks(b), m
	}
	base, empty := get("Calcula 7 × 12")
	if empty.recall != "" || strings.Contains(base, "M001") || !strings.Contains(base, "Ona") || !strings.Contains(base, "ous") || !strings.Contains(base, "comparteixis") {
		t.Fatal("unrelated facts or missing standing rule")
	}
	same, m := get("Tramuntana")
	if same != base || strings.Count(m.recall, "Coral") != 1 || !strings.Contains(m.recall, "L032") || strings.Contains(m.recall, "caducat") || strings.Count(m.recall, "Tramuntana") != 2 {
		t.Fatal(m.recall)
	}
	checkFollowupRecall(t, s, w, get)
	prompt := windTurnMessagesCtx("system", "", prev, "Tramuntana", time.Now(), 0)
	sent := chatReference(prompt, "", m.recall)
	if !strings.Contains(sent[len(sent)-1].Content, "Coral") || strings.Contains(prompt[len(prompt)-1].Content, "Coral") {
		t.Fatal("outgoing recall missing or persistent")
	}
	checkProfileAccess(t, s, w, m)
	if err := companion.ReplaceWindMemory(s.windStateDir(), w.ID, "- Tramuntana nou"); err != nil {
		t.Fatal(err)
	}
	_, changed := get("Tramuntana")
	if !strings.Contains(changed.recall, "nou") {
		t.Fatal("stale snapshot")
	}
}

func TestChatPrunedDecisions(t *testing.T) {
	prev := []llm.Message{{Role: "user", Content: "Correcció: sala Malva"}, {Role: "assistant", Content: "Correcció: sala Coral"}, {Role: "user", Kind: memoryKind, Content: "Correcció: sala Vermella"}}
	for i := range 20 {
		prev = append(prev, llm.Message{Role: "user", Content: fmt.Sprint(i)}, llm.Message{Role: "assistant", Content: strings.Repeat("x", 2800)})
	}
	turns := windPromptHistory(prev, 0, true)
	text := turns[0].Content
	if !strings.Contains(text, "Malva") || strings.Contains(text, "Coral") || strings.Contains(text, "Vermella") || strings.Contains(windChatTurns(prev, 0)[0].Content, "Malva") {
		t.Fatal(text)
	}
}
