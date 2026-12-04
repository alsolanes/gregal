package llm

import "strings"

// imatgesEinaComUsuari treu les imatges dels resultats d'eina i les torna a
// posar en un missatge d'usuari just després del lot de resultats, que és on
// les accepta qualsevol proveïdor compatible amb OpenAI. L'especificació de
// Chat Completions només admet text al content d'un missatge "tool", i
// opencode Go (deepseek-v4.1-flash) ho fa complir: «messages.N.tool.content.str:
// Input should be a valid string», HTTP 422. Vist el 2026-12-04: una captura
// de pantalla tallava el pas següent, i en una tasca autònoma de 87 minuts
// també cada pregunta d'ampliació. El cable de Responses ja ho feia així
// (responses.go).
//
// No modifica msgs: torna una còpia només si algun resultat porta imatges.
func imatgesEinaComUsuari(msgs []Message) []Message {
	hiHa := false
	for _, m := range msgs {
		if m.Role == "tool" && len(m.Images) > 0 {
			hiHa = true
			break
		}
	}
	if !hiHa {
		return msgs
	}
	out := make([]Message, 0, len(msgs)+1)
	var imatges []string
	var ids []string
	buida := func() {
		if len(imatges) == 0 {
			return
		}
		out = append(out, Message{
			Role:    "user",
			Content: "Images returned by tool call " + strings.Join(ids, ", ") + ":",
			Images:  imatges,
		})
		imatges, ids = nil, nil
	}
	for _, m := range msgs {
		if m.Role != "tool" {
			buida()
			out = append(out, m)
			continue
		}
		if len(m.Images) > 0 {
			imatges = append(imatges, m.Images...)
			ids = append(ids, m.ToolCallID)
			m.Images = nil
			if strings.TrimSpace(m.Content) != "" {
				m.Content += "\n"
			}
			m.Content += "(the image(s) from this result follow in the next user message)"
		}
		out = append(out, m)
	}
	buida()
	return out
}
