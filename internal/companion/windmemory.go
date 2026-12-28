package companion

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

// La memòria d'un vent sobre l'usuari: gustos, preferències i fets de
// converses anteriors. El cervell (windbrain) guarda fets del tema amb
// fonts; la memòria guarda fets de la persona, sense cites. Mateix
// format (markdown, bala per fet) i mateixes garanties: llegible,
// editable a mà i amb revisions perquè una extracció vella no ressusciti
// el que l'usuari ha esborrat.
//
//	<windID>.md dins wind-memory/
//
//	- A l'Aleix li agrada el cafè curt.
//	- No vol paraulotes als missatges.

const MaxWindMemoryBytes = 8 * 1024

var memoryMu sync.Mutex
var memoryRevisions = map[string]uint64{}

func memoryRevisionKey(stateDir, windID string) string {
	path := memoryPath(stateDir, windID)
	if absolute, err := filepath.Abs(path); err == nil {
		return absolute
	}
	return filepath.Clean(path)
}

// WindMemoryRevision captura la generació d'edicions manuals.
func WindMemoryRevision(stateDir, windID string) uint64 {
	memoryMu.Lock()
	defer memoryMu.Unlock()
	return memoryRevisions[memoryRevisionKey(stateDir, windID)]
}

// MemoryDir és la carpeta de les memòries dels vents.
func MemoryDir(stateDir string) string { return filepath.Join(stateDir, "wind-memory") }

func memoryPath(stateDir, windID string) string {
	return filepath.Join(MemoryDir(stateDir), slug(windID)+".md")
}

// EmptyWindNote recognises a standalone no-result marker, never a word
// inside a fact ("El gat es diu None."). Some models put their NONE
// response inside the requested bullet or add Markdown or punctuation.
func EmptyWindNote(note string) bool {
	s := strings.TrimSpace(note)
	if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") && strings.Trim(s, "[], 0123456789\t") == "" {
		return true
	}
	s = strings.Trim(s, " \t\r\n-*•_`'\"«»“”‘’.,:;!?…()[]{}<>~")
	switch strings.ToLower(strings.Join(strings.Fields(s), " ")) {
	case "", "none", "null", "nil", "n/a", "no durable facts", "no durable facts about the user", "nothing to remember", "cap fet durador", "res a recordar":
		return true
	}
	return false
}

// A read hides old sentinel bullets but does not mutate an existing file.
// Preserve all other text, including manual headings and CRLF endings.
func cleanWindMemory(text string) string {
	var b strings.Builder
	for line := range strings.SplitAfterSeq(text, "\n") {
		if note, ok := strings.CutPrefix(strings.TrimSpace(line), "- "); ok && EmptyWindNote(note) {
			continue
		}
		b.WriteString(line)
	}
	return b.String()
}

// LoadWindMemory torna el que el vent recorda de l'usuari ("" si res).
func LoadWindMemory(stateDir, windID string) string {
	raw, err := os.ReadFile(memoryPath(stateDir, windID))
	if err != nil {
		return ""
	}
	return cleanWindMemory(string(raw))
}

// ReplaceWindMemory substitueix la memòria sencera (inclòs buidar-la).
func ReplaceWindMemory(stateDir, windID, text string) error {
	if windID == "" || slug(windID) != windID {
		return fmt.Errorf("invalid wind id")
	}
	if len(text) > MaxWindMemoryBytes {
		return fmt.Errorf("memory exceeds %d bytes", MaxWindMemoryBytes)
	}
	memoryMu.Lock()
	defer memoryMu.Unlock()
	if err := writeWindMemory(stateDir, windID, text); err != nil {
		return err
	}
	memoryRevisions[memoryRevisionKey(stateDir, windID)]++
	return forgetPrevMemory(stateDir, windID)
}

// forgetPrevMemory: el que s'esborra expressament no pot quedar a la còpia.
func forgetPrevMemory(stateDir, windID string) error {
	if err := os.Remove(prevMemoryPath(stateDir, windID)); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func writeWindMemory(stateDir, windID, text string) error {
	if err := os.MkdirAll(MemoryDir(stateDir), 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(MemoryDir(stateDir), ".memory-*.tmp")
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
	return os.Rename(f.Name(), memoryPath(stateDir, windID))
}

// WindMemoryNotes torna la memòria com a línies.
func WindMemoryNotes(stateDir, windID string) []string {
	raw := LoadWindMemory(stateDir, windID)
	if raw == "" {
		return nil
	}
	var out []string
	for _, l := range strings.Split(raw, "\n") {
		if l = strings.TrimSpace(l); strings.HasPrefix(l, "- ") {
			out = append(out, strings.TrimPrefix(l, "- "))
		}
	}
	return out
}

// UpdateWindMemoryIfRevision afegeix fets i treu els que un de nou deixa
// obsolets. No ressuscita el que l'usuari ha editat mentrestant, i sense cap
// fet nou no treu res.
func UpdateWindMemoryIfRevision(stateDir, windID string, revision uint64, facts, superseded []string) error {
	_, err := LearnWindMemory(stateDir, windID, revision, facts, superseded)
	return err
}

// LearnWindMemory returns the notes actually inserted by this write. A
// before/after diff around the model call could announce another thread's
// private facts or a manual change as if this turn had learned them.
func LearnWindMemory(stateDir, windID string, revision uint64, facts, superseded []string) ([]string, error) {
	memoryMu.Lock()
	defer memoryMu.Unlock()
	if memoryRevisions[memoryRevisionKey(stateDir, windID)] != revision || len(facts) == 0 {
		return nil, nil
	}
	// A caller handing in a placeholder must never be able to remove a fact.
	for _, fact := range facts {
		if EmptyWindNote(fact) {
			return nil, nil
		}
	}
	before := WindMemoryNotes(stateDir, windID)
	notes, _ := changeNotes(slices.Clone(before), facts, superseded)
	if slices.Equal(before, notes) {
		return nil, nil
	}
	if err := writeWindMemory(stateDir, windID, notesText(notes)); err != nil {
		return nil, err
	}
	var added []string
	for _, n := range notes {
		if !slices.ContainsFunc(before, func(p string) bool { return sameNote(n, p) }) {
			added = append(added, n)
		}
	}
	return added, nil
}

// EditWindMemory és el canvi que fa el mateix vent durant un torn. Torna com
// queden les notes i les que volia treure i no hi són.
func EditWindMemory(stateDir, windID string, add, remove []string) (notes, missing []string, err error) {
	memoryMu.Lock()
	defer memoryMu.Unlock()
	if slices.ContainsFunc(add, EmptyWindNote) {
		return nil, nil, fmt.Errorf("empty wind memory note")
	}
	notes, missing = changeNotes(WindMemoryNotes(stateDir, windID), add, remove)
	if err = writeWindMemory(stateDir, windID, notesText(notes)); err == nil {
		memoryRevisions[memoryRevisionKey(stateDir, windID)]++
		err = forgetPrevMemory(stateDir, windID)
	}
	return notes, missing, err
}

// SwapWindMemory desa la memòria endreçada només si ningú no l'ha tocada
// mentrestant, i guarda la d'abans al costat (<windID>.prev).
func SwapWindMemory(stateDir, windID, old string, notes []string) error {
	memoryMu.Lock()
	defer memoryMu.Unlock()
	if len(notes) == 0 || slices.ContainsFunc(notes, EmptyWindNote) || LoadWindMemory(stateDir, windID) != old {
		return nil
	}
	if err := writeWindMemory(stateDir, windID, notesText(notes)); err != nil {
		return err
	}
	memoryRevisions[memoryRevisionKey(stateDir, windID)]++
	return os.WriteFile(prevMemoryPath(stateDir, windID), []byte(old), 0o600)
}

func prevMemoryPath(stateDir, windID string) string {
	return strings.TrimSuffix(memoryPath(stateDir, windID), ".md") + ".prev"
}

func sameNote(a, b string) bool {
	clean := func(s string) string {
		return strings.TrimRight(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s), "- ")), ".")
	}
	return strings.EqualFold(clean(a), clean(b))
}

// changeNotes treu remove i afegeix add al final, sense repetir. Si no hi cap,
// cauen les més antigues.
func changeNotes(notes, add, remove []string) (out, missing []string) {
	for _, r := range remove {
		n := len(notes)
		if notes = slices.DeleteFunc(notes, func(n string) bool { return sameNote(n, r) }); len(notes) == n {
			missing = append(missing, r)
		}
	}
	for _, f := range add {
		f = strings.Join(strings.Fields(f), " ")
		if f != "" && !slices.ContainsFunc(notes, func(n string) bool { return sameNote(n, f) }) {
			notes = append(notes, f)
		}
	}
	for len(notesText(notes)) > MaxWindMemoryBytes && len(notes) > 1 {
		notes = notes[1:]
	}
	return notes, missing
}

func notesText(notes []string) string {
	if len(notes) == 0 {
		return ""
	}
	return "- " + strings.Join(notes, "\n- ") + "\n"
}
