package agent

import (
	"fmt"
	"strings"

	"gregal/internal/config"
	"gregal/internal/llm"
)

// Pressupost de passos que no deixa mai el torn buit.
//
// La tirada que ho va destapar (2026-10-16): l'usuari demana en mode Pla
// «revisa a fons el projecte buscant punts febles» i rep només
// «Plan · error: límit de 10 passos exhaurit». L'agent havia gastat els
// deu passos llegint fitxers i el bucle d'exploració (web, TUI, Telegram,
// subagents) tancava amb un error: tota la feina llegida, llençada. El
// motor dels torns normals ja feia una síntesi final; els bucles curts no.
//
// La regla, per a totes les superfícies i modes: quedar-se sense passos
// (o sense temps, o amb el proveïdor caigut a mig torn) acaba amb la
// millor resposta possible amb el que s'ha reunit, marcada com a parcial,
// i amb una manera de continuar. Tres peces:
//
//   - AvisPassosRestants: dos passos abans del final el model ho sap i pot
//     anar tancant, en comptes de topar amb el límit a mitja lectura.
//   - una crida final SENSE eines (PromptFinalExploracio o FinalPrompt):
//     resum, troballes i propers passos amb el que ja té.
//   - ResumDeFeina: si fins i tot la crida final falla, un resum mecànic de
//     l'historial (què s'ha mirat, l'últim que ha dit el model). Mai res.

// PassosAvis és a quants passos del final s'avisa el model.
const PassosAvis = 2

// PassosMinimsPla és el pressupost mínim d'una exploració de pla. Explorar
// és només lectura (barat i sense risc) i una revisió de projecte llegeix
// fàcilment vint fitxers: amb el max_steps: 10 que portava la plantilla del
// config, un pla de revisió no arribava mai a escriure's.
const PassosMinimsPla = 25

// PassosPla és el pressupost d'una exploració de pla: el de l'agent, però
// mai per sota de PassosMinimsPla.
func PassosPla(maxSteps int) int {
	return max(maxSteps, PassosMinimsPla)
}

// AvisPassosRestants és la guia que rep el model quan li queden pocs passos
// (restants inclou el que està a punt de fer).
func AvisPassosRestants(restants int) string {
	return fmt.Sprintf("STEP BUDGET: only %d step(s) left, including this one. Wrap up: use them only for what is essential, then give your final answer (plan, findings, next steps) without more tool calls. If the budget runs out first, you will have to answer from what you already have.", restants)
}

// AmbAvisPassos afegeix AvisPassosRestants a l'historial si el pas que va
// a començar (pas, 1-based) és dins dels últims PassosAvis del límit. Torna
// l'historial tal qual si no toca. Només un cop: el pas exacte.
func AmbAvisPassos(hist []llm.Message, pas, limit int) []llm.Message {
	restants := limit - pas + 1
	if limit <= PassosAvis || restants != PassosAvis || pas <= 1 {
		return hist
	}
	return AfegeixUsuari(hist, AvisPassosRestants(restants))
}

// AfegeixUsuari afegeix una consigna d'usuari a l'historial. Si l'últim
// missatge ja és d'usuari, s'hi enganxa: alguns proveïdors no accepten dos
// torns d'usuari seguits.
func AfegeixUsuari(hist []llm.Message, text string) []llm.Message {
	if n := len(hist); n > 0 && hist[n-1].Role == "user" {
		out := append([]llm.Message(nil), hist...)
		out[n-1].Content = strings.TrimRight(out[n-1].Content, "\n") + "\n\n" + text
		return out
	}
	return append(hist, llm.Message{Role: "user", Content: text})
}

// PromptFinalExploracio és la crida final d'una exploració (pla, revisió,
// subagent) quan s'acaba el pressupost: sense eines, la millor resposta
// amb el que s'ha reunit.
func PromptFinalExploracio(lang string) string {
	return "The step budget for this exploration is used up and tools are now disabled: do not call any tool and do not write tool-call markup. Give your best answer NOW from what you have already gathered, in the format the task asked for (a numbered plan with files and VERIFICATION if a plan was requested; findings with file references if a review was requested). Then add a short section listing what you could not check yet and the next steps to complete it. Do not apologise and do not describe your internal process.\n\n" + config.LanguageDirective(lang)
}

// PromptContinuaExploracio reprèn una exploració parcial amb pressupost nou
// i la conversa intacta.
const PromptContinuaExploracio = "Continue the exploration where you left off, with a fresh step budget. Do not re-read what you already read: focus on what your previous answer listed as not checked yet, then give the complete answer in the requested format."

// PromptSegueixFeina és la consigna neutra d'una auto-continuació quan
// l'historial no acaba en resultats d'eina (Loop.Segueix): no parla
// d'explorar ni de cap resposta parcial, perquè no n'hi ha.
const PromptSegueixFeina = "Keep working on the same task from where you left off; you have a fresh step budget. Do not redo what is already done. When it is complete and checked, give the final answer."

// NetejaFinal treu de la resposta final qualsevol crida d'eina escrita com
// a text (la crida final va sense eines i res no s'executa).
func NetejaFinal(s string) string {
	net, _ := SenseEinaText(strings.TrimSpace(s))
	if n, dsml := llm.SenseCridesText(net); dsml {
		net = n
	}
	return strings.TrimSpace(net)
}

// motiuAmable tradueix el motiu d'interrupció a una frase curta i accionable.
// L'error cru del client duu la URL del proveïdor i el text de Go («provider
// https://…: dial tcp: lookup …»). A la conversa de l'usuari només hi ha
// d'arribar el que ha passat i què pot fer, mai adreces internes.
func motiuAmable(motiu, lang string) string {
	ca := lang == "ca"
	m := strings.ToLower(motiu)
	switch {
	case m == "" || m == MotiuPassos || strings.Contains(m, "passos"):
		return ""
	case strings.Contains(m, "no such host") || strings.Contains(m, "host not found"):
		if ca {
			return "no s'ha pogut arribar al proveïdor de models (DNS); comprova la connexió a internet"
		}
		return "could not reach the model provider (DNS); check the internet connection"
	case strings.Contains(m, "connection refused") || strings.Contains(m, "refused"):
		if ca {
			return "el proveïdor de models no accepta la connexió; comprova que el servidor local estigui engegat"
		}
		return "the model provider refused the connection; check that the local server is running"
	case strings.Contains(m, "deadline exceeded") || strings.Contains(m, "timeout") || strings.Contains(m, "context deadline"):
		if ca {
			return "el proveïdor de models ha trigat massa; torna-ho a provar d'aquí a una mica"
		}
		return "the model provider took too long; try again in a bit"
	case strings.Contains(m, "tls") || strings.Contains(m, "certificate"):
		if ca {
			return "error de certificat del proveïdor de models"
		}
		return "certificate error with the model provider"
	case strings.Contains(m, "context length") || strings.Contains(m, "maximum context"):
		if ca {
			return "la conversa ha superat la mida màxima del model"
		}
		return "the conversation exceeded the model context length"
	case strings.Contains(m, "unauthorized") || strings.Contains(m, "http 401") || strings.Contains(m, "invalid api key"):
		if ca {
			return "la clau del proveïdor de models no és vàlida (o ha caducat)"
		}
		return "the model provider key is invalid (or expired)"
	// Abans del 429: alguns proveïdors diuen «insufficient_quota» amb un 429, i
	// esperar no hi arregla res.
	case strings.Contains(m, "http 402") || strings.Contains(m, "insufficient_quota") || strings.Contains(m, "insufficient balance") || strings.Contains(m, "insufficient credit") || strings.Contains(m, "payment required"):
		if ca {
			return "el compte del proveïdor de models no té saldo o ha esgotat la quota; tria un altre model per continuar"
		}
		return "the model provider account is out of credit or quota; pick another model to continue"
	case strings.Contains(m, "http 429") || strings.Contains(m, "rate limit") || strings.Contains(m, "quota"):
		if ca {
			return "el proveïdor de models ha dit que hi ha massa tràfec; torna-ho a provar d'aquí a una mica"
		}
		return "the model provider is rate limiting; try again in a bit"
	case strings.Contains(m, "http 5"):
		if ca {
			return "el proveïdor de models té una incidència; torna-ho a provar d'aquí a una mica"
		}
		return "the model provider is having trouble; try again in a bit"
	case strings.Contains(m, "http 403") || strings.Contains(m, "forbidden"):
		if ca {
			return "el proveïdor de models no permet aquest model amb aquesta clau"
		}
		return "the model provider does not allow this model with this key"
	case strings.Contains(m, "http 404") || strings.Contains(m, "model not found") || strings.Contains(m, "model_not_found"):
		if ca {
			return "el model configurat no existeix al proveïdor; revisa'l a Configuració"
		}
		return "the configured model does not exist at the provider; check it in Settings"
	case strings.Contains(m, "stream del model s'ha interromput") || strings.Contains(m, "stream interrupted") ||
		strings.Contains(m, "connection reset") || strings.Contains(m, "broken pipe") || strings.Contains(m, "unexpected eof"):
		if ca {
			return "la connexió amb el model s'ha tallat a mitja resposta; torna-ho a provar"
		}
		return "the connection to the model dropped mid-answer; try again"
	case strings.Contains(m, "http 400") || strings.Contains(m, "bad request") || strings.Contains(m, "invalid_request"):
		if ca {
			return "el proveïdor de models ha rebutjat la petició; torna-ho a provar i, si es repeteix, prova un altre model"
		}
		return "the model provider rejected the request; try again and, if it happens again, try another model"
	case strings.Contains(m, "no side role"):
		return ""
	}
	// Unknown errors may include provider URLs, credentials or response bodies.
	if ca {
		return "no s’ha pogut completar la resposta"
	}
	return "the reply could not be completed"
}

// MotiuAmablePub és el pont públic de motiuAmable per als fronts (web,
// app): el motiu d'un torn aturat, en frase curta i sense adreces internes.
func MotiuAmablePub(motiu, lang string) string { return motiuAmable(motiu, lang) }

// ResumDeFeina reports the current turn without raw arguments, model
// preambles or tool output, which may contain secrets or unexecuted plans.
func ResumDeFeina(hist []llm.Message, motiu, lang string) string {
	ca := lang == "ca"
	motiu = motiuAmable(motiu, lang)
	var b strings.Builder
	if ca {
		b.WriteString("Resposta parcial: el torn s'ha aturat abans de la resposta final")
	} else {
		b.WriteString("Partial answer: the turn stopped before the final answer")
	}
	if motiu != "" {
		b.WriteString(" (" + motiu + ")")
	}
	b.WriteString(".\n")
	b.WriteString(partialActivity(hist, ca))
	if ca {
		b.WriteString("\nDigues «continua» per reprendre la feina.")
	} else {
		b.WriteString("\nSay \"continue\" to resume the task.")
	}
	return b.String()
}
