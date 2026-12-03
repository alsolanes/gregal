package cli

import (
	"io"
	"log"
	"os"
	"path/filepath"
)

// tuiLogMax és la mida a partir de la qual tui.log es buida en obrir-lo:
// només serveix per mirar què ha passat a l'última sessió, no és un arxiu.
const tuiLogMax = 4 << 20

// logDelTUI envia el log estàndard a <dir>/tui.log mentre el TUI té el
// terminal: les línies de log.Printf de l'agent (notes, memòria, scout…)
// anaven a stderr i sortien enmig de la pantalla de Bubble Tea, trencant el
// quadre d'escriure. Si el fitxer no es pot obrir, el log es descarta.
// Torna la funció que deixa el log com estava (stderr per a la resta de
// modes) i tanca el fitxer.
func logDelTUI(dir string) func() {
	prev := log.Writer()
	var f *os.File
	if err := os.MkdirAll(dir, 0o700); err == nil {
		path := filepath.Join(dir, "tui.log")
		flags := os.O_CREATE | os.O_APPEND | os.O_WRONLY
		if st, err := os.Stat(path); err == nil && st.Size() > tuiLogMax {
			flags |= os.O_TRUNC
		}
		f, _ = os.OpenFile(path, flags, 0o600)
	}
	if f != nil {
		log.SetOutput(f)
	} else {
		log.SetOutput(io.Discard)
	}
	return func() {
		log.SetOutput(prev)
		if f != nil {
			_ = f.Close()
		}
	}
}
