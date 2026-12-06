package tools

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

// IsRooted diu si p no és una ruta relativa innocent, mirant-ho amb els ulls
// de totes les plataformes alhora. filepath.IsAbs a Windows demana lletra
// d'unitat, de manera que "/etc/passwd" o "\Windows\System32" hi passen per
// relatives i s'escapen de qualsevol contenció feta amb Join: com que el
// binari també es distribueix per Windows, la comprovació no pot dependre del
// GOOS on corre.
func IsRooted(p string) bool {
	p = strings.TrimSpace(p)
	if p == "" {
		return false
	}
	if filepath.IsAbs(p) {
		return true
	}
	if p[0] == '/' || p[0] == '\\' { // arrel POSIX, o arrel del volum a Windows
		return true
	}
	// "C:" i "C:fitxer": relatiu al directori actual d'una altra unitat.
	if len(p) >= 2 && p[1] == ':' {
		c := p[0]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
			return true
		}
	}
	return false
}

// gitBashWindows: a Windows les ordres corren a Git Bash, i els models hi
// escriuen camins com /c/dev/projecte (C:/dev/projecte). Es pot canviar als
// tests (SimulaGitBash).
var gitBashWindows = runtime.GOOS == "windows"

var reGitBashDrive = regexp.MustCompile(`^/([a-zA-Z])(/|$)`)

// GitBashDrive torna /c/dev/x com a C:/dev/x a Windows. Go hi llegeix
// /c/dev/x com una arrel de la unitat actual (C:\c\dev\x): un write hi
// creava fitxers fora del projecte i deia «escrit», i esborrar un fitxer
// del projecte després d'un «cd /c/…/projecte» semblava fora. Fora de
// Windows (i amb /mnt/c/…, /tmp/… i la resta d'arrels POSIX) no canvia res.
func GitBashDrive(p string) string {
	if !gitBashWindows {
		return p
	}
	if m := reGitBashDrive.FindStringSubmatch(p); m != nil {
		return strings.ToUpper(m[1]) + ":/" + p[len(m[0]):]
	}
	return p
}

// ExpandHome torna ~ i ~/x (o ~\x) com a la carpeta de l'usuari. Abans
// l'eina rebia «~/x» tal qual: el permís el veia fora del projecte (bé),
// però resolArgs l'enganxava al projecte i s'escrivia <projecte>/~/x, un
// fitxer diferent del que la targeta d'aprovació havia ensenyat.
func ExpandHome(p string) string {
	if p != "~" && !strings.HasPrefix(p, "~/") && !strings.HasPrefix(p, `~\`) {
		return p
	}
	home := homeDir()
	if home == "" {
		return p
	}
	return filepath.Join(home, p[1:])
}

// homeDir es pot canviar als tests.
var homeDir = func() string {
	h, _ := os.UserHomeDir()
	return h
}

// GitBashArgs aplica GitBashDrive i ExpandHome als camins dels arguments
// d'una eina de fitxers ("path", "dir", "out" i la llista "paths"): el
// mateix JSON el llegeixen el permís i l'eina, i tots dos han de veure el
// mateix camí. Sense res a canviar torna argsJSON tal qual.
func GitBashArgs(argsJSON string) string {
	gitBash := gitBashWindows && strings.Contains(argsJSON, `"/`)
	if !gitBash && !strings.Contains(argsJSON, `"~`) {
		return argsJSON
	}
	var m map[string]any
	dec := json.NewDecoder(bytes.NewReader([]byte(argsJSON)))
	dec.UseNumber()
	if dec.Decode(&m) != nil || m == nil {
		return argsJSON // que falli on toca, amb el seu error
	}
	canviat := false
	for _, k := range []string{"path", "dir", "out"} {
		if p, ok := m[k].(string); ok {
			if q := ExpandHome(GitBashDrive(strings.TrimSpace(p))); q != strings.TrimSpace(p) {
				m[k], canviat = q, true
			}
		}
	}
	if ps, ok := m["paths"].([]any); ok {
		for i, v := range ps {
			if p, ok := v.(string); ok {
				if q := ExpandHome(GitBashDrive(strings.TrimSpace(p))); q != strings.TrimSpace(p) {
					ps[i], canviat = q, true
				}
			}
		}
	}
	if !canviat {
		return argsJSON
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if enc.Encode(m) != nil {
		return argsJSON
	}
	return strings.TrimSuffix(b.String(), "\n")
}

// SimulaGitBash fa que GitBashDrive tradueixi (o no) com a Windows, per
// provar-ho des de qualsevol sistema. Torna la funció que ho deixa com era.
func SimulaGitBash(windows bool) (restaura func()) {
	old := gitBashWindows
	gitBashWindows = windows
	return func() { gitBashWindows = old }
}
