package config

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Escriptura del format v2 (memory_records.go): la capçalera amb l'estat
// de la revisió, el text lliure i l'índex per seccions.

// Seccions del final de l'índex.
const (
	sectionPending = "Pending confirmation"
	sectionStale   = "Stale (kept until the next review)"
)

// render és la línia del fitxer: la visible i el comentari de metadades.
func (r Record) render() string {
	meta := []string{"id=" + r.ID, "tipus=" + r.Type}
	if r.Reviewed != "" {
		meta = append(meta, "revisat="+r.Reviewed)
	}
	if r.Stale {
		meta = append(meta, "obsolet")
	}
	if r.Conflict != "" {
		meta = append(meta, "conflicte="+r.Conflict)
	}
	return r.Line() + " <!-- " + strings.Join(meta, " ") + " -->"
}

// Render escriu el document en format v2: capçalera, text lliure,
// seccions per tipus (els més revisats primer) i, al final, les propostes
// pendents i els obsolets.
func (d MemoryDoc) Render() string {
	var b strings.Builder
	b.WriteString("<!-- " + memoryHeaderTag)
	if d.LastReview != "" {
		b.WriteString(" revisio=" + d.LastReview)
	}
	b.WriteString(" nous=" + strconv.Itoa(d.NewSince))
	b.WriteString(" · Gregal's memory index: one record per line, grouped by type. Edit the text freely; the comment at the end of each line keeps its id, type and dates. -->\n")
	for _, l := range d.Preamble {
		b.WriteString(l + "\n")
	}
	groups, pending, stale := d.grouped()
	for _, t := range MemoryTypes {
		if len(groups[t]) == 0 {
			continue
		}
		b.WriteString("\n## " + memoryTypeTitles[t] + "\n")
		for _, r := range groups[t] {
			b.WriteString(r.render() + "\n")
		}
	}
	if len(pending) > 0 {
		b.WriteString("\n## " + sectionPending + "\n")
		for _, r := range pending {
			b.WriteString(r.render() + "\n")
		}
	}
	if len(stale) > 0 {
		b.WriteString("\n## " + sectionStale + "\n")
		for _, r := range stale {
			b.WriteString(r.render() + "\n")
		}
	}
	return b.String()
}

// SaveMemoryDoc escriu el document sencer de manera atòmica.
func SaveMemoryDoc(path string, d MemoryDoc) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(d.Render()), 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// MemoryFileHash és l'empremta del fitxer tal com és ara ("" si no n'hi ha).
func MemoryFileHash(path string) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:8])
}
