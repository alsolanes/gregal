package agent

import (
	"context"
	"encoding/json"
	"strings"

	"gregal/internal/llm"
	"gregal/internal/tools"
)

// browserGate aplica el permís per lloc del navegador (tools.BrowserGate) a
// una crida del torn: el primer cop a cada lloc es pregunta; les accions
// irreversibles i el Chrome de l'usuari es pregunten encara que hi hagi
// aprovació automàtica. El que el mode ja ha denegat no arriba aquí.
func (t *Torn) browserGate(c llm.ToolCall, pl *CallPlan) {
	var args map[string]any
	if json.Unmarshal([]byte(c.Function.Arguments), &args) != nil || args == nil {
		pl.Fixed, pl.Reason = "TOOL BLOCKED: invalid browser action", "invalid browser action"
		return
	}
	if t.o.NavegadorLocal != "" {
		if why := tools.LocalBrowserOnly(t.o.NavegadorLocal, args); why != "" {
			pl.Fixed, pl.Reason = "TOOL BLOCKED: "+why, why
			return
		}
	}
	review := tools.ReviewBrowser(firstOf(t.o.NavegadorLocal, t.o.Sessio, procSession), args, t.autonom())
	d, reason, force := review.Decision, review.Reason, review.Force
	switch d {
	case "deny":
		pl.Ask, pl.ForceAsk = false, false
		pl.Fixed, pl.Reason = "TOOL BLOCKED: "+reason, reason
	case "ask":
		pl.Ask, pl.Reason = true, reason
		if force {
			t.forcaPregunta(c.ID, pl, reason)
		}
	default:
		// Lloc ja permès: el permís per acció de la política no cal, tret
		// que el config demani preguntar sempre pel navegador.
		if !t.o.Pol.BrowserAlwaysAsk() {
			pl.Ask = false
		}
	}
	if d, why, ok := t.o.Pol.ConfiguredTool("browser", c.Function.Arguments); ok && d == "ask" && pl.Fixed == "" && !pl.ForceAsk {
		t.forcaPregunta(c.ID, pl, why)
		review = review.ThisAction()
	}
	if t.browserReviews == nil {
		t.browserReviews = make(map[string]tools.BrowserReview)
	}
	t.browserReviews[browserCallKey(c)] = review
}

// Providers occasionally reuse a call ID within the same batch.
func browserCallKey(c llm.ToolCall) string {
	return c.ID + "\x00" + c.Function.Arguments
}

type toolSessionKey struct{}

// WithToolSession scopes browsers and processes separately from the owner
// used for local file checkpoints, document history and project knowledge.
func WithToolSession(ctx context.Context, session string) context.Context {
	if session == "" {
		return ctx
	}
	return context.WithValue(ctx, toolSessionKey{}, session)
}

// ToolContext carries the actual session and the reviewed browser destination
// to the executor without adding them to model arguments or conversation logs.
func (p Pas) ToolContext(ctx context.Context, call llm.ToolCall) context.Context {
	ctx = WithToolSession(ctx, p.toolSession)
	if call.Function.Name == "browser" {
		if review, ok := p.browserReviews[browserCallKey(call)]; ok {
			return review.WithContext(ctx)
		}
	}
	return ctx
}

func executionSession(ctx context.Context, session, name string) string {
	if session != "" {
		return session
	}
	switch name {
	case "browser", "bash", "bash_background", "bash_output", "bash_kill", "delegate":
		if id, _ := ctx.Value(toolSessionKey{}).(string); id != "" {
			return id
		}
	}
	return procSession
}

// forcaPregunta fa que la crida es confirmi sí o sí: no es pot recordar ni
// aprovar automàticament.
func (t *Torn) forcaPregunta(id string, pl *CallPlan, reason string) {
	pl.Ask, pl.ForceAsk, pl.Reason = true, true, reason
	if t.forcats == nil {
		t.forcats = map[string]bool{}
	}
	t.forcats[id] = true
}

// Motiu és per què la crida pendent demana permís (per a la targeta).
func (t *Torn) Motiu(id string) string { return t.motius[id] }

// Forcada diu si la crida s'ha de confirmar sí o sí (no es pot recordar ni
// aprovar automàticament).
func (t *Torn) Forcada(id string) bool { return t.forcats[id] }

// BrowserAskPrefix encapçala el motiu de la política per a una crida browser
// que actua sobre la pàgina («navegador: clic a «Accepta» (botó) a …»).
const BrowserAskPrefix = "navegador: "

// BrowserAskReason és el motiu que veu la persona a la targeta d'una crida
// browser: el que farà en paraules, amb les refs resoltes al navegador de la
// sessió, seguit (si n'hi ha) del motiu del permís de lloc o d'acció
// irreversible. motiu és el que ha decidit el torn (ja traduït si cal).
func BrowserAskReason(scope, argsJSON, motiu string, en bool) string {
	var args map[string]any
	if json.Unmarshal([]byte(argsJSON), &args) != nil || args == nil {
		return motiu
	}
	what := tools.BrowserCallText(scope, args, en)
	if motiu == "" || strings.HasPrefix(motiu, BrowserAskPrefix) {
		return what
	}
	return what + " — " + motiu
}
