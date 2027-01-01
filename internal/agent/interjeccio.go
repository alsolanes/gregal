package agent

import (
	"strings"
)

// Missatges de l'usuari escrits mentre el torn treballa (com fan els altres
// agents de codi): no esperen que acabi el torn ni el tallen. Entren a
// l'historial al següent punt segur (quan totes les crides del lot ja tenen
// resultat, via les guies) i el model els té en compte en el pas següent.
// Demanat el 2026-10-14: «si mentre treballa escrivim alguna cosa, que ho
// consideri i després segueixi amb les consideracions pertinents».

// GuiaInterjeccio emmarca el missatge perquè el model sàpiga d'on surt i què
// se n'espera: ajustar el que fa, no començar de zero. Si corregeix el que
// ja ha fet (el fitxer ja escrit), ho ha de canviar: abans la frase «no
// refacis feina» feia que el model deixés el fitxer tal com era (proves amb
// Qwen 4, 2026-12-08: «que siguin vegetarianes» i el menú seguia amb carn).
func GuiaInterjeccio(text string) string {
	return iniciInterjeccio + text + fiInterjeccio
}

const iniciInterjeccio = "The user sent this message while you were working:\n\n"
const fiInterjeccio = "\n\nTake it into account from now on. If it changes what they want, adjust or stop the current approach; " +
	"if it adds a requirement or a correction, apply it; if it is a separate request, do it too in this same turn " +
	"(before or after the current task, whichever is quicker) and cover both in your final answer; otherwise carry on. " +
	"If it corrects or restricts something you already produced (a file, a list, a decision), fix that output now so the result follows the message: " +
	"editing what is already done is expected in that case, and your final answer must say what you changed because of it. " +
	"If it is a question (about the task, your sources, what you are doing, or whether something is possible), answer it plainly at the very start of your final answer, before the report. " +
	"If it shows you misunderstood them (they only asked a question and you started building or changing things), stop that work now and answer the question instead. " +
	"Do not redo work the message does not affect, " +
	"and do not ask for confirmation unless the message really leaves you unable to continue."

// TextInterjeccio returns only the user's words, whether a live correction
// was framed for the model or the queued message is still plain text.
func TextInterjeccio(msg string) string {
	if rest, ok := strings.CutPrefix(msg, iniciInterjeccio); ok {
		if text, framed := strings.CutSuffix(rest, fiInterjeccio); framed {
			return text
		}
	}
	return msg
}

// Interjeccio afegeix un missatge de l'usuari al torn en curs. Si el torn
// ja havia escrit la resposta final (el missatge ha arribat mentre la
// redactava), el torn es reobre: aquella resposta queda com a pas de
// treball i el model continua amb el missatge nou. Un torn fallit no es
// reobre. Torna si el missatge ha entrat.
func (t *Torn) Interjeccio(text string) bool {
	text = strings.TrimSpace(text)
	if text == "" || t.fallit {
		return false
	}
	if t.acabat {
		t.acabat = false
		t.resposta = ""
		if t.esgotat {
			// Sense passos lliures el missatge no es podria atendre.
			t.esgotat = false
			t.extres += 8
		}
	}
	// La instrucció nova pot demanar que es repeteixi una comprovació.
	t.doom = DoomTracker{}
	t.focus = discovery{enabled: t.focus.enabled, allowRepeat: !scoutImplementar.MatchString(text)}
	t.guies = append(t.guies, GuiaInterjeccio(text))
	return true
}

// guiesPendents diu si hi ha missatges esperant el punt segur (tests).
func (t *Torn) guiesPendents() int { return len(t.guies) }
