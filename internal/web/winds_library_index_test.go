package web

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gregal/internal/companion"
	"gregal/internal/skills"
)

const librarySecret = "UNIQUE-WIND-INSTRUCTION"

func makeLibraryWind(t *testing.T, s *Server, name string) companion.Wind {
	t.Helper()
	w, err := s.winds.Save(companion.Wind{Name: name, Persona: "Persona-" + name})
	if err != nil {
		t.Fatal(err)
	}
	if err = companion.ReplaceWindMemory(s.windStateDir(), w.ID, "Acta privada de l'Àvia"); err != nil {
		t.Fatal(err)
	}
	if err = companion.ReplaceWindBrain(s.windStateDir(), w.ID, "Històric del compte"); err != nil {
		t.Fatal(err)
	}
	for _, sk := range []skills.Skill{
		{Nom: "inventari", Titol: "Inventari", Descripcio: "Tancament", Cos: strings.Repeat("Més dades. ", 12500) + librarySecret + name},
		{Nom: "albarans", Titol: "Controls", Descripcio: "Revisió", Cos: "ALTRE-TEXT"},
	} {
		if err = s.saveWindSkill(w.ID, sk); err != nil {
			t.Fatal(err)
		}
	}
	return w
}

func TestWindLibraryArchiveReadsOnlyTheHeader(t *testing.T) {
	s, _ := companionTestServer(t)
	w := makeLibraryWind(t, s, "Ada")
	snap, err := s.saveWindSnapshot(w, "archived")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(s.windArchiveDir(), snap.ID+".json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(data) < 120000 {
		t.Fatal("fixture too short")
	}
	checkArchiveReadLimit(t, w, data)
	checkReservedWindID(t, s, w)
}

func checkArchiveReadLimit(t *testing.T, w companion.Wind, data []byte) {
	t.Helper()
	for _, q := range []libraryRead{{idsOnly: true}, {compact: true}, {item: "active-someone-else"}} {
		reader := bytes.NewReader(data)
		item, err := q.decodeArchive(reader)
		if err != nil || item.Wind.ID != w.ID || len(item.Skills) != 0 {
			t.Fatalf("invalid header %v", err)
		}
		if reader.Len() < len(data)-8192 {
			t.Fatalf("%+v unexpectedly read %d bytes", q, len(data)-reader.Len())
		}
		if q.compact && (!item.HasMemory || !item.HasKnowledge || item.Memory != "" || item.Knowledge != "" || item.Wind.Persona != "" || item.SkillCount != 2) {
			t.Fatal("private fields in compact index, or incorrect counts")
		}
	}
}

func checkReservedWindID(t *testing.T, s *Server, w companion.Wind) {
	t.Helper()
	var err error
	if !s.windHasResidue(w.ID) {
		t.Fatal("archived ID was not reserved")
	}
	if err = s.archiveWind(w.ID); err != nil {
		t.Fatal(err)
	}
	if got, forced := s.freshWindID(companion.Wind{Name: w.Name}, true); !forced || got == w.ID {
		t.Fatalf("got %q", got)
	}
}

func TestWindLibraryReadsOlderArchivesInAnyOrder(t *testing.T) {
	old := `{"id":"old","kind":"version","wind":{"id":"a","name":"Ada"},"memory":"Private","skills":[{"Nom":"nom","Titol":"T","Cos":"Text","Font":"/private/path"}],"created":"2025-01-02T03:04:05Z","origin":"a","extra":"unknown"}`
	q := libraryRead{compact: true}
	summary, err := q.decodeArchive(strings.NewReader(old))
	if err != nil || summary.SkillCount != 1 || summary.Origin != "a" || summary.Created.Year() != 2025 || summary.Memory != "" || !summary.HasMemory {
		t.Fatal(err)
	}
	checkOldArchiveDetail(t, old)
	checkDamagedArchives(t, old)
}

func checkOldArchiveDetail(t *testing.T, old string) {
	t.Helper()
	q := libraryRead{compact: true}
	q.item = "old"
	detail, err := q.decodeArchive(strings.NewReader(old))
	if err != nil || len(detail.Skills) != 1 || detail.Skills[0].Cos != "" || detail.Skills[0].Font != "" || detail.Revision == "" {
		t.Fatal(err)
	}
	full, err := (libraryRead{}).decodeArchive(strings.NewReader(old))
	if err != nil || len(full.Skills) != 1 || full.Skills[0].Cos != "Text" || full.revision() != detail.Revision {
		t.Fatal(err)
	}
}

func checkDamagedArchives(t *testing.T, old string) {
	t.Helper()
	q := libraryRead{compact: true, item: "old"}
	var err error
	for _, raw := range []string{old + "{}", old[:len(old)-1], `{"skills":{}}`, `{}`} {
		if _, err = q.decodeArchive(strings.NewReader(raw)); err == nil {
			t.Fatal("invalid archive accepted")
		}
	}
}

func TestWindLibraryHeadersForLiveRecoveredAndArchivedWinds(t *testing.T) {
	s, _ := companionTestServer(t)
	active := makeLibraryWind(t, s, "Origin")
	archive := makeLibraryWind(t, s, "Old")
	if err := s.archiveWind(archive.ID); err != nil {
		t.Fatal(err)
	}
	if err := companion.ReplaceWindBrain(s.windStateDir(), "orphan", "recover me"); err != nil {
		t.Fatal(err)
	}
	items, err := s.readLibrary(libraryRead{compact: true})
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(items)
	for _, forbidden := range []string{librarySecret, "ALTRE-TEXT", "Persona-", "Històric", "Acta privada", "recover me", "inventari"} {
		if bytes.Contains(raw, []byte(forbidden)) {
			t.Fatalf("leaked %q", forbidden)
		}
	}
	checkCataloguedWinds(t, s, items, active, archive)
}

func checkCataloguedWinds(t *testing.T, s *Server, items []windLibraryItem, active, archive companion.Wind) {
	t.Helper()
	var seen int
	for _, item := range items {
		if item.Wind.ID == "orphan" {
			if item.Kind != "recovered" || !item.HasKnowledge {
				t.Fatal("legacy recovery lost")
			}
			seen++
		}
		if item.Wind.ID != active.ID && item.Wind.ID != archive.ID {
			continue
		}
		if !item.HasMemory || !item.HasKnowledge || item.SkillCount != 2 || item.Created.Equal(time.Time{}) {
			t.Fatal("incorrect metadata")
		}
		checkWindLibraryContents(t, s, item.ID)
		seen++
	}
	if seen != 3 {
		t.Fatalf("found %d entries", seen)
	}
}

func checkWindLibraryContents(t *testing.T, s *Server, id string) {
	t.Helper()
	compact := libraryRead{compact: true, item: id}
	views, err := s.readLibrary(compact)
	if err != nil || len(views) != 1 {
		t.Fatal(err)
	}
	d := views[0]
	if len(d.Skills) != 2 || len(d.SkillKeys) != 2 || d.Skills[1].Cos != "" || d.Memory == "" || d.Knowledge == "" {
		t.Fatal("detail includes bodies or lacks headers")
	}
	checkLibrarySelection(t, s, d)
}

func checkLibrarySelection(t *testing.T, s *Server, d windLibraryItem) {
	t.Helper()
	id := d.ID
	compact := libraryRead{compact: true, item: id, name: d.Skills[1].Nom, key: d.SkillKeys[1]}
	one, err := s.readLibrary(compact)
	if err != nil || len(one) != 1 || len(one[0].Skills) != 1 || !strings.Contains(one[0].Skills[0].Cos, librarySecret) {
		t.Fatal("could not load a single skill")
	}
	full, err := s.readLibrary(libraryRead{item: id})
	if err != nil || len(full) != 1 || full[0].revision() != d.Revision || full[0].Skills[1].Cos != one[0].Skills[0].Cos {
		t.Fatal("revision or body does not match")
	}
}
