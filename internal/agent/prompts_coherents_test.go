package agent

import (
	"strings"
	"testing"
)

func einesDelMode(mode string, compact bool) map[string]bool {
	out := map[string]bool{}
	for _, s := range SpecsFor(mode, compact) {
		out[s.Name] = true
	}
	return out
}

// El perfil compacte ofereix vuit eines. El seu prompt no n'ha d'anomenar
// cap altra pel nom: un model petit crida el que llegeix.
func TestCompactPromptNamesOnlyItsTools(t *testing.T) {
	prompt := PromptForModel("", ModeCode, true)
	te := einesDelMode(ModeCode, true)
	for _, s := range SpecsAll() {
		// Només noms inequívocs (office_create, web_fetch…): «read» o
		// «browser» també són paraules corrents.
		if te[s.Name] || !strings.Contains(s.Name, "_") {
			continue
		}
		if strings.Contains(prompt, s.Name) {
			t.Errorf("el prompt compacte anomena %q, que el perfil compacte no ofereix", s.Name)
		}
	}
}

// Al perfil compacte, la regla de reescriure els fitxers petits i la
// descripció de write diuen el mateix; fora d'ell, write no canvia.
func TestCompactWriteDescriptionMatchesItsRule(t *testing.T) {
	desc := func(compact bool) string {
		for _, s := range SpecsFor(ModeCode, compact) {
			if s.Name == "write" {
				return s.Description
			}
		}
		t.Fatal("no hi ha write")
		return ""
	}
	if got := desc(true); !strings.Contains(got, "rewrite a small one") {
		t.Errorf("la descripció compacta de write no permet reescriure un fitxer petit: %s", got)
	}
	if got := desc(false); strings.Contains(got, "rewrite a small one") || !strings.Contains(got, "for NEW files") {
		t.Errorf("la descripció normal de write ha canviat: %s", got)
	}
}

// En mode autònom ningú no respon i question no hi és: el prompt no ha de
// manar cridar-la.
func TestAutonomousPromptDoesNotTellToCallQuestion(t *testing.T) {
	prompt := PromptFor("", ModeAutonomous)
	if strings.Contains(prompt, "call `question`") {
		t.Error("el prompt autònom mana cridar question, que hi és desactivada")
	}
	if !strings.Contains(prompt, "2. Decide, do not ask") {
		t.Error("el prompt autònom ha perdut la regla 2")
	}
	if !strings.Contains(PromptFor("", ModeCode), "call `question`") {
		t.Error("el mode code ha de continuar preguntant les decisions reals")
	}
}

// Un fitxer que no hi cap en una crida es continua amb write i append a tot
// arreu: cap guia no en diu una altra (edit no pot afegir al final).
func TestLargeFileGuidanceAgrees(t *testing.T) {
	for nom, text := range map[string]string{
		"crida tallada":      GuiaCridaTallada("write"),
		"arguments trencats": GuiaArgumentsTrencats("write"),
		"mode autònom":       PromptFor("", ModeAutonomous),
	} {
		if !strings.Contains(text, "append: true") {
			t.Errorf("%s: no diu de continuar amb append: %s", nom, text)
		}
		for _, vell := range []string{"add the rest with edit", "Never build a file piece by piece"} {
			if strings.Contains(text, vell) {
				t.Errorf("%s: encara diu %q", nom, vell)
			}
		}
	}
}
