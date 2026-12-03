package cli

import (
	"bytes"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Mentre el TUI és obert, log.Printf no ha d'escriure al terminal (on
// trencava la pantalla) sinó a tui.log; en tancar, el log torna on era.
func TestLogDelTUIVaAlFitxerIEsRestaura(t *testing.T) {
	var abans bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&abans)
	defer log.SetOutput(prev)

	dir := filepath.Join(t.TempDir(), "dades")
	restaura := logDelTUI(dir)
	log.Printf("notes: 1 injectades")
	restaura()
	log.Printf("després")

	if strings.Contains(abans.String(), "injectades") {
		t.Fatalf("amb el TUI obert el log ha sortit pel terminal: %q", abans.String())
	}
	if !strings.Contains(abans.String(), "després") {
		t.Fatalf("en tancar el TUI el log no ha tornat on era: %q", abans.String())
	}
	b, err := os.ReadFile(filepath.Join(dir, "tui.log"))
	if err != nil || !strings.Contains(string(b), "notes: 1 injectades") {
		t.Fatalf("tui.log=%q err=%v", b, err)
	}
}

// Si no es pot crear el fitxer, el log es descarta: mai al terminal.
func TestLogDelTUISenseFitxerDescarta(t *testing.T) {
	var abans bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&abans)
	defer log.SetOutput(prev)

	// Un fitxer on hi hauria d'anar la carpeta: MkdirAll falla.
	blocat := filepath.Join(t.TempDir(), "fitxer")
	if err := os.WriteFile(blocat, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	restaura := logDelTUI(blocat)
	log.Printf("perdut")
	restaura()
	if abans.Len() != 0 {
		t.Fatalf("el log ha sortit pel terminal: %q", abans.String())
	}
}
