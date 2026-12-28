package web

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf8"

	"gregal/internal/agent"
)

// El rastre d'un torn de vent («trace»): el que el vent pensa i fa, pas a
// pas, perquè qui ha enviat el missatge ho pugui obrir sota el punt que
// respira al xat. És additiu: els clients antics ignoren l'event.
//
//   trace: {"kind":"thinking","step":N,"text":"fragment"}
//   trace: {"kind":"tool","step":N,"id":"t7","tool":"read","args":"{…}"}
//   trace: {"kind":"tool_result","step":N,"id":"t7","tool":"read","ok":true,"result":"…"}
//
// Només surt al flux del xat d'un vent de qui l'ha demanat (withWindTrace):
// ni /api/active, ni el registre d'events, ni els xats compartits, ni les
// consultes a altres vents (el bucle de dins no l'hereta). Res no es desa.
// windActivity continua sense arguments ni resultats.

const (
	windTraceArgsMax   = 2048 // bytes d'arguments per crida
	windTraceResultMax = 2048 // bytes de resultat per crida
	windTraceThinkMax  = 8192 // bytes de raonament per pas
	windTraceThinkSend = 240  // el raonament surt a trossos d'almenys tants bytes
)

type windTrace struct {
	Kind   string `json:"kind"`
	Step   int    `json:"step,omitempty"`
	ID     string `json:"id,omitempty"`
	Tool   string `json:"tool,omitempty"`
	Args   string `json:"args,omitempty"`
	Text   string `json:"text,omitempty"`
	Result string `json:"result,omitempty"`
	OK     *bool  `json:"ok,omitempty"`
}

type windTraceKey struct{}

// withWindTrace demana el rastre al bucle que corri amb aquest context.
func withWindTrace(ctx context.Context) context.Context {
	return context.WithValue(ctx, windTraceKey{}, true)
}

// takeWindTrace diu si el bucle ha d'emetre el rastre i el treu del context:
// els bucles de dins (consultes a especialistes) no l'hereten.
func takeWindTrace(ctx context.Context) (context.Context, bool) {
	on, _ := ctx.Value(windTraceKey{}).(bool)
	if !on {
		return ctx, false
	}
	return context.WithValue(ctx, windTraceKey{}, false), true
}

var windTraceSeq atomic.Int64

func newWindTraceID() string { return "t" + strconv.FormatInt(windTraceSeq.Add(1), 10) }

// trimTrace talla s a max bytes sense partir cap caràcter i ho marca amb «…».
func trimTrace(s string, max int) string {
	if len(s) <= max {
		return s
	}
	cut := max
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "…"
}

// windTraceTool és el que es pot ensenyar d'una crida: el nom (curt), els
// arguments i el resultat retallats. Les eines de contrasenyes no en diuen res.
func windTraceTool(name, args string) windTrace {
	t := windTrace{Kind: "tool", Tool: trimTrace(name, 64)}
	if !windTraceSecret(name) {
		t.Args = windToolPreview(name, args, windTraceArgsMax)
	}
	return t
}

// Keep file operations structured when their content exceeds the preview
// budget. Truncated JSON made clients render a fragment of HTML as a filename.
// The same summary is used in the live trace and the saved work history.
func windToolPreview(name, args string, limit int) string {
	args = strings.TrimSpace(args)
	if name == "skill" {
		var a struct{ Name, Nom, Action, File string }
		if json.Unmarshal([]byte(args), &a) != nil {
			return ""
		}
		if strings.EqualFold(strings.TrimSpace(a.Action), "search") {
			return `{"action":"search"}`
		}
		if a.Name == "" {
			a.Name = a.Nom
		}
		visible := map[string]string{"name": trimTrace(a.Name, 120)}
		if a.Action != "" {
			visible["action"] = trimTrace(a.Action, 24)
		}
		if a.File != "" {
			visible["file"] = "…"
		}
		raw, _ := json.Marshal(visible)
		return string(raw)
	}
	if len(args) <= limit {
		return args
	}
	switch name {
	case "read", "write", "edit", "patch":
		var a struct {
			Path    string            `json:"path"`
			Content string            `json:"content"`
			Old     string            `json:"old_string"`
			New     string            `json:"new_string"`
			Edits   []json.RawMessage `json:"edits"`
		}
		if json.Unmarshal([]byte(args), &a) != nil || a.Path == "" {
			return ""
		}
		lines := func(s string) int {
			if s == "" {
				return 0
			}
			return 1 + strings.Count(strings.TrimSuffix(s, "\n"), "\n")
		}
		summary := map[string]any{"path": a.Path, "summarized": true}
		switch name {
		case "write":
			summary["lines"] = lines(a.Content)
		case "edit":
			summary["removed"], summary["added"] = lines(a.Old), lines(a.New)
		case "patch":
			summary["edit_count"] = len(a.Edits)
		}
		b, _ := json.Marshal(summary)
		if len(b) > limit {
			path := strings.ReplaceAll(a.Path, "\\", "/")
			summary["path"] = path[strings.LastIndexByte(path, '/')+1:]
			b, _ = json.Marshal(summary)
		}
		if len(b) > limit {
			return ""
		}
		return string(b)
	}
	return trimTrace(args, limit)
}

func windTraceResult(id, name, out string, err error) windTrace {
	ok := err == nil
	res := agent.SenseMarcaExterna(out)
	if err != nil {
		res = strings.TrimSpace("ERROR: " + err.Error() + "\n" + out)
	}
	t := windTrace{Kind: "tool_result", ID: id, Tool: trimTrace(name, 64), OK: &ok}
	if !windTraceSecret(name) && name != "skill" {
		t.Result = trimTrace(strings.TrimSpace(res), windTraceResultMax)
	}
	return t
}

func windTraceSecret(name string) bool { return name == "secret" || name == "sudo" }

// windThinkBuf agrupa el raonament d'un pas en trossos (no un event per
// token) i en deixa de passar quan arriba al sostre del pas.
type windThinkBuf struct {
	mu   sync.Mutex
	buf  strings.Builder
	sent int
	out  func(text string)
}

func (b *windThinkBuf) add(s string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.sent+b.buf.Len() >= windTraceThinkMax {
		return
	}
	b.buf.WriteString(s)
	if b.buf.Len() >= windTraceThinkSend {
		b.flushLocked()
	}
}

func (b *windThinkBuf) flush() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.flushLocked()
}

func (b *windThinkBuf) flushLocked() {
	if b.buf.Len() == 0 {
		return
	}
	text := trimTrace(b.buf.String(), windTraceThinkMax-b.sent)
	b.buf.Reset()
	b.sent += len(text)
	b.out(text)
}

// windTraceEmitter és el rastre d'un bucle: emet pel mateix emit (amb el seu
// mutex) que els tokens, per mantenir l'ordre.
type windTraceEmitter struct {
	on   bool
	step func() int
	emit func(kind, text string)
}

func (e windTraceEmitter) send(t windTrace) {
	if !e.on {
		return
	}
	t.Step = e.step()
	b, err := json.Marshal(t)
	if err == nil {
		e.emit("trace", string(b))
	}
}

// thinking torna el callback de raonament d'un pas i el que l'ha de buidar
// en acabar; nil si no hi ha rastre.
func (e windTraceEmitter) thinking() (func(string), func()) {
	if !e.on {
		return nil, func() {}
	}
	b := &windThinkBuf{out: func(text string) { e.send(windTrace{Kind: "thinking", Text: text}) }}
	return b.add, b.flush
}

// wrapRunTool afegeix l'inici i el resultat de cada crida al rastre.
func (e windTraceEmitter) wrapRunTool(run func(ctx context.Context, name, args string) (string, []string, error)) func(ctx context.Context, name, args string) (string, []string, error) {
	if !e.on {
		return run
	}
	return func(ctx context.Context, name, args string) (string, []string, error) {
		if name == loadToolName {
			return run(ctx, name, args)
		}
		id := newWindTraceID()
		start := windTraceTool(name, args)
		start.ID = id
		e.send(start)
		out, imgs, err := run(ctx, name, args)
		e.send(windTraceResult(id, name, out, err))
		return out, imgs, err
	}
}
