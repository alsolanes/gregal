package web

import (
	"strings"
	"testing"

	"gregal/internal/agent"
	"gregal/internal/companion"
	"gregal/internal/skills"
)

func TestLongKnowledgeIsOpenedOnDemand(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	postJSON(t, s.handleWinds, `{"name":"Marinada","role":"natura"}`)
	set := func(text string) {
		if err := companion.ReplaceWindBrain(s.windStateDir(), "marinada", text); err != nil {
			t.Fatal(err)
		}
	}
	set("- El refugi obre al juny.")
	if got := s.windKnowledgeBrief("marinada"); !strings.Contains(got, "refugi obre al juny") {
		t.Fatalf("a short note belongs in the prompt: %q", got)
	}
	long := strings.Repeat("- El refugi obre al juny.\n", 200)
	set(long)
	if got := s.windKnowledgeBrief("marinada"); strings.Contains(got, "refugi") || len(got) > 400 || !strings.Contains(got, windKnowledgeSkill) {
		t.Fatalf("a long note must only be announced: %q", got)
	}
	ctx := agent.WithSkillsDirs(t.Context(), s.windSkillsDir("marinada"))
	out, _, err := s.runWindWorkspaceTool(ctx, t.TempDir(), "skill", `{"name":"knowledge"}`)
	if err != nil || out != long {
		t.Fatalf("the skill tool must open it: %v %d", err, len(out))
	}
	if _, ok := s.windKnowledgeTool(t.Context(), "skill", `{"name":"knowledge"}`); ok {
		t.Fatal("another context must not read a wind's notes")
	}
}

func TestOldAutomaticLessonsAreNotAnnounced(t *testing.T) {
	s, _ := companionTestServer(t)
	for _, name := range []string{"guide", windLessonsSkill} {
		if err := s.saveWindSkill("marinada", skills.Skill{Nom: name, Descripcio: "When researching", Cos: "Check sources."}); err != nil {
			t.Fatal(err)
		}
	}
	idx := s.windSkillsSystem("marinada")
	if strings.Contains(idx, windLessonsSkill) || !strings.Contains(idx, "guide") {
		t.Fatal(idx)
	}
	if len(s.windSkills("marinada")) != 2 {
		t.Fatal("the profile must keep them")
	}
}
