package llm

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"log"
	"os"
	"strings"
	"sync"
)

// Traça de la caché de prefix (GREGAL_CACHE_TRACE=1): per a cada petició diu
// on comença a ser diferent de l'anterior del mateix model. DeepSeek i
// llama.cpp només reaprofiten el prefix idèntic; un canvi a les eines (que
// molts models pinten al principi del prompt) o a un missatge vell obliga a
// tornar a processar tot el que ve després.
var cacheTrace = struct {
	sync.Mutex
	on   bool
	ring map[string][]traceEntry
}{on: os.Getenv("GREGAL_CACHE_TRACE") != "", ring: map[string][]traceEntry{}}

// traceEntry és una petició recent d'un model (traceRing per model).
type traceEntry struct {
	msgs  []json.RawMessage
	tools [32]byte
	names []string
}

const traceRing = 4

// commonPrefix diu quants missatges comparteixen dues peticions des del
// principi i quants caràcters fan.
func commonPrefix(a, b []json.RawMessage) (n, chars int) {
	for n < len(a) && n < len(b) && bytes.Equal(a[n], b[n]) {
		chars += len(a[n])
		n++
	}
	return n, chars
}

// toolNames treu els noms de les eines tal com van al servidor.
func toolNames(tb []byte) []string {
	var ts []struct {
		Function struct {
			Name string `json:"name"`
		} `json:"function"`
	}
	_ = json.Unmarshal(tb, &ts)
	out := make([]string, 0, len(ts))
	for _, t := range ts {
		out = append(out, t.Function.Name)
	}
	return out
}

// namesDiff diu quines eines hi ha de més (+) i de menys (-).
func namesDiff(prev, now []string) string {
	had := map[string]bool{}
	for _, n := range prev {
		had[n] = true
	}
	has := map[string]bool{}
	var out []string
	for _, n := range now {
		has[n] = true
		if !had[n] {
			out = append(out, "+"+n)
		}
	}
	for _, n := range prev {
		if !has[n] {
			out = append(out, "-"+n)
		}
	}
	if len(out) == 0 {
		return "same names, new schema or order"
	}
	return strings.Join(out, " ")
}

func traceCachePrefix(model string, msgs []json.RawMessage, tools []any) {
	if !cacheTrace.on {
		return
	}
	tb, _ := json.Marshal(tools)
	th := sha256.Sum256(tb)
	cacheTrace.Lock()
	defer cacheTrace.Unlock()
	names := toolNames(tb)
	now := traceEntry{msgs: msgs, tools: th, names: names}
	total := 0
	for _, m := range msgs {
		total += len(m)
	}
	// Es compara amb la petició recent més semblant, no amb l'última: les
	// crides laterals (lliçons, títol, resum) van al mateix model enmig d'un
	// torn i, comparades amb el pas següent, semblaven un canvi d'eines.
	ring := cacheTrace.ring[model]
	best, bestDiff, bestStable := -1, -1, 0
	for i, e := range ring {
		d, st := commonPrefix(msgs, e.msgs)
		if d > bestDiff || (d == bestDiff && e.tools == th) {
			best, bestDiff, bestStable = i, d, st
		}
	}
	if best < 0 || bestDiff == 0 {
		ring = append(ring, now)
		if len(ring) > traceRing {
			ring = ring[1:]
		}
		cacheTrace.ring[model] = ring
		log.Printf("cache-trace model=%s msgs=%d chars=%d first", model, len(msgs), total)
		return
	}
	pe := ring[best]
	ring[best] = now
	prev, prevTools, prevNames := pe.msgs, pe.tools, pe.names
	diff, stable := bestDiff, bestStable
	toolsChanged := th != prevTools
	what := "append-only"
	switch {
	case toolsChanged:
		what = "TOOLS CHANGED (" + namesDiff(prevNames, names) + "; whole prompt recomputed on most templates)"
	case diff < len(prev):
		role := ""
		var r struct {
			Role string `json:"role"`
		}
		if json.Unmarshal(msgs[diff], &r) == nil {
			role = r.Role
		}
		what = "REWROTE msg " + itoa(diff) + " (" + role + ")"
	}
	log.Printf("cache-trace model=%s msgs=%d prev=%d stable_chars=%d/%d %s", model, len(msgs), len(prev), stable, total, what)
	if diff >= len(prev) {
		if c := traceStepCalls(msgs[len(prev):]); c != "" {
			log.Print("cache-trace calls " + c)
		}
	}
}

// traceStepCalls: les crides d'eines dels missatges nous (el pas que s'acaba
// de fer), amb el principi dels arguments, per llegir un torn pas a pas.
func traceStepCalls(msgs []json.RawMessage) string {
	var out []string
	for _, raw := range msgs {
		var m struct {
			Role      string `json:"role"`
			ToolCalls []struct {
				Function struct {
					Name      string `json:"name"`
					Arguments string `json:"arguments"`
				} `json:"function"`
			} `json:"tool_calls"`
		}
		if json.Unmarshal(raw, &m) != nil || m.Role != "assistant" {
			continue
		}
		for _, c := range m.ToolCalls {
			a := strings.Join(strings.Fields(c.Function.Arguments), " ")
			if r := []rune(a); len(r) > 140 {
				a = string(r[:140]) + "…"
			}
			out = append(out, c.Function.Name+" "+a)
		}
	}
	return strings.Join(out, " | ")
}

// traceCacheUsage diu, per a cada crida, quant del prompt ha sortit de la
// caché segons el servidor. «append-only» només vol dir que Gregal no ha
// canviat el prefix: si el servidor el torna a processar igualment (un altre
// slot, una imatge, la caché plena), aquí es veu.
func traceCacheUsage(u Usage, t *LocalTimings) {
	if !cacheTrace.on || u.Buida() {
		return
	}
	cached := u.PromptTokensDetails.CachedTokens
	line := "cache-trace usage prompt=" + itoa(u.PromptTokens) + " cached=" + itoa(cached) + " new=" + itoa(u.PromptTokens-cached) + " out=" + itoa(u.CompletionTokens)
	if t != nil && t.PromptPerSecond > 0 {
		line += " prefill_tps=" + itoa(int(t.PromptPerSecond)) + " gen_tps=" + itoa(int(t.PredictedPerSecond))
	}
	log.Print(line)
}
