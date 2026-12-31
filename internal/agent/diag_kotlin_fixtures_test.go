package agent

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The Kotlin loop diagnostics are locked to small, self-contained sources
// under testdata/kotlin: the first build has the Float clock and the
// per-tick save, the corrected reference keeps integer minutes and saves
// on transitions, and the surrounding serializer and scene must stay out
// of the diagnostics. A later regexp change cannot silently stop flagging
// those defect classes. The full archives of the original review round
// (lab/) remain an optional integration check at the bottom of the file.
func fixtureSource(t *testing.T, variant, name string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "kotlin", variant, name))
	if err != nil {
		t.Fatalf("kotlin fixture %s/%s: %v", variant, name, err)
	}
	return strings.ReplaceAll(string(raw), "\r\n", "\n")
}

func TestFixtureDiagClockLine(t *testing.T) {
	src := fixtureSource(t, "loop", "GameState.kt")
	hint := capDiagN(kotlinLoopHint([]byte(src), []string{src}), MaxDiagChars)
	if !strings.Contains(hint, "Kotlin line 11") || !strings.Contains(hint, "609.375") {
		t.Fatalf("first build clock not flagged at line 11: %q", hint)
	}
	fixed := fixtureSource(t, "loop-fixed", "GameState.kt")
	if s := kotlinLoopHint([]byte(fixed), []string{fixed}); s != "" {
		t.Fatalf("corrected reference flagged: %q", s)
	}
}

func TestFixtureDiagSaveLine(t *testing.T) {
	src := fixtureSource(t, "loop", "GameViewModel.kt")
	hint := capDiagN(kotlinLoopHint([]byte(src), []string{src}), MaxDiagChars)
	if !strings.Contains(hint, "Kotlin line 22") || !strings.Contains(hint, "update loop") {
		t.Fatalf("first build save not flagged at line 22: %q", hint)
	}
	if !strings.Contains(hint, "applies its effects once") {
		t.Fatalf("resume-once guidance missing: %q", hint)
	}
	fixed := fixtureSource(t, "loop-fixed", "GameViewModel.kt")
	if s := kotlinLoopHint([]byte(fixed), []string{fixed}); s != "" {
		t.Fatalf("corrected reference flagged: %q", s)
	}
}

// The serializer and the scene must stay out of the loop diagnostics in
// the first build and in the corrected one: a frame function without a
// save and an entry point without a loop stay quiet too.
func TestFixtureDiagSerializerAndSceneQuiet(t *testing.T) {
	for _, name := range []string{"GameSerializer.kt", "SceneCanvas.kt", "GameScreen.kt", "MainActivity.kt"} {
		src := fixtureSource(t, "quiet", name)
		if s := kotlinLoopHint([]byte(src), []string{src}); s != "" {
			t.Fatalf("%s flagged: %q", name, s)
		}
	}
}

// The diagnostics run on the write path too, not only on direct calls.
func TestFixtureDiagViaWrite(t *testing.T) {
	old := getDiagMode()
	t.Cleanup(func() { SetDiagMode(old) })
	SetDiagMode("full")
	src := fixtureSource(t, "loop", "GameViewModel.kt")
	dir := t.TempDir()
	path := filepath.Join(dir, "GameViewModel.kt")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if hint := diagnosticaEdicio(path, []string{src}); !strings.Contains(hint, "Kotlin line 22") {
		t.Fatalf("write-path diagnostic missed the save: %q", hint)
	}
}

// labFixtureSource reads one source file from an archive of the original
// review round in lab/. The archives are offline fixtures; they are never
// modified and the tests below skip without them.
func labFixtureSource(t *testing.T, archive, path string) (string, int) {
	t.Helper()
	r, err := zip.OpenReader(filepath.Join("..", "..", "lab", archive))
	if err != nil {
		t.Skipf("lab fixture %s unavailable: %v", archive, err)
	}
	defer r.Close()
	for _, f := range r.File {
		if f.Name != path {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		defer rc.Close()
		data := make([]byte, f.UncompressedSize64)
		if _, err := io.ReadFull(rc, data); err != nil {
			t.Fatal(err)
		}
		text := strings.ReplaceAll(string(data), "\r\n", "\n")
		return text, strings.Count(text, "\n") + 1
	}
	t.Fatalf("%s: missing %s", archive, path)
	return "", 0
}

const labFixturePkg = "app/src/main/java/com/barri/nit/"

func TestLabArchiveDiagClockLine(t *testing.T) {
	src, _ := labFixtureSource(t, "vida-i-fonts.zip", labFixturePkg+"GameState.kt")
	hint := capDiagN(kotlinLoopHint([]byte(src), []string{src}), MaxDiagChars)
	if !strings.Contains(hint, "Kotlin line 120") || !strings.Contains(hint, "609.375") {
		t.Fatalf("first build clock not flagged at line 120: %q", hint)
	}
	fixed, _ := labFixtureSource(t, "vida-i-corregida-fonts.zip", labFixturePkg+"GameState.kt")
	if s := kotlinLoopHint([]byte(fixed), []string{fixed}); s != "" {
		t.Fatalf("corrected reference flagged: %q", s)
	}
}

func TestLabArchiveDiagSaveLine(t *testing.T) {
	src, _ := labFixtureSource(t, "vida-i-fonts.zip", labFixturePkg+"GameViewModel.kt")
	hint := capDiagN(kotlinLoopHint([]byte(src), []string{src}), MaxDiagChars)
	if !strings.Contains(hint, "Kotlin line 26") || !strings.Contains(hint, "update loop") {
		t.Fatalf("first build save not flagged at line 26: %q", hint)
	}
	if !strings.Contains(hint, "applies its effects once") {
		t.Fatalf("resume-once guidance missing: %q", hint)
	}
	fixed, _ := labFixtureSource(t, "vida-i-corregida-fonts.zip", labFixturePkg+"GameViewModel.kt")
	if s := kotlinLoopHint([]byte(fixed), []string{fixed}); s != "" {
		t.Fatalf("corrected reference flagged: %q", s)
	}
}

func TestLabArchiveDiagQuiet(t *testing.T) {
	for _, archive := range []string{"vida-i-fonts.zip", "vida-i-corregida-fonts.zip"} {
		for _, name := range []string{"GameSerializer.kt", "SceneCanvas.kt", "GameScreen.kt", "MainActivity.kt"} {
			src, _ := labFixtureSource(t, archive, labFixturePkg+name)
			if s := kotlinLoopHint([]byte(src), []string{src}); s != "" {
				t.Fatalf("%s/%s flagged: %q", archive, name, s)
			}
		}
	}
}
