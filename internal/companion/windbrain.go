package companion

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// El cervell d'un vent: el que la persona li ha escrit sobre el seu tema (o
// el que porta un vent importat). És un markdown senzill dins l'estat de
// l'usuari, llegible, editable i portàtil: <windID>.md

const MaxWindKnowledgeBytes = 24 * 1024

var brainMu sync.Mutex

// BrainDir és la carpeta dels cervells dels vents.
func BrainDir(stateDir string) string { return filepath.Join(stateDir, "wind-knowledge") }

func brainPath(stateDir, windID string) string {
	return filepath.Join(BrainDir(stateDir), slug(windID)+".md")
}

// LoadWindBrain torna el que el vent ja sap del seu tema ("" si res).
func LoadWindBrain(stateDir, windID string) string {
	raw, err := os.ReadFile(brainPath(stateDir, windID))
	if err != nil {
		return ""
	}
	return string(raw)
}

// ReplaceWindBrain replaces the complete markdown (including empty text).
// It shares the append lock, and publishes only a complete file via rename.
func ReplaceWindBrain(stateDir, windID, text string) error {
	if windID == "" || slug(windID) != windID {
		return fmt.Errorf("invalid wind id")
	}
	if len(text) > MaxWindKnowledgeBytes {
		return fmt.Errorf("knowledge exceeds %d bytes", MaxWindKnowledgeBytes)
	}
	brainMu.Lock()
	defer brainMu.Unlock()
	return writeWindBrain(stateDir, windID, text)
}

func writeWindBrain(stateDir, windID, text string) error {
	if err := os.MkdirAll(BrainDir(stateDir), 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(BrainDir(stateDir), ".knowledge-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.WriteString(text); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), brainPath(stateDir, windID))
}

// WindBrainSystem afegeix el cervell al brief del vent: què ja sap.
func WindBrainSystem(brain string) string {
	if strings.TrimSpace(brain) == "" {
		return ""
	}
	return "\n\nSAVED NOTES ABOUT YOUR TOPIC (past facts, possibly outdated: check what can change). Never reuse past odds, forecasts or standings as current. Verify against fresh sources or say you cannot confirm:\n" + brain
}
