package llm

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
)

// Crides d'eina escrites com a text (models locals).
//
// Molts models oberts, quan la plantilla de xat del servidor no tradueix
// la seva sintaxi a tool_calls (llama.cpp sense --jinja, plantilles
// «Generic», proxies), escriuen la crida dins del contingut:
//
//	Hermes/Qwen2.5:  <tool_call>{"name": "read", "arguments": {"path": "a.go"}}</tool_call>
//	Qwen3-Coder:     <tool_call><function=read><parameter=path>a.go</parameter></function></tool_call>
//	JSON pelat:      {"name": "read", "arguments": {"path": "a.go"}}
//
// Abans es treien del text i es demanava al model que ho repetís, cosa que
// en local costa un torn sencer (un altre prefill). Ara es converteixen en
// ToolCall normals, igual que el DSML de DeepSeek: passen per la mateixa
// política, permisos i aprovacions que qualsevol crida estructurada. Només
// s'accepten noms d'eines que s'han ofert en aquesta petició.

var (
	hermesBlock = regexp.MustCompile(`(?s)<tool_call>\s*(.*?)\s*(?:</tool_call>|$)`)
	qwenFunc    = regexp.MustCompile(`(?s)<function\s*=\s*([\w.\-]+)\s*>(.*?)(?:</function>|$)`)
	qwenParam   = regexp.MustCompile(`(?s)<parameter\s*=\s*([\w.\-]+)\s*>\n?(.*?)\n?</parameter>`)
	jsonFence   = regexp.MustCompile("(?s)^\\s*```(?:json)?\\s*(\\{.*\\})\\s*```\\s*$")
)

// RecoverCalls aplica totes les recuperacions a una resposta: DSML, crides
// en text (si s'han ofert eines) i reparació d'arguments.
func RecoverCalls(text string, calls []ToolCall, specs []ToolSpec) (string, []ToolCall) {
	if len(calls) == 0 && hasDSML(text) {
		text, calls = parseDSML(text)
	}
	if len(calls) == 0 && len(specs) > 0 {
		text, calls = parseTextCalls(text, specs)
	}
	return text, RepairCalls(calls, specs)
}

func specByName(specs []ToolSpec) map[string]ToolSpec {
	m := make(map[string]ToolSpec, len(specs))
	for _, s := range specs {
		m[s.Name] = s
	}
	return m
}

// parseTextCalls extreu crides escrites en text. Torna el text net i les
// crides; si no n'hi ha cap de vàlida, el text queda intacte.
func parseTextCalls(text string, specs []ToolSpec) (string, []ToolCall) {
	known := specByName(specs)
	var calls []ToolCall
	add := func(name string, args map[string]any) {
		name = nomOfert(name, known)
		if _, ok := known[name]; !ok {
			return
		}
		raw, _ := json.Marshal(args)
		tc := ToolCall{ID: idSintetic("txt"), Type: "function"}
		tc.Function.Name = name
		tc.Function.Arguments = string(raw)
		calls = append(calls, tc)
	}
	clean := text
	if strings.Contains(text, "<tool_call>") || strings.Contains(text, "<function=") || strings.Contains(text, "<function =") {
		bodies := []string{}
		for _, m := range hermesBlock.FindAllStringSubmatch(text, -1) {
			bodies = append(bodies, m[1])
		}
		if len(bodies) == 0 {
			bodies = []string{text}
		}
		for _, body := range bodies {
			if fs := qwenFunc.FindAllStringSubmatch(body, -1); len(fs) > 0 {
				for _, f := range fs {
					// Paràmetre obert i no tancat: la resposta es va tallar
					// (max_tokens) i la crida executaria amb arguments que
					// falten (un write sense content). Millor no recuperar-la.
					if strings.LastIndex(f[2], "<parameter") > strings.LastIndex(f[2], "</parameter>") {
						continue
					}
					args := map[string]any{}
					ps := qwenParam.FindAllStringSubmatch(f[2], -1)
					for _, p := range ps {
						args[p[1]] = paramValue(p[2])
					}
					// Estil Llama 3.1: <function=read>{"path":"a.go"}</function>.
					if len(ps) == 0 {
						if obj, ok := jsonObjecte(f[2]); ok {
							args = obj
						}
					}
					add(f[1], args)
				}
				continue
			}
			if name, args, ok := jsonCall(body); ok {
				add(name, args)
			}
		}
		if len(calls) > 0 {
			clean = hermesBlock.ReplaceAllString(clean, "")
			clean = qwenFunc.ReplaceAllString(clean, "")
		}
	} else if name, args, ok := jsonCall(text); ok {
		// JSON pelat: només si és TOT el missatge (no un exemple dins d'una
		// explicació).
		add(name, args)
		if len(calls) > 0 {
			clean = ""
		}
	}
	if len(calls) == 0 {
		return text, nil
	}
	return strings.TrimSpace(clean), calls
}

// comptadorID fa els ids sintètics únics per procés: reiniciats a cada
// resposta es repetien entre passos d'una mateixa conversa, i la neteja de
// l'historial va per id.
var comptadorID atomic.Int64

func idSintetic(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, comptadorID.Add(1))
}

// idsUnics dona un id propi a cada crida que arriba sense, o amb un que una
// altra crida de la mateixa resposta ja porta. Hi ha servidors que envien
// l'id buit (o el mateix per a totes), i qui executa les crides i neteja
// l'historial les desa per id: dues crides amb el mateix id es trepitgen i
// el resultat d'una acaba adjudicat a l'altra. L'id nou («call_N») surt del
// mateix comptador de procés que els altres sintètics i ja no canvia: és el
// que torna la resposta i el que portarà el missatge de l'eina.
func idsUnics(calls []ToolCall) {
	vistos := make(map[string]bool, len(calls))
	for _, c := range calls {
		vistos[c.ID] = true
	}
	posats := make(map[string]bool, len(calls))
	for i := range calls {
		id := calls[i].ID
		if id != "" && !posats[id] {
			posats[id] = true
			continue
		}
		for id == "" || vistos[id] {
			id = fmt.Sprintf("call_%d", comptadorID.Add(1))
		}
		vistos[id], posats[id] = true, true
		calls[i].ID = id
	}
}

// jsonObjecte llegeix s com un objecte JSON (reparant-lo amb fixJSON si cal).
func jsonObjecte(s string) (map[string]any, bool) {
	t := strings.TrimSpace(s)
	if !strings.HasPrefix(t, "{") {
		return nil, false
	}
	var obj map[string]any
	if json.Unmarshal([]byte(t), &obj) != nil {
		if json.Unmarshal([]byte(fixJSON(t)), &obj) != nil {
			return nil, false
		}
	}
	return obj, obj != nil
}

// paramValue: els paràmetres XML són text; objectes, llistes i booleans en
// JSON es descodifiquen. Els números es deixen com a text: RepairCalls els
// converteix si l'esquema diu que ho són (un «007» pot ser un codi).
func paramValue(s string) any {
	t := strings.TrimSpace(s)
	if strings.HasPrefix(t, "{") || strings.HasPrefix(t, "[") || t == "true" || t == "false" {
		var v any
		if json.Unmarshal([]byte(t), &v) == nil {
			return v
		}
	}
	return s
}

// jsonCall interpreta {"name": …, "arguments"|"parameters"|"input": {…}}.
func jsonCall(s string) (string, map[string]any, bool) {
	t := strings.TrimSpace(s)
	if m := jsonFence.FindStringSubmatch(t); m != nil {
		t = m[1]
	}
	if !strings.HasPrefix(t, "{") || !strings.HasSuffix(t, "}") {
		return "", nil, false
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(t), &obj); err != nil {
		fixed := fixJSON(t)
		if json.Unmarshal([]byte(fixed), &obj) != nil {
			return "", nil, false
		}
	}
	name, _ := obj["name"].(string)
	if name == "" {
		if fn, ok := obj["function"].(map[string]any); ok {
			name, _ = fn["name"].(string)
			obj = fn
		}
	}
	if name == "" {
		return "", nil, false
	}
	for _, k := range []string{"arguments", "parameters", "input", "args"} {
		switch a := obj[k].(type) {
		case map[string]any:
			return name, a, true
		case string:
			var m map[string]any
			if json.Unmarshal([]byte(a), &m) == nil {
				return name, m, true
			}
		}
	}
	return name, map[string]any{}, true
}

// ---------- reparació d'arguments ----------

var trailingComma = regexp.MustCompile(`,\s*([}\]])`)

// fixJSON arregla els errors típics dels models: blocs de codi, comes
// finals i text abans o després de l'objecte.
func fixJSON(s string) string {
	t := strings.TrimSpace(s)
	if m := jsonFence.FindStringSubmatch(t); m != nil {
		t = m[1]
	}
	if i := strings.Index(t, "{"); i > 0 {
		t = t[i:]
	}
	if j := strings.LastIndex(t, "}"); j >= 0 && j < len(t)-1 {
		t = t[:j+1]
	}
	return trailingComma.ReplaceAllString(t, "$1")
}

// RepairCalls corregeix arguments que el model ha codificat malament quan
// l'esquema deixa clara la intenció: JSON amb comes finals, objectes o
// llistes passats com a cadena, «"20"» per a un enter, «"false"» per a un
// booleà. Un argument que no es pot entendre es deixa tal qual (l'eina
// donarà un error útil). També posa al seu nom una eina cridada amb el nom
// que té en un altre arnès (nomOfert) i dona un id a les crides que no en
// porten o el repeteixen (idsUnics).
func RepairCalls(calls []ToolCall, specs []ToolSpec) []ToolCall {
	if len(calls) == 0 {
		return calls
	}
	idsUnics(calls)
	known := specByName(specs)
	for i := range calls {
		cridat := calls[i].Function.Name
		calls[i].Function.Name = nomOfert(cridat, known)
		raw := strings.TrimSpace(calls[i].Function.Arguments)
		var args map[string]any
		if json.Unmarshal([]byte(raw), &args) != nil {
			fixed := fixJSON(raw)
			if json.Unmarshal([]byte(fixed), &args) != nil {
				continue
			}
		}
		spec, ok := known[calls[i].Function.Name]
		changed := false
		if ok {
			changed = renombraAlies(args, spec.Parameters)
			props, _ := spec.Parameters["properties"].(map[string]any)
			// «ls» o «list_files» no porten patró: llisten la carpeta sencera.
			if _, te := args["pattern"]; !te && props["pattern"] != nil && cridat != spec.Name && aliesLlistat[normClau(cridat)] {
				args["pattern"] = "*"
				changed = true
			}
			for k, v := range args {
				p, _ := props[k].(map[string]any)
				if p == nil {
					continue
				}
				if nv, ok := coerce(v, p["type"]); ok {
					args[k] = nv
					changed = true
				}
			}
		}
		if changed || !json.Valid([]byte(raw)) {
			b, _ := json.Marshal(args)
			calls[i].Function.Arguments = string(b)
		}
	}
	return calls
}

// aliesArgs són els noms que els models donen als paràmetres, apresos
// d'altres arnesos: Claude Code (file_path, old_string), opencode
// (filePath, oldString), els editors str_replace (old_str), i el patch del
// mateix Gregal (old/new dins d'edits). Al banc, deepseek-v4.1-flash va
// cridar edit amb {"old": …, "new": …} i l'eina, que no els veia, va
// respondre dos cops «són iguals»: tres passos perduts en una tasca de cinc.
// Les claus es comparen normalitzades (minúscules, sense _ ni -), així que
// oldString, old_string i OLD-STRING són la mateixa.
var aliesArgs = map[string][]string{
	"path":        {"filepath", "file", "filename", "pathtofile", "targetfile", "filetoread", "absolutepath"},
	"dir":         {"path", "directory", "folder", "searchpath", "dirpath"},
	"pattern":     {"query", "regex", "searchterm", "globpattern"},
	"include":     {"glob", "filepattern", "includepattern"},
	"old_string":  {"old", "oldstr", "oldtext", "search", "find", "original"},
	"new_string":  {"new", "newstr", "newtext", "replace", "replacement"},
	"old":         {"oldstring", "oldstr", "oldtext", "search", "find", "original"},
	"new":         {"newstring", "newstr", "newtext", "replace", "replacement"},
	"content":     {"contents", "text", "filetext", "filecontent", "body", "data"},
	"command":     {"cmd", "script", "shellcommand"},
	"replace_all": {"replaceall", "all", "global"},
}

// aliesEines són els noms que tenen les nostres eines en altres arnesos
// (Claude Code, Cline, Cursor, Gemini CLI, els editors str_replace): un model
// entrenat amb ells crida «read_file» o «run_command» encara que la petició
// només ofereixi read i bash, i la crida moria amb «eina desconeguda» tot i
// ser evident què volia. Els noms van normalitzats com a aliesArgs
// (minúscules, sense _ ni -): «ReadFile», «read_file» i «read-file» són el
// mateix. Cada àlies surt en una sola llista.
var aliesEines = map[string][]string{
	"read":       {"readfile", "view", "viewfile", "cat"},
	"write":      {"writefile", "createfile", "writetofile"},
	"edit":       {"strreplace", "strreplaceeditor", "editfile", "replaceinfile"},
	"bash":       {"shell", "runcommand", "execute", "executecommand", "runshellcommand", "terminal", "runterminalcmd"},
	"grep":       {"search", "searchfiles", "grepsearch", "searchfilecontent"},
	"glob":       {"listfiles", "listdir", "ls", "findfiles", "listdirectory"},
	"web_search": {"searchweb", "googlewebsearch"},
	"web_fetch":  {"fetch", "fetchurl"},
}

// aliesLlistat són els àlies de glob que llisten una carpeta sense patró.
var aliesLlistat = map[string]bool{"listfiles": true, "listdir": true, "ls": true, "listdirectory": true}

// nomOfert torna el nom d'eina que s'ha ofert en aquesta petició per a un
// nom que no s'hi ha ofert: el mateix nom amb una altra grafia («Read»,
// «WebFetch») o un àlies conegut d'un altre arnès (aliesEines). Un nom que
// ja s'ha ofert no es toca mai, i si l'eina de destí no s'ha ofert (o n'hi
// ha dues que hi casen) el nom es deixa tal qual: no s'executa res que la
// petició no portés.
func nomOfert(name string, known map[string]ToolSpec) string {
	if _, ofert := known[name]; ofert || name == "" || len(known) == 0 {
		return name
	}
	n := normClau(name)
	desti := ""
	for k := range known {
		if normClau(k) == n {
			if desti != "" { // dos candidats: millor no endevinar
				return name
			}
			desti = k
		}
	}
	if desti != "" {
		return desti
	}
	for eina, alies := range aliesEines {
		if _, ofert := known[eina]; !ofert {
			continue
		}
		for _, a := range alies {
			if a == n {
				return eina
			}
		}
	}
	return name
}

func normClau(k string) string {
	return strings.NewReplacer("_", "", "-", "", " ", "").Replace(strings.ToLower(k))
}

// renombraAlies posa al seu nom les claus que l'esquema no coneix quan
// corresponen, sense ambigüitat, a un paràmetre que falta. També entra a
// les llistes d'objectes (les edicions de patch). Una clau que l'esquema ja
// coneix no es toca mai, i si l'objectiu ja hi és, l'àlies es deixa estar.
func renombraAlies(args map[string]any, schema map[string]any) bool {
	props, _ := schema["properties"].(map[string]any)
	if len(props) == 0 {
		return false
	}
	changed := false
	for k, v := range args {
		if _, conegut := props[k]; conegut {
			continue
		}
		nk := normClau(k)
		desti := ""
		for p := range props {
			if _, hiEs := args[p]; hiEs {
				continue
			}
			casa := normClau(p) == nk
			for _, a := range aliesArgs[p] {
				casa = casa || a == nk
			}
			if casa {
				if desti != "" { // dos candidats: millor no endevinar
					desti = ""
					break
				}
				desti = p
			}
		}
		if desti != "" {
			args[desti] = v
			delete(args, k)
			changed = true
		}
	}
	for k, v := range args {
		p, _ := props[k].(map[string]any)
		items, _ := p["items"].(map[string]any)
		llista, _ := v.([]any)
		if items == nil || llista == nil {
			continue
		}
		for _, el := range llista {
			if obj, ok := el.(map[string]any); ok && renombraAlies(obj, items) {
				changed = true
			}
		}
	}
	return changed
}

func coerce(v any, typ any) (any, bool) {
	t, _ := typ.(string)
	s, isStr := v.(string)
	switch t {
	case "integer", "number":
		if isStr {
			if n, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err == nil {
				return n, true
			}
		}
	case "boolean":
		if isStr {
			switch strings.ToLower(strings.TrimSpace(s)) {
			case "true", "yes", "1":
				return true, true
			case "false", "no", "0":
				return false, true
			}
		}
	case "object", "array":
		if isStr {
			var x any
			if json.Unmarshal([]byte(strings.TrimSpace(s)), &x) == nil {
				switch x.(type) {
				case map[string]any:
					if t == "object" {
						return x, true
					}
				case []any:
					if t == "array" {
						return x, true
					}
				}
			}
		}
	case "string":
		switch x := v.(type) {
		case float64:
			return strconv.FormatFloat(x, 'f', -1, 64), true
		case bool:
			return strconv.FormatBool(x), true
		}
	}
	return nil, false
}

// FixJSON és fixJSON per a altres paquets (specs JSON que escriuen els
// models: blocs de codi, comes finals, text al voltant).
func FixJSON(s string) string { return fixJSON(s) }
