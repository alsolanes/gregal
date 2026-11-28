package web

import (
	"bytes"
	"encoding/json"
	"io/fs"

	"slices"
	"strings"
	"testing"

	"golang.org/x/image/webp"
)

type charactersManifest struct {
	Size, Fps, MaskSize int
	Files, Mask, Cap    string
	Silhouettes         map[string]string
	Caps                []string
	Moods               map[string]struct {
		Frames, Still int
		Loop          *bool
	}
}

// Els personatges de plastilina (tools/characters/build.py) són fulls de
// fotogrames en fila: el manifest ha de dir exactament quins fitxers hi ha i
// de quina mida, perquè els reproductors hi confien sense mirar-los. Totes
// les famílies són de 256 px amb la màscara a 128 (157): un mòbil dibuixa un
// vent a 72-96 dp, de 190 a 340 px.
func TestCharactersManifestMatchesSheets(t *testing.T) {
	m := loadCharactersManifest(t)
	if m.Size != 256 || m.MaskSize != 128 {
		t.Fatalf("el manifest diu fotogrames de %d px i màscara de %d, no 256 i 128", m.Size, m.MaskSize)
	}
	expected := map[string]bool{"app/characters/manifest.json": true}
	for silhouette := range m.Silhouettes {
		for mood, spec := range m.Moods {
			if spec.Frames <= 0 || spec.Loop == nil || spec.Still < 0 || spec.Still >= spec.Frames {
				t.Fatalf("%s: frames=%d loop=%v still=%d", mood, spec.Frames, spec.Loop, spec.Still)
			}
			names := strings.NewReplacer("<silhouette>", silhouette, "<mood>", mood)
			sheets := map[string]int{m.Files: m.Size, m.Mask: m.MaskSize}
			if slices.Contains(m.Caps, silhouette) {
				sheets[m.Cap] = m.MaskSize
			}
			for pattern, size := range sheets {
				path := "app/characters/" + names.Replace(pattern)
				expected[path] = true
				checkSheet(t, path, spec.Frames, size)
			}
		}
	}
	// Llegendes (folk) are not sheets: three still layers per character (tools/characters/felt.py).
	for _, who := range []string{"minairo", "dona", "tio"} {
		for _, layer := range []string{".webp", ".mask.webp", ".eyes.webp"} {
			path := "app/characters/folk/" + who + layer
			if _, err := fs.Stat(assets, path); err != nil {
				t.Errorf("falta %s: %v", path, err)
			}
			expected[path] = true
		}
	}
	err := fs.WalkDir(assets, "app/characters", func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && !expected[path] {
			t.Errorf("%s no és al manifest", path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func loadCharactersManifest(t *testing.T) charactersManifest {
	t.Helper()
	raw, err := assets.ReadFile("app/characters/manifest.json")
	if err != nil {
		t.Fatalf("manifest no incrustat: %v", err)
	}
	var m charactersManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("manifest: %v", err)
	}
	if m.Size <= 0 || m.MaskSize <= 0 || m.Fps <= 0 || len(m.Silhouettes) == 0 || len(m.Moods) == 0 {
		t.Fatalf("manifest incomplet: %+v", m)
	}
	return m
}

func checkSheet(t *testing.T, path string, frames, size int) {
	t.Helper()
	sheet, err := assets.ReadFile(path)
	if err != nil {
		t.Fatalf("falta %s: %v", path, err)
	}
	cfg, err := webp.DecodeConfig(bytes.NewReader(sheet))
	if err != nil {
		t.Fatalf("%s no és WebP: %v", path, err)
	}
	if cfg.Width != frames*size || cfg.Height != size {
		t.Fatalf("%s fa %dx%d, el manifest diu %d fotogrames de %d", path, cfg.Width, cfg.Height, frames, size)
	}
}
