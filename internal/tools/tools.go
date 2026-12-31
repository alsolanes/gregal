package tools

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"gregal/internal/procs"
	"gregal/internal/sandbox"
	"gregal/internal/serviceguard"
	"gregal/internal/shell"
)

// Límits de seguretat per defecte.
const (
	MaxOutputChars = 8000
	// MaxReadChars és el sostre d'una lectura amb read. Més ample que la
	// resta de sortides: un fitxer de codi mitjà (500-800 línies) hi cap
	// sencer i el model no l'ha de llegir a trossos de 8.000 caràcters.
	MaxReadChars = 30000
	// MaxCaptureBytes és el sostre de memòria que qualsevol eina pot
	// dedicar a capturar sortida o llegir un fitxer abans de tallar.
	// El truncat a MaxOutputChars era sempre al FINAL: una comanda que
	// escupi gigabytes (find sobre un home amb 39 GB de models, cat d'un
	// vídeo) omplia la RAM del procés sencer abans d'arribar al tall —
	// el kernel ha arribat a matar el bot per OOM amb 37,9 GB. Tallar a
	// la font vol dir que el procés segueix corrent fins al final, però
	// nosaltres deixem d'emmagatzemar passat aquest sostre.
	MaxCaptureBytes = 4 << 20 // 4 MiB per captura/lectura
	// DefaultTimeout eren 30s, i es quedaven curts per a la primera cosa
	// que fa qualsevol agent en un projecte: compilar. Mesurat en aquest
	// mateix repositori amb la cau buida, `go build ./...` triga 36s —amb
	// la cau calenta, 9s—, o sigui que la primera compilació d'una sessió
	// es tallava sempre, i el que arribava al model era un timeout sec del
	// qual no es pot saber si el codi està trencat o si només ha faltat
	// temps. `npm install` i un `cargo build` en fred són del mateix ordre.
	//
	// Dos minuts cobreixen compilar i els tests d'un paquet. El que és
	// llarg de mena —la suite sencera, un servidor— continua sent feina de
	// bash_background, que no bloqueja el torn.
	DefaultTimeout = 120 * time.Second
)

// Read retorna línies numerades d'un fitxer (offset 1-based, limit 0 = tot).
func Read(path string, offset, limit int) (string, error) {
	raw, fi, err := readSource(path, true)
	if err != nil {
		return "", err
	}
	result, err := llegeix(path, raw, offset, limit)
	if err != nil {
		return "", err
	}
	return prefixNotice(fi) + result.text, nil
}

// lectura és el que surt de llegeix: el text i el rang de línies que hi ha
// de debò (fi < el demanat si no hi cabia).
type lectura struct {
	text    string
	ini, fi int
}

// llegeix numera les línies demanades fins a MaxReadChars. Si no hi
// caben, talla per una línia sencera i diu amb quin offset continuar: abans
// tallava a mitja línia amb un «(truncat)» que no deia per on seguir, i el
// model tornava a llegir el fitxer sencer per trobar-ne el final.
func llegeix(path string, raw []byte, offset, limit int) (lectura, error) {
	// Avoid allocating a slice per line of a long log. Only materialize
	// lines that are actually sent, including a final empty line after LF.
	count := bytes.Count(raw, []byte{'\n'}) + 1
	offset = max(1, offset)
	if offset > count {
		return lectura{}, fmt.Errorf("%s: has only %d lines", path, count)
	}
	end := count
	if limit > 0 && limit < count-offset+1 {
		end = offset - 1 + limit
	}
	for i := 1; i < offset; i++ {
		raw = raw[bytes.IndexByte(raw, '\n')+1:]
	}
	var b strings.Builder
	fi := offset - 1
	for i := offset; i <= end; i++ {
		line, rest, _ := bytes.Cut(raw, []byte{'\n'})
		raw = rest
		number := strconv.Itoa(i) + "|"
		if len(number)+len(line)+1 > MaxOutputChars {
			line = line[:MaxOutputChars-len(number)]
			line = []byte(tallaLinia(string(line), false) + "…(line truncated)")
		}
		if b.Len()+len(number)+len(line)+1 > MaxReadChars && i > offset {
			fmt.Fprintf(&b, "…(truncated: showing lines %d–%d of %d; continue with offset=%d)", offset, fi, count, fi+1)
			break
		}
		b.WriteString(number)
		b.Write(line)
		b.WriteByte('\n')
		fi = i
	}
	return lectura{text: b.String(), ini: offset, fi: fi}, nil
}

// Write escriu contingut sencer (crea el directori pare). Retorna bytes.
func Write(path string, content []byte) (int, error) {
	Active.SnapOp(path, "write")
	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return 0, err
		}
	}
	if err := os.WriteFile(path, content, 0o644); err != nil {
		return 0, err
	}
	return len(content), nil
}

// Append afegeix contingut al final del fitxer (el crea, i el directori
// pare, si no hi és). Retorna bytes.
func Append(path string, content []byte) (int, error) {
	Active.SnapOp(path, "write")
	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return 0, err
		}
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return 0, err
	}
	n, err := f.Write(content)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return n, err
}

// Edit substitueix un bloc; exigeix que casi en UN sol lloc.
//
// Els finals de línia no compten. Un fitxer sortit d'un git amb
// core.autocrlf a Windows —aquest repositori mateix— té \r\n, i el model
// escriu el bloc amb \n, que és el que fa tothom. La comparació exacta
// fallava sempre i el que rebia era «bloc no trobat»: ni una pista, així
// que el que feia era tornar-hi igual o reescriure el fitxer sencer.
// El fitxer es desa amb els finals de línia que tenia: passar-lo a \n
// faria un diff de totes les línies.
//
// Si el bloc no hi és tal qual, prova la cascada de fuzzy.go (espais,
// sagnat, Unicode, àncores). Aquesta versió no té memòria de sessió ni fa
// la guarda de lectura: és la de les proves i dels camins sense model. El
// loop fa servir Seguiment.Edit.
func Edit(path, old, new string) error {
	_, err := edita(path, old, new, false, nil)
	return err
}

// substitueixTotes és replace_all: totes les aparicions exactes d'old (els
// finals de línia no compten). Sense cap aparició exacta torna "" i edita
// prova la via d'un sol bloc, amb la cascada aproximada.
func substitueixTotes(text, old, new string) (string, string) {
	if strings.Contains(text, old) {
		return strings.ReplaceAll(text, old, new), nivExacte
	}
	pla, oldPla := senseCR(text), senseCR(old)
	if !strings.Contains(pla, oldPla) {
		return "", ""
	}
	nou := strings.ReplaceAll(pla, oldPla, senseCR(new))
	if strings.Contains(text, "\r\n") {
		nou = strings.ReplaceAll(nou, "\n", "\r\n")
	}
	return nou, nivExacte
}

// editaText aplica old→new sobre el contingut d'un fitxer i torna el
// contingut nou (amb els finals de línia originals) i el nivell que ha
// casat.
func editaText(text, old, new string) (string, string, error) {
	if n := strings.Count(text, old); old != "" && n > 1 {
		return "", "", errAmbigu{n: n, nivell: nivExacte}
	} else if old != "" && n == 1 {
		return strings.Replace(text, old, new, 1), nivExacte, nil
	}
	nou, nivell, err := substitueix(senseCR(text), senseCR(old), senseCR(new))
	if err != nil {
		return "", "", err
	}
	if strings.Contains(text, "\r\n") {
		nou = strings.ReplaceAll(nou, "\n", "\r\n")
	}
	return nou, nivell, nil
}

// edita és el cos d'Edit. Amb seg != nil (i el seu mutex agafat) aplica la
// guarda de lectura, actualitza què coneix el model i torna el resum.
func edita(path, old, new string, totes bool, seg *Seguiment) (string, error) {
	// Un fitxer per damunt del sostre no és editable amb blocs: fallar
	// net (el model ja sap que ha de fer servir bash) val més que OOM.
	if fi, err := os.Stat(path); err == nil && fi.Size() > MaxCaptureBytes {
		return "", fmt.Errorf("%s is too large to edit (%d bytes; limit %d): use bash for files like this", path, fi.Size(), MaxCaptureBytes)
	}
	raw, err := readForEdit(path)
	if err != nil {
		return "", err
	}
	text := string(raw)
	// old buit no és «old igual a new»: és un argument que no ha arribat
	// (el model l'ha anomenat d'una altra manera) o una creació mal
	// adreçada. «Són iguals» feia que el model repetís la mateixa crida.
	if old == "" {
		return "", fmt.Errorf("old_string is empty: put the exact block you want to replace (to create a file or rewrite it whole, use write)")
	}
	if old == new {
		return "", fmt.Errorf("old_string and new_string are identical: there is nothing to change")
	}
	var nou, nivell string
	if totes {
		nou, nivell = substitueixTotes(text, old, new)
	}
	if nou == "" {
		nou, nivell, err = editaText(text, old, new)
		if err != nil {
			return "", errEdicio(path, text, old, err, text)
		}
	}
	if seg != nil && nivell != nivExacte {
		if ok, perque := seg.alDia(path, raw); !ok {
			return "", errNoAlDia(path, perque, nivell)
		}
	}
	Active.SnapOp(path, "edit")
	if err := os.WriteFile(path, []byte(nou), 0o644); err != nil {
		return "", err
	}
	if seg != nil {
		seg.conegut(path, []byte(nou))
	}
	return notaNivell(nivell) + resumCanvi(text, nou), nil
}

// notaNivell avisa quan no ha casat exacte: el model ha de saber que el
// bloc que tenia al cap no era ben bé el del fitxer.
func notaNivell(nivell string) string {
	if nivell == nivExacte {
		return ""
	}
	return "\n(applied with an approximate match: level \"" + nivell + "\"; check the diff)"
}

// errEdicio explica per què no s'ha pogut aplicar old.
func errEdicio(path, text, old string, err error, saved string) error {
	var amb errAmbigu
	if errors.As(err, &amb) {
		return fmt.Errorf("%s in %s%s", amb.Error(), path, matchingLines(saved, old))
	}
	if errors.Is(err, errNoTrobat) {
		pla, oldPla := senseCR(text), senseCR(old)
		if hint := escapedBlockHint(pla, oldPla); hint != "" {
			return fmt.Errorf("block not found in %s: %s", path, hint)
		}
		return fmt.Errorf("block not found in %s: %s%s", path, perQueNoHiEs(pla, oldPla), fragmentSemblant(pla, oldPla))
	}
	return fmt.Errorf("%s: %w", path, err)
}

// senseCR normalitza els finals de línia per comparar.
func senseCR(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }

// perQueNoHiEs mira per què ha fallat la cerca i ho diu. «bloc no trobat» a
// seques no deixa saber si el text no hi és, si hi és amb un altre sagnat o
// si te l'has inventat, i cadascun es resol d'una manera diferent.
func perQueNoHiEs(text, old string) string {
	retalla := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	if strings.Contains(retalla(text), retalla(old)) {
		return "the text is there but with different spacing or indentation — read the file again with read and copy it exactly as shown"
	}
	// Si alguna línia prou llarga del bloc sí que hi és, el que balla és el
	// context del voltant; si no n'hi ha cap, el bloc no és d'aquest fitxer.
	// Es miren totes, i no només la més llarga: la més llarga pot ser
	// justament la que t'has inventat.
	for _, l := range strings.Split(old, "\n") {
		if l = strings.TrimSpace(l); len(l) >= 8 && strings.Contains(text, l) {
			return "the line " + strconv.Quote(escurça(l, 60)) + " is there, but the surrounding context block is not — read the file again with read"
		}
	}
	return "nothing similar in this file — check it is the right file and read it with read before editing"
}

func escurça(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}

// Grep cerca pattern línia a línia sota dir (vegeu coincidencia: text
// literal i, si en té la forma, també regex). include filtra per glob de
// nom de fitxer (p. ex. "*.go"; buit = tot). Omet .git, binaris i dirs
// pesants. Topall de 50 coincidències.
func Grep(pattern, dir, include string, maxMatches int) (string, error) {
	return grepGuardat(pattern, dir, include, maxMatches, "", false)
}

// GrepProjecte és Grep sabent quin és el projecte de la sessió: a més dels
// magatzems de claus, se salta els .env de fora del projecte (els de dins
// són feina del dia). projecte buit = el directori del procés.
func GrepProjecte(pattern, dir, include string, maxMatches int, projecte string) (string, error) {
	return grepGuardat(pattern, dir, include, maxMatches, projecte, true)
}

func grepGuardat(pattern, dir, include string, maxMatches int, projecte string, miraEnv bool) (string, error) {
	if strings.TrimSpace(pattern) == "" {
		return "", fmt.Errorf("grep: empty pattern")
	}
	dir, maxMatches = limitsGrep(dir, maxMatches)
	casa := coincidencia(pattern)
	var out []string
	budget := newWalkBudget()
	// Una cerca recursiva no ha de ser la manera de llegir una clau: els
	// magatzems i les credencials se salten (secrets.go).
	guarda := novaGuardaGrep(dir, projecte, miraEnv)
	saltats := 0
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // continua amb la resta
		}
		if d.IsDir() {
			return grepCarpeta(dir, path, d)
		}
		if ok, _ := filepath.Match(include, d.Name()); include != "" && !ok {
			return nil
		}
		if !budget.spend() {
			return errStop
		}
		// Fotos, vídeos, binaris i fitxers només al núvol: no s'obren.
		if skipRead(d) {
			return nil
		}
		if guarda.secret(path, d) {
			saltats++
			return nil
		}
		out = append(out, grepFitxer(path, casa, maxMatches-len(out))...)
		if len(out) >= maxMatches {
			return errStop
		}
		return nil
	})
	if err != nil && !errors.Is(err, errStop) {
		return "", err
	}
	more := notesGrep(budget.hit, saltats)
	if len(out) == 0 {
		return "no matches" + more, nil
	}
	return strings.Join(out, "\n") + more, nil
}

// limitsGrep: la carpeta per defecte és la de treball, i el topall va de 1
// a 200 coincidències (50 si no se n'ha dit cap de vàlid).
func limitsGrep(dir string, maxMatches int) (string, int) {
	if dir == "" {
		dir = "."
	}
	if maxMatches <= 0 || maxMatches > 200 {
		maxMatches = 50
	}
	return dir, maxMatches
}

// notesGrep és el que s'afegeix al resultat: si la cerca s'ha aturat abans
// d'acabar i quants fitxers de claus s'ha saltat.
func notesGrep(aturada bool, saltats int) string {
	more := ""
	if aturada {
		more = fmt.Sprintf("\n(search stopped after %d files or %s: narrow the folder or the include pattern)", walkMaxFiles, walkMaxTime)
	}
	if saltats > 0 {
		more += fmt.Sprintf("\n(%d credential file(s) skipped: grep never searches key stores or credential files)", saltats)
	}
	return more
}

// grepCarpeta decideix si la cerca entra en una carpeta.
func grepCarpeta(dir, path string, d fs.DirEntry) error {
	base := d.Name()
	if base == ".git" || base == "dist" || base == "target" || (path != dir && CarpetaDependencies(base)) {
		return filepath.SkipDir
	}
	// Una carpeta de núvol només es recorre si la cerca és a dins:
	// obrir-ne els fitxers els baixa (walkguard.go).
	if path != dir && (isCloudDir(base) || isWorktreesDir(path) || nestedCheckout(path)) {
		return filepath.SkipDir
	}
	return nil
}

// grepFitxer torna fins a max coincidències d'un fitxer. La lectura es
// limita a la font: abans os.ReadFile carregava el fitxer sencer (un model
// de 39 GB a l'arbre i prou per OOM) només per descartar-lo com a binari o
// sense coincidències.
func grepFitxer(path string, casa func(string) int, max int) []string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	raw, readErr := io.ReadAll(io.LimitReader(f, MaxCaptureBytes))
	_ = f.Close()
	if readErr != nil || bytes.IndexByte(raw, 0) >= 0 {
		return nil // il·legible o binari
	}
	var out []string
	for i, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if on := casa(line); on >= 0 {
			out = append(out, fmt.Sprintf("%s:%d:%s", path, i+1, tallLinia(line, on)))
			if len(out) >= max {
				break
			}
		}
	}
	return out
}

var errStop = errors.New("topall")

// regexMeta són els caràcters que delaten una expressió regular. El punt
// no hi és: «tools.Grep» és text literal molt més sovint que regex.
const regexMeta = `\^$|()[]*+?{}`

// coincidencia diu on casa una línia amb el pattern de grep (-1 si no hi
// casa). L'eina cerca
// text literal, però els models hi escriuen expressions regulars sovint
// (`a|b`, `Decide\(`, `^func `, `func.*Run`): a les preguntes sobre aquest
// mateix repositori, 17 de 68 greps tornaven «sense coincidències» per
// això, i cadascun costava un pas més amb tot l'historial
// (docs/research/explore.md). Ara una línia casa si:
//   - conté el text literal;
//   - el pattern té forma de regex i compila (RE2), o compila prenent els
//     parèntesis com a text (`\.Decide(`);
//   - conté el text sense les barres d'escapar (`func \(c \*Client\)`);
//   - el text té espais i hi és amb qualsevol tira d'espais (gofmt alinea
//     `ModeCode    = "code"`).
//
// Si el pattern sencer no compila i té `|`, cada alternativa es prova per
// separat de totes aquestes maneres.
func coincidencia(pattern string) func(string) int {
	literals := []string{pattern}
	var rxs []*regexp.Regexp
	if strings.ContainsAny(pattern, regexMeta) {
		parts := []string{pattern}
		if _, err := regexp.Compile(pattern); err != nil && strings.Contains(pattern, "|") {
			parts = strings.Split(pattern, "|")
		}
		for _, p := range parts {
			if p = strings.TrimSpace(p); p == "" {
				continue
			}
			if rx, err := regexp.Compile(p); err == nil {
				rxs = append(rxs, rx)
			} else if rx, err := regexp.Compile(parentesiLiterals(p)); err == nil {
				rxs = append(rxs, rx)
			}
			if l := desescapa(p); l != pattern && strings.TrimSpace(l) != "" {
				literals = append(literals, l)
			}
		}
	}
	for _, l := range literals {
		if camps := strings.Fields(l); len(camps) > 1 {
			for i, c := range camps {
				camps[i] = regexp.QuoteMeta(c)
			}
			rxs = append(rxs, regexp.MustCompile(strings.Join(camps, `\s+`)))
		}
	}
	return func(line string) int {
		for _, l := range literals {
			if i := strings.Index(line, l); i >= 0 {
				return i
			}
		}
		for _, rx := range rxs {
			if loc := rx.FindStringIndex(line); loc != nil {
				return loc[0]
			}
		}
		return -1
	}
}

// maxLiniaGrep és el tros de línia que torna grep per coincidència. Un
// fitxer minificat (internal/web/app/vendor/*.min.js) té línies de fins a
// 600 k caràcters: una sola coincidència hi posava tot el fitxer al prompt,
// i a cada pas següent hi tornava a viatjar.
const maxLiniaGrep = 300

// tallLinia torna la línia sense els espais dels costats o, si és massa
// llarga, el tros del voltant de la coincidència (on, en bytes) i la mida.
func tallLinia(line string, on int) string {
	t := strings.TrimSpace(line)
	if len(t) <= maxLiniaGrep {
		return t
	}
	ini := on - maxLiniaGrep/3
	if ini < 0 {
		ini = 0
	}
	fi := ini + maxLiniaGrep
	if fi > len(line) {
		fi = len(line)
	}
	// Sense partir un caràcter UTF-8.
	for ini > 0 && !utf8.RuneStart(line[ini]) {
		ini--
	}
	for fi < len(line) && !utf8.RuneStart(line[fi]) {
		fi++
	}
	tros := line[ini:fi]
	if ini > 0 {
		tros = "…" + tros
	}
	if fi < len(line) {
		tros += "…"
	}
	return fmt.Sprintf("%s [line of %d characters]", strings.TrimSpace(tros), len(line))
}

// parentesiLiterals escapa els parèntesis que no ho estan: `Decide(` →
// `Decide\(`.
func parentesiLiterals(p string) string {
	var b strings.Builder
	for i := 0; i < len(p); i++ {
		c := p[i]
		if c == '\\' && i+1 < len(p) {
			b.WriteByte(c)
			b.WriteByte(p[i+1])
			i++
			continue
		}
		if c == '(' || c == ')' {
			b.WriteByte('\\')
		}
		b.WriteByte(c)
	}
	return b.String()
}

// desescapa treu la barra de davant dels signes (`\(` → `(`, `\.` → `.`);
// les classes com `\s` o `\w` es queden com són.
func desescapa(p string) string {
	var b strings.Builder
	for i := 0; i < len(p); i++ {
		c := p[i]
		if c == '\\' && i+1 < len(p) {
			n := p[i+1]
			if !(n >= 'a' && n <= 'z' || n >= 'A' && n <= 'Z' || n >= '0' && n <= '9') {
				b.WriteByte(n)
				i++
				continue
			}
		}
		b.WriteByte(c)
	}
	return b.String()
}

// CaminsRelatius treu el prefix del workspace dels camins al començament
// de cada línia (sortides de grep i glob) i hi posa barres /. Un camí
// absolut a Windows són ~50 caràcters per línia que tornen a viatjar a cada
// pas del torn, i les cites fitxer:línia de la resposta surten com al mapa.
func CaminsRelatius(out, base string) string {
	base = strings.TrimSpace(base)
	if base == "" || out == "" {
		return out
	}
	if abs, err := filepath.Abs(base); err == nil {
		base = abs
	}
	prefix := strings.TrimRight(filepath.Clean(base), `\/`) + string(filepath.Separator)
	linies := strings.Split(out, "\n")
	for i, l := range linies {
		if len(l) <= len(prefix) || !strings.EqualFold(l[:len(prefix)], prefix) {
			continue
		}
		rest := l[len(prefix):]
		cami, cua := rest, ""
		// grep: «camí:línia:text». A Windows el camí no porta «:» (ja no
		// hi ha la lletra d'unitat).
		if j := strings.Index(rest, ":"); j >= 0 {
			cami, cua = rest[:j], rest[j:]
		}
		linies[i] = filepath.ToSlash(cami) + cua
	}
	return strings.Join(linies, "\n")
}

// Glob llista fitxers sota dir que casen amb pattern. Suporta ** recursiu
// (p. ex. **/*.go, **/go.mod, internal/**/*.go), com esperen els agents.
func Glob(pattern, dir string, max int) (string, error) {
	if strings.TrimSpace(pattern) == "" {
		return "", fmt.Errorf("glob: empty pattern")
	}
	if dir == "" {
		dir = "."
	}
	if max <= 0 || max > 500 {
		max = 100
	}
	var matches []string
	start, partial := time.Now(), false
	if !strings.Contains(pattern, "**") {
		var err error
		matches, err = filepath.Glob(filepath.Join(dir, pattern))
		if err != nil {
			return "", err
		}
	} else {
		rx, err := doublestarRegexp(filepath.ToSlash(pattern))
		if err != nil {
			return "", err
		}
		err = filepath.WalkDir(dir, func(full string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return nil
			}
			if time.Since(start) > walkMaxTime {
				partial = true
				return errStop
			}
			if d.IsDir() {
				switch d.Name() {
				case ".git", "dist", "target":
					if full != dir {
						return filepath.SkipDir
					}
				}
				if full != dir && CarpetaDependencies(d.Name()) {
					return filepath.SkipDir
				}
				if full != dir && (isCloudDir(d.Name()) || isWorktreesDir(full) || nestedCheckout(full)) {
					return filepath.SkipDir
				}
				return nil
			}
			rel, err := filepath.Rel(dir, full)
			if err == nil && rx.MatchString(filepath.ToSlash(rel)) {
				matches = append(matches, full)
				if len(matches) >= max {
					return errStop
				}
			}
			return nil
		})
		if err != nil && !errors.Is(err, errStop) {
			return "", err
		}
	}
	if len(matches) > max {
		matches = matches[:max]
	}
	if len(matches) == 0 {
		matches = []string{"no matches"}
	}
	if partial {
		matches = append(matches, "(stopped: too many folders. Search in a narrower dir.)")
	}
	return strings.Join(matches, "\n"), nil
}

// doublestarRegexp converteix un glob amb separadors / a regexp.
// **/ també casa zero directoris, de manera que **/go.mod troba ./go.mod.
func doublestarRegexp(pattern string) (*regexp.Regexp, error) {
	var b strings.Builder
	b.WriteString("^")
	for i := 0; i < len(pattern); {
		switch pattern[i] {
		case '*':
			if i+1 < len(pattern) && pattern[i+1] == '*' {
				i += 2
				if i < len(pattern) && pattern[i] == '/' {
					b.WriteString("(?:.*/)?")
					i++
				} else {
					b.WriteString(".*")
				}
			} else {
				b.WriteString("[^/]*")
				i++
			}
		case '?':
			b.WriteString("[^/]")
			i++
		default:
			b.WriteString(regexp.QuoteMeta(string(pattern[i])))
			i++
		}
	}
	b.WriteString("$")
	return regexp.Compile(b.String())
}
func PreviewEdit(old, new string) string {
	return "--- vell\n" + old + "\n+++ nou\n" + new
}

// prefixosSegurs són ordres de només lectura (o compilació/prova del
// projecte, que és la feina de l'agent i es desfà amb git). Van amb el
// mateix criteri que abans: coincidència exacta o prefix.
var prefixosSegurs = []string{
	"ls", "cat ", "head ", "tail ", "wc ", "file ", "stat ", "pwd",
	"echo ", "du ", "df ", "git status", "git diff", "git log", "git show ",
	"git branch", "go version", "gofmt ", "grep ", "rg ", "find ",
	// Compilar, provar i inspeccionar el projecte: sense això l'agent no
	// pot tancar cap cicle (escriu → comprova → arregla) sense un popup
	// per passa. `go run`/`python3`/`node` executen codi del projecte,
	// que és el que ja fan `go test` i els scripts de npm/gradle.
	"go build", "go test", "go vet", "go run ", "go list ",
	"python3 ", "node ", "npm run ", "npm test ", "npm ls ",
	"./gradlew ", "gradle ",
	// Informació del sistema: només mira. `date -s` i `hostname nou` sí
	// que canvien coses, però tots dos demanen root i `sudo` és a la
	// llista de denegats, així que l'agent (que corre com l'usuari) no
	// hi pot arribar. Sense `date`, el mode xat no podia ni saber quin
	// dia és i responia de memòria.
	"date", "uname", "hostname", "whoami", "id", "uptime", "free",
	"nproc", "lsblk", "locale", "lsb_release", "which ",
	"sha256sum ", "md5sum ",
	// Contenidors i serveis, només lectura.
	"docker ps", "docker images",
	"systemctl status", "systemctl is-active", "systemctl is-enabled",
	// Crear directoris: reversible i sense contingut.
	"mkdir ",
	// Windows segures (dir/type com ls/cat)
	"dir", "type ", "where ", "tasklist",
}

// prefixSegur diu si una ordre simple (sense operadors de shell) és de
// la llista segura.
func prefixSegur(lower string, extraAllow []string) bool {
	for _, p := range append(prefixosSegurs, extraAllow...) {
		if lower == strings.TrimSpace(p) || strings.HasPrefix(lower, p) {
			// "ls"/"dir" sols també valen; evita "less"/"directory".
			if (p == "ls" || p == "dir") && !(lower == strings.TrimSpace(p) || strings.HasPrefix(lower, p+" ")) {
				continue
			}
			return true
		}
	}
	return false
}

// cometesTancades rebutja ordres amb cometes sense tancar: partir-les per
// operadors podria canviar-ne el sentit (un `&&` dins de cometes no separa).
func cometesTancades(s string) bool {
	var simple, doble bool
	esc := false
	for _, r := range s {
		if esc {
			esc = false
			continue
		}
		switch r {
		case '\\':
			esc = true
		case '\'':
			if !doble {
				simple = !simple
			}
		case '"':
			if !simple {
				doble = !doble
			}
		}
	}
	return !simple && !doble
}

// senseRedirSegura treu les redireccions que no escriuen enlloc: fondre
// stderr a stdout (`2>&1`, `>&2`) o llençar (`>/dev/null`). La resta de
// `>`/`<` escriu o llegeix fitxers i continua demanant permís.
//
// A Windows, `nul` és el dispositiu nul: amb cmd.exe ja ho és, i amb el sh
// del Git el shell (shell.NormalitzaPathsWindows) el converteix en /dev/null
// abans d'executar (allà `> nul` creava un fitxer «nul»). Un model petit hi
// escriu `2>nul` sovint, i cada ordre així demanava una aprovació.
func senseRedirSegura(s string) string {
	s = redirNullRe.ReplaceAllString(s, " $1")
	if runtime.GOOS == "windows" {
		s = redirNulRe.ReplaceAllString(s, " $1")
	}
	return redirDupRe.ReplaceAllString(s, " ")
}

var (
	redirNullRe = regexp.MustCompile(`(?i)(?:&>|\d?>>?)\s*/dev/null(\s|$|[;|&)])`)
	redirNulRe  = regexp.MustCompile(`(?i)(?:&>|\d?>>?)\s*nul(\s|$|[;|&)])`)
	redirDupRe  = regexp.MustCompile(`\d?>&\d`)
)

// etapaSegura classifica un tros sense encadenaments ni canonades.
func etapaSegura(etapa string, extraAllow []string) (string, string) {
	e := strings.TrimSpace(senseRedirSegura(strings.ToLower(strings.TrimSpace(etapa))))
	if e == "" {
		return "ask", "etapa buida"
	}
	// `cd` sol no destrueix res: el que vingui després es classifica a part.
	if e == "cd" || strings.HasPrefix(e, "cd ") {
		return "allow", ""
	}
	if strings.ContainsAny(e, "><&\r\n`") || strings.Contains(e, "$(") {
		if strings.ContainsAny(e, "\r\n`") || strings.Contains(e, "$(") {
			return "ask", "operador de shell: confirma"
		}
		if strings.Contains(e, "&") {
			return "ask", "operador &: confirma"
		}
		return "ask", "redirecció a fitxer: confirma"
	}
	if prefixSegur(e, extraAllow) {
		return "allow", ""
	}
	return "ask", "fora de la llista segura"
}

// composta classifica cadenes (`&&`, `||`, `;`) i canonades (`|`): passen
// soles si TOTES les etapes són segures. Això cobreix el dia a dia
// (`cd dir && go build`, `go test ./... 2>&1 | tail -20`) sense obrir la
// porta a res nou: cada etapa passa pel mateix sedàs que una ordre sola,
// i les negacions denegades es comproven abans, sobre la comanda sencera.
func composta(cmd string, extraAllow []string) (string, string) {
	if !cometesTancades(cmd) {
		return "ask", "operador de shell: confirma"
	}
	parts := []string{cmd}
	for _, sep := range []string{"&&", "||", ";"} {
		var trossos []string
		for _, p := range parts {
			trossos = append(trossos, strings.Split(p, sep)...)
		}
		parts = trossos
	}
	for _, p := range parts {
		for _, etapa := range strings.Split(p, "|") {
			if d, rao := etapaSegura(etapa, extraAllow); d != "allow" {
				if len(parts) > 1 || strings.Contains(p, "|") {
					return "ask", "«" + strings.TrimSpace(etapa) + "»: " + rao
				}
				return d, rao
			}
		}
	}
	return "allow", ""
}

// ReplaceLines substitueix les línies start..end (1-based, inclusives) per repl.
func ReplaceLines(content string, start, end int, repl []string) (string, error) {
	lines := strings.Split(content, "\n")
	// Traiem l'últim buit fantasma del split si el fitxer acaba en \n.
	trailing := false
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
		trailing = true
	}
	if start < 1 || end < start || end > len(lines) {
		return "", fmt.Errorf("range %d-%d is outside the %d lines", start, end, len(lines))
	}
	out := append(append([]string{}, lines[:start-1]...), repl...)
	out = append(out, lines[end:]...)
	res := strings.Join(out, "\n")
	if trailing {
		res += "\n"
	}
	return res, nil
}

// caminsCritics són els arbres que l'agent no pot espatllar: les còpies, les
// dades vives de Nextcloud, el sistema i la seva pròpia configuració. Això
// últim no és un detall: un agent que es pot reescriure les regles de
// permisos ja no és un agent de confiança.
var caminsCritics = []string{
	"/mnt/backups", "/mnt/backups2", "/srv/storage",
	"/etc", "/boot", "/usr", "/bin", "/sbin", "/lib", "/var/lib",
	"~/.ssh", "~/.gnupg", "~/.config/gregal", "~/.config/gregal-jocs", "~/.hermes",
	// Windows: el sistema i els programes instal·lats.
	`c:\windows`, "c:/windows", "/c/windows", `c:\program files`, "c:/program files", "/c/program files",
}

// verbsEscriptura són els verbs que poden fer mal si apunten a un camí
// crític. Els de només llegir (cat, ls, grep, rsync…) no hi són a posta.
var verbsEscriptura = []string{
	"rm ", "mv ", "truncate", "shred", "dd ", "mkfs", "mkswap",
	"chmod ", "chown ", "cp ", "ln ", "install ", "tee ", "sed -i",
	"del ", "erase ", "rd ", "rmdir ", "remove-item", "move ", "copy ",
}

// camiCriticA retorna el camí crític que apareix a la comanda (ja en
// minúscules) com a mot sencer, o "" si no n'hi ha cap.
func camiCriticA(lower string) string {
	for _, c := range caminsCritics {
		if conteCami(lower, c) {
			return c
		}
	}
	return ""
}

// conteCami diu si lower conté cami delimitat: al davant, començament o un
// separador (mai un caràcter de camí, perquè `./bin` no és `/bin`); al
// darrere, final, separador o `/` (així `/mnt/backups` atrapa també
// `/mnt/backups/current`, i `/etc/hosts` compta com a `/etc`).
func conteCami(lower, cami string) bool {
	const davant = "./-_~abcdefghijklmnopqrstuvwxyz0123456789$"
	const darrere = "/\\ \t\"';&|<>()`$=:"
	for i := 0; i+len(cami) <= len(lower); {
		j := strings.Index(lower[i:], cami)
		if j < 0 {
			return false
		}
		pos := i + j
		end := pos + len(cami)
		okDavant := pos == 0 || !strings.ContainsRune(davant, rune(lower[pos-1]))
		okDarrere := end == len(lower) || strings.ContainsRune(darrere, rune(lower[end]))
		if okDavant && okDarrere {
			return true
		}
		i = end
	}
	return false
}

// escripturaSobreCritic diu si la comanda escriu o destrueix dins d'algun
// camí crític. Només mira què ve DESPRÉS del verb o de la redirecció: un
// `cat /etc/hosts > /tmp/x` llegeix /etc i no hi escriu, i ha de passar.
// Si una ordre barreja lectura i escriptura, mana la part d'escriptura.
func escripturaSobreCritic(lower string) bool {
	base := senseRedirSegura(lower)
	// Redirecció que escriu: el destí és el que ve després del «>».
	if i := strings.Index(base, ">"); i >= 0 && camiCriticA(base[i:]) != "" {
		return true
	}
	// `find … -delete` porta el camí abans del verb: mira tota l'ordre.
	if strings.Contains(base, "-delete") && camiCriticA(base) != "" {
		return true
	}
	for _, v := range verbsEscriptura {
		for i := 0; ; {
			j := strings.Index(base[i:], v)
			if j < 0 {
				break
			}
			fi := i + j + len(v)
			if camiCriticA(base[fi:]) != "" {
				return true
			}
			i = fi
		}
	}
	return false
}

// Classifica una comanda: allow (lectura segura), deny (perillosa), ask (resta).
func Classify(cmd string) (string, string) {
	return ClassifyWith(cmd, nil, nil)
}

// ClassifyWith afegeix prefixos allow i subcadenes deny del config.
func ClassifyWith(cmd string, extraAllow, extraDeny []string) (string, string) {
	if err := serviceguard.Check(cmd); err != nil {
		return "deny", err.Error()
	}
	lower := strings.ToLower(strings.TrimSpace(cmd))
	// `rm -rf /` (l'arrel, sola o amb més trossos) no té marxa enrere: es
	// denega. `rm -rf /tmp/x` o `rm -rf ./build` són esborrats acotats i
	// passen a demanar permís com qualsevol altra escriptura.
	if i := strings.Index(lower, "rm -rf /"); i >= 0 {
		rest := lower[i+len("rm -rf /"):]
		if rest == "" || strings.ContainsAny(rest[:1], " 	;&|\r\n") {
			return "deny", "patró bloquejat: rm -rf /"
		}
	}
	// La llista dura té dues famílies: ORDRES prohibides (programes que mai
	// no s'executen, perquè fan mal directament: sudo, mkfs, curl…; vegeu
	// ordreDenegada) i CAMINS crítics (on no s'hi escriu ni s'hi esborra —
	// vegeu caminsCritics). Cap mode ni cap override del config les relaxa.
	// Els patrons «deny» del config continuen sent subcadenes.
	if d, enCadena := ordreDenegadaOn(strings.TrimSpace(cmd), false); d != "" {
		return "deny", motiuOrdreDenegadaOn(d, enCadena)
	}
	for _, d := range extraDeny {
		if strings.Contains(lower, strings.ToLower(d)) {
			return "deny", "patró bloquejat: " + d
		}
	}
	// Camins crítics: val en tots els modes. Llegir-los (cat, ls, grep, rsync
	// en sec…) és legítim i sovint necessari; escriure-hi o esborrar-hi, mai.
	if c := camiCriticA(lower); c != "" && escripturaSobreCritic(lower) {
		return "deny", "camí crític protegit: no s'hi escriu ni s'hi esborra (" + c + ")"
	}
	// Els prefixes de lectura només són segurs si la shell executa una única
	// ordre. Redireccions, canonades i encadenaments poden convertir `echo`,
	// `cat` o `git status` en una escriptura: composta() parteix la comanda
	// i exigeix que TOTES les etapes siguin segures.
	return composta(cmd, extraAllow)
}

// motiuOrdreDenegada: amb només «patró bloquejat: curl», el model tornava a
// provar el mateix curl. Per a curl i wget li diem quina sortida té.
func motiuOrdreDenegada(patro string) string {
	switch patro {
	case "curl", "wget":
		return "patró bloquejat: " + patro + ". To read web pages, use the web_fetch tool. curl and wget only work against localhost, and a localhost curl or wget must be its own command, without inline code (python -c, a heredoc <<EOF, bash -c) in the same command."
	case "curl | sh":
		return "patró bloquejat: curl | sh. Downloading something and piping it to a shell is never allowed."
	}
	return "patró bloquejat: " + patro
}

// motiuOrdreDenegadaOn: quan el patró s'ha trobat dins de codi en una cadena
// (python -c, un heretext, bash -c) i no fent d'ordre, el filtre no pot saber
// si és l'ordre o només text. Amb «patró bloquejat: shutdown» i prou, el
// model tornava a provar la mateixa paraula d'una altra manera i la tasca es
// tancava. Li diem què passa i quina sortida té.
func motiuOrdreDenegadaOn(patro string, enCadena bool) string {
	motiu := motiuOrdreDenegada(patro)
	if !enCadena || patro == "curl" || patro == "wget" || patro == "curl | sh" {
		return motiu
	}
	return motiu + ". The word «" + strings.TrimSpace(patro) + "» appears inside inline code or a quoted string of this command (python -c, a heredoc <<EOF, bash -c), where the filter cannot tell it apart from the system command. If it is only text or data (a JSON field, a string being searched or replaced), do not retry the same command: put that code or data in a file with the write or edit tool and run the file."
}

// ClassifyServer és la classificació amb PODERS DE SERVIDOR (l'administrador
// els activa perquè els seus vents facin de sysadmin, com un agent amb
// terminal al servidor): tot passa llevat del que no té marxa enrere o
// trenca el mateix Gregal. Continuen prohibits: aturar o reiniciar el
// Gregal, rm -rf /, sudo (ningú no hi pot escriure la contrasenya), mkfs/dd,
// apagar la màquina, baixar i executar en una shell, les subcadenes deny del
// config i escriure als camins crítics. home és la casa del servei
// (/var/lib/gregal a la instal·lació de Linux): és dins de /var/lib, que
// compta com a crític, i s'hi ha de poder escriure.
func ClassifyServer(cmd, home string, extraDeny []string) (string, string) {
	if err := serviceguard.Check(cmd); err != nil {
		return "deny", err.Error()
	}
	lower := strings.ToLower(strings.TrimSpace(cmd))
	if i := strings.Index(lower, "rm -rf /"); i >= 0 {
		rest := lower[i+len("rm -rf /"):]
		if rest == "" || strings.ContainsAny(rest[:1], " \t;&|\r\n") {
			return "deny", "patró bloquejat: rm -rf /"
		}
	}
	if d, enCadena := ordreDenegadaOn(strings.TrimSpace(cmd), true); d != "" {
		return "deny", motiuOrdreDenegadaOn(d, enCadena)
	}
	for _, d := range extraDeny {
		if strings.Contains(lower, strings.ToLower(d)) {
			return "deny", "patró bloquejat: " + d
		}
	}
	mira := lower
	if h := strings.ToLower(strings.TrimRight(filepath.ToSlash(home), "/")); h != "" && h != "/" {
		mira = strings.ReplaceAll(mira, h, "~home")
	}
	if c := camiCriticA(mira); c != "" && escripturaSobreCritic(mira) {
		return "deny", "camí crític protegit: no s'hi escriu ni s'hi esborra (" + c + ")"
	}
	return "allow", ""
}

// EscripturaCritica diu si escriure al camí path tocaria un camí crític
// (caminsCritics), amb la casa del servei exempta.
func EscripturaCritica(path, home string) bool {
	p := strings.ToLower(filepath.ToSlash(path))
	if h := strings.ToLower(strings.TrimRight(filepath.ToSlash(home), "/")); h != "" && h != "/" {
		if p == h || strings.HasPrefix(p, h+"/") {
			return false
		}
	}
	if hd, err := os.UserHomeDir(); err == nil {
		hd = strings.ToLower(strings.TrimRight(filepath.ToSlash(hd), "/"))
		if hd != "" && (p == hd || strings.HasPrefix(p, hd+"/")) {
			p = "~" + p[len(hd):]
		}
	}
	return camiCriticA(" "+p+" ") != ""
}

// Bash executa una comanda al directori del procés.
func Bash(cmd string, timeout time.Duration) (string, error) { return BashIn("", cmd, timeout) }

// BashIn és el mateix dient ON s'executa. Amb dir buit, el directori del
// procés (TUI, headless, Telegram: només hi ha un projecte). El web hi
// passa el workspace de la sessió: sense això, una pestanya que havia
// canviat de projecte seguia executant les ordres a l'altre.
func BashIn(dir, cmd string, timeout time.Duration) (string, error) {
	return BashCtx(context.Background(), dir, cmd, timeout)
}

// limitedWriter emmagatzema fins a max bytes i després descarta: la
// comanda segueix corrent (el seu exit code és vàlid), però la RAM del
// procés no creix amb la sortida. Budget compartit per stdout i stderr.
type limitedWriter struct {
	mu     sync.Mutex
	buf    bytes.Buffer
	max    int
	n      int // bytes vists en total
	capped bool
}

func (w *limitedWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.n += len(p)
	if w.capped || w.buf.Len() >= w.max {
		w.capped = true
		return len(p), nil // consumim tot: el procés no es bloqueja
	}
	if room := w.max - w.buf.Len(); len(p) > room {
		w.buf.Write(p[:room])
		w.capped = true
		return len(p), nil
	}
	w.buf.Write(p)
	return len(p), nil
}

// String torna el que s'ha guardat, amb la nota si s'ha tallat.
func (w *limitedWriter) String() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.capped {
		return w.buf.String() + "\n…(sortida tallada: supera el sostre de captura)"
	}
	return w.buf.String()
}

type commandExitKey struct{}

// WithCommandExit reports a completed foreground command's process exit code
// without asking consumers to guess it from stdout. A launch error, timeout,
// cancellation or detached job has no observed exit code.
func WithCommandExit(ctx context.Context, report func(int)) context.Context {
	return context.WithValue(ctx, commandExitKey{}, report)
}

// BashCtx és BashIn amb context de l'usuari: cancel·lar-lo mata la
// comanda. Sense això, Esc durant un `go test` de dos minuts no aturava
// res —el procés seguia i el TUI esperava igual— i Ctrl+C tancava el
// programa sencer perquè no hi havia cap cancel·lació a què agafar-se.
func BashCtx(ctx context.Context, dir, cmd string, timeout time.Duration) (string, error) {
	return bashRun(ctx, dir, cmd, timeout, nil)
}

// bashRun és BashCtx amb una entrada estàndard opcional (BashSudo hi passa
// la contrasenya). Amb entrada, el seu valor es tapa a la sortida ABANS de
// desar-la a .gregal/out o de tornar-la.
func bashRun(ctx context.Context, dir, cmd string, timeout time.Duration, stdin []byte) (string, error) {
	if err := serviceguard.Check(cmd); err != nil {
		return "", err
	}
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	// El sandbox (internal/sandbox, opt-in) embolica l'ordre; en mode
	// strict sense backend la refusa.
	plan, err := sandbox.Command(dir, cmd)
	if err != nil {
		return "", err
	}
	c := exec.Command(plan.Name, plan.Args...)
	c.Dir = plan.Dir
	c.Env = append(shell.ChildEnv(), ExtraEnv(ctx)...)
	// Sostre de captura A LA FONT: el buffer il·limitat d'abans és el
	// que portava el procés a l'OOM (una comanda de sortida gegant
	// omplia la RAM sencera abans del truncat final a 8.000 caràcters).
	var out limitedWriter
	out.max = MaxCaptureBytes
	c.Stdout = &out
	c.Stderr = &out
	if stdin != nil {
		c.Stdin = bytes.NewReader(stdin)
	}
	err = procs.Run(ctx, c)
	if ctx.Err() != nil {
		plan.Cleanup()
	} else if report, ok := ctx.Value(commandExitKey{}).(func(int)); ok && report != nil && c.ProcessState != nil && c.ProcessState.Exited() {
		report(c.ProcessState.ExitCode())
	}
	// Cap i cua, i la sortida sencera a .gregal/out: els errors de
	// compilació i de test solen ser al final, i abans només en quedava el
	// principi.
	raw := out.String()
	if stdin != nil {
		raw = MaskValue(raw, bytes.TrimRight(stdin, "\n"))
	}
	text := retallaCapICua(shell.DecodeOutput([]byte(raw)), MaxOutputChars, func(full string) string {
		return desaSortida(dir, "bash", full)
	})
	if plan.Warning != "" {
		text = "[" + plan.Warning + "]\n" + text
	}
	if ctx.Err() == context.Canceled {
		return text, fmt.Errorf("stopped by the user")
	}
	if ctx.Err() == context.DeadlineExceeded {
		// «timeout (30s)» sol no diu què fer, i el que fa el model és
		// tornar-hi igual i tornar-se a menjar els trenta segons. La
		// sortida d'abans del tall també hi va: sovint ja diu prou.
		return text, fmt.Errorf("timeout (%s): the command was still running and was cut off. Do not repeat it as is: a build that needs more time goes again with a larger timeout (up to 600 seconds); tests that do not finish usually leave a server or a handle open, so fix that instead of waiting longer; a server or anything that does not end by itself goes in bash_background (read it with bash_output)", timeout)
	}
	if err != nil {
		return text, fmt.Errorf("exit: %v\n%s", err, text)
	}
	return text, nil
}

// GitBranch retorna la branca git de dir ("" si no és repo).
func GitBranch(dir string) string {
	out, err := gitOut(dir, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return ""
	}
	if b := strings.TrimSpace(out); b != "" && b != "HEAD" {
		return b
	}
	return ""
}

// GitDiff retorna l'estat i tots els canvis del repo: unstaged, staged i
// fitxers nous. Torna "" si no hi ha repo o no hi ha canvis. Amb paths, només
// els d'aquests camins, relatius a dir ("." és la carpeta del projecte).
func GitDiff(dir string, paths ...string) string {
	only := append([]string{"--"}, paths...)
	status, err := gitOut(dir, append([]string{"status", "--short"}, only...)...)
	if err != nil || strings.TrimSpace(status) == "" {
		return ""
	}

	stat, statErr := gitOut(dir, append([]string{"diff", "HEAD", "--stat"}, only...)...)
	diff, diffErr := gitOut(dir, append([]string{"diff", "HEAD"}, only...)...)
	if statErr != nil || diffErr != nil { // repo encara sense HEAD
		stagedStat, _ := gitOut(dir, append([]string{"diff", "--cached", "--stat"}, only...)...)
		workStat, _ := gitOut(dir, append([]string{"diff", "--stat"}, only...)...)
		stat = stagedStat + workStat
		stagedDiff, _ := gitOut(dir, append([]string{"diff", "--cached"}, only...)...)
		workDiff, _ := gitOut(dir, append([]string{"diff"}, only...)...)
		diff = stagedDiff + workDiff
	}

	var untracked strings.Builder
	rawNames, _ := gitOut(dir, "ls-files", "--others", "--exclude-standard", "-z")
	for _, rel := range strings.Split(rawNames, "\x00") {
		if rel != "" {
			writeUntracked(&untracked, dir, rel)
		}
	}

	body := status + "\n" + stat + "\n" + diff + untracked.String()
	return truncate("```diff\n"+body+"\n```", 8000)
}

// GitTimeout és el que pot trigar una ordre de git interna (estat, diff per
// al revisor, punts de control). Sense límit, un git penjat (un index.lock,
// un antivirus, un repo enorme) deixava penjat el final del torn: el 3/12 un
// torn de Codi va quedar «en marxa» 88 minuts després de respondre, entre
// l'estat del repo i el diff per al revisor. Passat el temps, git falla i qui
// el crida fa com si no hi hagués repo (GitDiff torna "").
var GitTimeout = 60 * time.Second

func gitOut(dir string, args ...string) (string, error) {
	full := append([]string{"-C", dir}, args...)
	ctx, cancel := context.WithTimeout(context.Background(), GitTimeout)
	defer cancel()
	c := exec.CommandContext(ctx, "git", full...)
	// Limitat a la font (vegeu MaxCaptureBytes): un «git log -p» sobre
	// una història llarga pot ser de centenars de MB.
	var out limitedWriter
	out.max = MaxCaptureBytes
	c.Stdout = &out
	c.Stderr = &out
	if err := c.Run(); err != nil {
		return "", err
	}
	return out.String(), nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "\n…(truncat)"
}

// ShellStages parteix una comanda pels encadenaments i canonades (`&&`,
// `||`, `;`, `|`, `&`, salts de línia) i torna les etapes sense buits. La
// partició no distingeix cometes: parteix de més, que per a qui decideix
// permisos és el costat segur (cada tros ha de passar per si sol).
func ShellStages(cmd string) []string {
	r := strings.NewReplacer("&&", "\x00", "||", "\x00", ";", "\x00", "|", "\x00", "&", "\x00", "\r", "\x00", "\n", "\x00")
	var out []string
	for _, s := range strings.Split(r.Replace(cmd), "\x00") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// HasFileRedirect diu si la comanda redirigeix de o cap a un fitxer (no
// compten `2>&1` ni `>/dev/null`).
func HasFileRedirect(cmd string) bool {
	return strings.ContainsAny(senseRedirSegura(cmd), "<>")
}

// A nested checkout may have a .git file (worktree) or directory.
// An explicit search rooted there still works.
func nestedCheckout(path string) bool {
	_, err := os.Lstat(filepath.Join(path, ".git"))
	return err == nil
}
