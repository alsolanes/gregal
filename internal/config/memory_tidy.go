package config

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"strings"
)

// Higiene de les notes del projecte (.gregal/memory.md): la consolidació
// (gregal memory tidy, botó de la web) proposa una llista nova, l'usuari
// en veu el diff i només llavors s'escriu. ReplaceNotes és l'única
// escriptura i NotesHash evita trepitjar una nota afegida entremig.

// NotesHash és l'empremta del fitxer de notes tal com és ara ("" si no
// n'hi ha).
func NotesHash(cwd string) string {
	p := ProjectMemoryPath(cwd)
	if p == "" {
		return ""
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:8])
}

// ReplaceNotes reescriu les notes del projecte amb aquestes línies (una
// per nota, format "- <data>: <text>"). Les buides s'ignoren. Cada línia
// que correspon a un record que ja hi era (mateix text, o el text fusionat
// d'un de semblant) en conserva l'id, el tipus i la data de creació; totes
// queden revisades avui i l'índex es reescriu.
func ReplaceNotes(cwd string, lines []string) error {
	p := ProjectMemoryPath(cwd)
	if p == "" {
		return errSenseProjecte
	}
	return UpdateMemoryFile(p, func(d *MemoryDoc) error {
		*d = ReplaceRecords(*d, lines)
		return nil
	})
}

// ReplaceRecords és el nucli de ReplaceNotes: el document que resulta de
// quedar-se només amb aquestes línies.
func ReplaceRecords(d MemoryDoc, lines []string) MemoryDoc {
	t := today()
	old := d.Records
	used := make([]bool, len(old))
	out := MemoryDoc{Preamble: nil, LastReview: t}
	ids := map[string]bool{}
	for _, l := range lines {
		l = strings.TrimSpace(strings.ReplaceAll(l, "\n", " "))
		if l == "" {
			continue
		}
		rec, ok := parseRecordLine(strings.TrimPrefix(strings.TrimPrefix(l, "- "), "* "))
		if !ok {
			continue
		}
		if match := matchRecord(old, used, rec.Text); match >= 0 {
			used[match] = true
			rec = inherit(rec, old[match])
		}
		if rec.Created == "" {
			rec.Created = t
		}
		rec.Reviewed = t
		rec.ID = uniqueID(rec, ids)
		out.Records = append(out.Records, rec)
	}
	return out
}

// matchRecord és l'índex del record no usat amb el mateix text o, si no
// n'hi ha, el més semblant (-1 si cap s'hi assembla prou).
func matchRecord(old []Record, used []bool, text string) int {
	for i, o := range old {
		if !used[i] && MemoryKey(o.Text) == MemoryKey(text) {
			return i
		}
	}
	match, best := -1, 0.0
	for i, o := range old {
		if s := MemorySimilarity(o.Text, text); !used[i] && s > best && s >= RelatedRecordSimilarity {
			best, match = s, i
		}
	}
	return match
}

// inherit passa a rec l'id, el tipus, la data de creació i l'estat de
// pendent del record o del qual surt.
func inherit(rec, o Record) Record {
	rec.ID, rec.Conflict = o.ID, o.Conflict
	if rec.Type == TipusAltre {
		rec.Type = o.Type
	}
	if rec.Created == "" || (o.Created != "" && o.Created < rec.Created) {
		rec.Created = o.Created
	}
	return rec
}

// IsDuplicateNote diu si l'error de Note/Remember és «ja hi era».
func IsDuplicateNote(err error) bool { return err == errRecordaDuplicat }
