package tools

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"gregal/internal/profile"
)

// Secrets: el que l'agent no ha de llegir.
//
// caminsCritics només guarda les ESCRIPTURES. Les lectures (read, grep,
// office_read, `cat` per shell…) passaven soles a qualsevol camí del disc, i
// és per aquí que una injecció fa mal: una pàgina web, un correu o la sortida
// d'un servidor MCP amb instruccions amagades feia llegir
// ~/.config/gregal/auth.yaml (les claus de tots els proveïdors) o
// ~/.ssh/id_ed25519 i enviar-ho fora, sense que ningú hagués d'aprovar res.
//
// Hi ha dues classes, i cap mode ni cap override del config les relaxa:
//
//   - SecretPropi: els magatzems de claus del mateix Gregal. L'agent no hi
//     entra mai, ni per llegir ni per escriure: cap feina legítima hi passa
//     (les claus es gestionen a Configuració).
//   - SecretPersonal: credencials de la persona (claus SSH, tokens de núvol,
//     el magatzem de contrasenyes del navegador, el config.yaml del Gregal,
//     que pot dur claus). Només amb el seu sí explícit, cada vegada; on no
//     hi ha ningú per dir-lo, es denega.
//
// Per a les eines de fitxers la classificació és exacta (resol enllaços i
// noms curts de Windows). Per a la shell és una lectura del TEXT de l'ordre:
// atura el cas directe i el descuit, però una shell sempre té una altra
// manera de dir el mateix. És una mitigació, no una frontera.

// Secret diu quina mena de secret és un camí.
type Secret int

const (
	// SecretCap és un fitxer qualsevol.
	SecretCap Secret = iota
	// SecretPersonal: credencials de la persona; cal el seu sí explícit.
	SecretPersonal
	// SecretPropi: magatzems de claus del Gregal; l'agent no hi entra mai.
	SecretPropi
)

// esWindows decideix les normalitzacions que només valen a Windows (punts i
// espais finals, fluxos alternatius, /c/… de Git Bash).
var esWindows = runtime.GOOS == "windows"

// magatzemsDades són els fitxers de claus de la carpeta de dades del Gregal
// (GREGAL_DATA_DIR o ~/.local/share/gregal): tokens de sessió, contrasenyes,
// comptes gestionats, la clau dels enllaços de previsualització, els tokens
// OAuth dels servidors MCP i el compte de servei de les notificacions.
var magatzemsDades = map[string]bool{
	"tokens.json": true, "passwords.json": true, "managed-accounts.json": true,
	"preview-key": true, "mcp-oauth.json": true, "fcm-service-account.json": true,
}

// carpetaCaixa és la caixa forta de les connexions (connexions/vault.go):
// dins de la carpeta de dades, tot el que hi ha a sota són claus xifrades i la
// clau que les obre.
const carpetaCaixa = "secrets"

// nomsPerfil són els noms de les carpetes de perfil que compten: les del
// Gregal de sempre i les del producte d'aquest procés (gregal-jocs).
func nomsPerfil() []string {
	out := []string{profile.DirNameFor("")}
	if n := profile.DirName(); n != out[0] {
		out = append(out, n)
	}
	return out
}

// secretsACasa són credencials conegudes, relatives a la casa de la persona
// (en minúscules; «/**» vol dir tot el que hi ha a sota).
var secretsACasa = []string{
	".aws/credentials", ".aws/sso/cache/**", ".aws/cli/cache/**",
	".azure/accesstokens.json", ".azure/msal_token_cache*", ".azure/service_principal_entries*",
	".config/gcloud/credentials.db", ".config/gcloud/access_tokens.db",
	".config/gcloud/application_default_credentials.json", ".config/gcloud/legacy_credentials/**",
	"appdata/roaming/gcloud/credentials.db", "appdata/roaming/gcloud/access_tokens.db",
	"appdata/roaming/gcloud/application_default_credentials.json", "appdata/roaming/gcloud/legacy_credentials/**",
	".kube/config", ".docker/config.json",
	".netrc", "_netrc", ".npmrc", ".pypirc", ".git-credentials", ".config/git/credentials",
	".config/gh/hosts.yml", "appdata/roaming/github cli/hosts.yml",
	".claude/.credentials.json", ".codex/auth.json", ".local/share/opencode/auth.json",
	".cloudflared/*.json", ".cloudflared/cert.pem",
	".gnupg/private-keys-v1.d/**", ".gnupg/secring.gpg", ".gnupg/openpgp-revocs.d/**",
	".config/rclone/rclone.conf", ".terraform.d/credentials.tfrc.json", ".vault-token",
	".cargo/credentials", ".cargo/credentials.toml", ".gem/credentials", ".android/adbkey",
	".password-store/**", ".local/share/keyrings/**", "library/keychains/**",
	"appdata/roaming/microsoft/credentials/**", "appdata/local/microsoft/credentials/**",
	"appdata/roaming/microsoft/protect/**",
}

// primersTrossos són les primeres carpetes (o fitxers) de casa on hi pot haver
// una credencial. Un projecte sol ser a ~/dev o ~/projectes: amb això un grep
// de cent mil fitxers no paga cap patró.
var primersTrossos = func() map[string]bool {
	m := map[string]bool{".ssh": true}
	for _, llista := range [][]string{secretsACasa, perfilsNavegador} {
		for _, pat := range llista {
			primer, _, _ := strings.Cut(pat, "/")
			m[primer] = true
		}
	}
	return m
}()

// perfilsNavegador són les carpetes de perfil dels navegadors, relatives a
// casa: a dins hi ha les contrasenyes desades i les galetes de sessió.
var perfilsNavegador = []string{
	"appdata/local/google/chrome/user data", "appdata/local/microsoft/edge/user data",
	"appdata/local/bravesoftware/brave-browser/user data", "appdata/local/chromium/user data",
	"appdata/roaming/mozilla/firefox/profiles",
	".config/google-chrome", ".config/chromium", ".config/microsoft-edge",
	".config/bravesoftware/brave-browser", ".mozilla/firefox",
	"library/application support/google/chrome", "library/application support/microsoft edge",
	"library/application support/bravesoftware/brave-browser", "library/application support/firefox/profiles",
}

var magatzemsNavegador = map[string]bool{
	"login data": true, "login data for account": true, "cookies": true, "web data": true,
	"local state": true, "logins.json": true, "key4.db": true, "key3.db": true,
	"cookies.sqlite": true, "signons.sqlite": true,
}

// clausSSH són els noms de clau privada d'OpenSSH: secrets siguin on siguin.
var clausSSH = map[string]bool{
	"id_rsa": true, "id_dsa": true, "id_ecdsa": true, "id_ed25519": true,
	"id_ecdsa_sk": true, "id_ed25519_sk": true,
}

// extsClau són magatzems de claus per extensió (Java, PKCS#12, KeePass, PuTTY).
var extsClau = map[string]bool{
	".keystore": true, ".jks": true, ".p12": true, ".pfx": true, ".kdbx": true, ".ppk": true,
}

// arrelsSecret és on són els secrets en aquesta màquina, amb els camins ja
// normalitzats (normSecret) i, quan difereixen, també resolts al disc.
type arrelsSecret struct {
	cases   []string // cases de la persona
	auth    []string // el fitxer de claus (exacte)
	dades   []string // carpetes de dades del Gregal
	cfg     []string // carpetes de configuració del Gregal (les de sempre)
	cfgAlt  []string // carpetes d'un config posat en un altre lloc (--config)
	configs []string // fitxers config.yaml (exactes)

	coneguts    []secretConegut // per casar amb comodins de shell
	contenidors []contenidor
	agulles     []string // trossos que delaten un magatzem propi dins d'una paraula
}

type secretConegut struct {
	cami   string
	classe Secret
}

// contenidor és una carpeta que una ordre de shell pot escombrar sencera
// (tar, cp -r, grep -r, cat carpeta/*).
type contenidor struct {
	cami   string
	classe Secret
	// mena: "gregal" (a sota només compten els magatzems), "personal" (a sota
	// tot compta, tret de les claus públiques) o "ample" (casa, ~/.config:
	// només quan l'ordre s'emporta la carpeta sencera).
	mena string
}

var configsRegistrats struct {
	sync.Mutex
	camins []string
	versio int
}

// RegistraConfigSecret apunta on és el config del Gregal quan no és al lloc de
// sempre (--config): el fitxer pot dur claus i la seva carpeta guarda les
// connexions dels vents. config.Load ho crida, de manera que val per a totes
// les entrades (web, TUI, Telegram, headless).
func RegistraConfigSecret(cfgPath string) {
	cfgPath = strings.TrimSpace(cfgPath)
	if cfgPath == "" {
		return
	}
	if abs, err := filepath.Abs(cfgPath); err == nil {
		cfgPath = abs
	}
	configsRegistrats.Lock()
	defer configsRegistrats.Unlock()
	for _, c := range configsRegistrats.camins {
		if c == cfgPath {
			return
		}
	}
	configsRegistrats.camins = append(configsRegistrats.camins, cfgPath)
	// Un procés en carrega un o dos; les proves, centenars: amb els últims
	// n'hi ha prou.
	if n := len(configsRegistrats.camins); n > 16 {
		configsRegistrats.camins = configsRegistrats.camins[n-16:]
	}
	configsRegistrats.versio++
}

var arrelsCache struct {
	sync.Mutex
	clau string
	a    *arrelsSecret
}

// arrelsSecretes torna els secrets d'aquesta màquina. Depèn de l'entorn (les
// proves el canvien), i resoldre enllaços costa: es recalcula només quan
// l'entorn o els configs registrats canvien.
func arrelsSecretes() *arrelsSecret {
	home, _ := os.UserHomeDir()
	configsRegistrats.Lock()
	registrats := append([]string(nil), configsRegistrats.camins...)
	configsRegistrats.Unlock()
	clau := strings.Join(append([]string{
		home, os.Getenv("HOME"), os.Getenv("USERPROFILE"), os.Getenv("GREGAL_AUTH"),
		os.Getenv("GREGAL_DATA_DIR"), os.Getenv("APPDATA"), os.Getenv("XDG_CONFIG_HOME"),
		os.Getenv("GREGAL_FCM_CREDENTIALS"), profile.Product(),
	}, registrats...), "\x00")
	arrelsCache.Lock()
	defer arrelsCache.Unlock()
	if arrelsCache.a != nil && arrelsCache.clau == clau {
		return arrelsCache.a
	}
	a := novesArrels(home, registrats)
	arrelsCache.clau, arrelsCache.a = clau, a
	return a
}

// novesArrels calcula on són els secrets amb l'entorn d'ara.
func novesArrels(home string, registrats []string) *arrelsSecret {
	a := &arrelsSecret{}
	for _, h := range []string{home, os.Getenv("HOME"), os.Getenv("USERPROFILE")} {
		if strings.TrimSpace(h) != "" {
			a.afegeixCasa(h)
		}
	}
	for _, env := range []struct {
		dst *[]string
		nom string
	}{{&a.auth, "GREGAL_AUTH"}, {&a.auth, "GREGAL_FCM_CREDENTIALS"}, {&a.dades, "GREGAL_DATA_DIR"}} {
		if p := strings.TrimSpace(os.Getenv(env.nom)); p != "" {
			posaArrel(env.dst, p)
		}
	}
	if d, err := os.UserConfigDir(); err == nil && d != "" {
		for _, nom := range nomsPerfil() {
			posaArrel(&a.cfg, filepath.Join(d, nom))
		}
	}
	for _, f := range registrats {
		posaArrel(&a.configs, f)
		// La carpeta d'un --config pot ser el mateix projecte: només hi
		// compten els fitxers exactes, no la carpeta sencera (`git add .`).
		posaArrel(&a.cfgAlt, filepath.Dir(f))
	}
	a.prepara()
	return a
}

// afegeixCasa apunta una casa i els llocs per defecte del Gregal a dins. Els
// llocs per defecte compten sempre, encara que GREGAL_AUTH o GREGAL_DATA_DIR
// apuntin a un altre lloc: una segona instància de proves no ha de poder
// llegir les claus de la de debò.
func (a *arrelsSecret) afegeixCasa(h string) {
	posaArrel(&a.cases, h)
	for _, nom := range nomsPerfil() {
		posaArrel(&a.auth, filepath.Join(h, ".config", nom, "auth.yaml"))
		posaArrel(&a.dades, filepath.Join(h, ".local", "share", nom))
		posaArrel(&a.cfg, filepath.Join(h, ".config", nom))
		posaArrel(&a.configs, filepath.Join(h, ".config", nom, "config.yaml"))
	}
}

// posaArrel afegeix les formes d'un camí (tal com s'escriu i tal com és al
// disc) a una llista d'arrels, sense repetir-les.
func posaArrel(dst *[]string, p string) {
	for _, v := range variantsSecret(p) {
		// Una arrel buida o que és l'arrel del disc ho taparia tot.
		if v == "" || v == "/" || (len(v) == 2 && v[1] == ':') || conteText(*dst, v) {
			continue
		}
		*dst = append(*dst, v)
	}
}

// prepara deriva el que fa servir l'escàner de shell: els secrets coneguts
// (per als comodins), les carpetes que es poden escombrar i les agulles.
func (a *arrelsSecret) prepara() {
	a.preparaGregal()
	for _, h := range a.cases {
		a.preparaCasa(h)
	}
}

// preparaGregal: els magatzems del Gregal (claus, dades, configuració).
func (a *arrelsSecret) preparaGregal() {
	for _, f := range a.auth {
		a.coneguts = append(a.coneguts, secretConegut{f, SecretPropi})
		a.agulles = append(a.agulles, f)
	}
	for _, d := range a.dades {
		for nom := range magatzemsDades {
			a.coneguts = append(a.coneguts, secretConegut{d + "/" + nom, SecretPropi})
			a.agulles = append(a.agulles, d+"/"+nom)
		}
		a.agulles = append(a.agulles, d+"/"+carpetaCaixa+"/")
		a.contenidors = append(a.contenidors,
			contenidor{d, SecretPropi, "gregal"},
			contenidor{d + "/" + carpetaCaixa, SecretPropi, "personal"})
	}
	for _, c := range a.cfg {
		a.coneguts = append(a.coneguts, secretConegut{c + "/connections.json", SecretPropi})
		a.agulles = append(a.agulles, c+"/connections.json")
		a.contenidors = append(a.contenidors,
			contenidor{c, SecretPropi, "gregal"},
			contenidor{c + "/users", SecretPropi, "gregal"},
			contenidor{c + "/users/.identity-v1", SecretPropi, "gregal"})
	}
	for _, c := range a.cfgAlt {
		a.coneguts = append(a.coneguts, secretConegut{c + "/connections.json", SecretPropi})
		a.agulles = append(a.agulles, c+"/connections.json")
	}
	for _, f := range a.configs {
		a.coneguts = append(a.coneguts, secretConegut{f, SecretPersonal})
	}
}

// preparaCasa: les credencials de la persona a la seva casa.
func (a *arrelsSecret) preparaCasa(h string) {
	for _, pat := range secretsACasa {
		if !strings.ContainsAny(pat, "*?[") {
			a.coneguts = append(a.coneguts, secretConegut{h + "/" + pat, SecretPersonal})
		}
	}
	for nom := range clausSSH {
		a.coneguts = append(a.coneguts, secretConegut{h + "/.ssh/" + nom, SecretPersonal})
	}
	for _, d := range append([]string{".ssh", ".gnupg", ".aws"}, perfilsNavegador...) {
		a.contenidors = append(a.contenidors, contenidor{h + "/" + d, SecretPersonal, "personal"})
	}
	for _, d := range []string{"", "/.config", "/.local", "/.local/share", "/appdata", "/appdata/roaming", "/appdata/local"} {
		a.contenidors = append(a.contenidors, contenidor{h + d, SecretPersonal, "ample"})
	}
	// Escrit des de casa (~/…, $HOME/…, %USERPROFILE%\…) sempre acaba igual.
	for _, perfil := range nomsPerfil() {
		a.agulles = append(a.agulles, ".config/"+perfil+"/auth.yaml", ".config/"+perfil+"/connections.json",
			".local/share/"+perfil+"/"+carpetaCaixa+"/")
		for nom := range magatzemsDades {
			a.agulles = append(a.agulles, ".local/share/"+perfil+"/"+nom)
		}
	}
}

func conteText(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}

// variantsSecret torna el camí normalitzat tal com s'escriu i tal com és al
// disc (enllaços, noms curts 8.3), que és per on arriba una eina.
func variantsSecret(p string) []string {
	out := []string{normSecret(p)}
	if abs, err := filepath.Abs(p); err == nil {
		if r := normSecret(resolReal(abs)); r != out[0] {
			out = append(out, r)
		}
	}
	return out
}

// resolReal resol enllaços i noms curts fins on el disc permet: si el camí
// sencer no existeix, resol el primer avantpassat que sí i hi reenganxa la
// cua. Mai torna buit.
func resolReal(abs string) string {
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		return real
	}
	var cua []string
	curr := abs
	for {
		parent := filepath.Dir(curr)
		if parent == curr {
			return abs
		}
		cua = append([]string{filepath.Base(curr)}, cua...)
		if real, err := filepath.EvalSymlinks(parent); err == nil {
			return filepath.Join(append([]string{real}, cua...)...)
		}
		curr = parent
	}
}

// normSecret deixa un camí comparable: minúscules, barres endavant, la casa
// expandida, sense cometes i, a Windows, sense les disfresses que el sistema
// accepta per al mateix fitxer (\\?\, \\localhost\c$, punts i espais finals,
// fluxos «::$DATA», /c/… de Git Bash).
func normSecret(p string) string {
	p = strings.Trim(strings.TrimSpace(p), `"'`)
	if p == "" {
		return ""
	}
	p = senseRecursLocal(senseprefixDispositiu(strings.ToLower(strings.ReplaceAll(p, `\`, "/"))))
	p = expandeixCasa(p)
	if esWindows {
		p = senseDisfressa(unitatDeGitBash(p))
	}
	if p == "" {
		return ""
	}
	return path.Clean(p)
}

// senseprefixDispositiu treu els prefixos de dispositiu de Windows
// (//?/, //./, //?/unc/). p ja ve en minúscules i amb barres endavant.
func senseprefixDispositiu(p string) string {
	if rest, ok := strings.CutPrefix(p, "//?/unc/"); ok {
		return "//" + rest
	}
	for _, pre := range []string{"//?/", "//./"} {
		if rest, ok := strings.CutPrefix(p, pre); ok {
			return rest
		}
	}
	return p
}

// senseRecursLocal: el recurs administratiu de la mateixa màquina
// (//localhost/c$/…) és el mateix disc.
func senseRecursLocal(p string) string {
	if !strings.HasPrefix(p, "//") {
		return p
	}
	host, rest, _ := strings.Cut(p[2:], "/")
	local := host == "localhost" || host == "127.0.0.1" || host == "::1" || host == nomMaquina()
	if local && len(rest) >= 2 && rest[1] == '$' && (len(rest) == 2 || rest[2] == '/') {
		return rest[:1] + ":" + rest[2:]
	}
	return p
}

// unitatDeGitBash passa /c/…, /cygdrive/c/… i /mnt/c/… a c:/….
func unitatDeGitBash(p string) string {
	for _, pre := range []string{"/cygdrive/", "/mnt/"} {
		if strings.HasPrefix(p, pre) && len(p) > len(pre) && (len(p) == len(pre)+1 || p[len(pre)+1] == '/') {
			p = p[len(pre)-1:]
			break
		}
	}
	if len(p) >= 2 && p[0] == '/' && p[1] >= 'a' && p[1] <= 'z' && (len(p) == 2 || p[2] == '/') {
		p = p[1:2] + ":" + p[2:]
	}
	return p
}

func nomMaquina() string {
	h, err := os.Hostname()
	if err != nil || h == "" {
		return "\x00"
	}
	return strings.ToLower(h)
}

// expandeixCasa canvia les maneres d'escriure la casa (i l'AppData de
// Windows) pel camí de debò. p ja ve en minúscules i amb barres endavant.
func expandeixCasa(p string) string {
	casa := ""
	if h, err := os.UserHomeDir(); err == nil {
		casa = strings.ToLower(filepath.ToSlash(h))
	}
	if casa == "" {
		casa = strings.ToLower(filepath.ToSlash(os.Getenv("HOME")))
	}
	envNorm := func(k string) string { return strings.ToLower(filepath.ToSlash(os.Getenv(k))) }
	for _, e := range []struct{ pre, val string }{
		{"${home}", casa}, {"$home", casa}, {"%userprofile%", casa}, {"$env:userprofile", casa},
		{"${userprofile}", casa}, {"$userprofile", casa}, {"%home%", casa}, {"$env:home", casa},
		{"${env:userprofile}", casa}, {"${env:home}", casa},
		{"${env:appdata}", envNorm("APPDATA")}, {"${env:localappdata}", envNorm("LOCALAPPDATA")},
		{"%appdata%", envNorm("APPDATA")}, {"$env:appdata", envNorm("APPDATA")}, {"$appdata", envNorm("APPDATA")},
		{"%localappdata%", envNorm("LOCALAPPDATA")}, {"$env:localappdata", envNorm("LOCALAPPDATA")}, {"$localappdata", envNorm("LOCALAPPDATA")},
		{"~", casa},
	} {
		if e.val == "" || !strings.HasPrefix(p, e.pre) {
			continue
		}
		rest := p[len(e.pre):]
		if rest == "" || rest[0] == '/' {
			return e.val + rest
		}
	}
	return p
}

// senseDisfressa treu el que Windows ignora en obrir un fitxer: els punts i
// espais finals de cada tros («auth.yaml.») i el flux alternatiu
// («auth.yaml::$DATA»).
func senseDisfressa(p string) string {
	parts := strings.Split(p, "/")
	for i, s := range parts {
		if s == "." || s == ".." {
			continue
		}
		if i != 0 || len(s) != 2 || s[1] != ':' {
			if j := strings.IndexByte(s, ':'); j >= 0 {
				s = s[:j]
			}
		}
		parts[i] = strings.TrimRight(s, ". ")
	}
	return strings.Join(parts, "/")
}

func normAbs(n string) bool {
	return strings.HasPrefix(n, "/") || (len(n) >= 2 && n[1] == ':')
}

// sotaDe diu si p és dins d'arrel i torna la part relativa.
func sotaDe(p, arrel string) (string, bool) {
	if len(p) > len(arrel)+1 && strings.HasPrefix(p, arrel) && p[len(arrel)] == '/' {
		return p[len(arrel)+1:], true
	}
	return "", false
}

// casaPatro casa una ruta relativa amb un patró de secretsACasa.
func casaPatro(pat, rel string) bool {
	if pre, ok := strings.CutSuffix(pat, "/**"); ok {
		return strings.HasPrefix(rel, pre+"/")
	}
	ok, _ := path.Match(pat, rel)
	return ok
}

// classe classifica un camí absolut ja normalitzat.
func (a *arrelsSecret) classe(p string) Secret {
	if a.propi(p) {
		return SecretPropi
	}
	base := path.Base(p)
	for _, f := range a.configs {
		if p == f {
			return SecretPersonal
		}
	}
	for _, h := range a.cases {
		if rel, ok := sotaDe(p, h); ok && personalACasa(rel) {
			return SecretPersonal
		}
	}
	if clausSSH[base] || extsClau[path.Ext(base)] {
		return SecretPersonal
	}
	return SecretCap
}

// propi diu si p és un magatzem de claus del Gregal.
func (a *arrelsSecret) propi(p string) bool {
	if conteText(a.auth, p) {
		return true
	}
	dir, base := path.Dir(p), path.Base(p)
	for _, d := range a.dades {
		if dir == d && magatzemsDades[base] {
			return true
		}
		if _, ok := sotaDe(p, d+"/"+carpetaCaixa); ok {
			return true
		}
	}
	for _, c := range append(append([]string(nil), a.cfg...), a.cfgAlt...) {
		if rel, ok := sotaDe(p, c); ok && connexionsDelGregal(rel) {
			return true
		}
	}
	return false
}

// connexionsDelGregal: les connexions dels vents, al costat del config o per
// usuari (rel és relatiu a la carpeta del config).
func connexionsDelGregal(rel string) bool {
	if rel == "connections.json" {
		return true
	}
	ok, _ := path.Match("users/.identity-v1/*/connections.json", rel)
	return ok
}

// personalACasa diu si rel (relatiu a casa) és una credencial de la persona.
func personalACasa(rel string) bool {
	if primer, _, _ := strings.Cut(rel, "/"); !primersTrossos[primer] {
		return false
	}
	if strings.HasPrefix(rel, ".ssh/") {
		// A ~/.ssh tot és clau tret del que és públic o configuració.
		b := path.Base(rel)
		return !strings.HasSuffix(b, ".pub") && !strings.HasPrefix(b, "known_hosts") &&
			b != "config" && b != "authorized_keys"
	}
	for _, pat := range secretsACasa {
		if casaPatro(pat, rel) {
			return true
		}
	}
	if magatzemsNavegador[path.Base(rel)] {
		for _, perfil := range perfilsNavegador {
			if strings.HasPrefix(rel, perfil+"/") {
				return true
			}
		}
	}
	return false
}

// ClasseSecret diu si llegir o escriure path toca un secret. dir és on
// treballa la sessió, per a les rutes relatives ("" = el directori del procés).
func ClasseSecret(p, dir string) Secret {
	p = strings.Trim(strings.TrimSpace(p), `"'`)
	if p == "" {
		return SecretCap
	}
	a := arrelsSecretes()
	millor := SecretCap
	for _, c := range candidatsSecret(p, dir) {
		if s := a.classe(c); s > millor {
			millor = s
		}
	}
	return millor
}

// ClasseSecretCarpeta és ClasseSecret per a les eines que agafen una carpeta
// SENCERA (publish, app): anomenar la carpeta de claus del Gregal o ~/.ssh és
// com anomenar-ne els fitxers. Amb pares, també compta una carpeta que les
// conté (la casa, l'arrel del disc): és per a publish, que ensenya a fora tot
// el que hi ha a dins.
func ClasseSecretCarpeta(p, dir string, pares bool) Secret {
	p = strings.Trim(strings.TrimSpace(p), `"'`)
	if p == "" {
		return SecretCap
	}
	a := arrelsSecretes()
	millor := SecretCap
	for _, c := range candidatsSecret(p, dir) {
		if s := a.classe(c); s > millor {
			millor = s
		}
		c = strings.TrimSuffix(c, "/")
		for _, k := range a.contenidors {
			if k.classe <= millor {
				continue
			}
			if c == k.cami && (pares || k.mena != "ample") {
				millor = k.classe
			} else if _, dins := sotaDe(k.cami, c); dins && pares {
				millor = k.classe
			}
		}
	}
	return millor
}

// candidatsSecret torna les formes normalitzades d'un camí: tal com s'ha
// escrit i tal com és al disc.
func candidatsSecret(p, dir string) []string {
	n := normSecret(p)
	if n == "" {
		return nil
	}
	base := strings.TrimSpace(dir)
	if base == "" {
		base, _ = os.Getwd()
	}
	if absBase, err := filepath.Abs(base); err == nil {
		base = absBase
	}
	if !normAbs(n) {
		n = path.Join(normSecret(base), n)
	}
	out := []string{n}
	// La forma de disc només té sentit per al que una eina pot obrir: ni «~»
	// ni variables, que les eines de fitxers no expandeixen.
	if strings.HasPrefix(p, "~") || strings.ContainsAny(p, "$%") {
		return out
	}
	cami := p
	if !IsRooted(cami) {
		cami = filepath.Join(base, cami)
	}
	if abs, err := filepath.Abs(cami); err == nil {
		if r := normSecret(resolReal(abs)); r != n {
			out = append(out, r)
		}
	}
	return out
}

// EsFitxerEnv diu si el nom és un fitxer d'entorn amb valors de debò (.env,
// .env.local, .env.production…), no una plantilla.
func EsFitxerEnv(p string) bool {
	b := strings.ToLower(filepath.Base(filepath.FromSlash(strings.ReplaceAll(p, `\`, "/"))))
	if b == ".env" {
		return true
	}
	if !strings.HasPrefix(b, ".env.") {
		return false
	}
	for _, s := range []string{".example", ".sample", ".template", ".dist", ".defaults"} {
		if strings.HasSuffix(b, s) {
			return false
		}
	}
	return true
}

// MotiuSecret és el que es diu al model (i a la targeta d'aprovació) quan una
// crida toca un secret.
func MotiuSecret(s Secret, on string) string {
	on = strings.TrimSpace(on)
	if len(on) > 120 {
		on = on[:120] + "…"
	}
	switch s {
	case SecretPropi:
		return "protected: this touches Gregal's own key store (" + on + "). The agent never reads or writes it; keys and accounts are managed in Settings. If you need another file of that folder, name that file exactly; if the path is only text you are searching or writing, use the grep or write tools instead of the shell"
	case SecretPersonal:
		return "credential file (" + on + "): needs the user's explicit approval"
	}
	return ""
}

// ---- Grep -----------------------------------------------------------------

// guardaGrep decideix, fitxer a fitxer, què se salta una cerca recursiva. La
// carpeta de la cerca es resol un sol cop: per fitxer només es comparen
// textos (resoldre enllaços a cada fitxer faria lenta una cerca gran).
type guardaGrep struct {
	a        *arrelsSecret
	dir      string
	bases    []string // la carpeta de la cerca: com s'ha escrit i com és al disc
	projecte []string // el projecte, igual; nil = no es miren els .env
}

func novaGuardaGrep(dir, projecte string, miraEnv bool) *guardaGrep {
	g := &guardaGrep{a: arrelsSecretes(), dir: dir}
	g.bases = candidatsSecret(dir, "")
	if miraEnv {
		if strings.TrimSpace(projecte) == "" {
			projecte = "."
		}
		g.projecte = candidatsSecret(projecte, "")
	}
	return g
}

// secret diu si la cerca s'ha de saltar aquest fitxer.
func (g *guardaGrep) secret(p string, d fs.DirEntry) bool {
	// Un enllaç pot apuntar a qualsevol lloc: aquest sí que es resol.
	if d.Type()&fs.ModeSymlink != 0 {
		if ClasseSecret(p, "") != SecretCap {
			return true
		}
	}
	rel, err := filepath.Rel(g.dir, p)
	if err != nil {
		return ClasseSecret(p, "") != SecretCap
	}
	rel = strings.ToLower(filepath.ToSlash(rel))
	env := g.projecte != nil && EsFitxerEnv(d.Name())
	for _, b := range g.bases {
		n := b
		if rel != "." {
			n = path.Join(b, rel)
		}
		if g.a.classe(n) != SecretCap {
			return true
		}
		if env && !g.dinsProjecte(n) {
			return true
		}
	}
	return false
}

func (g *guardaGrep) dinsProjecte(n string) bool {
	for _, pr := range g.projecte {
		if _, ok := sotaDe(n, pr); ok {
			return true
		}
	}
	return false
}

// ---- Shell ----------------------------------------------------------------

// programesSenseLectura no llegeixen el contingut del que anomenen: llisten,
// es mouen o només diuen el nom. Amb ells, anomenar ~/.ssh no és cap fuga.
var programesSenseLectura = map[string]bool{
	"ls": true, "dir": true, "cd": true, "pushd": true, "popd": true, "stat": true,
	"test": true, "[": true, "[[": true, "mkdir": true, "tree": true, "du": true, "df": true,
	"find": true, "echo": true, "printf": true, "pwd": true, "which": true, "export": true,
	"basename": true, "dirname": true, "realpath": true, "readlink": true, "cygpath": true,
	"chmod": true, "chown": true, "get-childitem": true, "gci": true, "test-path": true,
	"set-location": true, "sl": true,
}

// programesAmbClau fan SERVIR una credencial sense ensenyar-la: `ssh -i clau`,
// `apksigner --ks magatzem`. Passen sense el sí explícit.
var programesAmbClau = map[string]map[string]bool{
	"ssh": {"-i": true}, "scp": {"-i": true}, "sftp": {"-i": true}, "autossh": {"-i": true},
	"mosh": {"-i": true}, "ssh-copy-id": {"-i": true}, "rsync": {"-i": true},
	"ssh-keygen": {"-f": true},
	"apksigner":  {"--ks": true}, "keytool": {"-keystore": true, "--keystore": true},
	"jarsigner": {"-keystore": true, "--keystore": true}, "bundletool": {"--ks": true},
	"kubectl": {"--kubeconfig": true}, "helm": {"--kubeconfig": true},
	"curl": {"--key": true, "--cert": true, "-e": true, "--netrc-file": true},
}

// programesTotClau: tot el que anomenen ho fan servir, no ho ensenyen.
var programesTotClau = map[string]bool{"ssh-add": true}

// SecretsDeLOrdre mira si una ordre de shell anomena un secret: torna la
// classe més greu, el tros que l'ha delatat i els fitxers .env que hi surten
// (qui crida decideix si són del projecte). dir és on corre l'ordre.
func SecretsDeLOrdre(cmd, dir string) (Secret, string, []string) {
	base := strings.TrimSpace(dir)
	if base == "" {
		base, _ = os.Getwd()
	}
	if abs, err := filepath.Abs(base); err == nil {
		base = abs
	}
	e := &escanerSecrets{a: arrelsSecretes(), cwd: normSecret(base), cwdOS: base}
	net := stripHeredocs(cmd)
	e.ordre(net, 0)
	// El cos d'un heretext és text que s'escriu o codi per a un intèrpret
	// (`python - <<EOF`): no s'hi busquen camins, però un magatzem propi
	// escrit amb totes les lletres hi compta igual.
	if e.pitjor < SecretPropi && len(net) != len(cmd) {
		if ag := e.a.agulla(cmd); ag != "" {
			e.apunta(SecretPropi, ag)
		}
	}
	return e.pitjor, e.on, e.envs
}

// agulla torna el magatzem propi que surt escrit dins d'un text ("" si cap).
func (a *arrelsSecret) agulla(text string) string {
	pla := strings.ToLower(strings.ReplaceAll(text, `\`, "/"))
	for strings.Contains(pla, "//") {
		pla = strings.ReplaceAll(pla, "//", "/")
	}
	for _, ag := range a.agulles {
		if strings.Contains(pla, ag) {
			return ag
		}
	}
	return ""
}

type escanerSecrets struct {
	a      *arrelsSecret
	cwd    string // on és l'ordre, normalitzat (segueix els `cd`)
	cwdOS  string // el mateix, tal com és al disc
	pitjor Secret
	on     string
	envs   []string
}

func (e *escanerSecrets) apunta(s Secret, on string) {
	if s > e.pitjor {
		e.pitjor, e.on = s, on
	}
}

func (e *escanerSecrets) ordre(cmd string, fondo int) {
	for _, et := range etapesDeLOrdre(cmd) {
		e.etapa(et, fondo)
	}
}

// programesCd canvien la carpeta on corre la resta de l'ordre.
var programesCd = map[string]bool{"cd": true, "pushd": true, "set-location": true, "sl": true}

func (e *escanerSecrets) etapa(ws []paraulaSecret, fondo int) {
	prog, pi := programaDeLEtapa(ws)
	senseLectura := etapaSenseLectura(prog, ws)
	for i, w := range ws {
		prev := ""
		if i > 0 {
			prev = strings.ToLower(ws[i-1].text)
		}
		// El text d'un commit o d'una cerca no és cap camí.
		if !w.redir && (prev == "-m" || prev == "--message" || prev == "--grep") {
			continue
		}
		e.paraula(w, prog, prev, senseLectura)
		e.ordreDins(w.text, prog, fondo)
		if programesCd[prog] && i == pi+1 {
			e.canviaDir(w.text)
		}
	}
}

// programaDeLEtapa torna el programa d'una etapa i on és (-1 si no n'hi ha):
// la primera paraula que no és una redirecció ni una assignació.
func programaDeLEtapa(ws []paraulaSecret) (string, int) {
	for i, w := range ws {
		if !w.redir && !esAssignacio(strings.ToLower(w.text)) {
			return nomPrograma(w.text), i
		}
	}
	return "", -1
}

// etapaSenseLectura diu si el programa no llegeix el que anomena (ls, cd…).
// Un find que executa o esborra sí que hi toca.
func etapaSenseLectura(prog string, ws []paraulaSecret) bool {
	if !programesSenseLectura[prog] {
		return false
	}
	if prog == "find" {
		for _, w := range ws {
			switch w.text {
			case "-exec", "-execdir", "-ok", "-okdir", "-delete":
				return false
			}
		}
	}
	return true
}

// paraula classifica els llocs d'una paraula on hi pot haver un camí.
func (e *escanerSecrets) paraula(w paraulaSecret, prog, prev string, senseLectura bool) {
	us := programesTotClau[prog] || programesAmbClau[prog][prev]
	for _, t := range trossosDeParaula(w.text) {
		// On escriu o d'on llegeix una redirecció compta sempre, també
		// darrere d'un `echo`.
		s := e.classifica(t.text, senseLectura && !w.redir)
		if s == SecretPersonal && (us || clauDUs(t.clau)) {
			s = SecretCap
		}
		e.apunta(s, t.text)
	}
}

// ordreDins mira una ordre dins d'una cadena (`bash -c "…"`, `ssh host '…'`,
// GIT_SSH_COMMAND="ssh -i …", "$(cat …)") com una ordre més. El text d'un
// echo només si porta una substitució.
func (e *escanerSecrets) ordreDins(text, prog string, fondo int) {
	dins := strings.Contains(text, "$(") || strings.Contains(text, "`")
	if prog != "echo" && prog != "printf" {
		dins = dins || strings.ContainsAny(text, " \t\n;|&<>")
	}
	if fondo >= 3 || !dins {
		return
	}
	if _, valor, ok := clauValor(text); ok {
		text = valor
	}
	e.ordre(text, fondo+1)
}

// clauValor parteix un «clau=valor» (A=1, core.sshCommand=…, --opt=…).
func clauValor(w string) (string, string, bool) {
	i := strings.IndexByte(w, '=')
	if i <= 0 {
		return "", "", false
	}
	for _, c := range w[:i] {
		if !lletraDeClau(c) {
			return "", "", false
		}
	}
	return strings.ToLower(strings.TrimLeft(w[:i], "-")), w[i+1:], true
}

// lletraDeClau: el que pot dur el nom d'un «clau=valor».
func lletraDeClau(c rune) bool {
	return c == '_' || c == '.' || c == '-' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

func (e *escanerSecrets) canviaDir(w string) {
	n := normSecret(w)
	if n == "" || strings.HasPrefix(n, "-") {
		return
	}
	if normAbs(n) {
		e.cwd, e.cwdOS = n, filepath.FromSlash(n)
		return
	}
	e.cwd = path.Join(e.cwd, n)
	e.cwdOS = filepath.Join(e.cwdOS, filepath.FromSlash(strings.Trim(w, `"'`)))
}

// classifica mira un tros de paraula com a camí.
func (e *escanerSecrets) classifica(text string, senseLectura bool) Secret {
	t, ok := paraulaCami(text)
	if !ok || senseLectura {
		return SecretCap
	}
	n := normSecret(t)
	if n == "" {
		return SecretCap
	}
	relativa := !normAbs(n)
	if relativa {
		n = path.Join(e.cwd, n)
	}
	// Una carpeta ampla (casa, ~/.config) només compta escrita sencera: «.»
	// quan la sessió ja és a casa és la feina de cada dia.
	s := e.a.classeOrdre(n, !relativa)
	if s < SecretPropi {
		// El camí d'un magatzem propi dins d'una cadena més llarga (codi de
		// Python, un argument compost): n'hi ha prou que hi surti.
		if e.a.agulla(t) != "" {
			return SecretPropi
		}
	}
	if s == SecretCap && EsFitxerEnv(n) && !strings.ContainsAny(n, "*?[") {
		e.apuntaEnv(n, t, relativa)
	}
	return s
}

// paraulaCami deixa un tros de paraula a punt per mirar-lo com a camí, o diu
// que no n'és cap (una opció, una URL, una ordre dins d'una cadena).
func paraulaCami(text string) (string, bool) {
	t := strings.Trim(strings.TrimSpace(text), `"'`)
	if low := strings.ToLower(t); strings.HasPrefix(low, "file://") {
		// curl file:///home/…: és un fitxer d'aquí.
		t = treuFileURL(t)
	}
	if t == "" || strings.HasPrefix(t, "-") || strings.Contains(t, "://") {
		return "", false
	}
	// Una paraula amb espais només és un camí si comença com un camí
	// («C:\Users\x\User Data»); si no, és una ordre dins d'una cadena, que
	// es mira a part.
	if strings.ContainsAny(t, " \t\n") && !comencaComCami(t) {
		return "", false
	}
	return t, true
}

// treuFileURL deixa «file:///C:/x» i «file:///home/x» com a camins.
func treuFileURL(t string) string {
	t = t[len("file://"):]
	if len(t) >= 3 && t[0] == '/' && t[2] == ':' {
		t = t[1:]
	}
	return t
}

// apuntaEnv apunta un .env que surt a l'ordre (qui crida decideix si és del
// projecte). A Windows el disc no distingeix majúscules i n ja val; a la
// resta cal el camí tal com s'ha escrit.
func (e *escanerSecrets) apuntaEnv(n, t string, relativa bool) {
	env := n
	if !esWindows {
		env = t
		if relativa {
			env = filepath.Join(e.cwdOS, t)
		}
	}
	if !conteText(e.envs, env) {
		e.envs = append(e.envs, env)
	}
}

func comencaComCami(t string) bool {
	if strings.ContainsAny(t[:1], `/\~$%.`) {
		return true
	}
	return len(t) >= 2 && t[1] == ':'
}

// classeOrdre classifica un camí normalitzat que surt en una ordre de shell:
// a més del fitxer exacte, entén els comodins i les carpetes senceres.
func (a *arrelsSecret) classeOrdre(n string, amples bool) Secret {
	if strings.ContainsAny(n, "*?[") {
		return a.classeComodi(n, amples)
	}
	if s := a.classe(n); s != SecretCap {
		return s
	}
	for _, c := range a.contenidors {
		if n == c.cami && (amples || c.mena != "ample") {
			return c.classe
		}
	}
	return SecretCap
}

// classeComodi és classeOrdre per a un camí amb comodins: la classe més
// greu de tot el que el comodí pot agafar.
func (a *arrelsSecret) classeComodi(n string, amples bool) Secret {
	millor := SecretCap
	for _, k := range a.coneguts {
		if ok, _ := path.Match(n, k.cami); ok && k.classe > millor {
			millor = k.classe
		}
	}
	for _, c := range a.contenidors {
		if s := c.classeComodi(n, amples); s > millor {
			millor = s
		}
	}
	return millor
}

// classeComodi diu què agafa d'aquest contenidor un camí amb comodins: el
// contenidor sencer o, a dins, el que hi compta segons la mena.
func (c contenidor) classeComodi(n string, amples bool) Secret {
	if ok, _ := path.Match(n, c.cami); ok && (amples || c.mena != "ample") {
		return c.classe
	}
	rest, ok := sotaDe(n, c.cami)
	if !ok {
		return SecretCap
	}
	switch c.mena {
	case "personal":
		if !strings.HasSuffix(rest, ".pub") {
			return c.classe
		}
	case "gregal":
		if magatzemGregalComodi(rest) {
			return c.classe
		}
	}
	return SecretCap
}

// magatzemGregalComodi diu si un patró relatiu a una carpeta del Gregal pot
// agafar-ne un magatzem de claus.
func magatzemGregalComodi(rest string) bool {
	noms := []string{"auth.yaml", "connections.json", "users", carpetaCaixa}
	for nom := range magatzemsDades {
		noms = append(noms, nom)
	}
	for _, nom := range noms {
		if ok, _ := path.Match(rest, nom); ok {
			return true
		}
	}
	if strings.HasPrefix(rest, "users/") {
		ok, _ := path.Match(path.Base(rest), "connections.json")
		return ok
	}
	return false
}

type trosParaula struct{ text, clau string }

// trossosDeParaula torna els llocs d'una paraula on hi pot haver un camí: la
// paraula sencera, el valor d'un «clau=valor», el fitxer d'un «@fitxer» de
// curl i cada part d'un «a:b» o «a,b» (scp, volums de Docker).
func trossosDeParaula(w string) []trosParaula {
	out := []trosParaula{{text: w}}
	resta, clau := w, ""
	if c, valor, ok := clauValor(w); ok {
		resta, clau = valor, c
		out = append(out, trosParaula{text: valor, clau: c})
	}
	if strings.HasPrefix(resta, "@") {
		resta = resta[1:]
		out = append(out, trosParaula{text: resta, clau: clau})
	}
	if strings.ContainsAny(resta, ":,") && !strings.Contains(resta, "://") {
		for _, part := range strings.Split(resta, ",") {
			ps := strings.Split(part, ":")
			for i := 0; i < len(ps); i++ {
				p := ps[i]
				// «c:\…» és una unitat, no dues parts.
				if len(p) == 1 && i+1 < len(ps) && (strings.HasPrefix(ps[i+1], "/") || strings.HasPrefix(ps[i+1], `\`)) {
					p += ":" + ps[i+1]
					i++
				}
				if p != resta && p != "" {
					out = append(out, trosParaula{text: p, clau: clau})
				}
			}
		}
	}
	return out
}

// clauDUs diu si la clau d'un «clau=valor» fa servir el fitxer en comptes de
// llegir-lo (IdentityFile d'ssh, el magatzem de signatura de Gradle, les
// variables que diuen a una eina on té les credencials).
func clauDUs(clau string) bool {
	switch clau {
	case "":
		return false
	case "identityfile", "ks", "kubeconfig", "google_application_credentials",
		"aws_shared_credentials_file", "npm_config_userconfig", "netrc":
		return true
	}
	return strings.HasSuffix(clau, "keystore") || strings.HasSuffix(clau, "store.file") ||
		strings.HasSuffix(clau, "storefile")
}

// paraulaSecret és una paraula d'una ordre; redir diu si és el fitxer d'una
// redirecció (`> fitxer`, `< fitxer`).
type paraulaSecret struct {
	text  string
	redir bool
}

// etapesDeLOrdre parteix una ordre en etapes (programa i arguments) pels
// separadors de la shell, i treu les cometes. No és un parser de shell: n'hi
// ha prou per trobar-hi camins.
func etapesDeLOrdre(cmd string) [][]paraulaSecret {
	l := &lexOrdre{rs: []rune(cmd)}
	for i := 0; i < len(l.rs); i++ {
		if l.cometa != 0 {
			i = l.dinsCometa(i)
		} else {
			i = l.fora(i)
		}
	}
	l.tancaEtapa()
	return l.etapes
}

// lexOrdre és l'estat de etapesDeLOrdre mentre llegeix l'ordre lletra a
// lletra. Cada mètode rep on és i torna l'última lletra que ha fet servir.
type lexOrdre struct {
	rs     []rune
	etapes [][]paraulaSecret
	actual []paraulaSecret
	w      strings.Builder
	teW    bool // hi ha una paraula a mig fer (també "" entre cometes)
	redir  bool // la paraula a mig fer és el fitxer d'una redirecció
	cometa rune // la cometa oberta, o 0
}

func (l *lexOrdre) tancaParaula() {
	if l.teW {
		l.actual = append(l.actual, paraulaSecret{text: l.w.String(), redir: l.redir})
		l.w.Reset()
		l.teW, l.redir = false, false
	}
}

func (l *lexOrdre) tancaEtapa() {
	l.tancaParaula()
	l.redir = false
	if len(l.actual) > 0 {
		l.etapes = append(l.etapes, l.actual)
		l.actual = nil
	}
}

func (l *lexOrdre) escriu(r rune) {
	l.w.WriteRune(r)
	l.teW = true
}

// seguent diu si la lletra de després de i és r.
func (l *lexOrdre) seguent(i int, r rune) bool {
	return i+1 < len(l.rs) && l.rs[i+1] == r
}

// dinsCometa: entre cometes tot és paraula; entre les dobles, la barra
// escapa « " \ $ ` ».
func (l *lexOrdre) dinsCometa(i int) int {
	r := l.rs[i]
	if r == l.cometa {
		l.cometa = 0
		return i
	}
	if l.cometa == '"' && r == '\\' && i+1 < len(l.rs) && strings.ContainsRune("\"\\$`", l.rs[i+1]) {
		i++
		r = l.rs[i]
	}
	l.w.WriteRune(r)
	return i
}

// fora tracta una lletra de fora de cometes.
func (l *lexOrdre) fora(i int) int {
	switch r := l.rs[i]; r {
	case '\'', '"':
		l.cometa, l.teW = r, true
	case ' ', '\t':
		l.tancaParaula()
	case '<', '>':
		l.tancaParaula()
		l.redir = true
	case '\n', '\r', ';', '|', '&', '(', ')', '`', '{', '}':
		l.tancaEtapa()
	case '\\':
		if l.seguent(i, '\n') { // continuació de línia
			return i + 1
		}
		l.escriu(r)
	case '$':
		return l.dolar(i)
	default:
		l.escriu(r)
	}
	return i
}

// dolar: «$(» obre una altra ordre; «${VAR}» forma part de la paraula.
func (l *lexOrdre) dolar(i int) int {
	switch {
	case l.seguent(i, '('):
		l.tancaEtapa()
		return i + 1
	case l.seguent(i, '{'):
		for ; i < len(l.rs); i++ {
			l.w.WriteRune(l.rs[i])
			if l.rs[i] == '}' {
				break
			}
		}
		l.teW = true
		return i
	}
	l.escriu('$')
	return i
}
