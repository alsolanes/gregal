package web

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/agent"
	"gregal/internal/companion"
)

func memoryWind(t *testing.T, notes string) (*Server, companion.Wind) {
	t.Helper()
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	postJSON(t, s.handleWinds, `{"name":"Llevant","color":"#29ADFF","role":"sistema"}`)
	if err := companion.ReplaceWindMemory(s.windStateDir(), "llevant", notes); err != nil {
		t.Fatal(err)
	}
	return s, mustWindID(t, s, "llevant")
}

// L'eina memory d'un vent toca la seva memòria, no les notes d'un projecte.
func TestWindMemoryToolEditsItsOwnMemory(t *testing.T) {
	s, w := memoryWind(t, "- Viu a Olot.\n- Li agrada el te.\n")
	project := t.TempDir()
	run := func(args string) string {
		out, _, err := s.runWindWorkspaceTool(agent.WithSkillsDirs(context.Background(), s.windSkillsDir(w.ID)), project, "memory", args)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	run(`{"note":"Viu a Girona.","replaces":["- viu a olot"]}`)
	if got := companion.LoadWindMemory(s.windStateDir(), w.ID); got != "- Li agrada el te.\n- Viu a Girona.\n" {
		t.Fatalf("memory: %q", got)
	}
	if out := run(`{"replaces":["Té un gos."]}`); !strings.Contains(out, "not found") || !strings.Contains(out, "Viu a Girona.") {
		t.Fatalf("an unknown note must be reported with the current ones: %q", out)
	}
	run(`{"replaces":["Li agrada el te.","Viu a Girona."]}`)
	if got := companion.LoadWindMemory(s.windStateDir(), w.ID); got != "" {
		t.Fatalf("forgotten notes stay: %q", got)
	}
	if _, err := os.Stat(filepath.Join(project, ".gregal")); !os.IsNotExist(err) {
		t.Fatal("project notes were touched")
	}
}

// El que el model no esmenta, o esmenta malament, es queda com és.
func TestApplyWindTidyLosesNothingByOmission(t *testing.T) {
	notes := []string{"A", "B", "C", "D", "E"}
	for out, want := range map[string]string{
		"MERGE 1, 3: A i C\nDROP 4": "B|A i C|E",
		"":                          "A|B|C|D|E",
		"MERGE 1, 2:":               "A|B|C|D|E",
		"DROP 9\nDROP 0":            "A|B|C|D|E",
		"MERGE 1, 2: X\nDROP 2, 5":  "X|C|D",
	} {
		if cut := applyWindTidy(notes, out); len(cut) != len(notes) {
			t.Errorf("%q: a cut reply was applied: %v", out, cut)
		}
		if got := strings.Join(applyWindTidy(notes, out+"\nDONE"), "|"); got != want {
			t.Errorf("%q: %s, want %s", out, got, want)
		}
	}
}

func TestTidyWindMemoryKeepsUserEditsAndACopy(t *testing.T) {
	long := "- " + strings.Repeat("Té una bicicleta vermella al garatge. ", 120) + "\n- Li agrada el te.\n- Beu te cada dia.\n"
	s, w := memoryWind(t, long)
	dir := s.windStateDir()
	merge := func(context.Context, string) (string, error) {
		return "MERGE 2, 3: Beu te cada dia i li agrada.\nDONE", nil
	}
	windMemoryTidied.Delete(dir + "|" + w.ID)
	s.tidyWindMemory(context.Background(), w, func(ctx context.Context, p string) (string, error) {
		_ = companion.ReplaceWindMemory(dir, w.ID, "- Editat a mà.\n")
		return merge(ctx, p)
	})
	if got := companion.LoadWindMemory(dir, w.ID); got != "- Editat a mà.\n" {
		t.Fatalf("the user's edit must win: %q", got)
	}
	_ = companion.ReplaceWindMemory(dir, w.ID, long)
	windMemoryTidied.Delete(dir + "|" + w.ID)
	s.tidyWindMemory(context.Background(), w, merge)
	if got := companion.WindMemoryNotes(dir, w.ID); len(got) != 2 || got[1] != "Beu te cada dia i li agrada." {
		t.Fatalf("tidy: %q", got)
	}
	prev := filepath.Join(companion.MemoryDir(dir), w.ID+".prev")
	if raw, err := os.ReadFile(prev); err != nil || string(raw) != long {
		t.Fatalf("copy: %v", err)
	}
	_ = companion.ReplaceWindMemory(dir, w.ID, "")
	if _, err := os.Stat(prev); !os.IsNotExist(err) {
		t.Fatal("what the user erases must not survive in the copy")
	}
}
