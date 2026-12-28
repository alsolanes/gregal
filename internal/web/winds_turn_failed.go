package web

import (
	"errors"
	"strings"
	"time"

	"gregal/internal/agent"
	"gregal/internal/llm"
)

// turnErrorKind marca l'avís d'un torn d'un vent que no ha pogut acabar (el
// model ha caigut, el stream s'ha tallat…). Les apps el pinten com a error
// («No he pogut arribar-hi» + «Torna-ho a provar») i no entra mai al prompt.
const turnErrorKind = "error"

// windFailedTurnHistory és el que queda al fil quan un torn falla o l'aturen:
// el teu missatge, el que el vent ja havia escrit entre eines, el que li has
// escrit pel mig i, si n'hi ha, l'avís de l'error. Abans no es desava res i,
// en recarregar el fil (o tornar a l'app), el missatge havia desaparegut
// encara que el vent ja hagués fet part de la feina.
func windFailedTurnHistory(base []llm.Message, msg string, isContinue bool, turnStart time.Time, narracions []string, steer []llm.Message, note string) []llm.Message {
	history := append([]llm.Message(nil), base...)
	if !isContinue {
		history = append(history, llm.Message{Role: "user", Content: msg, Ts: turnStart.Unix()})
	}
	for _, n := range narracions {
		history = append(history, llm.Message{Role: "assistant", Kind: windProgressKind, Content: n, Ts: time.Now().Unix()})
	}
	history = append(history, steer...)
	if note != "" {
		history = append(history, llm.Message{Role: "assistant", Kind: turnErrorKind, Content: note, Ts: time.Now().Unix(), ID: newMessageID()})
	}
	return history
}

// trimFailedRetry: «Torna-ho a provar» reenvia el mateix text. Si el fil acaba
// en l'avís d'error d'aquest mateix missatge, el torn nou substitueix l'intent
// fallat en lloc de deixar el missatge dues vegades.
func trimFailedRetry(base []llm.Message, msg string) []llm.Message {
	n := len(base)
	if n == 0 || strings.TrimSpace(msg) == "" {
		return base
	}
	last := base[n-1]
	// Un torn aturat abans de la primera resposta només deixa el text de
	// l'usuari. Recuperar-lo i reenviar-lo no ha de duplicar la petició ni
	// al context del model ni al fil. Conserva els afegits i les respostes.
	if last.Role == "user" && last.Kind == "" && last.SpeakerID == "" && last.Name == "" &&
		len(last.Images) == 0 && strings.TrimSpace(last.Content) == strings.TrimSpace(msg) {
		return base[:n-1]
	}
	if last.Kind != turnErrorKind {
		return base
	}
	for i := n - 2; i >= 0; i-- {
		if base[i].Role != "user" {
			continue
		}
		if strings.TrimSpace(base[i].Content) == strings.TrimSpace(msg) {
			return base[:i]
		}
		return base
	}
	return base
}

// windTurnFailedNote és l'avís curt de l'error, en la llengua de l'app: què
// ha passat i què s'hi pot fer, en una frase. L'error cru (text de Go, URL
// del proveïdor, cos de la resposta) no va mai al fil ni a l'app; va al
// registre del servidor, que és on el busca qui l'ha d'arreglar.
func (s *Server) windTurnFailedNote(err error) string {
	if errors.Is(err, errWindCheckpoint) {
		return s.tr("No he pogut desar el progrés. M’he aturat per evitar repetir accions. Comprova l’espai del servidor i els últims canvis abans de reprendre la feina.", "I could not save progress. I stopped to avoid repeating actions. Check server storage and the latest changes before resuming.")
	}
	lang := "en"
	if s != nil && s.cfg != nil {
		lang = s.cfg.Lang()
	}
	why := ""
	if err != nil {
		why = agent.MotiuAmablePub(err.Error(), lang)
	}
	if why == "" {
		return s.tr("No he pogut acabar aquest torn. Torna-ho a provar.", "I couldn't finish this turn. Try again.")
	}
	return s.tr("No he pogut acabar aquest torn: ", "I couldn't finish this turn: ") + why + "."
}
