package agent

import (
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
		return
	}
	d, reason, force := tools.BrowserGate(t.o.Sessio, args, t.autonom())
	switch d {
	case "deny":
		pl.Fixed, pl.Reason = "TOOL BLOCKED: "+reason, reason
	case "ask":
		pl.Ask, pl.Reason = true, reason
		if force {
			t.forcaPregunta(c.ID, pl, reason)
		}
	default:
		// Lloc ja permès: el permís per acció de la política no cal, tret
		// que el config demani preguntar sempre pel navegador.
		if t.o.Pol == nil || (t.o.Pol.Tools["browser"] != "ask" && len(t.o.Pol.rulesFor("browser")) == 0) {
			pl.Ask = false
		}
	}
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
