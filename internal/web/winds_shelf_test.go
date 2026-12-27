package web

import (
	"gregal/internal/companion"
	"gregal/internal/skills"
	"strings"
	"testing"
	"time"
)

func TestShelfLegacy(t *testing.T) {
	s, w := memoryWind(t, "- Likes football")
	id := w.ID
	now := time.Now()
	if err := companion.ReplaceWindBrain(s.windStateDir(), id, "- Odds 60%\n- Rules\n"); err != nil {
		t.Fatal(err)
	}
	if err := s.saveWindSkill(id, skills.Skill{Nom: "test", Descripcio: "Study", Cos: "Text"}); err != nil {
		t.Fatal(err)
	}
	b, err := s.readShelf(id, now)
	if err != nil || len(b.Notes) != 3 {
		t.Fatal(err, b, s.windSkills(id))
	}
	key := b.Notes[0].ID
	action := func(key, action string) {
		t.Helper()
		if err := s.applyShelfRequest(shelfRequest{Wind: id, ID: key, Action: action}, now); err != nil {
			t.Fatal(err)
		}
	}
	action(key, "archive")
	if strings.Contains(s.windBrain(id), "Odds") || !strings.Contains(s.windBrain(id), "Rules") {
		t.Fatal(s.windBrain(id))
	}
	if s.applyShelfRequest(shelfRequest{Wind: id, ID: key, Action: "pin"}, now) == nil {
		t.Fatal("stale edit")
	}
	future, _ := s.readShelf(id, now.Add(31*24*time.Hour))
	if len(future.Archive) != 0 {
		t.Fatal("expired")
	}
	action(key, "restore")
	card := b.Notes[2].ID
	action(card, "archive")
	if len(s.windSkills(id)) != 0 {
		t.Fatal("still active")
	}
	action(card, "restore")
	b, _ = s.readShelf(id, now)
	checkRestored(t, b, key, card)
	if companion.LoadWindMemory(s.windStateDir(), id) != "- Likes football" {
		t.Fatal("personal memory changed")
	}
}
func checkRestored(t *testing.T, b *windShelf, key, card string) {
	if !b.Marks[key].Pinned || !b.Marks[card].Pinned || len(b.Archive) != 0 || len(b.Activity) != 4 {
		t.Fatal(b)
	}
}
func TestShelfManual(t *testing.T) {
	s, w := memoryWind(t, "")
	postJSON(t, s.handleWindMemory, `{"wind":"llevant","text":"- Manual"}`)
	b, err := s.readShelf(w.ID, time.Now())
	if err != nil || len(b.Notes) != 1 || !b.Notes[0].Pinned {
		t.Fatal(b, err)
	}
	if len(shelfLines("code\n- not a note\nend")) != 1 {
		t.Fatal("prose split")
	}
}
