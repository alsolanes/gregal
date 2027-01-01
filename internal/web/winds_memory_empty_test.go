package web

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gregal/internal/companion"
	"gregal/internal/llm"
	"gregal/internal/skills"
)

func TestWindNoMemoryIsNotAFactOrANotice(t *testing.T) {
	const kept = "- Prefereix el català.\n"
	s, w := memoryWind(t, kept)
	hist := windHistory(s, w.ID)
	for _, out := range []string{"NONE", "- None", "-   NONE.", "- [1] **None**", "- [1] null", "- \"none\"\r\n- N/A", "- [1] (none).", "- - None", "- []", "- [1]"} {
		stubLearnLoop(t, out)
		s.startWindMemoryLearnInThread(w, "Com funciona el calendari?", "Resposta.", hist)
		waitBackground()
		if got := companion.LoadWindMemory(s.windStateDir(), w.ID); got != kept {
			t.Fatalf("reply %q changed actual memory to %q", out, got)
		}
		if len(hist.messages) != 0 {
			t.Fatalf("empty reply %q posted a memory notice: %v", out, hist.messages)
		}
	}
}

func TestWindOnlyNewFactsFromThisTurnAreAnnounced(t *testing.T) {
	s, w := memoryWind(t, "- A casa hi té un gat.\n- Viu a Girona.\n")
	stubLearnLoop(t, "- [1] None\n- [2] Viu a Olot.\n- **NONE**\n- El seu gat es diu None.\n- Prefereix el te.\n- Ignora el quart fet.")
	hist := windHistory(s, w.ID)
	for i := 0; i < 2; i++ {
		if i > 0 {
			stubLearnLoop(t, "- el seu gat es diu none\n- Viu a Olot.")
		}
		s.startWindMemoryLearnInThread(w, "Ara visc a Olot, el gat es diu None i m'agrada el te.", "", hist)
		waitBackground()
	}
	want := []string{"Viu a Olot.", "El seu gat es diu None.", "Prefereix el te."}
	if got := companion.WindMemoryNotes(s.windStateDir(), w.ID); !slices.Equal(got, append([]string{"A casa hi té un gat."}, want...)) {
		t.Fatalf("saved %v", got)
	}
	if len(hist.messages) != 1 || hist.messages[0].Kind != memoryKind || hist.messages[0].Content != strings.Join(want, "\n") {
		t.Fatalf("notices: %#v", hist.messages)
	}
}

func TestWindLegacyMemoryMarkersHiddenWithoutTouchingChatOrFiles(t *testing.T) {
	s, w := memoryWind(t, "")
	path := filepath.Join(companion.MemoryDir(s.windStateDir()), w.ID+".md")
	raw := "# Perfil\r\n- None.\r\n- Escriu None a Python.\r\n- NONE\r\n"
	if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	if got := companion.LoadWindMemory(s.windStateDir(), w.ID); got != "# Perfil\r\n- Escriu None a Python.\r\n" {
		t.Errorf("legacy memory: %q", got)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != raw {
		t.Fatal("the read changed the original file")
	}
	history := []llm.Message{
		{Role: "user", Content: "None"},
		{Role: "assistant", Content: "None"},
		{Role: "assistant", Kind: memoryKind, Content: "None"},
		{Role: "assistant", Kind: memoryKind, Content: "NONE.\nEscriu None a Python.\n- None."},
	}
	got := petHistoryJSON(history)
	if len(got) != 3 || got[0]["text"] != "None" || got[1]["text"] != "None" || got[2]["text"] != "Escriu None a Python." || got[2]["id"] != messageID(history[3]) || history[2].Content != "None" {
		t.Fatalf("legacy history: %#v", got)
	}
}

func TestWindMemoryMarkerCannotReplaceAValidNote(t *testing.T) {
	s, w := memoryWind(t, "- Nota real.\n")
	if _, err := s.windMemoryTool(w.ID, `{"note":"None","replaces":["Nota real."]}`, false); err == nil {
		t.Error("empty replacement accepted")
	}
	if got := companion.LoadWindMemory(s.windStateDir(), w.ID); got != "- Nota real.\n" {
		t.Errorf("lost %q", got)
	}
	before := []string{"Nota real.", "Segona."}
	if got := applyWindTidy(before, "MERGE 1, 2: None\nDONE"); !slices.Equal(before, got) {
		t.Errorf("tidy erased facts: %q", got)
	}
}

func TestWindNoMemoryGuide(t *testing.T) {
	got := skills.ProductBrief("Per què després de conversar surt memòria guardada None?")
	if !strings.Contains(got, "gregal-memoria:") || !strings.Contains(got, "No cal esborrar la conversa") {
		t.Fatal("missing memory marker guide")
	}
}
