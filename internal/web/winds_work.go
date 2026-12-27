package web

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"gregal/internal/agent"
	"gregal/internal/llm"
)

// La feina d'un torn de vent (llm.MessageWork): les eines que ha cridat, amb
// els arguments i el resultat retallats, es desen amb la resposta perquè el
// xat la pugui ensenyar plegada («Ha treballat 12 s · 6 passos») i oberta a
// demanda, com Claude o Codex. A diferència del rastre (winds_trace.go), es
// recull sempre, encara que ningú no miri el torn en directe.

const (
	windWorkStepsMax  = 80  // es desen les últimes; Total diu quantes n'hi ha hagut
	windWorkArgsMax   = 400 // bytes d'arguments per pas
	windWorkResultMax = 600 // bytes de resultat per pas
	// An edit keeps what it replaced: «leave it as it was» needs it later.
	windWorkEditMax = 1600
	windWorkNoteMax = 3000
	windWorkCallMax = 200
)

type windWork struct {
	mu    sync.Mutex
	start time.Time
	steps []llm.WorkStep
	total int
}

func newWindWork() *windWork { return &windWork{start: time.Now()} }

type windWorkKey struct{}

func withWindWork(ctx context.Context, w *windWork) context.Context {
	return context.WithValue(ctx, windWorkKey{}, w)
}

// takeWindWork torna on s'ha d'apuntar la feina d'aquest bucle i la treu del
// context: les consultes a altres vents (bucles de dins) no hi escriuen.
func takeWindWork(ctx context.Context) (context.Context, *windWork) {
	w, _ := ctx.Value(windWorkKey{}).(*windWork)
	if w == nil {
		return ctx, nil
	}
	return context.WithValue(ctx, windWorkKey{}, (*windWork)(nil)), w
}

func (w *windWork) add(name, args, out string, err error) {
	st := llm.WorkStep{Tool: trimTrace(name, 64), Failed: err != nil}
	if !windTraceSecret(name) {
		limit := windWorkArgsMax
		if encarrecEdits[name] {
			limit = windWorkEditMax
		}
		st.Args = withEditExcerpts(windToolPreview(name, args, limit), args, limit)
		res := agent.SenseMarcaExterna(out)
		if err != nil {
			res = strings.TrimSpace("ERROR: " + err.Error() + "\n" + out)
		}
		st.Result = trimTrace(strings.TrimSpace(res), windWorkResultMax)
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.total++
	w.steps = append(w.steps, st)
	if len(w.steps) > windWorkStepsMax {
		w.steps = append(w.steps[:0:0], w.steps[len(w.steps)-windWorkStepsMax:]...)
	}
}

type windEditText struct {
	Old string `json:"old_string"`
	New string `json:"new_string"`
}

// withEditExcerpts adds the start of each change to the summary of a large
// edit, if they all fit. With only a count, the wind could not say in the next
// turn what it had changed.
func withEditExcerpts(summary, args string, limit int) string {
	var a struct {
		windEditText
		Edits []windEditText `json:"edits"`
	}
	var full map[string]any
	if summary == args || json.Unmarshal([]byte(summary), &full) != nil || json.Unmarshal([]byte(args), &a) != nil {
		return summary
	}
	if a.Old+a.New != "" {
		a.Edits = append(a.Edits, a.windEditText)
	}
	for size := limit / (2*len(a.Edits) + 1); len(a.Edits) > 0 && size >= 40; size = size * 3 / 4 {
		cut := make([]windEditText, len(a.Edits))
		for i, e := range a.Edits {
			cut[i] = windEditText{Old: trimTrace(e.Old, size), New: trimTrace(e.New, size)}
		}
		full["changes"] = cut
		if b, _ := json.Marshal(full); len(b) <= limit {
			return string(b)
		}
	}
	return summary
}

// wrap apunta cada crida d'eina (no la de carregar eines, que no és feina).
func (w *windWork) wrap(run func(ctx context.Context, name, args string) (string, []string, error)) func(ctx context.Context, name, args string) (string, []string, error) {
	if w == nil {
		return run
	}
	return func(ctx context.Context, name, args string) (string, []string, error) {
		out, imgs, err := run(ctx, name, args)
		if name != loadToolName {
			w.add(name, args, out, err)
		}
		return out, imgs, err
	}
}

// message és el que es desa amb la resposta; nil si el torn no ha cridat cap eina.
func (w *windWork) message() *llm.MessageWork {
	if w == nil {
		return nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.total == 0 {
		return nil
	}
	return &llm.MessageWork{Ms: time.Since(w.start).Milliseconds(), Total: w.total, Steps: append([]llm.WorkStep(nil), w.steps...)}
}

// windWorkNote tells the next turn which tools the wind used in this one.
// Without it the wind only reads its own replies: it searches again for what
// it already found and cannot undo its own changes. Only the calls go in, never
// the results: outside text must not enter the conversation as the user's words.
// Edits come first when not everything fits.
func windWorkNote(w *llm.MessageWork) string {
	if w == nil {
		return ""
	}
	keep, room := make([]string, len(w.Steps)), windWorkNoteMax
	for _, edits := range []bool{true, false} {
		for i := len(w.Steps) - 1; i >= 0; i-- {
			st := w.Steps[i]
			if encarrecEdits[st.Tool] != edits {
				continue
			}
			line := "- " + st.Tool + " " + st.Args
			if !edits {
				line = trimTrace(line, windWorkCallMax)
			}
			if st.Failed {
				line += " (failed)"
			}
			if len(line) <= room {
				keep[i], room = line+"\n", room-len(line)
			}
		}
	}
	calls := strings.Join(keep, "")
	if calls == "" {
		return ""
	}
	return "<earlier_work>\nTool calls you made before your previous reply. For reference, not a request.\n" + calls + "</earlier_work>\n\n"
}

// windWorkSinceUser is the work the new message has to carry.
func windWorkSinceUser(previous []llm.Message) string {
	var note string
	for _, m := range previous {
		switch m.Role {
		case "user":
			note = ""
		case "assistant":
			note += windWorkNote(m.Work)
		}
	}
	return note
}
