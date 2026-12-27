package agent

// Execució en paral·lel de les eines d'un mateix pas.
//
// Quan el model demana quatre lectures i dues cerques web en un sol pas,
// no hi ha cap motiu per fer-les una darrere l'altra: cap escriu res, i
// la més lenta (una pàgina web) marcava el temps de totes. Aquí les eines
// de només lectura que van seguides s'executen alhora (fins a
// MaxParallelTools) i les que modifiquen l'estat (write, edit, patch,
// bash, office_*, MCP) es fan d'una en una i en l'ordre que el model les
// ha demanat. Els resultats tornen sempre en l'ordre original: l'historial
// que veu el model no canvia.
//
// Ho fan servir el TUI, el headless (-p), el backend web/escriptori, el
// Loop de proves i els subagents.

import (
	"fmt"
	"sync"

	"gregal/internal/llm"
)

// MaxParallelTools és el màxim d'eines de lectura alhora dins d'un pas.
const MaxParallelTools = 6

// MaxCridesPerPas topa les crides EXECUTABLES d'un pas (després de
// política i repeticions). Sense cap, un pas amb 10 bash o 15 accions
// browser bloqueja el torn 20+ min sense consumir "passos" ni tocar cap
// deadline: ModelContext només cobreix la crida al model. La resta queda
// ajornada amb el seu tool_result i el model la torna a proposar.
const MaxCridesPerPas = 8

func deferredToolCall() string {
	return fmt.Sprintf("DEFERRED: too many calls in one step (maximum %d executable calls). Not executed; propose it again in the next step and split the work.", MaxCridesPerPas)
}

// ParallelSafe diu si una eina es pot executar alhora amb d'altres del
// mateix pas: no escriu al disc ni engega processos. bash no hi és encara
// que sigui de lectura (ClassifyWith) perquè un `go test` i un `go build`
// alhora es trepitgen la cache.
func ParallelSafe(name string) bool {
	switch name {
	case "read", "grep", "glob", "symbols", "web_search", "web_fetch", "gh_issue", "gh_pr",
		"office_read", "office_render", "pdf_read", "read_image", "todoread", "bash_output", "delegate", "knowledge_search":
		return true
	}
	return false
}

// RunExecutions reuses identical, side-effect-free local reads within a
// single parallel batch. Preserve each call's identity for progress, results
// and permission accounting. There is no cache across steps or mutations.
func RunExecutions(calls []llm.ToolCall, run func(int, llm.ToolCall) Execucio) []Execucio {
	return RunReadBatch(calls, nil, func(r Execucio, c llm.ToolCall) Execucio {
		r.Call = c
		return r
	}, run)
}

// RunReadBatch is the typed version shared with the TUI and loop adapters.
// Decisions must already be complete. Rebind the result to the original call
// before emitting any per-call completion. Parallelism is bounded by RunCalls.
func RunReadBatch[R any](calls []llm.ToolCall, skip func(int) bool, reuse func(R, llm.ToolCall) R, run func(int, llm.ToolCall) R) []R {
	if len(calls) < 2 {
		return RunCalls(calls, skip, run)
	}
	type query struct{ name, args string }
	seen := map[query]int{}
	// Store original index + 1 so zero means an independent call.
	var repeats []int
	count := 0
	for i, c := range calls {
		if skip != nil && skip(i) {
			continue
		}
		switch c.Function.Name {
		case "read", "grep", "glob", "symbols":
			k := query{c.Function.Name, c.Function.Arguments}
			if j, ok := seen[k]; ok {
				if repeats == nil {
					repeats = make([]int, len(calls))
				}
				repeats[i] = j + 1
				count++
			} else {
				seen[k] = i
			}
		default:
			// Even a parallel-safe delegate may change the workspace.
			clear(seen)
		}
	}
	if len(repeats) == 0 {
		return RunCalls(calls, skip, run)
	}
	// All calls identical: no scheduler, scan or goroutine required.
	var out []R
	if count == len(calls)-1 {
		out = make([]R, len(calls))
		out[0] = run(0, calls[0])
	} else {
		out = RunCalls(calls, func(i int) bool { return repeats[i] != 0 || (skip != nil && skip(i)) }, run)
	}
	for i, original := range repeats {
		if original > 0 {
			out[i] = reuse(out[original-1], calls[i])
		}
	}
	return out
}

// RunCalls executa les crides: les seguides que són ParallelSafe alhora,
// la resta seqüencialment; torna els resultats en l'ordre de calls.
// skip(i) == true vol dir que la crida i no s'executa (ja té resposta:
// bloquejada, repetida, ajornada) i el seu resultat queda al zero value.
func RunCalls[R any](calls []llm.ToolCall, skip func(i int) bool, run func(i int, c llm.ToolCall) R) []R {
	out := make([]R, len(calls))
	salta := func(i int) bool { return skip != nil && skip(i) }
	i := 0
	for i < len(calls) {
		c := calls[i]
		if salta(i) {
			i++
			continue
		}
		if !ParallelSafe(c.Function.Name) {
			out[i] = run(i, c)
			i++
			continue
		}
		// Lot de crides segures seguides (saltant les que no s'executen).
		j := i
		var local [MaxCridesPerPas]int
		lot := local[:0]
		for j < len(calls) && (salta(j) || ParallelSafe(calls[j].Function.Name)) {
			if !salta(j) {
				lot = append(lot, j)
			}
			j++
		}
		if len(lot) == 1 {
			out[lot[0]] = run(lot[0], calls[lot[0]])
		} else {
			var wg sync.WaitGroup
			// Launch at most six reads. Small batches need no semaphore.
			var sem chan struct{}
			if len(lot) > MaxParallelTools {
				sem = make(chan struct{}, MaxParallelTools)
			}
			for _, k := range lot {
				if sem != nil {
					sem <- struct{}{}
				}
				wg.Go(func() {
					if sem != nil {
						defer func() { <-sem }()
					}
					out[k] = run(k, calls[k])
				})
			}
			wg.Wait()
		}
		i = j
	}
	return out
}
