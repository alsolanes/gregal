package web

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gregal/internal/agent"
	"gregal/internal/llm"
	"gregal/internal/tools"
)

// Un model petit copia malament un camí llarg. Al banc de proves escrivia
// «…\scratchpad\home\gregal\projectes\llista-tasques» en lloc de
// «…\scratchpad\stress\home\gregal\projectes\…»: s'havia menjat un tros.
// write crea les carpetes que calen, i la feina anava a parar a un arbre nou
// fora de la carpeta de projectes: cada write i cada edit demanava permís
// (cinc targetes al mòbil) i l'app quedava on ningú no la buscava.
//
// Un camí absolut que acaba en «<pare>/<projectes>» (les dues últimes peces
// de la carpeta de projectes) però que no és la carpeta de projectes, i que
// no existeix, és la carpeta de projectes mal copiada: es corregeix quan
// arriba la crida, abans que el permís, l'eina i la història la vegin. Si la
// carpeta escrita existeix de debò, és una altra i no es toca.

var (
	snapPathKeys = []string{"path", "dir", "cwd", "workdir"}
	snapTextKeys = []string{"command"}
)

// snapProjectesCalls corregeix els camins de les crides d'un pas.
func snapProjectesCalls(calls []llm.ToolCall) {
	pd := projectesDir()
	if pd == "" {
		return
	}
	for i := range calls {
		calls[i].Function.Arguments = snapProjectesArgs(pd, calls[i].Function.Arguments)
	}
}

func snapProjectesArgs(pd, argsJSON string) string {
	seg1, seg2, ok := projectesTail(pd)
	if !ok || !strings.Contains(strings.ToLower(argsJSON), strings.ToLower(seg2)) {
		return argsJSON
	}
	var m map[string]any
	dec := json.NewDecoder(strings.NewReader(argsJSON))
	dec.UseNumber()
	if dec.Decode(&m) != nil || m == nil {
		return argsJSON
	}
	changed := false
	for _, k := range snapPathKeys {
		if v, ok := m[k].(string); ok {
			if nv := snapProjectesPath(pd, seg1, seg2, v); nv != v {
				m[k], changed = nv, true
			}
		}
	}
	for _, k := range snapTextKeys {
		if v, ok := m[k].(string); ok {
			if nv := snapProjectesText(pd, seg1, seg2, v); nv != v {
				m[k], changed = nv, true
			}
		}
	}
	if !changed {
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

// projectesTail: les dues últimes peces de la carpeta de projectes
// («gregal», «projectes»). Amb menys de tres peces (D:/feina) no es corregeix
// res: el final seria massa comú per reconèixer-lo.
func projectesTail(pd string) (string, string, bool) {
	parts := strings.Split(strings.Trim(filepath.ToSlash(pd), "/"), "/")
	if len(parts) < 3 {
		return "", "", false
	}
	return parts[len(parts)-2], parts[len(parts)-1], true
}

// snapProjectesPath corregeix un camí sol.
func snapProjectesPath(pd, seg1, seg2, p string) string {
	s := strings.TrimSpace(p)
	if !tools.IsRooted(s) {
		return p
	}
	ps := filepath.ToSlash(s)
	low := strings.ToLower(ps)
	tail := strings.ToLower("/" + seg1 + "/" + seg2)
	end := -1
	if i := strings.Index(low, tail+"/"); i >= 0 {
		end = i + len(tail)
	} else if strings.HasSuffix(low, tail) {
		end = len(ps)
	}
	if end < 0 {
		return p
	}
	fixed, ok := snapProjectesRoot(pd, ps[:end])
	if !ok {
		return p
	}
	out := fixed + ps[end:]
	if strings.Contains(s, `\`) {
		out = filepath.FromSlash(out)
	}
	return out
}

// snapProjectesRoot: si written és la carpeta de projectes mal copiada, la
// bona (amb barres /).
func snapProjectesRoot(pd, written string) (string, bool) {
	native := tools.GitBashDrive(written)
	if agent.InsideProject(pd, native) {
		return "", false
	}
	if _, err := os.Stat(filepath.FromSlash(native)); err == nil {
		return "", false
	}
	return filepath.ToSlash(pd), true
}

// snapProjectesText corregeix els camins absoluts d'una ordre (cd «…», node «…»).
// Un camí comença al principi, després d'un espai, d'unes cometes, d'un «=» o
// d'un parèntesi: «foo/gregal/projectes» relatiu no és cap camí absolut.
func snapProjectesText(pd, seg1, seg2, cmd string) string {
	re := regexp.MustCompile(`(?i)(?:^|[\s"'=(])((?:[A-Za-z]:)?[\\/][^\s"'<>|;&]*?[\\/]` + regexp.QuoteMeta(seg1) + `[\\/]` + regexp.QuoteMeta(seg2) + `)(?:[\\/"'\s;&|)]|$)`)
	locs := re.FindAllStringSubmatchIndex(cmd, -1)
	if locs == nil {
		return cmd
	}
	out := cmd
	for i := len(locs) - 1; i >= 0; i-- {
		a, b := locs[i][2], locs[i][3]
		written := cmd[a:b]
		fixed, ok := snapProjectesRoot(pd, filepath.ToSlash(written))
		if !ok {
			continue
		}
		if strings.Contains(written, `\`) {
			fixed = strings.ReplaceAll(fixed, "/", `\`)
		}
		out = out[:a] + fixed + out[b:]
	}
	return out
}
