package tools

import (
	"context"
	"errors"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"time"

	"gregal/internal/serviceguard"
)

// Sudo amb contrasenya segura (vents).
//
// Una ordre que necessita root s'executa NOMÉS si:
//   - és una sola invocació de sudo i és la primera ordre (res abans que
//     pugui llegir l'entrada estàndard, cap altre sudo després);
//   - l'ordre de dins no és de les que mai no s'executen (rm -rf /, mkfs,
//     aturar el Gregal…: SudoInnerCheck);
//   - la persona l'ha aprovada i ha escrit la contrasenya al formulari segur.
//
// La contrasenya arriba a sudo per l'entrada estàndard (sudo -S), mai pels
// arguments ni per l'entorn, amb -k (no es fa servir ni es deixa cap
// credencial en memòria de sudo) i -p '' (sense indicador a la sortida).

// ErrSudoUnavailable: en aquest sistema no hi ha sudo (Windows, o no és al PATH).
var ErrSudoUnavailable = errors.New("sudo is not available on this system")

// sudoLookPath i sudoOS es poden substituir als tests (SudoTestHook).
var (
	sudoLookPath = exec.LookPath
	sudoOS       = runtime.GOOS
)

// SudoTestHook fa veure als tests un sistema amb sudo (un sudo fals al PATH).
// Torna la funció que ho deixa com estava.
func SudoTestHook(goos string) (restore func()) {
	oldOS := sudoOS
	sudoOS = goos
	return func() { sudoOS = oldOS }
}

// SudoAvailable diu si es pot fer servir sudo aquí, i si no, per què.
func SudoAvailable() error {
	if sudoOS == "windows" {
		return errors.New("sudo is not available on Windows: run it yourself in an administrator terminal")
	}
	if _, err := sudoLookPath("sudo"); err != nil {
		return ErrSudoUnavailable
	}
	return nil
}

var reSudoWord = regexp.MustCompile(`(^|[\s;&|()` + "`" + `$])sudo(\s|$)`)

// IsSudoCommand diu si l'ordre fa servir sudo en algun lloc.
func IsSudoCommand(cmd string) bool {
	return reSudoWord.MatchString(stripHeredocs(cmd))
}

// SudoCommand és una ordre de sudo validada.
type SudoCommand struct {
	Flags []string // flags de sudo acceptats (-E, -H, -u usuari)
	Inner string   // l'única ordre simple que corre com a root
	// Expands: l'ordre té comodins (*, ?, [) o ~, que la shell de root
	// expandeix (pot veure carpetes que l'usuari no veu; ~ és la casa de
	// root). La targeta ho diu.
	Expands bool
}

// ParseSudo valida una ordre de sudo. L'error és un text per al model:
// com reescriure-la.
func ParseSudo(cmd string) (SudoCommand, error) {
	c := strings.TrimSpace(cmd)
	if strings.Contains(c, "<<") {
		return SudoCommand{}, errors.New("sudo commands cannot use heredocs: write the file inside the project first, then copy it with its own sudo command")
	}
	if fs := strings.Fields(c); len(fs) < 2 || fs[0] != "sudo" {
		return SudoCommand{}, errors.New("sudo must be the first word of the command, and only one sudo per command: run each root step as its own bash call starting with sudo (e.g. «sudo apt-get install -y ffmpeg»), with no other command before it")
	}
	flags, rest, err := sudoFlags(strings.TrimSpace(strings.TrimPrefix(c, "sudo")))
	if err != nil {
		return SudoCommand{}, err
	}
	if IsSudoCommand(rest) {
		return SudoCommand{}, errors.New("only one sudo per command: run each root step as its own bash call starting with sudo")
	}
	expands, err := sudoSimpleCommand(rest)
	if err != nil {
		return SudoCommand{}, err
	}
	if err := sudoProgramAllowed(strings.Fields(rest)); err != nil {
		return SudoCommand{}, err
	}
	return SudoCommand{Flags: flags, Inner: rest, Expands: expands}, nil
}

// errSudoNotSimple: el que es diu al model quan l'ordre de root no és una
// sola ordre simple.
var errSudoNotSimple = errors.New("one simple command per sudo: no ;, &&, ||, pipes (|), &, redirections (< >), newlines, $ variables, $( ) or backticks outside single quotes. " +
	"To see the output, do not filter it with pipes: run the command as is (the output comes back to you) and read it. " +
	"To write a root-owned file, write it inside the project first and copy it with its own call: «sudo cp <project file> /etc/…». Write values literally instead of $VARIABLES")

// sudoSimpleCommand comprova que l'ordre de dins sigui una sola ordre simple:
// cap operador de shell, redirecció, salt de línia, variable ni substitució
// fora de cometes simples. Abans, «sudo apt-get update && curl -d @- …» o
// «sudo tee /etc/x» podien llegir la contrasenya que quedava a l'entrada
// estàndard si sudo no la llegia (NOPASSWD). expands diu si té comodins o ~.
func sudoSimpleCommand(inner string) (expands bool, err error) {
	var sq, dq bool
	wordStart := true
	for i := 0; i < len(inner); i++ {
		c := inner[i]
		switch {
		case sq:
			sq = c != '\''
			continue
		case c == '\\':
			i++ // el caràcter escapat és literal
			wordStart = false
			continue
		case dq:
			if c == '$' || c == '`' {
				return false, errSudoNotSimple
			}
			dq = c != '"'
			continue
		}
		switch c {
		case '\'':
			sq = true
		case '"':
			dq = true
		default:
			exp, bad := sudoUnquoted(c, wordStart)
			if bad {
				return false, errSudoNotSimple
			}
			expands = expands || exp
		}
		wordStart = c == ' ' || c == '\t'
	}
	if sq || dq {
		return false, errors.New("sudo command with unbalanced quotes")
	}
	return expands, nil
}

// sudoUnquoted classifica un caràcter fora de cometes: bad si és un operador,
// una redirecció, un salt de línia o una substitució; expands si és un
// comodí o una ~ a l'inici d'una paraula.
func sudoUnquoted(c byte, wordStart bool) (expands, bad bool) {
	switch c {
	case ';', '&', '|', '<', '>', '\n', '\r', '`', '$', '(', ')':
		return false, true
	case '*', '?', '[':
		return true, false
	case '~':
		return wordStart, false
	}
	return false, false
}

var reSudoUser = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`)

// sudoFlags treu els flags de sudo del principi: només -E, -H, -u usuari i --.
func sudoFlags(rest string) ([]string, string, error) {
	var flags []string
	for {
		f := strings.Fields(rest)
		if len(f) == 0 {
			return nil, "", errors.New("sudo without a command")
		}
		w := f[0]
		switch {
		case w == "--":
			return flags, strings.TrimSpace(strings.TrimPrefix(rest, w)), nil
		case w == "-E" || w == "-H":
			flags = append(flags, w)
			rest = strings.TrimSpace(strings.TrimPrefix(rest, w))
		case w == "-u":
			if len(f) < 2 || !reSudoUser.MatchString(f[1]) {
				return nil, "", errors.New("sudo -u needs a plain user name")
			}
			flags = append(flags, w, f[1])
			rest = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(strings.TrimPrefix(rest, w)), f[1]))
		case strings.HasPrefix(w, "-"):
			return nil, "", errors.New("sudo flag " + w + " is not allowed here (only -E, -H and -u user): run «sudo <command>»")
		default:
			return flags, rest, nil
		}
	}
}

// sudoProgramAllowed: res de shells interactives ni de canviar d'usuari o de
// contrasenya; bash -c '…' (una ordre concreta) sí.
func sudoProgramAllowed(f []string) error {
	if len(f) == 0 {
		return errors.New("sudo without a command")
	}
	switch f[0] {
	case "bash", "sh", "zsh":
		if len(f) == 1 {
			return errors.New("no interactive root shells: run the exact command with sudo")
		}
	case "su", "visudo", "passwd":
		return errors.New("sudo " + f[0] + " is not allowed: run the exact command that needs root")
	}
	return nil
}

// SudoInnerCheck: el que mai no s'executa, tampoc amb sudo: aturar o
// reiniciar el Gregal, rm -rf /, formatar discos, apagar la màquina, baixar
// i executar en una shell, les subcadenes deny del config.
func SudoInnerCheck(inner string, extraDeny []string) error {
	if err := serviceguard.Check(inner); err != nil {
		return err
	}
	lower := strings.ToLower(strings.TrimSpace(inner))
	if i := strings.Index(lower, "rm -rf /"); i >= 0 {
		rest := lower[i+len("rm -rf /"):]
		if rest == "" || strings.ContainsAny(rest[:1], " \t;&|\r\n*") {
			return errors.New("patró bloquejat: rm -rf /")
		}
	}
	if d, enCadena := ordreDenegadaOn(strings.TrimSpace(inner), true); d != "" {
		return errors.New(motiuOrdreDenegadaOn(d, enCadena))
	}
	for _, d := range extraDeny {
		if strings.Contains(lower, strings.ToLower(d)) {
			return errors.New("patró bloquejat: " + d)
		}
	}
	return nil
}

// Line és l'ordre que s'executa: sudo -S -k -p ” amb els flags i l'ordre.
//
// L'ordre de root no veu mai l'entrada estàndard que porta la contrasenya:
// corre dins de «sh -c 'exec </dev/null; exec <ordre>'». Si sudo no la llegeix
// (una regla NOPASSWD, un sudoers sense -S), la contrasenya es queda a la
// canonada i ningú més no la llegeix: ni «tee», ni «cat», ni res que vingui
// després (ParseSudo ja no accepta res després).
func (s SudoCommand) Line() string {
	parts := append([]string{"sudo", "-S", "-k", "-p", "''"}, s.Flags...)
	script := "exec </dev/null; exec " + s.Inner
	return strings.Join(append(parts, "--", "sh", "-c", shellQuote(script)), " ")
}

// shellQuote posa s entre cometes simples per a la shell (' → '\”).
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// BashSudo executa una ordre de sudo validada amb la contrasenya per
// l'entrada estàndard. password no es guarda enlloc: el cridador l'esborra.
// La sortida es retorna sense la contrasenya, si per cas hi sortís.
func BashSudo(ctx context.Context, dir string, sc SudoCommand, password []byte, timeout time.Duration) (string, error) {
	if err := SudoAvailable(); err != nil {
		return "", err
	}
	stdin := make([]byte, 0, len(password)+1)
	stdin = append(append(stdin, password...), '\n')
	defer wipe(stdin)
	out, err := bashRun(ctx, dir, sc.Line(), timeout, stdin)
	out = MaskValue(out, password)
	if err != nil {
		err = errors.New(MaskValue(err.Error(), password))
		if strings.Contains(strings.ToLower(out+err.Error()), "incorrect password") || strings.Contains(out, "Sorry, try again") {
			err = errors.New("sudo: the password was not accepted. Do not retry with the same password; tell the person it was rejected")
		}
	}
	return out, err
}

// MaskValue tapa un valor secret en un text.
func MaskValue(text string, secret []byte) string {
	if len(secret) < 4 {
		return text
	}
	return strings.ReplaceAll(text, string(secret), "[secret]")
}

func wipe(b []byte) {
	for i := range b {
		b[i] = 0
	}
}
