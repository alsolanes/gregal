package web

import (
	"context"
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
		st.Args = trimTrace(strings.TrimSpace(args), windWorkArgsMax)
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
