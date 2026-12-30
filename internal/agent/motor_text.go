package agent

import "fmt"

// Textos per defecte dels events amb clau (Clau + Args). El TUI els tradueix
// amb el seu diccionari; els clients sense diccionari (el bot de Telegram)
// fan servir aquests. Si una clau nova del motor no és aquí, el test
// TestTotsElsEventsTenenText ho diu.
var textosMotor = map[string]string{
	"app.ampliaSegueix":      "continuo amb %d passos més (ara %d)",
	"app.ampliaPerChecklist": "no he entès si cal continuar (%s), però la checklist és a %d/%d: continuo amb %d passos més (ara %d)",
	"app.checkpoint":         "autònom · checkpoint %d",
	"app.passosEsgotats":     "s'han acabat els %d passos disponibles: el que ve és un resum, no la feina acabada",
	"app.senseAccionsNoves":  "el model no proposa accions noves (eines repetides): tanco la tasca…",
	"app.ratxaVermella":      "%d comprovacions vermelles seguides: demano al model que llegeixi l'error sencer i miri si és preexistent",
	"app.serverReintentCurt": "error del servidor, reintentant el pas…",
	"app.todosPendents":      "checklist %d/%d pendent: continuo sol…",
	"app.tornBuit":           "el model ha acabat el torn sense resposta (pas %d/%d): torna-ho a demanar o puja max_tokens",
	"app.verifReintent":      "l'última comprovació ha fallat: continuo…",
	"app.anunciSenseFer":     "el model ha dit què faria i no ho ha fet: li demano que ho faci…",
	"app.visualPendent":      "%d fitxers d'interfície canviats sense mirar com queden: demano una captura…",
	"app.jocPendent":         "Reviso si es pot jugar des dels controls de pantalla…",
	"app.reintentModel":      "%v; ho torno a demanar",
	"app.autonomAturat":      "autònom: %v: torn aturat, faig el resum",
	"compact.fallida":        "compactació fallida (ho torno a provar al proper torn): %v",
	"compact.fet":            "conversa compactada: %d → %d missatges + resum (%d caràcters)",
	"est.agentCancel":        "agent cancel·lat",
	"est.cancellat":          "cancel·lat",
}

// textosMotorEn és la mateixa taula en anglès. Abans només la tenia el bot de
// Telegram, i la web ensenyava aquests avisos en català a qui té l'app en
// anglès. TestTotsElsEventsTenenText comprova que les dues taules tenen les
// mateixes claus i els mateixos verbs de format.
var textosMotorEn = map[string]string{
	"app.ampliaSegueix":      "continuing with %d more steps (now %d)",
	"app.ampliaPerChecklist": "could not read whether to continue (%s), but the checklist is %d/%d: continuing with %d more steps (now %d)",
	"app.checkpoint":         "autonomous · checkpoint %d",
	"app.passosEsgotats":     "all %d available steps used: next is a summary, not completed work (say \"continue\" to carry on)",
	"app.senseAccionsNoves":  "the model proposed no new actions (tools were repeated); closing the task…",
	"app.ratxaVermella":      "%d consecutive checks failed: asking the model to inspect the full error and check whether it predates this task",
	"app.serverReintentCurt": "server error; retrying this step…",
	"app.todosPendents":      "checklist %d/%d still pending; continuing automatically…",
	"app.tornBuit":           "the model ended the turn without a response (step %d/%d); try again or increase max_tokens",
	"app.verifReintent":      "the last check failed; continuing…",
	"app.anunciSenseFer":     "the model said what it would do and did not do it; asking it to do it…",
	"app.visualPendent":      "%d interface files changed without looking at them; asking for a capture…",
	"app.jocPendent":         "Checking whether the game is playable using its controls…",
	"app.reintentModel":      "%v; asking again",
	"app.autonomAturat":      "autonomous: %v: turn stopped, writing the summary",
	"compact.fallida":        "compaction failed (will retry next turn): %v",
	"compact.fet":            "conversation compacted: %d → %d messages + summary (%d characters)",
	"est.agentCancel":        "agent cancelled",
	"est.cancellat":          "cancelled",
}

// Missatge és el text de l'event en català, resolent la clau si n'hi ha.
func (e Event) Missatge() string {
	return e.MissatgeEn("ca")
}

// MissatgeEn és el text de l'event en la llengua demanada («ca» o «en»). Un
// event sense clau porta el text ja fet i surt tal com és.
func (e Event) MissatgeEn(lang string) string {
	if e.Clau == "" {
		return e.Text
	}
	taula := textosMotorEn
	if lang == "ca" {
		taula = textosMotor
	}
	f, ok := taula[e.Clau]
	if !ok {
		return e.Clau
	}
	return fmt.Sprintf(f, e.Args...)
}
