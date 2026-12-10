package llm

import (
	"encoding/json"
	"fmt"
	"testing"
)

var tcSpecs = []ToolSpec{
	{Name: "read", Parameters: map[string]any{"type": "object", "properties": map[string]any{
		"path": map[string]any{"type": "string"}, "offset": map[string]any{"type": "integer"}}}},
	{Name: "bash", Parameters: map[string]any{"type": "object", "properties": map[string]any{
		"command": map[string]any{"type": "string"}}}},
	{Name: "office_edit", Parameters: map[string]any{"type": "object", "properties": map[string]any{
		"track": map[string]any{"type": "boolean"}, "shapes": map[string]any{"type": "object"}}}},
}

func args(t *testing.T, tc ToolCall) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(tc.Function.Arguments), &m); err != nil {
		t.Fatalf("arguments invàlids %q: %v", tc.Function.Arguments, err)
	}
	return m
}

func TestRecoverHermesCall(t *testing.T) {
	text, calls := RecoverCalls("Ho llegeixo.\n<tool_call>\n{\"name\": \"read\", \"arguments\": {\"path\": \"a.go\", \"offset\": \"20\"}}\n</tool_call>", nil, tcSpecs)
	if len(calls) != 1 || calls[0].Function.Name != "read" {
		t.Fatalf("calls=%+v", calls)
	}
	a := args(t, calls[0])
	if a["path"] != "a.go" || a["offset"] != 20.0 {
		t.Fatalf("args=%v", a)
	}
	if text != "Ho llegeixo." {
		t.Fatalf("text=%q", text)
	}
}

func TestRecoverBareJSONOnlyWhenWholeMessage(t *testing.T) {
	_, calls := RecoverCalls(`{"name":"read","arguments":{"path":"x.md",}}`, nil, tcSpecs)
	if len(calls) != 1 || args(t, calls[0])["path"] != "x.md" {
		t.Fatalf("calls=%+v", calls)
	}
	// Dins d'una explicació no és una crida.
	text, calls := RecoverCalls("Per exemple: {\"name\":\"read\",\"arguments\":{}} fa una lectura.", nil, tcSpecs)
	if len(calls) != 0 || text == "" {
		t.Fatalf("no s'havia de convertir: %+v", calls)
	}
}

func TestUnknownToolIsNotExecuted(t *testing.T) {
	in := "<tool_call>{\"name\": \"rm_rf\", \"arguments\": {}}</tool_call>"
	text, calls := RecoverCalls(in, nil, tcSpecs)
	if len(calls) != 0 || text != in {
		t.Fatalf("una eina no oferta no es pot cridar: %+v", calls)
	}
	// Sense eines a la petició, mai.
	if _, calls := RecoverCalls("<tool_call>{\"name\": \"read\", \"arguments\": {}}</tool_call>", nil, nil); len(calls) != 0 {
		t.Fatal("sense specs no hi ha crides")
	}
}

func TestRepairNativeArguments(t *testing.T) {
	tc := ToolCall{Type: "function"}
	tc.Function.Name = "office_edit"
	tc.Function.Arguments = `{"track": "true", "shapes": "{\"title\": \"Hola\"}",}`
	out := RepairCalls([]ToolCall{tc}, tcSpecs)
	a := args(t, out[0])
	if a["track"] != true {
		t.Fatalf("track=%v", a["track"])
	}
	if sh, ok := a["shapes"].(map[string]any); !ok || sh["title"] != "Hola" {
		t.Fatalf("shapes=%v", a["shapes"])
	}
}

var paramText = map[string]any{"type": "string"}

// arnesSpecs són les eines de fitxers i shell amb l'esquema que tenen a
// Gregal (internal/agent/specs.go).
var arnesSpecs = []ToolSpec{
	{Name: "read", Parameters: map[string]any{"type": "object", "properties": map[string]any{"path": paramText, "offset": map[string]any{"type": "integer"}}}},
	{Name: "write", Parameters: map[string]any{"type": "object", "properties": map[string]any{"path": paramText, "content": paramText}}},
	{Name: "edit", Parameters: map[string]any{"type": "object", "properties": map[string]any{"path": paramText, "old_string": paramText, "new_string": paramText}}},
	{Name: "bash", Parameters: map[string]any{"type": "object", "properties": map[string]any{"command": paramText}}},
	{Name: "grep", Parameters: map[string]any{"type": "object", "properties": map[string]any{"pattern": paramText, "dir": paramText, "include": paramText}}},
	{Name: "glob", Parameters: map[string]any{"type": "object", "properties": map[string]any{"pattern": paramText, "dir": paramText}}},
	{Name: "web_search", Parameters: map[string]any{"type": "object", "properties": map[string]any{"query": paramText}}},
	{Name: "web_fetch", Parameters: map[string]any{"type": "object", "properties": map[string]any{"url": paramText}}},
}

// Un model entrenat amb un altre arnès crida l'eina amb el nom que té allà:
// abans la crida moria amb «eina desconeguda».
func TestNomsDEinaDAltresArnesos(t *testing.T) {
	for nom, vol := range map[string]string{
		"read_file": "read", "view": "read", "view_file": "read", "cat": "read",
		"write_file": "write", "create_file": "write",
		"str_replace": "edit", "str_replace_editor": "edit", "edit_file": "edit", "replace_in_file": "edit",
		"shell": "bash", "run_command": "bash", "execute": "bash", "execute_command": "bash", "run_shell_command": "bash", "terminal": "bash",
		"search": "grep", "search_files": "grep", "grep_search": "grep",
		"list_files": "glob", "list_dir": "glob", "ls": "glob", "find_files": "glob",
		"search_web": "web_search", "fetch_url": "web_fetch",
		// El mateix nom amb una altra grafia.
		"Read": "read", "Bash": "bash", "WebFetch": "web_fetch", "web-search": "web_search", "readFile": "read",
		// Els nostres no es toquen.
		"read": "read", "glob": "glob",
		// Ni els que no sabem què són.
		"rm_rf": "rm_rf", "": "",
	} {
		if got := RepairCalls(crida(nom, `{}`), arnesSpecs)[0].Function.Name; got != vol {
			t.Errorf("%q → %q, volia %q", nom, got, vol)
		}
	}
}

// L'àlies només val si el nom cridat NO s'ha ofert i el de destí SÍ.
func TestNomDEinaNomesSiElDestiSHaOfert(t *testing.T) {
	// Sense read a la petició, read_file no es converteix en res.
	if got := RepairCalls(crida("read_file", `{"path":"a.go"}`), tcSpecs[1:])[0].Function.Name; got != "read_file" {
		t.Errorf("sense l'eina de destí el nom no es toca: %q", got)
	}
	if got := RepairCalls(crida("read_file", `{"path":"a.go"}`), nil)[0].Function.Name; got != "read_file" {
		t.Errorf("sense eines el nom no es toca: %q", got)
	}
	// Una eina oferta que es diu com un àlies (un MCP «search») és ella.
	specs := append([]ToolSpec{{Name: "search", Parameters: map[string]any{"type": "object", "properties": map[string]any{"query": paramText}}}}, arnesSpecs...)
	c := RepairCalls(crida("search", `{"query":"x"}`), specs)[0]
	if c.Function.Name != "search" || args(t, c)["query"] != "x" {
		t.Errorf("una eina oferta no es renombra: %+v", c)
	}
	// Dues eines que només es distingeixen per la grafia: no s'endevina.
	dues := []ToolSpec{{Name: "web_fetch"}, {Name: "webfetch"}}
	if got := RepairCalls(crida("WebFetch", `{}`), dues)[0].Function.Name; got != "WebFetch" {
		t.Errorf("amb dos candidats el nom no es toca: %q", got)
	}
}

// Amb el nom arreglat, els arguments de l'altre arnès també han d'arribar
// amb el nom que l'eina espera.
func TestNomsDEinaAmbElsSeusArguments(t *testing.T) {
	for _, c := range []struct {
		nom, args, vol string
		claus          map[string]any
	}{
		{"read_file", `{"file_path":"a.go","offset":"3"}`, "read", map[string]any{"path": "a.go", "offset": 3.0}},
		{"view", `{"path":"a.go"}`, "read", map[string]any{"path": "a.go"}},
		{"create_file", `{"path":"a.go","file_text":"x"}`, "write", map[string]any{"path": "a.go", "content": "x"}},
		{"str_replace", `{"path":"a.go","old_str":"x","new_str":"y"}`, "edit", map[string]any{"path": "a.go", "old_string": "x", "new_string": "y"}},
		{"run_command", `{"cmd":"ls"}`, "bash", map[string]any{"command": "ls"}},
		{"run_shell_command", `{"command":"ls"}`, "bash", map[string]any{"command": "ls"}},
		{"grep_search", `{"query":"TODO","path":"internal"}`, "grep", map[string]any{"pattern": "TODO", "dir": "internal"}},
		{"search_files", `{"path":"src","regex":"a|b","file_pattern":"*.go"}`, "grep", map[string]any{"dir": "src", "pattern": "a|b", "include": "*.go"}},
		{"Grep", `{"pattern":"x","path":"src","glob":"*.go"}`, "grep", map[string]any{"pattern": "x", "dir": "src", "include": "*.go"}},
		{"find_files", `{"pattern":"*.go"}`, "glob", map[string]any{"pattern": "*.go"}},
		// Un llistat no porta patró: tota la carpeta.
		{"ls", `{"path":"src"}`, "glob", map[string]any{"dir": "src", "pattern": "*"}},
		{"list_files", `{}`, "glob", map[string]any{"pattern": "*"}},
		{"list_dir", `{"directory":"a","pattern":"*.md"}`, "glob", map[string]any{"dir": "a", "pattern": "*.md"}},
	} {
		out := RepairCalls(crida(c.nom, c.args), arnesSpecs)[0]
		got := args(t, out)
		if out.Function.Name != c.vol || len(got) != len(c.claus) {
			t.Errorf("%s %s → %s %v", c.nom, c.args, out.Function.Name, got)
			continue
		}
		for k, v := range c.claus {
			if got[k] != v {
				t.Errorf("%s %s → %s %v (volia %s=%v)", c.nom, c.args, out.Function.Name, got, k, v)
			}
		}
	}
	// Un glob de debò sense patró no se n'inventa cap: l'eina dirà què falta.
	if got := args(t, RepairCalls(crida("glob", `{"dir":"src"}`), arnesSpecs)[0]); got["pattern"] != nil {
		t.Errorf("només els àlies de llistat reben patró: %v", got)
	}
}

// Cada àlies porta a una sola eina, i cap àlies no és el nom d'una altra.
func TestAliesDEinaSenseAmbiguitat(t *testing.T) {
	de := map[string]string{}
	for eina, alies := range aliesEines {
		for _, a := range alies {
			if a != normClau(a) {
				t.Errorf("%q ha d'anar normalitzat", a)
			}
			if altra, ja := de[a]; ja {
				t.Errorf("%q surt a %s i a %s", a, altra, eina)
			}
			de[a] = eina
		}
	}
	for eina := range aliesEines {
		if altra, ja := de[normClau(eina)]; ja {
			t.Errorf("%s és una eina i també un àlies de %s", eina, altra)
		}
	}
	for a := range aliesLlistat {
		if de[a] != "glob" {
			t.Errorf("%q és un llistat però no és àlies de glob", a)
		}
	}
}

// Les crides escrites al text passen pel mateix: el nom d'un altre arnès
// es recupera si l'eina de destí s'ha ofert.
func TestRecoverTextCallAmbNomDUnAltreArnes(t *testing.T) {
	text, calls := RecoverCalls(`<tool_call>{"name": "read_file", "arguments": {"file_path": "a.go"}}</tool_call>`, nil, tcSpecs)
	if len(calls) != 1 || calls[0].Function.Name != "read" || args(t, calls[0])["path"] != "a.go" || text != "" {
		t.Fatalf("text=%q calls=%+v", text, calls)
	}
}

// Ids buits o repetits dins d'una resposta reben un id propi; els altres
// queden com venien.
func TestRepairCallsIDsUnics(t *testing.T) {
	fes := func(id string) ToolCall {
		c := crida("read", `{"path":"a.go"}`)[0]
		c.ID = id
		return c
	}
	out := RepairCalls([]ToolCall{fes(""), fes("c1"), fes(""), fes("c1"), fes("c2")}, tcSpecs)
	vist := map[string]bool{}
	for _, c := range out {
		if c.ID == "" || vist[c.ID] {
			t.Fatalf("id buit o repetit: %+v", out)
		}
		vist[c.ID] = true
	}
	if out[1].ID != "c1" || out[4].ID != "c2" {
		t.Fatalf("els ids bons no es toquen: %+v", out)
	}
	// Un id sintètic no pot coincidir amb un que el servidor envia després.
	seguent := fmt.Sprintf("call_%d", comptadorID.Load()+1)
	out = RepairCalls([]ToolCall{fes(""), fes(seguent)}, tcSpecs)
	if out[0].ID == "" || out[0].ID == seguent || out[1].ID != seguent {
		t.Fatalf("xoc amb un id del servidor: %+v", out)
	}
}
