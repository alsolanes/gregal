package web

import (
	"fmt"
	"strings"
	"testing"

	"gregal/internal/companion"
	"gregal/internal/jobs"
	"gregal/internal/llm"
	"gregal/internal/session"
)

func TestTidyMergeFullWinds(t *testing.T) {
	s := remindTestServer(t)
	dir := s.windStateDir()
	originals := map[string]string{}
	for _, name := range []string{"Marinada", "Mestral"} {
		w, err := s.winds.Save(companion.Wind{Name: name})
		if err != nil {
			t.Fatal(err)
		}
		var notes strings.Builder
		for i := 0; i < 100; i++ {
			fmt.Fprintf(&notes, "- %s %d %s\n", w.ID, i, strings.Repeat("à", 30))
		}
		notes.WriteString("- Nota comuna\n")
		originals[w.ID] = notes.String()
		if err := companion.ReplaceWindMemory(dir, w.ID, notes.String()); err != nil {
			t.Fatal(err)
		}
		if err := companion.ReplaceWindBrain(dir, w.ID, strings.ReplaceAll(notes.String(), "à", "àéí")); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.windMerge("marinada", "mestral"); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{companion.LoadWindMemory(dir, "marinada"), companion.LoadWindBrain(dir, "marinada")} {
		if strings.Count(text, "- Nota comuna") != 1 || !strings.Contains(text, "marinada 99") || !strings.Contains(text, "mestral 99") {
			t.Fatal("falten notes recents o hi ha duplicats")
		}
	}
	checkTidyOriginals(t, s, originals)
}

func checkTidyOriginals(t *testing.T, s *Server, originals map[string]string) {
	t.Helper()
	items, err := s.archivedWinds()
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		want := originals[item.Wind.ID]
		if item.Memory != want || item.Knowledge != strings.ReplaceAll(want, "à", "àéí") {
			t.Fatal("còpia incompleta")
		}
		delete(originals, item.Wind.ID)
	}
	if len(originals) != 0 {
		t.Fatal("falten còpies")
	}
}

func TestTidyWindText(t *testing.T) {
	if got := tidyWindText("- vell\n- nou", "- vell\n- altre", 22); got != "- vell\n- altre\n- nou" {
		t.Fatalf("notes: %q", got)
	}
	if got := tidyWindText("- àèí", "- més", 10); got != "- àèí" {
		t.Fatalf("nota tallada: %q", got)
	}
	code := "Exemple\n~~~\n- a\n- a\n~~~"
	if got := tidyWindText(code, "- nou", 100); got != code+"\n\n- nou" {
		t.Fatalf("Markdown alterat: %q", got)
	}
}

func tidySeedThread(t *testing.T, s *Server, windID, text string) {
	t.Helper()
	if _, err := session.SaveSession(s.sessDir(), session.Session{Name: "company-" + windID, Title: "Company — x", Convo: []llm.Message{
		{Role: "user", Content: text}, {Role: "assistant", Content: "D'acord."},
	}}); err != nil {
		t.Fatal(err)
	}
}

// Dues Marinades i un «fdsaf»: «Posa ordre» les troba; ajuntar-les deixa
// una sola Marinada amb la memòria de les dues, totes les converses, les
// rutines i els grups; l'altra queda arxivada (amb còpia), no esborrada.
func TestTidyFindsDuplicatesAndMergesEverything(t *testing.T) {
	s := remindTestServer(t)
	a, err := s.winds.Save(companion.Wind{Name: "Marinada", Role: "Compres i comparacions"})
	if err != nil {
		t.Fatal(err)
	}
	// Com els duplicats de debò: un altre id (w-…) amb el mateix nom.
	b, err := s.winds.SaveNew(companion.Wind{Name: "marinada", Role: "calma i benestar"}, "w-0123456789abcdef01234567")
	if err != nil {
		t.Fatal(err)
	}
	junk, _ := s.winds.Save(companion.Wind{Name: "fdsaf"})
	_ = companion.ReplaceWindMemory(s.windStateDir(), a.ID, "- Li agraden els preus concrets")
	_ = companion.ReplaceWindMemory(s.windStateDir(), b.ID, "- Fa ioga els dimarts")
	tidySeedThread(t, s, a.ID, "Compara'm mòbils")
	tidySeedThread(t, s, a.ID+"-s1", "segona conversa de la A")
	tidySeedThread(t, s, b.ID, "Com respiro millor?")
	if _, err := s.jobs.Save(jobs.Job{ID: "rut-b", Name: "Respira", Kind: "daily", Wind: b.ID, Prompt: "Recorda'm respirar", Time: "09:00"}); err != nil {
		t.Fatal(err)
	}
	rot, err := s.saveRotllana(Rotllana{Name: "Benestar", Members: []string{b.ID, junk.ID}})
	if err != nil {
		t.Fatal(err)
	}

	rep, err := s.windTidyReport()
	if err != nil {
		t.Fatal(err)
	}
	var g *tidyGroup
	for i := range rep.Groups {
		if rep.Groups[i].Reason == "same_name" {
			g = &rep.Groups[i]
		}
	}
	if g == nil || len(g.Winds) != 2 || g.Keep != a.ID {
		t.Fatalf("havia de trobar les dues Marinades i quedar-se la que té més: %+v", rep.Groups)
	}
	if len(rep.Test) != 1 || rep.Test[0].ID != junk.ID {
		t.Fatalf("«fdsaf» és de prova: %+v", rep.Test)
	}

	res, err := s.windMerge(a.ID, b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Archived || res.Threads != 1 || res.Jobs != 1 || res.Groups != 1 || !res.Memory {
		t.Fatalf("resultat: %+v", res)
	}
	if _, ok := s.winds.ByID(b.ID); ok {
		t.Fatal("la Marinada absorbida havia de quedar arxivada")
	}
	mem := companion.LoadWindMemory(s.windStateDir(), a.ID)
	if !strings.Contains(mem, "preus concrets") || !strings.Contains(mem, "ioga") {
		t.Fatalf("memòria ajuntada: %q", mem)
	}
	threads := s.windSessionList(a.ID)
	if len(threads) != 3 {
		t.Fatalf("totes les converses a la que es queda: %+v", threads)
	}
	if len(s.windSessionList(b.ID)) != 0 {
		t.Fatal("cap conversa ha de quedar a nom de l'absorbida")
	}
	j, _ := s.jobs.List()
	for _, x := range j {
		if x.ID == "rut-b" && x.Wind != a.ID {
			t.Fatalf("la rutina havia de passar a la que es queda: %+v", x)
		}
	}
	got, _ := s.rotllanaByID(rot.ID)
	if !containsStr(got.Members, a.ID) || containsStr(got.Members, b.ID) {
		t.Fatalf("grup: %+v", got.Members)
	}
	// Arxivada vol dir recuperable: és a la biblioteca.
	lib, _ := s.windLibrary()
	found := false
	for _, it := range lib {
		if it.Kind == "archived" && it.Wind.ID == b.ID {
			found = true
		}
	}
	if !found {
		t.Fatal("la Marinada absorbida havia de quedar a la biblioteca, recuperable")
	}
	// Gregal no es pot absorbir.
	if _, err := s.windMerge(a.ID, "gregal"); err == nil {
		t.Fatal("Gregal no s'ha de poder ajuntar a un altre")
	}
}
