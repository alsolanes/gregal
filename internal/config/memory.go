package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"gregal/internal/profile"
)

var (
	errRecordaDuplicat = errors.New("ja ho tens apuntat")
	errSenseProjecte   = errors.New("sense directori de projecte")
)

// UserMemory: memòria persistent entre sessions (~/.config/gregal/memory.md).
// L'usuari hi desa fets estables (preferències, context, decisions) amb
// /remember; el sistema la injecta a cada system prompt. L'agent no hi
// escriu sol (B1 explícit; res d'inferències silencioses).
const MaxUserMemoryChars = 8000

// UserMemoryPath retorna el fitxer (GREGAL_MEMORY o ~/.config/gregal/memory.md).
func UserMemoryPath() string {
	if p := strings.TrimSpace(os.Getenv("GREGAL_MEMORY")); p != "" {
		return p
	}
	return filepath.Join(profile.ConfigDir(), "memory.md")
}

// LoadUserMemory llegeix la memòria ("" si no n'hi ha). Retalla a
// MaxUserMemoryChars: és context de totes les sessions, ha de ser dens.
func LoadUserMemory() string {
	return LoadUserMemoryAt(UserMemoryPath())
}

// LoadUserMemoryAt reads only the supplied user's memory; never falls back.
// Torna la forma compacta per al prompt (seccions per tipus, sense els
// obsolets ni els comentaris de metadades).
func LoadUserMemoryAt(path string) string {
	text := LoadMemoryDoc(path).PromptText()
	if text == "" {
		return ""
	}
	if len([]rune(text)) > MaxUserMemoryChars {
		text = string([]rune(text)[:MaxUserMemoryChars]) + "\n…(truncated)"
	}
	return text
}

// userMemoryBlock el compon SystemPrompt (buit si no hi ha memòria).
func userMemoryBlock() string {
	if m := LoadUserMemory(); m != "" {
		return "\n\nUSER MEMORY (stable facts across sessions, high priority):\n" + m
	}
	return ""
}

// memFileMu serialitza les escriptures de llegir-modificar-escriure de
// tots els fitxers de memòria del procés (la memòria automàtica corre en
// segon pla mentre la persona fa /nota).
var memFileMu sync.Mutex

// UpdateMemoryFile llegeix el document, hi aplica fn i, si fn no falla,
// l'escriu en format v2.
func UpdateMemoryFile(path string, fn func(*MemoryDoc) error) error {
	memFileMu.Lock()
	defer memFileMu.Unlock()
	d := LoadMemoryDoc(path)
	if err := fn(&d); err != nil {
		return err
	}
	return SaveMemoryDoc(path, d)
}

// Nucli compartit per les dues memòries (usuari i projecte). Totes
// rebutgen buits i duplicats; un text que només detalla un record que ja
// hi és l'actualitza en lloc de crear-ne un altre.
func readEntries(path string) []string {
	return LoadMemoryDoc(path).Lines()
}

func appendEntry(path, text, usage string) error {
	_, err := addEntry(path, "", text, usage)
	return err
}

// addEntry és appendEntry amb tipus i el resultat de la comprovació.
func addEntry(path, typ, text, usage string) (SaveResult, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return SaveResult{}, errors.New(usage)
	}
	var res SaveResult
	err := UpdateMemoryFile(path, func(d *MemoryDoc) error {
		res = d.AddRecord(NewRecord(typ, text))
		return nil
	})
	if err != nil {
		return res, err
	}
	if res.Action == SaveRefreshed {
		return res, errRecordaDuplicat
	}
	return res, nil
}

func dropEntries(path, term, usage string) (int, error) {
	term = strings.ToLower(strings.TrimSpace(term))
	if term == "" {
		return 0, errors.New(usage)
	}
	if _, err := os.Stat(path); err != nil {
		return 0, nil
	}
	dropped := 0
	err := UpdateMemoryFile(path, func(d *MemoryDoc) error {
		dropped = d.RemoveRecords(term)
		if dropped == 0 {
			return errNoChange
		}
		return nil
	})
	if err == errNoChange {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return dropped, nil
}

var errNoChange = errors.New("no change")

// Remember afegeix una línia a la memòria d'usuari.
func Remember(text string) error {
	return RememberAt(UserMemoryPath(), text)
}

func RememberAt(path, text string) error {
	return appendEntry(path, text, "res a recordar: /remember <text>")
}

// Recall torna les línies d'usuari que contenen el terme (buit = totes).
func Recall(term string) []string {
	return RecallAt(UserMemoryPath(), term)
}

func RecallAt(path, term string) []string {
	return filterEntries(readEntries(path), term)
}

// Forget esborra línies d'usuari que contenen el terme i torna quantes.
func Forget(term string) (int, error) {
	return ForgetAt(UserMemoryPath(), term)
}

func ForgetAt(path, term string) (int, error) {
	return dropEntries(path, term, "què oblidem? /forget <terme>")
}

// filterEntries mai torna nil: els endpoints que serialitzen a JSON
// han d'emetre [] i no null (contracte de la UI Android/web).
func filterEntries(lines []string, term string) []string {
	out := []string{}
	term = strings.ToLower(strings.TrimSpace(term))
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}
		if term == "" || strings.Contains(strings.ToLower(l), term) {
			out = append(out, l)
		}
	}
	return out
}

// Projecte: notes persistents a <cwd>/.gregal/memory.md (equip/agent).
// Telegram queda fora: el cwd del bot no és cap projecte (nota honesta al
// pla). TUI/headless/web les carreguen soles pel cwd de cada sessió.

// ProjectMemoryPath retorna el fitxer de notes del projecte ("" si cwd buit).
func ProjectMemoryPath(cwd string) string {
	if strings.TrimSpace(cwd) == "" {
		return ""
	}
	return filepath.Join(cwd, ".gregal", "memory.md")
}

// Note afegeix una línia a les notes del projecte.
func Note(cwd, text string) error {
	p := ProjectMemoryPath(cwd)
	if p == "" {
		return errSenseProjecte
	}
	return appendEntry(p, text, "res a anotar: /nota <text>")
}

// NoteRecord desa una nota de projecte amb tipus i torna què n'ha fet la
// comprovació determinista (afegida, renovada o actualitzada). Un duplicat
// exacte no és error aquí: és SaveRefreshed.
func NoteRecord(cwd, typ, text string) (SaveResult, error) {
	p := ProjectMemoryPath(cwd)
	if p == "" {
		return SaveResult{}, errSenseProjecte
	}
	res, err := addEntry(p, typ, text, "res a anotar")
	if err == errRecordaDuplicat {
		err = nil
	}
	return res, err
}

// Notes torna les línies del projecte que contenen el terme (buit = totes).
func Notes(cwd, term string) []string {
	if p := ProjectMemoryPath(cwd); p != "" {
		return filterEntries(readEntries(p), term)
	}
	return nil
}

// ForgetNote esborra línies del projecte que contenen el terme.
func ForgetNote(cwd, term string) (int, error) {
	p := ProjectMemoryPath(cwd)
	if p == "" {
		return 0, errSenseProjecte
	}
	return dropEntries(p, term, "quina nota oblidem? /oblida-nota <terme>")
}

// LoadProjectNotes llegeix les notes en brut per injectar al prompt.
func LoadProjectNotes(cwd string) string {
	p := ProjectMemoryPath(cwd)
	if p == "" {
		return ""
	}
	return strings.TrimSpace(strings.Join(readEntries(p), "\n"))
}
