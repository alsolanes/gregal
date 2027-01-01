package web

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode"

	"gregal/internal/agent"
	"gregal/internal/llm"
	"gregal/internal/tools"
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

type windSkillReadKey struct{}
type windSkillRead struct{ name, revision string }

func (w *windWork) noteRead(read windSkillRead) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.opened = append(w.opened, read)
}

type windWork struct {
	mu     sync.Mutex
	start  time.Time
	opened []windSkillRead
	steps  []llm.WorkStep
	total  int
	kept   map[string]bool // files already copied in this turn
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

func (w *windWork) add(name, args, out string, err error, before string) {
	st := llm.WorkStep{Tool: trimTrace(name, 64), Failed: err != nil, Before: before}
	if !windTraceSecret(name) {
		limit := windWorkArgsMax
		if encarrecEdits[name] {
			limit = windWorkEditMax
		}
		st.Args = windToolPreview(name, args, limit)
		res := agent.SenseMarcaExterna(out)
		if err != nil {
			res = strings.TrimSpace("ERROR: " + err.Error() + "\n" + out)
		}
		if name != "skill" {
			st.Result = trimTrace(strings.TrimSpace(res), windWorkResultMax)
		}
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.total++
	w.steps = append(w.steps, st)
	if len(w.steps) > windWorkStepsMax {
		w.steps = append(w.steps[:0:0], w.steps[len(w.steps)-windWorkStepsMax:]...)
	}
}

// keepBefore copies each file the first time the turn is about to change it, so
// that a later "leave it as it was" does not depend on what the model can
// remember: the file an edit names, or the ones a command names.
func (w *windWork) keepBefore(dir, name, args string) string {
	var a struct {
		Path    string `json:"path"`
		Command string `json:"command"`
	}
	if dir == "" || json.Unmarshal([]byte(args), &a) != nil {
		return ""
	}
	var files []string
	switch {
	case encarrecEdits[name]:
		files = []string{a.Path}
	case name == "bash" || name == "bash_background":
		if verdict, _ := tools.Classify(a.Command); verdict != "allow" {
			files = commandFiles(dir, a.Command)
		}
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	var copies []string
	for _, f := range files {
		if f != "" && !filepath.IsAbs(f) {
			f = filepath.Join(dir, f)
		}
		f = filepath.Clean(f)
		if w.kept[f] {
			continue
		}
		if w.kept == nil {
			w.kept = map[string]bool{}
		}
		w.kept[f] = true
		if c := tools.KeepBefore(dir, f); c != "" {
			copies = append(copies, c)
		}
	}
	return strings.Join(copies, ", ")
}

// commandFiles are the files inside dir that a shell command names, also in the
// code of a script. Relative names count from dir and from any folder it names.
func commandFiles(dir, command string) []string {
	const most = 20
	bases, files := []string{dir}, []string{}
	words := strings.FieldsFunc(command, func(r rune) bool {
		return unicode.IsSpace(r) || strings.ContainsRune("\\\"'`()[]{}<>|;&=,", r)
	})
	// A name with spaces comes whole between quotes.
	words = append(words, strings.FieldsFunc(command, func(r rune) bool { return strings.ContainsRune("\"'`\n", r) })...)
	for _, word := range words {
		for _, base := range bases {
			f := word
			if !filepath.IsAbs(f) {
				f = filepath.Join(base, f)
			}
			rel, err := filepath.Rel(dir, f)
			// What Gregal keeps for itself is no work of theirs.
			if err != nil || rel == "." || !filepath.IsLocal(rel) || strings.HasPrefix(filepath.ToSlash(rel), ".gregal/") {
				continue
			}
			info, err := os.Lstat(f)
			if err != nil {
				continue
			}
			if info.IsDir() {
				bases = append(bases, f)
			} else if info.Mode().IsRegular() {
				files = append(files, f)
			}
			break
		}
		if len(files) == most || len(bases) == most {
			break
		}
	}
	return files
}

// wrap apunta cada crida d'eina (no la de carregar eines, que no és feina).
func (w *windWork) wrap(dir string, run func(ctx context.Context, name, args string) (string, []string, error)) func(ctx context.Context, name, args string) (string, []string, error) {
	if w == nil {
		return run
	}
	return func(ctx context.Context, name, args string) (string, []string, error) {
		before := w.keepBefore(dir, name, args)
		// Keep only the identity and revision the resolver actually read.
		// An identically named account or project document earns no credit.
		var read windSkillRead
		if name == "skill" {
			ctx = context.WithValue(ctx, windSkillReadKey{}, &read)
		}
		out, imgs, err := run(ctx, name, args)
		if err == nil && read.revision != "" && strings.HasPrefix(out, "SKILL "+read.name+"\n\n") {
			w.noteRead(read)
		}
		if name != loadToolName {
			w.add(name, args, out, err, before)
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
			// Loading schemas changes no files and grants no permissions.
			// The actual calls below are the useful evidence for later turns.
			if st.Tool == loadToolName && !st.Failed {
				continue
			}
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
			if st.Before != "" {
				line += " (as it was before: " + st.Before + ")"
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
