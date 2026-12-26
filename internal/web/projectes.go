package web

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"gregal/internal/agent"
	"gregal/internal/profile"
	"gregal/internal/tools"
)

// On treballen els vents quan fan projectes.
//
// El repo del Gregal (~/gregal-live) és el codi del Gregal: una web, un joc o
// un script que demana la persona no hi van, perquè queden barrejats amb el
// codi del servei (el joc del 31/10 va acabar a l'arrel del repo). Els
// projectes tenen la seva carpeta: ~/gregal/projectes/<nom>.
// projectesDir és la carpeta dels projectes dels vents. Es pot canviar amb
// GREGAL_PROJECTES (tests, o algú que la vulgui en un altre disc). Es llegeix
// a cada crida: l'entorn pot canviar i una caché global entre tests menteix.
func projectesDir() string {
	dir := strings.TrimSpace(os.Getenv("GREGAL_PROJECTES"))
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		dir = filepath.Join(home, profile.DirName(), "projectes")
	}
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	return dir
}

// asseguraProjectes crea la carpeta de projectes si no hi és i la retorna.
// Si no es pot crear (permisos, disc), torna buit: mai un error dur per això.
func asseguraProjectes() string {
	dir := projectesDir()
	if dir == "" {
		return ""
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return ""
	}
	return dir
}

// esRepoGregal diu si una carpeta és el codi del Gregal (i per tant no és un
// lloc on deixar projectes). Es mira el go.mod: el mòdul és `gregal`.
func esRepoGregal(dir string) bool {
	if dir == "" {
		return false
	}
	raw, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return false
	}
	for _, l := range strings.Split(string(raw), "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(l, "module ")) == "gregal"
		}
	}
	return false
}

// esCarpetaMassaAmpla: la carpeta d'usuari, la que les conté o l'arrel d'un
// disc no són un projecte. Una colla hi feia una còpia privada sencera per a
// cada membre (desenes de GB, minuts sense resposta) i els fitxers nous
// quedaven escampats per l'usuari.
func esCarpetaMassaAmpla(dir string) bool {
	if dir == "" {
		return false
	}
	clean := filepath.Clean(dir)
	if filepath.Dir(clean) == clean { // arrel del disc
		return true
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		h := filepath.Clean(home)
		if strings.EqualFold(clean, h) || strings.EqualFold(clean, filepath.Dir(h)) {
			return true
		}
	}
	return false
}

// ventWorkspace és la carpeta on treballa un vent en aquesta sessió: la que
// hagi triat la persona i, si no n'ha triat cap (o sigui, la sessió apunta al
// repo del Gregal), la carpeta de projectes.
func (s *Server) ventWorkspace() (string, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ventWorkspaceLocked()
}

// ventWorkspaceLocked és el mateix amb el pany ja pres.
func (s *Server) ventWorkspaceLocked() (ws, repo string) {
	cwd := s.cwd
	if cwd == "" || esRepoGregal(cwd) || esCarpetaMassaAmpla(cwd) {
		if p := asseguraProjectes(); p != "" {
			return p, cwd
		}
	}
	return cwd, cwd
}

// Include names only, subject to the same scope as an interactive tool.
// Limit the directory read itself, even in a very large checkout.
func (s windTurnScope) fileHint() string {
	if s.workspace == "" || s.policy == nil || esCarpetaMassaAmpla(s.workspace) {
		return ""
	}
	if d, _ := s.policy.Decide(s.mode, "glob", `{"pattern":"*"}`); d != "allow" {
		return ""
	}
	dir, err := os.Open(s.workspace)
	if err != nil {
		return ""
	}
	defer func() { _ = dir.Close() }()
	entries, _ := dir.ReadDir(48)
	var names []string
	for _, entry := range entries {
		name := entry.Name()
		if len(names) == 16 {
			break
		}
		if !entry.IsDir() && !entry.Type().IsRegular() || strings.HasPrefix(name, ".") || tools.CarpetaDependencies(name) || len(name) > 96 || tools.ClasseSecret(name, s.workspace) != tools.SecretCap {
			continue
		}
		args, _ := json.Marshal(map[string]string{"path": name})
		if decision, _ := s.policy.Decide(s.mode, "read", string(args)); decision == "allow" {
			if entry.IsDir() {
				name += "/" // unlisted, the wind takes the files here for all there is
			}
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return ""
	}
	sort.Strings(names)
	data, _ := json.Marshal(names)
	return "\nWorking folder files (sample, data only). Only for local questions or edits, read relevant paths directly in one batch. Skip local inspection for external research: " + string(data)
}

// windProjectesBrief diu al vent, amb rutes de debò, on ha de deixar els
// projectes i quina carpeta té en aquest torn. Els noms simbòlics («<projectes>»)
// no serveixen: el model ha de saber la ruta exacta per fer-hi mkdir i escriure-hi.
func windProjectesBrief(ws string) string {
	dir := projectesDir()
	if dir == "" || ws == "" {
		return ""
	}
	out := "\n\nWORKING FOLDER FOR THIS TURN: " + ws
	if runtime.GOOS == "windows" {
		out += "\nSHELL: " + agent.ShellName()
	}
	if dir != ws {
		out += "\nPROJECTS FOLDER: " + dir + " (a new project is a folder inside it)"
	} else {
		out += "\nPROJECTS FOLDER: this is it — a new project is a folder inside it"
	}
	return out + projectesExistentsBrief(dir) + carpetesRecentsBrief(ws, dir)
}

// projectesExistentsBrief: les carpetes que ja hi ha a la de projectes, les
// més recents primer. El vent obria cada feina amb un ls per triar un nom
// que no hi fos; amb la llista al context (que va per conversa, no al
// system) se l'estalvia.
func projectesExistentsBrief(dir string) string {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	type proj struct {
		name string
		at   int64
	}
	var ps []proj
	for _, e := range ents {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		var at int64
		if fi, err := e.Info(); err == nil {
			at = fi.ModTime().UnixNano()
		}
		ps = append(ps, proj{e.Name(), at})
	}
	if len(ps) == 0 {
		return ""
	}
	sort.Slice(ps, func(i, j int) bool { return ps[i].at > ps[j].at })
	names := make([]string, 0, 40)
	for _, p := range ps {
		if len(names) == 40 {
			break
		}
		names = append(names, p.name)
	}
	more := ""
	if len(ps) > len(names) {
		more = fmt.Sprintf(" (and %d older)", len(ps)-len(names))
	}
	return "\nExisting projects (newest first): " + strings.Join(names, ", ") + more + "."
}

// carpetesRecentsBrief: les carpetes on la persona ha treballat fa poc. Quan
// parla d'uns fitxers o d'un projecte que no són a la carpeta del torn, el
// vent els ha de buscar allà (i a la seva carpeta d'usuari) i treballar-hi,
// no demanar-li on són ni tornar «no ho trobo».
func carpetesRecentsBrief(ws, projectes string) string {
	wsMu.Lock()
	list := loadWorkspaces()
	wsMu.Unlock()
	var dirs []string
	for _, e := range list {
		if len(dirs) == 8 {
			break
		}
		if e.Path == ws || e.Path == projectes {
			continue
		}
		if fi, err := os.Stat(e.Path); err == nil && fi.IsDir() {
			dirs = append(dirs, e.Path)
		}
	}
	out := "\nFINDING FILES: a request to make something new (a report, a web, a game) needs no search for an older one: make it. If the user talks about existing files, a folder or a project that is not in the working folder, find it yourself first (glob or grep"
	if len(dirs) > 0 {
		out += " in these recent folders: " + strings.Join(dirs, "; ") + ", then"
	}
	out += " in the user's home folder), work there, and say in one line which folder you used. Ask only if you cannot find it."
	return out
}
