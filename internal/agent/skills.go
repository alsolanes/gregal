package agent

import (
	"context"
	"encoding/json"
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

type skillReadCheckKey struct{}

// WithSkillReadCheck attaches a host's review policy to a turn. Apply it
// after resolution to the very snapshot being returned, even for an
// explicit read, aliases and a folder's reference files.
func WithSkillReadCheck(ctx context.Context, check func(context.Context, skills.Skill) error) context.Context {
	return context.WithValue(ctx, skillReadCheckKey{}, check)
}

// LlegeixSkillFitxer és LlegeixSkillDirs que, amb fitxer, torna un fitxer
// de referència d'una skill en carpeta (com `skill_view` de Hermes) en
// comptes del cos. Sense fitxer, el cos acaba dient quins fitxers té.
func LlegeixSkillFitxer(cwd, nom, fitxer string, extra ...string) (string, []string, error) {
	return readSkillFile(context.Background(), cwd, nom, fitxer, extra...)
}

func readSkillFile(ctx context.Context, cwd, nom, fitxer string, extra ...string) (string, []string, error) {
	dirs := DirsSkillsWith(extra, cwd)
	s, ok := skills.Per(nom, dirs...)
	if ok && !skills.Habilitada(s.Nom) {
		return "", nil, fmt.Errorf("la skill %q està desactivada als ajustos", s.Nom)
	}
	if !ok {
		disponibles := skills.Noms(dirs...)
		if len(disponibles) > 20 {
			return "", nil, fmt.Errorf("no hi ha cap skill que es digui %q. Algunes opcions: %s. Use skill(action=search,name=keywords) for more", nom, strings.Join(disponibles[:20], ", "))
		}
		if len(disponibles) == 0 {
			return "", nil, fmt.Errorf("no hi ha cap skill")
		}
		return "", nil, fmt.Errorf("no hi ha cap skill que es digui %q; les que hi ha: %s", nom, strings.Join(disponibles, ", "))
	}
	if check, _ := ctx.Value(skillReadCheckKey{}).(func(context.Context, skills.Skill) error); check != nil {
		if err := check(ctx, s); err != nil {
			return "", nil, err
		}
	}
	bundle := skills.BundleFor(s)
	if fitxer = strings.TrimSpace(fitxer); fitxer != "" {
		if text, ok := bundle[fitxer]; ok {
			return "SKILL " + s.Nom + " · " + fitxer + "\n\n" + text, nil, nil
		}
		text, err := skills.Fitxer(s, fitxer)
		if err != nil {
			return "", nil, err
		}
		return "SKILL " + s.Nom + " · " + fitxer + "\n\n" + text, nil, nil
	}
	out := "SKILL " + s.Nom + "\n\n" + s.Cos + bundle.Hint()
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
	if idx := skills.Index(skills.Headers(DirsSkillsWith(extraDirs, cwd)...)); idx != "" {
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

// IsSkillSave uses the same action comparison as ExecCtx, including old clients.
func IsSkillSave(name, args string) bool {
	return name == "skill" && strings.EqualFold(actionOf(args), "save")
}

// SkillToSave returns the exact text that must be shown for review.
func SkillToSave(args string) (skills.Skill, error) {
	var a struct{ Name, Nom, Description, Body string }
	if err := json.Unmarshal([]byte(args), &a); err != nil || !IsSkillSave("skill", args) {
		return skills.Skill{}, fmt.Errorf("invalid skill proposal")
	}
	return normalizedSkill(firstOf(a.Name, a.Nom), a.Description, a.Body)
}

func normalizedSkill(nom, desc, cos string) (skills.Skill, error) {
	sk := skills.Skill{Nom: skills.Normalitza(nom), Descripcio: strings.Trim(strings.Join(strings.Fields(desc), " "), "\"'"), Cos: strings.TrimSpace(strings.ReplaceAll(cos, "\r\n", "\n"))}
	return sk, validaSkill(sk.Nom, sk.Descripcio, sk.Cos)
}

// DesaSkill és l'acció save de l'eina `skill`: el que fa Hermes quan aprèn
// una manera de fer. Escriu <nom>.md (o el SKILL.md d'una skill en carpeta
// que ja hi era) a la primera carpeta extra del
// context (la de l'usuari en un servidor amb usuaris, la del vent per a un
// vent) o, sense, a les skills de la persona. Marca la skill amb
// `created_by: agent` i només en torna a escriure una que també ho porti:
// les de la persona no es toquen, ni les integrades es tapen.
func DesaSkill(extra []string, nom, desc, cos string) (string, error) {
	sk, err := normalizedSkill(nom, desc, cos)
	if err != nil {
		return "", err
	}
	nom, desc, cos = sk.Nom, sk.Descripcio, sk.Cos
	path, err := SkillDestination(extra, nom)
	if err != nil {
		return "", err
	}
	text := "---\nname: " + nom + "\ndescription: " + desc + "\ncreated_by: agent\nupdated: " + time.Now().Format("2006-01-02") + "\n---\n\n" + cos + "\n"
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".skill-*.tmp")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err = tmp.WriteString(text); err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return "", err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return "", err
	}
	return "Saved the skill " + nom + " (" + path + "). It is in the index from the next message.", nil
}

func validaSkill(nom, desc, cos string) error {
	switch {
	case !nomSkillDesable.MatchString(nom):
		return fmt.Errorf("name: lowercase letters, digits and hyphens, 3 to 64 characters")
	case desc == "" || len(desc) > 300 || desc == ">" || desc == "|" || desc == ">-" || desc == "|-":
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

// SkillDestination és el fitxer on va la skill: la que l'agent ja havia desat
// amb aquest nom o un <nom>.md nou, pla com els coneixements dels vents i
// les skills d'usuari (les pantalles que les llisten el veuen igual).
func SkillDestination(extra []string, nom string) (string, error) {
	if !nomSkillDesable.MatchString(nom) {
		return "", fmt.Errorf("invalid skill name")
	}
	dir := ""
	if len(extra) > 0 {
		dir = extra[0]
	} else if ds := DirsSkills(""); len(ds) > 0 {
		dir = ds[0]
	}
	if dir == "" {
		return "", fmt.Errorf("no folder for skills")
	}
	return skillFileIn(dir, nom)
}

func skillFileIn(dir, nom string) (string, error) {
	path := filepath.Join(dir, nom+".md")
	found := false
	for _, s := range skills.HeadersIn(dir) {
		if s.Nom != nom {
			continue
		}
		if found || !s.WrittenByAgent() {
			return "", fmt.Errorf("the person wrote the skill %q: save yours under another name, or tell them what to change", nom)
		}
		path, found = s.Font, true
	}
	if info, err := os.Lstat(path); err == nil {
		if !found || !info.Mode().IsRegular() {
			return "", fmt.Errorf("skill file already exists or is protected")
		}
	} else if !os.IsNotExist(err) || found {
		return "", fmt.Errorf("cannot verify skill destination")
	}
	return path, nil
}

func SearchSkills(cwd, query string, extra ...string) string {
	return skills.Search(skills.Cataleg(DirsSkillsWith(extra, cwd)...), query)
}
