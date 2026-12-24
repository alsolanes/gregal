package session

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"gregal/internal/privatefile"
)

// Model defaults are shared by all conversations for one user. A process-wide
// lock protects the read/modify/write cycle when several web sessions select a
// model at the same time.
var modelDefaultsMu sync.Mutex

func modelDefaultsPath(user string) string { return modelDefaultsPathIn(baseDataDir(), user) }

func modelDefaultsPathIn(dataDir, user string) string {
	// Hash the identity rather than slugifying it: distinct usernames such as
	// "ana maria" and "ana-maria" must never share model preferences.
	identity := strings.TrimSpace(user)
	sum := sha256.Sum256([]byte(identity))
	return filepath.Join(dataDir, "model-preferences", hex.EncodeToString(sum[:])+".json")
}

// LoadModelDefaults returns the most recently selected model for each role
// for a user. The returned map is independent of the stored data.
func LoadModelDefaults(user string) (map[string]string, error) {
	modelDefaultsMu.Lock()
	defer modelDefaultsMu.Unlock()
	return readModelDefaults(modelDefaultsPath(user))
}

// LoadModelDefaultsIn llegeix (només lectura) els models triats per un
// usuari a la carpeta de dades d'un altre perfil (la de Gregal, des de
// Gregal Jocs, per importar-ne el model).
func LoadModelDefaultsIn(dataDir, user string) (map[string]string, error) {
	return readModelDefaults(modelDefaultsPathIn(dataDir, user))
}

// SaveModelDefault updates one role's default model for a user, preserving
// choices for the user's other roles.
func SaveModelDefault(user, role, selection string) error {
	return ChooseModelDefault(user, role, selection)
}

// ChooseModelDefault is SaveModelDefault that also forgets the choices in
// drop, in a single write: one chosen model replaces the older ones.
func ChooseModelDefault(user, role, selection string, drop ...string) error {
	role = strings.TrimSpace(role)
	selection = strings.TrimSpace(selection)
	if role == "" || selection == "" {
		return fmt.Errorf("session: buit rol o model per defecte")
	}
	return updateModelDefaults(user, func(defaults map[string]string) bool {
		for _, k := range drop {
			delete(defaults, k)
		}
		defaults[role] = selection
		return true
	})
}

// ClearModelDefaults restores the configured model for the supplied scopes
// only. Preserve the user's reasoning and specialist team preferences.
func ClearModelDefaults(user string, roles ...string) error {
	return updateModelDefaults(user, func(defaults map[string]string) bool {
		before := len(defaults)
		for _, k := range roles {
			delete(defaults, k)
		}
		return before != len(defaults)
	})
}

func updateModelDefaults(user string, update func(map[string]string) bool) error {
	modelDefaultsMu.Lock()
	defer modelDefaultsMu.Unlock()
	path := modelDefaultsPath(user)
	defaults, err := readModelDefaults(path)
	if err != nil {
		return err
	}
	if !update(defaults) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(defaults, "", "  ")
	if err != nil {
		return err
	}
	return privatefile.Write(path, raw)
}

func readModelDefaults(path string) (map[string]string, error) {
	defaults := map[string]string{}
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return defaults, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(raw, &defaults); err != nil {
		return nil, fmt.Errorf("session: preferències de model corruptes: %w", err)
	}
	if defaults == nil {
		defaults = map[string]string{}
	}
	return defaults, nil
}
