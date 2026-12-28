package agent

import (
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"gregal/internal/tools"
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

// Remember guarda auto-permisos de sessió a la memòria. Cada frontend fa
// servir el seu àmbit ("web", "tui", "tg:<chat>") i el neteja en canviar de
// sessió. Un àmbit pot tenir a més un magatzem durable (SetDurable) que
// sobreviu a la sessió: el servidor web hi desa el «sempre» per projecte.
type Remember struct {
	mu      sync.Mutex
	scopes  map[string]map[string]bool
	durable map[string]func() Durable
}

// Durable és un magatzem de permisos que sobreviu a la sessió viva (per
// exemple, al disc i per projecte). Clear no el toca: oblidar-lo és una
// acció explícita de qui el gestiona.
type Durable interface {
	Has(sig string) bool
	Add(sig string)
}

func NewRemember() *Remember { return &Remember{scopes: map[string]map[string]bool{}} }

// SetDurable lliga l'àmbit a un magatzem durable. La funció es crida a cada
// consulta (el projecte pot canviar entre torns) i pot tornar nil.
func (r *Remember) SetDurable(scope string, d func() Durable) {
	if r == nil || scope == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.durable == nil {
		r.durable = map[string]func() Durable{}
	}
	if d == nil {
		delete(r.durable, scope)
		return
	}
	r.durable[scope] = d
}

func (r *Remember) durableFor(scope string) Durable {
	r.mu.Lock()
	d := r.durable[scope]
	r.mu.Unlock()
	if d == nil {
		return nil
	}
	return d()
}

// dirOf normalitza el directori d'una ruta per a signatures ("", "." i
// buits col·lapsen a "."). /c/dev de Git Bash i ~ es tradueixen com fa
// l'eina: abans «sempre» per a /c/dev/x no cobria C:/dev/x.
func dirOf(p string) string {
	p = tools.ExpandHome(tools.GitBashDrive(strings.TrimSpace(p)))
	if p == "" {
		return "."
	}
	return filepath.Clean(filepath.Dir(p))
}

// sigsAvantpassats: «sempre» en una carpeta cobreix també les de dins. Abans
// la signatura era la carpeta exacta, i aprovar D:\docs\a\x.txt tornava a
// preguntar per D:\docs\a\sub\y.txt. No es puja mai fins a l'arrel d'un
// disc ni fins a la carpeta de l'usuari: un «sempre» d'un fitxer solt
// d'allà no ha d'obrir tot el disc.
func sigsAvantpassats(sig string) []string {
	name, dir, ok := strings.Cut(sig, "\x00")
	if !ok || (name != "write" && name != "edit" && name != "read") || !filepath.IsAbs(dir) {
		return nil
	}
	home, _ := os.UserHomeDir()
	var out []string
	for d := filepath.Dir(dir); d != dir; dir, d = d, filepath.Dir(d) {
		if d == filepath.Dir(d) || (home != "" && strings.EqualFold(filepath.Clean(d), filepath.Clean(home))) {
			break
		}
		out = append(out, name+"\x00"+d)
	}
	return out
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
	d := r.durable[scope]
	r.mu.Unlock()
	// Fora del bloqueig: el magatzem durable pot llegir i escriure al disc.
	if d != nil {
		if st := d(); st != nil {
			st.Add(sig)
		}
	}
	r.mu.Lock()
}

func (r *Remember) Allowed(scope, sig string) bool {
	if r == nil || scope == "" || sig == "" {
		return false
	}
	sigs := append([]string{sig}, sigsAvantpassats(sig)...)
	r.mu.Lock()
	for _, s := range sigs {
		if r.scopes[scope][s] {
			r.mu.Unlock()
			return true
		}
	}
	r.mu.Unlock()
	if st := r.durableFor(scope); st != nil {
		for _, s := range sigs {
			if st.Has(s) {
				return true
			}
		}
	}
	return false
}

func (r *Remember) Clear(scope string) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.scopes, scope)
}

// loopFields preserves numeric identifiers, including IDs above 2^53.
// Only used for comparing requests. Permission signatures are independent.
func loopFields(args string) map[string]any {
	var fields map[string]any
	dec := json.NewDecoder(strings.NewReader(args))
	dec.UseNumber()
	if dec.Decode(&fields) != nil || strings.TrimSpace(args[dec.InputOffset():]) != "" {
		return nil
	}
	return fields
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
	m := loopFields(argsJSON)
	if m == nil {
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
		return name + "\x00" + str("path") + "\x00" + str("content")
	case "edit":
		return name + "\x00" + str("path") + "\x00" + str("old_string") + "\x00" + str("new_string")
	case "patch":
		raw, _ := json.Marshal(m["edits"])
		return name + "\x00" + str("path") + "\x00" + string(raw)
	case "read", "skill", "glob", "grep", "browser":
		// Permission scopes may group searches by directory and pattern.
		// For progress, distinguish pagination, filters and target controls.
		ordered, _ := json.Marshal(m)
		return name + "\x00" + string(ordered)
	case "bash", "bash_background":
		// L'ordre exacta: «go test ./a» i «go test ./b» no són la mateixa
		// crida (els permisos sí que les agrupen per prefix, Sig).
		return name + "\x00" + str("command")
	}
	if isMCP(name) {
		// Sig agrupa les eines MCP pel nom (per als permisos); aquí, tres
		// consultes diferents seguides a la mateixa eina no són un bucle.
		ordered, _ := json.Marshal(m)
		return name + "\x00" + string(ordered)
	}
	return Sig(name, argsJSON)
}

// bashPrefixTools: programes de desenvolupament on «sempre» val per al
// subcomandament, no per l'ordre exacta (npm install, cargo test, pytest…).
// gradlew i uv: el que construeix l'APK i el que corre els scripts del
// projecte; sense, cada `./gradlew assembleDebug` tornava a preguntar.
var bashPrefixTools = map[string]bool{
	"npm": true, "pnpm": true, "yarn": true, "pip": true, "pip3": true, "cargo": true, "go": true,
	"dotnet": true, "mvn": true, "mvnw": true, "gradle": true, "gradlew": true, "make": true, "pytest": true, "git": true,
	"uv": true,
}

// bashWrappers: els scripts del projecte que per costum s'engeguen amb el
// camí («./gradlew», «.\gradlew.bat», «./mvnw»). Qualsevol altre programa amb
// camí es recorda per l'ordre exacta.
var bashWrappers = map[string]bool{"gradlew": true, "mvnw": true}

// bashQuiet: etapes que només llegeixen o escriuen a la pantalla. En una
// ordre encadenada no compten per al permís («go build ./... 2>&1 | tail» és
// el mateix permís que «go build»). sort i uniq només ho són sense la forma
// que escriu un fitxer (etapaCallada); cd no hi és: va a la signatura.
var bashQuiet = map[string]bool{
	"echo": true, "head": true, "tail": true, "grep": true, "sort": true, "uniq": true,
	"wc": true, "cat": true, "true": true, "pwd": true, "ls": true,
}

// bashHarmlessRedirect: redireccions que no escriuen cap fitxer. El destí ha
// d'acabar allà mateix (espai, separador o final): «> nul.txt» i
// «>/dev/null.bak» sí que n'escriuen un. El separador es torna a posar ($1).
var bashHarmlessRedirect = regexp.MustCompile(`\s*(?:2>&1|[12]?>\s*/dev/null|[12]?>\s*nul|&>\s*/dev/null)(\s|[;|&)]|$)`)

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
// programes de desenvolupament, i per la carpeta dels cd («cd app &&
// prefix:gradlew test»). Qualsevol altra cosa (una redirecció a un fitxer,
// $(…), un programa desconegut o amb camí, & al fons) torna l'ordre exacta.
func bashChainTarget(cmd string) string {
	clean := bashHarmlessRedirect.ReplaceAllString(cmd, "$1")
	if strings.ContainsAny(clean, "<>`") || strings.Contains(clean, "$(") {
		return cmd
	}
	// & sol (al fons) no és && : es treu && abans de mirar-ho.
	if strings.Contains(strings.ReplaceAll(clean, "&&", ""), "&") {
		return cmd
	}
	split := strings.NewReplacer("&&", "\x00", "||", "\x00", ";", "\x00", "|", "\x00", "\r", "\x00", "\n", "\x00")
	var parts []string
	// tram: on comença el que s'ha fet des de l'últim cd; feina: quantes
	// etapes fan alguna cosa.
	tram, feina := 0, 0
	for _, st := range strings.Split(split.Replace(clean), "\x00") {
		st = strings.TrimSpace(st)
		if st == "" {
			continue
		}
		f := strings.Fields(st)
		if strings.ToLower(f[0]) == "cd" {
			// La carpeta forma part del permís: «npm run build» aprovat aquí
			// no val per a «cd /un/altre/repo && npm run build».
			parts = append(parts, "cd "+cdTarget(f[1:]))
			tram = len(parts)
			continue
		}
		if etapaCallada(f) {
			continue
		}
		t := bashSimpleTarget(st)
		if !strings.HasPrefix(t, "prefix:") && !bashPrefixTools[t] {
			return cmd
		}
		dup := false
		for _, p := range parts[tram:] {
			dup = dup || p == t
		}
		if !dup {
			parts = append(parts, t)
			feina++
		}
	}
	if feina == 0 {
		return cmd
	}
	return strings.Join(parts, " && ")
}

// cdTarget és la carpeta d'un «cd» tal com va a la signatura: sense cometes
// i neta («android/» i «./android» són «android»).
func cdTarget(args []string) string {
	d := strings.Trim(strings.Join(args, " "), `"'`)
	if d == "" {
		return "~"
	}
	return path.Clean(strings.ReplaceAll(d, "\\", "/"))
}

// senseCometes treu el que el shell treuria d'un argument abans de passar-lo.
var senseCometes = strings.NewReplacer(`"`, "", `'`, "", `\`, "")

// etapaCallada diu si una etapa només llegeix o escriu a la pantalla. sort i
// uniq saben escriure un fitxer («sort -o FITXER», «uniq ENTRADA SORTIDA») i
// sort pot engegar un programa (--compress-program): amb aquestes formes, o
// amb una variable que les pot amagar, deixen de ser-ho.
func etapaCallada(f []string) bool {
	prog := strings.ToLower(f[0])
	if !bashQuiet[prog] {
		return false
	}
	if prog != "sort" && prog != "uniq" {
		return true
	}
	operands := 0
	for _, a := range f[1:] {
		a = senseCometes.Replace(a)
		switch {
		case strings.Contains(a, "$"):
			return false
		case !strings.HasPrefix(a, "-") || a == "-":
			operands++
		case prog != "sort":
		case strings.HasPrefix(a, "--"):
			// --output i --compress-program, també abreujats.
			if strings.HasPrefix(a, "--o") || strings.HasPrefix(a, "--c") {
				return false
			}
		case strings.Contains(a, "o"):
			return false
		}
	}
	return prog != "uniq" || operands < 2
}

// bashSimpleTarget és el «sempre» d'una sola ordre sense encadenar.
func bashSimpleTarget(cmd string) string {
	f := strings.Fields(cmd)
	if len(f) == 0 {
		return cmd
	}
	// Un programa amb camí no és el programa recordat: «./git» o «/tmp/x/go»
	// poden ser un script que l'agent acaba d'escriure. Només els embolcalls
	// del projecte («./gradlew», «.\gradlew.bat», «./mvnw») es criden així.
	tool := strings.ToLower(strings.ReplaceAll(f[0], "\\", "/"))
	local := strings.HasPrefix(tool, "./")
	tool = strings.TrimPrefix(tool, "./")
	for _, ext := range []string{".exe", ".bat", ".cmd"} {
		tool = strings.TrimSuffix(tool, ext)
	}
	if strings.Contains(tool, "/") || (local && !bashWrappers[tool]) {
		return cmd
	}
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
