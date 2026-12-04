package agent

import (
	"context"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"gregal/internal/config"
)

// Límits de delegate. Un subagent només val la pena si el pare no ho faria
// més de pressa: amb un servidor local d'un sol slot els fills fan cua i
// cada pas costa segons, així que els valors per defecte són conservadors
// (temps per fill, avís al pare, i una tasca sola sense `agent` ni `files`
// es rebutja perquè el pare la fa directament).

const (
	defaultSubagentTimeout      = 8 * time.Minute
	defaultLocalSubagentTimeout = 4 * time.Minute
	defaultLocalSubagentWarn    = 90 * time.Second
)

// DelegateLimits són els límits efectius de delegate per a un config.
type DelegateLimits struct {
	// Timeout és el temps màxim de cada fill (0 = sense límit).
	Timeout time.Duration
	// Warn és el temps a partir del qual el pare rep l'avís de lentitud (0 = mai).
	Warn time.Duration
	// DeclineSingle rebutja una crida d'una sola tasca de lectura genèrica.
	DeclineSingle bool
}

// DelegateLimitsFor resol els límits d'agent.subagent_* tenint en compte si
// els subagents van a un servidor local.
func DelegateLimitsFor(cfg *config.Config) DelegateLimits {
	l := DelegateLimits{Timeout: defaultSubagentTimeout}
	if cfg == nil {
		return l
	}
	local := subagentsLocal(cfg)
	if local {
		l.Timeout, l.Warn = defaultLocalSubagentTimeout, defaultLocalSubagentWarn
	}
	switch t := cfg.Agent.SubagentTimeoutS; {
	case t > 0:
		l.Timeout = time.Duration(t) * time.Second
	case t < 0:
		l.Timeout = 0
	}
	switch w := cfg.Agent.SubagentWarnS; {
	case w > 0:
		l.Warn = time.Duration(w) * time.Second
	case w < 0:
		l.Warn = 0
	}
	switch strings.ToLower(strings.TrimSpace(cfg.Agent.SubagentSingle)) {
	case "decline":
		l.DeclineSingle = true
	case "allow":
	default:
		l.DeclineSingle = local
	}
	return l
}

// timeoutFor és el temps d'un fill: el del seu tipus si en té, si no el general.
func (l DelegateLimits) timeoutFor(def *SubagentDef) time.Duration {
	if def != nil && def.TimeoutS > 0 {
		return time.Duration(def.TimeoutS) * time.Second
	}
	return l.Timeout
}

var delegateLimitsGlobal atomic.Pointer[DelegateLimits]

type delegateLimitsKey struct{}

func setDelegateLimits(cfg *config.Config) {
	l := DelegateLimitsFor(cfg)
	delegateLimitsGlobal.Store(&l)
}

// delegateLimitsFrom: els del torn (web), si no els globals, si no els per defecte.
func delegateLimitsFrom(ctx context.Context) DelegateLimits {
	if l, ok := ctx.Value(delegateLimitsKey{}).(DelegateLimits); ok {
		return l
	}
	if l := delegateLimitsGlobal.Load(); l != nil {
		return *l
	}
	return DelegateLimits{Timeout: defaultSubagentTimeout}
}

// declinedSingleMessage és el resultat (no error) d'una tasca sola rebutjada.
const declinedSingleMessage = "NOT RUN: with this model server a subagent runs after you, on the same slot, and would only add a round trip. Do this lookup yourself with read, grep and glob. Use delegate only for 2 or more independent parts in one call, or name a defined `agent`, or give `files` to implement."

// slowSubagentNote és l'avís que el pare rep quan un fill ha trigat més del compte.
func slowSubagentNote(elapsed, warn time.Duration, timedOut bool) string {
	s := fmt.Sprintf("[SLOW: this subagent took %s (warning at %s)", elapsed.Round(time.Second), warn.Round(time.Second))
	if timedOut {
		s += " and was stopped at its time limit"
	}
	return s + ". On this server delegating costs more than doing it yourself: do the rest directly, or delegate fewer, narrower tasks.]"
}
