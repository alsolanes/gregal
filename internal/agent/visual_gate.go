package agent

import (
	"encoding/json"
	"regexp"
	"strings"

	"gregal/internal/llm"
)

// La porta visual: si el torn ha tocat fitxers que una persona veu i no ha
// mirat mai el resultat (una captura del navegador o de la pantalla, una
// imatge), abans de tancar se li demana una vegada que ho miri. Les regles
// del mode codi ja demanen verificar, però un canvi de CSS «verificat» amb
// un go build no diu res de com queda.

// fitxerVisual són els fitxers d'interfície (el mateix criteri que la
// retro de la web): estils, plantilles, pantalles, i .js/.ts només dins de
// carpetes de front.
var fitxerVisual = regexp.MustCompile(`(?i)(\.(css|scss|sass|less|html?|jsx|tsx|vue|svelte|xaml|storyboard|xib|kt|swift|dart)\b|(^|/)(app|ui|web|frontend|client|components?|pages?)/\S*\.(js|mjs|ts)\b|(^|/)(tui|views?|screens?|layouts?|styles?|res/layout)/)`)

// miraElResultat diu si la crida posa el resultat davant del model.
func miraElResultat(c llm.ToolCall) bool {
	switch c.Function.Name {
	case "screenshot", "read_image", "office_render":
		return true
	case "browser":
		return strings.Contains(c.Function.Arguments, `"screenshot"`)
	case "bash_background":
		// Amb capture, engega l'app i n'adjunta la captura.
		var a struct {
			Capture string `json:"capture"`
		}
		_ = json.Unmarshal([]byte(c.Function.Arguments), &a)
		return titolDeFinestra(a.Capture) != ""
	}
	return false
}

// GuiaVisual és el que es demana al model abans de tancar.
func GuiaVisual(fitxers []string) string {
	if len(fitxers) > 5 {
		fitxers = append(fitxers[:5:5], "…")
	}
	llista, _ := json.Marshal(fitxers)
	for _, file := range fitxers {
		if strings.HasSuffix(file, ".kt") && strings.Contains(strings.ReplaceAll(file, "\\", "/"), "android/") {
			return "Review the changed Android UI in " + string(llista) + ". First check for PNGs produced by the tests just run (e.g. find android/app/build -name '*.png' excluding intermediates) and inspect a relevant fresh render with read_image. Otherwise use an already running authorized test emulator if available. If neither is available or image input fails, report the gap and finish with the checks you ran. Do not retry Gradle just for a screenshot, provision devices or scan the host."
		}
	}
	return "You changed files that people see (" + string(llista) + ") and have not looked at the result since. Before finishing, look at it: " +
		"for a web page, one call does it: screenshot with target page and path (the .html file) or url (a dev server you started with bash_background); " +
		"for a desktop window, a terminal running a TUI or the Android emulator, screenshot with that target (bash_background with capture starts an app and captures it). " +
		"Check what you changed is there and nothing else broke, fix what is off and look again. Do not build your own capture scripts. " +
		"If there is really no way to see it (no display, nothing that can run here), say so in your answer instead."
}

// Les tasques restringides, com ara Persistent amb verificació per relectura,
// no poden fer una captura. Demanar-la després de la verificació afegia una
// falsa petició de l'usuari i substituïa la resposta per un error irrellevant.
func admetCaptura(specs []llm.ToolSpec) bool {
	for _, spec := range specs {
		switch spec.Name {
		case "screenshot", "browser", "bash_background":
			return true
		}
	}
	return false
}

// visualGate demana una vegada per torn que el model miri el resultat.
func (t *Torn) visualGate() []Event {
	if t.o.SenseCaptura || t.visualDemanat || (t.o.Mode != ModeCode && t.o.Mode != ModeAutonomous && t.o.Mode != ModeDebug) {
		return nil
	}
	fitxers := t.visual.pending
	gap := t.visual.gap()
	if len(fitxers) == 0 && (gap == "" || t.visual.asked) {
		return nil
	}
	t.visualDemanat = true
	if gap != "" {
		t.visual.asked = true
		t.demanaSeguir(gap + reviewPlayerPath)
		return []Event{notaClau("app.jocPendent")}
	}
	t.demanaSeguir(GuiaVisual(fitxers))
	return []Event{notaClau("app.visualPendent", len(fitxers))}
}
