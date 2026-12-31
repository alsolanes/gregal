//go:build gregal_lab

package agent

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// labFixtureSource reads one source file from an archive of the original
// review round in lab/. The archives are offline fixtures; they are never
// modified and the tests require GREGAL_LAB_DIR.
func labFixtureSource(t *testing.T, archive, path string) (string, int) {
	t.Helper()
	r, err := zip.OpenReader(filepath.Join(os.Getenv("GREGAL_LAB_DIR"), archive))
	if err != nil {
		t.Fatalf("lab fixture %s unavailable: %v", archive, err)
	}
	defer func() { _ = r.Close() }()
	for _, f := range r.File {
		if f.Name != path {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = rc.Close() }()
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
