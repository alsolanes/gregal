package agent

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"gregal/internal/config"
	"gregal/internal/knowledge"
	"gregal/internal/skills"
)

// Les skills són el coneixement que l'agent obre quan li fa falta (vegeu
// internal/skills). Aquí només hi ha d'on es llegeixen i com entren al
// prompt: el paquet skills no ha de saber res del config.

// DirsSkills són els directoris on es busquen, de menys a més específic:
// primer les de la persona, després les del projecte (que manen).
func DirsSkills(cwd string) []string {
	var dirs []string
	if base := filepath.Dir(config.DefaultPath()); base != "" && base != "." {
		dirs = append(dirs, filepath.Join(base, "skills"))
	}
	if cwd = strings.TrimSpace(cwd); cwd != "" {
		dirs = append(dirs, filepath.Join(cwd, ".gregal", "skills"))
	}
	return dirs
}

// IndexSkills és el bloc d'una línia per skill que va al prompt.
func IndexSkills(cwd string) string {
	return skills.Index(skills.Cataleg(DirsSkills(cwd)...))
}

// DirsSkillsWith és DirsSkills amb directoris extra al davant: primer
// l'extra (usuari), després la persona, i el projecte mana al final.
func DirsSkillsWith(extra []string, cwd string) []string {
	var dirs []string
	dirs = append(dirs, extra...)
	dirs = append(dirs, DirsSkills(cwd)...)
	return dirs
}

// WithSkillsDirs guarda directoris de skills extra al context, perquè
// l'eina `skill` i l'índex del prompt els vegin sense tocar signatures.
type skillsDirsKey struct{}

func WithSkillsDirs(ctx context.Context, dirs ...string) context.Context {
	if len(dirs) == 0 {
		return ctx
	}
	return context.WithValue(ctx, skillsDirsKey{}, dirs)
}

// SkillsDirsOf retorna els directoris extra del context (nil si no n'hi ha).
func SkillsDirsOf(ctx context.Context) []string {
	if ctx == nil {
		return nil
	}
	if v, ok := ctx.Value(skillsDirsKey{}).([]string); ok {
		return v
	}
	return nil
}

// LlegeixSkill és el que executa l'eina `skill`. Si el nom no hi és, es
// diuen els que hi ha: un nom mal escrit no ha de costar un pas perdut.
func LlegeixSkill(cwd, nom string) (string, []string, error) {
	return LlegeixSkillDirs(cwd, nom)
}

// maxAdjuntsSkill és quants fitxers adjunts es llisten en obrir una skill.
const maxAdjuntsSkill = 40

// LlegeixSkillDirs és LlegeixSkill amb directoris extra al davant (p. ex.
// les skills d'un usuari d'un servidor multiusuari).
func LlegeixSkillDirs(cwd, nom string, extra ...string) (string, []string, error) {
	return LlegeixSkillFitxer(cwd, nom, "", extra...)
}

// LlegeixSkillFitxer és LlegeixSkillDirs que, amb fitxer, torna un fitxer
// de referència d'una skill en carpeta (com `skill_view` de Hermes) en
// comptes del cos. Sense fitxer, el cos acaba dient quins fitxers té.
func LlegeixSkillFitxer(cwd, nom, fitxer string, extra ...string) (string, []string, error) {
	dirs := DirsSkillsWith(extra, cwd)
	s, ok := skills.Per(nom, dirs...)
	if ok && !skills.Habilitada(s.Nom) {
		return "", nil, fmt.Errorf("la skill %q està desactivada als ajustos", s.Nom)
	}
	if !ok {
		disponibles := skills.Noms(dirs...)
		if len(disponibles) == 0 {
			return "", nil, fmt.Errorf("no hi ha cap skill")
		}
		return "", nil, fmt.Errorf("no hi ha cap skill que es digui %q; les que hi ha: %s", nom, strings.Join(disponibles, ", "))
	}
	if fitxer = strings.TrimSpace(fitxer); fitxer != "" {
		text, err := skills.Fitxer(s, fitxer)
		if err != nil {
			return "", nil, err
		}
		return "SKILL " + s.Nom + " · " + fitxer + "\n\n" + text, nil, nil
	}
	out := "SKILL " + s.Nom + "\n\n" + s.Cos
	if fs := skills.Fitxers(s); len(fs) > 0 {
		out += "\n\nFILES in this skill (open one with the skill tool: name and file): " + strings.Join(fs, ", ")
	}
	return out, nil, nil
}

// ContextProjecte és el que se sap del lloc on es treballa: la memòria
// (AGENTS.md i les notes) i l'índex de skills. Va en una sola funció
// perquè els sis llocs que componen un prompt de sistema no se n'hagin de
// recordar per separat; abans cadascun cridava LoadProjectMemory i prou.
func ContextProjecte(cwd string) string { return ContextProjecteSessio(cwd, "") }

// ContextProjecteSessio és ContextProjecte sabent també la sessió: així
// el prompt inclou les col·leccions de coneixement d'aquesta conversa.
func ContextProjecteSessio(cwd, session string) string {
	return ContextProjecteExtra(cwd, session)
}

// ContextProjecteExtra és ContextProjecteSessio amb directoris de skills
// extra (per usuari d'un servidor): entren a l'índex del prompt.
func ContextProjecteExtra(cwd, session string, extraDirs ...string) string {
	parts := make([]string, 0, 4)
	if mem := LoadProjectMemory(cwd); mem != "" {
		parts = append(parts, mem)
	}
	if idx := skills.Index(skills.Cataleg(DirsSkillsWith(extraDirs, cwd)...)); idx != "" {
		parts = append(parts, idx)
	}
	if idx := IndexSubagents(cwd); idx != "" {
		parts = append(parts, idx)
	}
	if idx := knowledge.PromptIndex(knowledge.Where{Project: strings.TrimSpace(cwd), Session: session}); idx != "" {
		parts = append(parts, idx)
	}
	return strings.Join(parts, "\n\n")
}

var nomSkillDesable = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,62}[a-z0-9]$`)

// DesaSkill és l'acció save de l'eina `skill`: el que fa Hermes quan aprèn
// una manera de fer. Escriu <nom>.md (o el SKILL.md d'una skill en carpeta
// que ja hi era) a la primera carpeta extra del
// context (la de l'usuari en un servidor amb usuaris, la del vent per a un
// vent) o, sense, a les skills de la persona. Marca la skill amb
// `created_by: agent` i només en torna a escriure una que també ho porti:
// les de la persona no es toquen, ni les integrades es tapen.
func DesaSkill(extra []string, nom, desc, cos string) (string, error) {
	nom = skills.Normalitza(nom)
	desc = strings.Join(strings.Fields(desc), " ")
	cos = strings.TrimSpace(cos)
	if err := validaSkill(nom, desc, cos); err != nil {
		return "", err
	}
	path, err := destiSkill(extra, nom)
	if err != nil {
		return "", err
	}
	text := "---\nname: " + nom + "\ndescription: " + desc + "\ncreated_by: agent\nupdated: " + time.Now().Format("2006-01-02") + "\n---\n\n" + cos + "\n"
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(text), 0o644); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	return "Saved the skill " + nom + " (" + path + "). It is in the index from the next message.", nil
}

func validaSkill(nom, desc, cos string) error {
	switch {
	case !nomSkillDesable.MatchString(nom):
		return fmt.Errorf("name: lowercase letters, digits and hyphens, 3 to 64 characters")
	case desc == "" || len(desc) > 300:
		return fmt.Errorf("description: one line, up to 300 characters, saying when to use the skill")
	case cos == "" || len(cos) > 20000:
		return fmt.Errorf("body: the steps, traps and checks, up to 20000 characters")
	case AppPrefixWorkaround(nom + " " + desc):
		return fmt.Errorf("not saved: Gregal itself adds and strips the /apps/<id>/ prefix of an app (links, fetch calls and redirects), so a skill about handling it would make you write code for a prefix the server never receives")
	case toolDownWorkaround(nom + " " + desc):
		return fmt.Errorf("not saved: a skill must not be a workaround for a tool that failed this time (the browser, search): those failures are temporary and the skill would keep you off the tool once it works again. Say in your answer what could not be checked instead")
	}
	for _, s := range skills.Integrades() {
		if s.Nom == nom {
			return fmt.Errorf("%q is a built-in skill: save yours under another name", nom)
		}
	}
	return nil
}

// toolDownWorkaround: el nom o la descripció diuen que és per quan el
// navegador o la cerca no funcionen. Un vent que no podia obrir Chrome es va
// desar «web-sense-navegador» (provar amb jsdom) i la va seguir quan el
// navegador ja funcionava: cada web, vint passos de més.
func toolDownWorkaround(text string) bool {
	l := strings.ToLower(text)
	tool := false
	for _, t := range []string{"browser", "navegador", "web_search", "web_fetch", "web_images", "cerca", "search"} {
		tool = tool || strings.Contains(l, t)
	}
	if !tool {
		return false
	}
	for _, d := range []string{"no respon", "doesn't respond", "does not respond", "not responding", "no funciona", "doesn't work", "does not work", "unavailable", "not available", "no està disponible", "sense navegador", "sense-navegador", "without a browser", "without-browser", "no-browser", "bloquejad", "blocked"} {
		if strings.Contains(l, d) {
			return true
		}
	}
	return false
}

// AppPrefixWorkaround: el nom o la descripció parlen de fer que una app
// entengui el prefix amb què Gregal la serveix (/apps/<id>/, /share/…).
// Gregal ja l'hi treu a les peticions i l'hi posa a les pàgines: un vent
// que s'havia desat «node-app-sota-prefix-gregal» (tallar el prefix del
// req.url, que el servidor no rep mai) la carregava a cada app i hi
// escrivia codi de més.
func AppPrefixWorkaround(text string) bool {
	l := strings.ToLower(text)
	if !strings.Contains(l, "prefix") && !strings.Contains(l, "base_path") {
		return false
	}
	for _, t := range []string{"/apps/", "/share/", "proxi", "proxy", "gregal", "base_path"} {
		if strings.Contains(l, t) {
			return true
		}
	}
	return false
}

// destiSkill és el fitxer on va la skill: la que l'agent ja havia desat
// amb aquest nom o un <nom>.md nou, pla com els coneixements dels vents i
// les skills d'usuari (les pantalles que les llisten el veuen igual).
func destiSkill(extra []string, nom string) (string, error) {
	dir := ""
	if len(extra) > 0 {
		dir = extra[0]
	} else if ds := DirsSkills(""); len(ds) > 0 {
		dir = ds[0]
	}
	if dir == "" {
		return "", fmt.Errorf("no folder for skills")
	}
	path := filepath.Join(dir, nom+".md")
	for _, s := range skills.DeDir(dir) {
		if s.Nom != nom {
			continue
		}
		raw, _ := os.ReadFile(s.Font)
		if !strings.Contains(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\ncreated_by: agent\n") {
			return "", fmt.Errorf("the person wrote the skill %q: save yours under another name, or tell them what to change", nom)
		}
		path = s.Font
	}
	return path, nil
}
