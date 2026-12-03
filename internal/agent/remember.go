package agent

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

// Sig resumeix una crida en una signatura estable per recordar aprovacions
// dins la sessió: eina + objectiu (ruta, comanda, URL...), no els detalls
// volàtils. Dues crides amb el mateix objectiu comparteixen signatura.
func Sig(name, argsJSON string) string {
	target := ""
	var m map[string]any
	if err := json.Unmarshal([]byte(argsJSON), &m); err == nil {
		str := func(k string) string {
			if v, ok := m[k].(string); ok {
				return strings.TrimSpace(v)
			}
			return ""
		}
		switch name {
		case "write", "edit", "read":
			// Per directori, no per fitxer: "sempre" en una carpeta de codi
			// cobreix tot el paquet sense obrir la resta del disc.
			target = dirOf(str("path"))
		case "bash":
			target = bashRememberTarget(str("command"))
		case "grep":
			target = str("pattern") + "\x00" + str("dir")
		case "glob":
			target = str("pattern") + "\x00" + str("dir")
		case "web_fetch":
			target = str("url")
		case "web_search":
			target = str("query")
		case "git_commit":
			// Un commit local és el mateix permís sigui quin sigui el
			// missatge: abans la signatura era el JSON sencer i «sempre» no
			// tornava a coincidir mai.
			target = name
		default:
			if isMCP(name) {
				// L'eina sencera: els args MCP varien massa per ser útils.
				target = name
			}
		}
	}
	if target == "" {
		target = strings.TrimSpace(argsJSON)
	}
	return name + "\x00" + target
}

// Remember guarda auto-permisos de sessió (només memòria, mai disc).
// Cada frontend fa servir el seu àmbit ("web", "tui", "tg:<chat>") i el
// neteja en canviar de sessió.
type Remember struct {
	mu     sync.Mutex
	scopes map[string]map[string]bool
}

func NewRemember() *Remember { return &Remember{scopes: map[string]map[string]bool{}} }

// dirOf normalitza el directori d'una ruta per a signatures ("", "." i
// buits col·lapsen a ".").
func dirOf(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return "."
	}
	return filepath.Clean(filepath.Dir(p))
}

func (r *Remember) Allow(scope, sig string) {
	if r == nil || scope == "" || sig == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	m, ok := r.scopes[scope]
	if !ok {
		m = map[string]bool{}
		r.scopes[scope] = m
	}
	m[sig] = true
}

func (r *Remember) Allowed(scope, sig string) bool {
	if r == nil || scope == "" || sig == "" {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.scopes[scope][sig]
}

func (r *Remember) Clear(scope string) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.scopes, scope)
}

// DoomSig és la signatura per al detector de bucles (DoomTracker), no per
// als permisos. Sig agrupa write/edit/read per DIRECTORI (perquè un
// «sempre» cobreixi el paquet), i això feia que quatre write de fitxers
// diferents a la mateixa carpeta —una tasca normal— comptessin com la
// mateixa crida repetida i el tercer quedés bloquejat com a «eina
// repetida». Aquí es distingeix per fitxer i pel que s'hi fa: dues
// escriptures iguals del mateix contingut sí que són repetició; dues de
// fitxers diferents, no.
func DoomSig(name, argsJSON string) string {
	var m map[string]any
	if err := json.Unmarshal([]byte(argsJSON), &m); err != nil {
		return Sig(name, argsJSON)
	}
	str := func(k string) string {
		if v, ok := m[k].(string); ok {
			return strings.TrimSpace(v)
		}
		return ""
	}
	switch name {
	case "write":
		return name + "\x00" + str("path") + "\x00" + capRunes(str("content"), 400)
	case "edit":
		return name + "\x00" + str("path") + "\x00" + capRunes(str("old_string"), 200) + "\x00" + capRunes(str("new_string"), 200)
	case "patch":
		raw, _ := json.Marshal(m["edits"])
		return name + "\x00" + str("path") + "\x00" + capRunes(string(raw), 400)
	case "read":
		return name + "\x00" + str("path") + "\x00" + strings.TrimSpace(argsJSON)
	case "bash", "bash_background":
		// L'ordre exacta: «go test ./a» i «go test ./b» no són la mateixa
		// crida (els permisos sí que les agrupen per prefix, Sig).
		return name + "\x00" + str("command")
	}
	if isMCP(name) {
		// Sig agrupa les eines MCP pel nom (per als permisos); aquí, tres
		// consultes diferents seguides a la mateixa eina no són un bucle.
		return name + "\x00" + capRunes(strings.TrimSpace(argsJSON), 2000)
	}
	return Sig(name, argsJSON)
}

// bashPrefixTools: programes de desenvolupament on «sempre» val per al
// subcomandament, no per l'ordre exacta (npm install, cargo test, pytest…).
// gradlew i uv: el que construeix l'APK i el que corre els scripts del
// projecte; sense, cada `./gradlew assembleDebug` tornava a preguntar.
var bashPrefixTools = map[string]bool{
	"npm": true, "pnpm": true, "yarn": true, "pip": true, "pip3": true, "cargo": true, "go": true,
	"dotnet": true, "mvn": true, "gradle": true, "gradlew": true, "make": true, "pytest": true, "git": true,
	"uv": true,
}

// bashQuiet: etapes que només llegeixen o escriuen a la pantalla. En una
// ordre encadenada no compten per al permís («go build ./... 2>&1 | tail» és
// el mateix permís que «go build»).
var bashQuiet = map[string]bool{
	"cd": true, "echo": true, "head": true, "tail": true, "grep": true, "sort": true, "uniq": true,
	"wc": true, "cat": true, "true": true, "pwd": true, "ls": true,
}

// bashHarmlessRedirect: redireccions que no escriuen cap fitxer.
var bashHarmlessRedirect = regexp.MustCompile(`\s*(2>&1|[12]?>\s*/dev/null|[12]?>\s*nul|&>\s*/dev/null)\b`)

// git: només subcomandaments que no esborren ni envien res.
var gitPrefixSubs = map[string]bool{"add": true, "status": true, "diff": true, "log": true, "switch": true, "checkout": true, "show": true}

var shellControl = regexp.MustCompile(`[;&|<>` + "`" + `\n\r]|\$\(`)

// bashRememberTarget és el que «Permet sempre» recorda d'una ordre: per a una
// ordre simple d'un programa de desenvolupament, el programa i el subcomandament
// («npm install»), de manera que npm install express i npm install lodash no
// tornen a preguntar; per a la resta, l'ordre exacta. Mai un prefix per a
// ordres encadenades, redirigides o perilloses (npm install -g, git push…):
// aquestes continuen sent exactes i, per tant, tornen a preguntar.
func bashRememberTarget(cmd string) string {
	cmd = strings.TrimSpace(cmd)
	if cmd == "" || perillosa.MatchString(cmd) {
		return cmd
	}
	if shellControl.MatchString(cmd) {
		return bashChainTarget(cmd)
	}
	return bashSimpleTarget(cmd)
}

// bashChainTarget: una ordre encadenada («cd app && ./gradlew test 2>&1 |
// tail -20») es recorda per les etapes que fan feina, si totes són de
// programes de desenvolupament. Qualsevol altra cosa (una redirecció a un
// fitxer, $(…), un programa desconegut, & al fons) torna l'ordre exacta.
func bashChainTarget(cmd string) string {
	clean := bashHarmlessRedirect.ReplaceAllString(cmd, "")
	if strings.ContainsAny(clean, "<>`") || strings.Contains(clean, "$(") {
		return cmd
	}
	// & sol (al fons) no és && : es treu && abans de mirar-ho.
	if strings.Contains(strings.ReplaceAll(clean, "&&", ""), "&") {
		return cmd
	}
	split := strings.NewReplacer("&&", "\x00", "||", "\x00", ";", "\x00", "|", "\x00", "\r", "\x00", "\n", "\x00")
	var parts []string
	for _, st := range strings.Split(split.Replace(clean), "\x00") {
		st = strings.TrimSpace(st)
		if st == "" {
			continue
		}
		if bashQuiet[strings.ToLower(strings.Fields(st)[0])] {
			continue
		}
		t := bashSimpleTarget(st)
		if !strings.HasPrefix(t, "prefix:") && !bashPrefixTools[t] {
			return cmd
		}
		dup := false
		for _, p := range parts {
			dup = dup || p == t
		}
		if !dup {
			parts = append(parts, t)
		}
	}
	if len(parts) == 0 {
		return cmd
	}
	return strings.Join(parts, " && ")
}

// bashSimpleTarget és el «sempre» d'una sola ordre sense encadenar.
func bashSimpleTarget(cmd string) string {
	f := strings.Fields(cmd)
	if len(f) == 0 {
		return cmd
	}
	// ./gradlew, gradlew.bat, C:\…\go.exe: el programa és el nom de base.
	tool := strings.ToLower(filepath.Base(strings.ReplaceAll(f[0], "\\", "/")))
	tool = strings.TrimSuffix(strings.TrimSuffix(tool, ".exe"), ".bat")
	if !bashPrefixTools[tool] {
		return cmd
	}
	if len(f) == 1 {
		return tool
	}
	sub := strings.ToLower(f[1])
	if strings.HasPrefix(sub, "-") || strings.ContainsAny(sub, `/\.=:`) {
		// «go ./x», «pytest tests/», «make -j4»: sense subcomandament clar.
		if tool == "pytest" || tool == "make" {
			return tool
		}
		return cmd
	}
	if tool == "git" && !gitPrefixSubs[sub] {
		return cmd
	}
	return "prefix:" + tool + " " + sub
}
