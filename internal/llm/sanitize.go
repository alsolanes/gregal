package llm

import "strings"

// SanitizeHist garanteix que un històric sigui enviable a qualsevol
// proveïdor OpenAI-compatible. El cas real que ha portat aquesta funció:
// un torn que mor a mig pas (OOM del procés, cancel·lació, 400 de
// l'upstream) deixa a l'Hist un missatge d'assistant amb tool_calls la
// resposta del qual mai no s'hi ha afegit. Tornar a enviar aquella
// conversa fa que endpoints estrictes (opencode zen) responguin
// HTTP 400 {"model":"..."} — i com que un 400 no és recuperable, el torn
// mor una i altra vegada a cada missatge del usuari: la sessió queda
// enverinada per sempre.
//
// El comprovant privat d'una cadena viva és necessari a cada pas en mode
// thinking. Els historials antics sense comprovant només retenen l'últim.
// Els identificadors de les crides es poden tornar a fer servir en un altre
// lot, de manera que cada assistant es valida per separat.
func SanitizeHist(msgs []Message) []Message {
	last := -1
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].Role == "assistant" {
			last = i
			break
		}
	}
	var out []Message
	// Copy only when repairing an interrupted step or trimming old data.
	copyPrefix := func(i int) {
		if out == nil {
			out = make([]Message, i, len(msgs))
			copy(out, msgs[:i])
		}
	}
	skipTools := false
	for i, m := range msgs {
		if m.Role == "assistant" {
			skipTools = false
			if i != last && m.ReasoningContent != "" && m.reasoning == nil {
				copyPrefix(i)
				m.ReasoningContent = ""
			}
			if len(m.ToolCalls) != 0 && !batchComplete(m.ToolCalls, msgs[i+1:]) {
				copyPrefix(i)
				skipTools = true
				m = incompleteBatch(m)
			}
		} else if m.Role == "tool" && skipTools {
			continue
		}
		if out != nil {
			out = append(out, m)
		}
	}
	if out != nil {
		return out
	}
	return msgs
}

func batchComplete(calls []ToolCall, rest []Message) bool {
	pending := make(map[string]bool, len(calls))
	for _, c := range calls {
		if c.ID != "" {
			pending[c.ID] = true
		}
	}
	for _, m := range rest {
		if len(pending) == 0 || m.Role == "assistant" {
			break
		}
		if m.Role == "tool" {
			delete(pending, m.ToolCallID)
		}
	}
	return len(pending) == 0
}

func incompleteBatch(m Message) Message {
	nou := Message{Role: "assistant"}
	var b strings.Builder
	if strings.TrimSpace(m.Content) != "" {
		b.WriteString(m.Content)
		b.WriteString("\n\n")
	}
	b.WriteString("((la crida d'eina següent es va quedar sense resposta: ")
	noms := make([]string, 0, len(m.ToolCalls))
	for _, c := range m.ToolCalls {
		if c.ID != "" {
			noms = append(noms, c.Function.Name+"("+trunca120(c.Function.Arguments)+")")
		}
	}
	b.WriteString(strings.Join(noms, ", "))
	b.WriteString("))")
	nou.Content = b.String()
	return nou
}

func trunca120(s string) string {
	if len(s) <= 120 {
		return s
	}
	return s[:120] + "…"
}
