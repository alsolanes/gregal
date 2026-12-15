package llm

import (
	"context"
	"crypto/sha256"
	"strings"
	"sync"
)

// Raonament d'anada i tornada (reasoning_content).
//
// Els models amb mode de raonament que criden eines (DeepSeek V3.2+/V4,
// Kimi K2 thinking…) tornen el raonament al camp reasoning_content i
// exigeixen que, dins de la mateixa cadena de crides d'eina, el missatge
// assistant es torni a enviar amb aquell camp. Sense, alguns upstreams
// responen 400 «The `reasoning_content` in the thinking mode must be passed
// back to the API» i el torn es mor a mitja feina (vist en viu amb
// deepseek-v4.1-flash a opencode zen: intermitent, depèn de l'upstream).
//
// Les signatures de ChatWithTools* no tornen el raonament: canviar-les
// tocaria tots els fronts. En lloc d'això, qui condueix el torn posa un
// ReasoningCapture al context (WithReasoningCapture) i el llegeix després de
// la crida. Només es captura reasoning_content (el camp que s'ha de tornar);
// reasoning/thought/thinking d'altres proveïdors no es reenvien, perquè
// aquells proveïdors no ho demanen i un camp desconegut podria molestar.

// ReasoningCapture recull el reasoning_content de l'última resposta
// correcta d'una crida feta amb aquest context.
type ReasoningCapture struct {
	mu    sync.Mutex
	reply *reasoningReceipt
}

// A provider can reuse a call ID within a conversation or across sessions.
// Keep the original receipt with the returned value. No global lookup by ID,
// no credential retained, and no reasoning in serialized conversations.
type reasoningReceipt struct {
	target [sha256.Size]byte
	text   string
}

func reasoningTarget(base, key, model string) [sha256.Size]byte {
	return sha256.Sum256([]byte(cacheKey(base, model) + "\x00" + key))
}

type reasoningCaptureKey struct{}

// WithReasoningCapture adjunta un capturador de raonament al context.
func WithReasoningCapture(ctx context.Context, rc *ReasoningCapture) context.Context {
	if rc == nil {
		return ctx
	}
	return context.WithValue(ctx, reasoningCaptureKey{}, rc)
}

// Text torna el raonament capturat ("" si el proveïdor no n'ha enviat).
func (rc *ReasoningCapture) Text() string {
	if rc == nil {
		return ""
	}
	rc.mu.Lock()
	defer rc.mu.Unlock()
	if rc.reply == nil {
		return ""
	}
	return rc.reply.text
}

// Reset buida el capturador abans de reutilitzar-lo en una altra crida.
func (rc *ReasoningCapture) Reset() {
	if rc == nil {
		return
	}
	rc.mu.Lock()
	rc.reply = nil
	rc.mu.Unlock()
}

// Attach binds a tool step (or a text step that the loop is about to
// continue) to its original target. The last user-visible answer needs none.
func (rc *ReasoningCapture) Attach(m *Message) {
	if rc == nil || m.Role != "assistant" {
		return
	}
	rc.mu.Lock()
	defer rc.mu.Unlock()
	if rc.reply != nil {
		m.reasoning = rc.reply
		m.ReasoningContent = rc.reply.text
	}
}

func noteReasoning(ctx context.Context, base, key, model string, calls []ToolCall, text string) {
	var receipt *reasoningReceipt
	if text != "" {
		receipt = &reasoningReceipt{target: reasoningTarget(base, key, model), text: text}
		// Some clients reconstruct assistant messages using just the calls.
		for i := range calls {
			calls[i].reasoning = receipt
		}
	}
	if rc, _ := ctx.Value(reasoningCaptureKey{}).(*ReasoningCapture); rc != nil {
		rc.mu.Lock()
		rc.reply = receipt
		rc.mu.Unlock()
	}
}

// A fallback, different model or rotated credential must never receive the
// previous target's private reasoning. Copy only if the wire has to change.
func reasoningFor(msgs []Message, base, key, model string) []Message {
	var out []Message
	var target [sha256.Size]byte
	computed := false
	for i, m := range msgs {
		if m.Role != "assistant" {
			continue
		}
		r := m.reasoning
		if r == nil && len(m.ToolCalls) != 0 {
			r = m.ToolCalls[0].reasoning
		}
		if r == nil {
			continue
		}
		if !computed {
			target = reasoningTarget(base, key, model)
			computed = true
		}
		text := ""
		if r.target == target {
			text = r.text
		}
		if text == m.ReasoningContent {
			continue
		}
		if out == nil {
			out = append([]Message(nil), msgs...)
		}
		out[i].ReasoningContent = text
	}
	if out != nil {
		return out
	}
	return msgs
}

// IsReasoningRoundTripError diu si el proveïdor ha rebutjat la petició
// perquè un missatge assistant no portava el reasoning_content que havia
// generat. Amb el raonament ja reenviat no hauria de passar; quan passa (un
// historial antic, un upstream estricte), un reintent sol anar bé: el motor
// el tracta com a recuperable una vegada.
func IsReasoningRoundTripError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "reasoning_content") &&
		(strings.Contains(msg, "passed back") || strings.Contains(msg, "must be"))
}

// normalitzaOrdreEines és una defensa del cable: els proveïdors estrictes
// (OpenAI, DeepSeek) rebutgen amb 400 qualsevol missatge que s'interposi
// entre un assistant amb tool_calls i els tool results que el responen
// («An assistant message with 'tool_calls' must be followed by tool
// messages responding to each 'tool_call_id'»). El motor no n'hauria de
// generar cap, però un sol avís mal col·locat matava el torn sencer. Aquí
// els missatges que no són tool i cauen enmig es mouen just després de
// l'últim resultat d'aquell lot. No toca res si l'ordre ja és correcte ni si
// algun resultat no arriba mai (llavors no hi ha on moure'ls).
func normalitzaOrdreEines(msgs []Message) []Message {
	if !calNormalitzar(msgs) {
		return msgs
	}
	out := make([]Message, 0, len(msgs))
	for i := 0; i < len(msgs); i++ {
		m := msgs[i]
		out = append(out, m)
		if m.Role != "assistant" || len(m.ToolCalls) == 0 {
			continue
		}
		falten := map[string]bool{}
		for _, c := range m.ToolCalls {
			if c.ID != "" {
				falten[c.ID] = true
			}
		}
		// Busca fins on arriben els resultats d'aquest lot.
		fi := -1
		pendents := len(falten)
		for j := i + 1; j < len(msgs) && pendents > 0; j++ {
			r := msgs[j]
			if r.Role == "assistant" {
				break
			}
			if r.Role == "tool" && falten[r.ToolCallID] {
				falten[r.ToolCallID] = false
				pendents--
				fi = j
			}
		}
		if fi < 0 {
			continue
		}
		var eines, altres []Message
		for j := i + 1; j <= fi; j++ {
			if msgs[j].Role == "tool" {
				eines = append(eines, msgs[j])
			} else {
				altres = append(altres, msgs[j])
			}
		}
		out = append(out, eines...)
		out = append(out, altres...)
		i = fi
	}
	return out
}

// calNormalitzar evita la còpia en el cas normal (cap missatge enmig).
func calNormalitzar(msgs []Message) bool {
	for i, m := range msgs {
		if m.Role != "assistant" || len(m.ToolCalls) == 0 {
			continue
		}
		falten := map[string]bool{}
		for _, c := range m.ToolCalls {
			if c.ID != "" {
				falten[c.ID] = true
			}
		}
		pendents := len(falten)
		vistAltre := false
		for j := i + 1; j < len(msgs) && pendents > 0; j++ {
			r := msgs[j]
			if r.Role == "assistant" {
				break
			}
			if r.Role == "tool" {
				if falten[r.ToolCallID] {
					falten[r.ToolCallID] = false
					pendents--
					if vistAltre {
						return true
					}
				}
				continue
			}
			vistAltre = true
		}
	}
	return false
}
