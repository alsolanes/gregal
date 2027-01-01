package web

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"

	"gregal/internal/llm"
)

// Eines diferides. Cada pas d'un torn envia l'esquema de les 54 eines
// (uns 13.000 tokens) encara que la majoria de torns només cerquin al web o
// llegeixin un fitxer, i en un model local això són minuts de prefill. Com a
// Claude Code, el model només porta completes les eines de cada dia; de la
// resta veu el nom i una línia (a la descripció de load_tool) i en demana
// l'esquema quan el necessita. La llista d'eines no canvia durant el torn,
// així el servidor local pot reaprofitar el prefix.

const loadToolName = "load_tool"

// windCoreTools són les que sempre porten l'esquema complet. patch hi és
// perquè els models l'usen per editar tant com edit: diferida, la primera
// edició de cada feina canviava la llista d'eines i trencava la caché.
var windCoreTools = map[string]bool{
	"web_search": true, "web_fetch": true, "web_images": true, "read": true, "write": true,
	"edit": true, "patch": true, "glob": true, "grep": true, "bash": true, "bash_output": true, "bash_kill": true,
	"question": true, "secret": true, "todowrite": true, "todoread": true,
	"remind": true, "memory": true, "send_file": true, "skill": true, "wind": true, "calaix": true, loadToolName: true,
}

// windCompactCoreTools és el conjunt mínim per a models locals compactes
// (Mistral 5 Nano): les eines que un vent necessita en un torn normal; la
// resta queden darrere de load_tool amb una línia cada una.
var windCompactCoreTools = map[string]bool{
	"web_search": true, "web_fetch": true, "read": true, "write": true,
	"edit": true, "patch": true, "glob": true, "grep": true, "bash": true,
	"question": true, loadToolName: true,
}

// windDeferTools diu si els vents difereixen les eines (per defecte sí;
// GREGAL_WIND_ALL_TOOLS=1 les torna a enviar totes, per comparar o desfer-ho).
func windDeferTools() bool { return os.Getenv("GREGAL_WIND_ALL_TOOLS") != "1" }

// firstSentence retalla una descripció a la primera frase, com a molt n lletres.
func firstSentence(d string, n int) string {
	d = strings.Join(strings.Fields(d), " ")
	if i := strings.Index(d, ". "); i > 0 && i < n {
		return d[:i+1]
	}
	r := []rune(d)
	if len(r) > n {
		return string(r[:n]) + "…"
	}
	return d
}

// deferWindSpecs separa les eines: les de cada dia completes (més load_tool,
// que descriu la resta en una línia cada una) i les diferides, per nom. Amb
// compact=true es queda només amb el nucli mínim per a models locals.
func deferWindSpecs(all []llm.ToolSpec, compact ...bool) (active []llm.ToolSpec, deferred map[string]llm.ToolSpec) {
	core := windCoreTools
	if len(compact) > 0 && compact[0] {
		core = windCompactCoreTools
	}
	return deferSpecs(all, func(name string) bool { return core[name] })
}

func deferSpecs(all []llm.ToolSpec, core func(string) bool) (active []llm.ToolSpec, deferred map[string]llm.ToolSpec) {
	return splitToolMenu(all, core, false)
}

func splitToolMenu(all []llm.ToolSpec, core func(string) bool, namesOnly bool) (active []llm.ToolSpec, deferred map[string]llm.ToolSpec) {
	deferred = map[string]llm.ToolSpec{}
	var names []string
	for _, t := range all {
		if core(t.Name) {
			active = append(active, t)
			continue
		}
		deferred[t.Name] = t
		names = append(names, t.Name)
	}
	if len(deferred) == 0 {
		return all, nil
	}
	sort.Strings(names)
	var b strings.Builder
	if namesOnly {
		b.WriteString("Load tools by names or search descriptions by intent with query. Load all needed tools together, then call them. Available: ")
		b.WriteString(strings.Join(names, ", "))
	} else {
		b.WriteString("Load extra tools before calling them. Use names for known tools or query for an intent. Available tools:\n")
		for _, n := range names {
			fmt.Fprintf(&b, "- %s: %s\n", n, firstSentence(deferred[n].Description, 110))
		}
	}
	active = append(active, llm.ToolSpec{
		Name:        loadToolName,
		Description: strings.TrimRight(b.String(), "\n"),
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"names": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "Names of the tools to load, from the list in this tool's description",
				},
				"query": map[string]any{
					"type":        "string",
					"description": "What you want to do, in a few words (e.g. \"spreadsheet\", \"browser\", \"github issue\"). Returns the tools that match, with their parameters",
				},
			},
		},
	})
	return active, deferred
}

// windToolLoader recorda quines eines diferides ja s'han carregat en aquest torn.
type windToolLoader struct {
	mu       sync.Mutex
	deferred map[string]llm.ToolSpec
	loaded   map[string]bool
	active   map[string]bool // actual base menu after the current turn’s policy gates
	project  string          // deferred workspace guidance for ordinary chats
	extra    []llm.ToolSpec  // carregades: entren a la llista d'eines del pas següent
}

func newWindToolLoader(deferred map[string]llm.ToolSpec) *windToolLoader {
	return &windToolLoader{deferred: deferred, loaded: map[string]bool{}, active: windCoreTools}
}

func definitionOf(t llm.ToolSpec) string {
	b, _ := json.Marshal(map[string]any{"name": t.Name, "description": t.Description, "parameters": t.Parameters})
	return string(b)
}

// Load torna les definicions demanades i les marca com a carregades.
func (l *windToolLoader) Load(argsJSON string) string {
	var in struct {
		Names []string `json:"names"`
		Name  string   `json:"name"`
		Query string   `json:"query"`
	}
	_ = json.Unmarshal([]byte(argsJSON), &in)
	if in.Name != "" {
		in.Names = append(in.Names, in.Name)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	// Per intenció: el model sap què vol fer encara que no reconegui el nom de
	// l'eina («spreadsheet», «github issue»). Es queda amb les millors.
	if q := strings.TrimSpace(in.Query); q != "" && len(in.Names) == 0 {
		in.Names = l.byQuery(q)
	}
	var out []string
	definitions := 0
	for _, n := range in.Names {
		n = strings.TrimSpace(n)
		t, ok := l.deferred[n]
		if !ok {
			if l.active[n] {
				out = append(out, n+": already available, call it directly.")
			} else {
				out = append(out, n+": unknown tool.")
			}
			continue
		}
		if !l.loaded[n] {
			l.extra = append(l.extra, t)
		}
		l.loaded[n] = true
		definitions++
		out = append(out, l.definition(t))
	}
	if len(out) == 0 {
		return "Pass names, e.g. {\"names\":[\"browser\"]}."
	}
	if definitions == 0 {
		return strings.Join(out, "\n\n")
	}
	return strings.Join(out, "\n\n") + "\n\nOnly the returned definitions were loaded. Call those tools directly with these parameters."
}

// windPreloadBuild són les eines diferides que gairebé tota feina de construir
// acaba fent servir (veure-la, publicar-la, servir-la, mirar una captura).
var windPreloadBuild = []string{"browser", "publish", "app", "read_image"}

// Preload carrega des del primer pas les eines que el torn segur que farà
// servir. Carregar-les a mig torn canvia la llista d'eines, i molts models
// (Qwen, DeepSeek) la pinten al principi del prompt: cada load_tool feia
// tornar a processar tot l'historial (en una web de 60 passos, un terç dels
// tokens del prompt no es treien de la caché).
func (l *windToolLoader) Preload(names ...string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, n := range names {
		if t, ok := l.deferred[n]; ok && !l.loaded[n] {
			l.loaded[n] = true
			l.extra = append(l.extra, t)
		}
	}
}

// Needs diu si la crida és a una eina diferida que encara no s'ha carregat;
// en aquest cas retorna la definició perquè el model repeteixi la crida bé.
func (l *windToolLoader) Needs(name string) (string, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	t, ok := l.deferred[name]
	if !ok || l.loaded[name] {
		return "", false
	}
	l.loaded[name] = true
	l.extra = append(l.extra, t)
	return "NOT RUN: load this tool first. Its definition is below; call it again now with these parameters.\n" + l.definition(t), true
}

// With afegeix a la llista base les eines carregades fins ara: els models
// només ometen crides a eines que són a la llista que reben, així que, un cop
// carregada, l'eina hi entra (la llista només canvia en els torns que en
// carreguen alguna).
func (l *windToolLoader) With(base []llm.ToolSpec) []llm.ToolSpec {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.active = make(map[string]bool, len(base))
	for _, spec := range base {
		l.active[spec.Name] = true
	}
	if len(l.extra) == 0 {
		return base
	}
	out := append([]llm.ToolSpec(nil), base...)
	for _, spec := range l.extra {
		if !l.active[spec.Name] {
			out = append(out, spec)
		}
	}
	return out
}

// byQuery troba eines diferides pel que fan, no pel nom: el model demana
// «spreadsheet» i en surt office_create; «github issue» i en surt gh_issue.
// La puntuació és senzilla a posta (cada paraula de la consulta que surt al
// nom o a la descripció suma; el nom pesa més), i les paraules curtes o buides
// no compten.
func (l *windToolLoader) byQuery(q string) []string {
	words := strings.Fields(strings.ToLower(q))
	type hit struct {
		name  string
		score int
	}
	var hits []hit
	for name, t := range l.deferred {
		desc := strings.ToLower(t.Description)
		low := strings.ToLower(name)
		score := 0
		for _, w := range words {
			if len([]rune(w)) < 3 || stopWords[w] {
				continue
			}
			if strings.Contains(low, w) {
				score += 3
			}
			if strings.Contains(desc, w) {
				score++
			}
		}
		if score > 0 {
			hits = append(hits, hit{name, score})
		}
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].score != hits[j].score {
			return hits[i].score > hits[j].score
		}
		return hits[i].name < hits[j].name
	})
	const max = 4
	var names []string
	for _, h := range hits {
		if len(names) == max {
			break
		}
		names = append(names, h.name)
	}
	return names
}

var stopWords = map[string]bool{
	"the": true, "and": true, "for": true, "with": true, "that": true, "this": true,
	"una": true, "uns": true, "amb": true, "per": true, "que": true, "els": true, "les": true, "del": true,
	"los": true, "las": true, "con": true, "por": true, "para": true,
}
