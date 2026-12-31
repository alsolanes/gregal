package agent

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"gregal/internal/config"
	"gregal/internal/llm"
)

// CompactThreshold és la fracció de finestra a partir de la qual es compacta.
// El 25% restant és el marge d'error d'EstimateTokens (llm/client.go): mai
// compacteu al 100% amb una estimació heurística.
const CompactThreshold = 0.75

// DefaultWindow quan el rol no en declara (els locals són 32K natius).
const DefaultWindow = 32768

// NeedsCompact diu si l'estimació supera el llindar de la finestra.
func NeedsCompact(estTokens, window int) bool {
	if window <= 0 {
		window = DefaultWindow
	}
	return estTokens > int(float64(window)*CompactThreshold)
}

// Calibratge del comptatge de tokens (P14). EstimateTokens és
// caràcters/4, amb un error d'un ±30% segons el tokenitzador i la llengua,
// i no compta els esquemes de les eines. Amb finestres petites, si
// s'estima de menys, Ollama trunca el principi en silenci; si s'estima de
// més, es compacta massa aviat. Cada pas, el proveïdor diu quants tokens
// tenia el prompt de debò: amb les últimes mostres de cada model s'ajusta
// real ≈ a·estimat + b (b recull els esquemes de les eines, que no varien
// dins d'una sessió) i la compactació decideix amb aquest valor.

type mostraTokens struct{ est, real float64 }

var calibratge = struct {
	sync.Mutex
	m map[string][]mostraTokens
}{m: map[string][]mostraTokens{}}

const (
	maxMostresTokens = 16
	// Una ràtio fora d'aquest marge no és d'aquest prompt (usage d'una
	// altra crida, proveïdor que no compta bé): es descarta.
	minRatioTokens, maxRatioTokens = 0.3, 4.0
	// Pendent acceptat de l'ajust (tokens reals per token estimat).
	minPendentTokens, maxPendentTokens = 0.5, 2.5
)

// CalibraTokens apunta una mostra: l'estimació d'un prompt i els tokens
// que el proveïdor hi ha comptat (prompt_tokens).
func CalibraTokens(model string, estimat, real int) {
	model = strings.TrimSpace(model)
	if model == "" || estimat < 200 || real <= 0 {
		return
	}
	if r := float64(real) / float64(estimat); r < minRatioTokens || r > maxRatioTokens {
		return
	}
	calibratge.Lock()
	defer calibratge.Unlock()
	ms := append(calibratge.m[model], mostraTokens{float64(estimat), float64(real)})
	if len(ms) > maxMostresTokens {
		ms = ms[len(ms)-maxMostresTokens:]
	}
	calibratge.m[model] = ms
}

// ajustTokens torna a i b de real ≈ a·est + b per al model (ok=false si
// encara no hi ha cap mostra).
func ajustTokens(model string) (a, b float64, ok bool) {
	calibratge.Lock()
	ms := append([]mostraTokens(nil), calibratge.m[strings.TrimSpace(model)]...)
	calibratge.Unlock()
	if len(ms) == 0 {
		return 1, 0, false
	}
	var sx, sy, sxx, sxy float64
	for _, m := range ms {
		sx += m.est
		sy += m.real
		sxx += m.est * m.est
		sxy += m.est * m.real
	}
	n := float64(len(ms))
	ratio := clampF(sy/sx, minPendentTokens, maxPendentTokens)
	// Amb una sola mostra o prompts gairebé iguals no es pot separar el
	// pendent de la constant: ràtio simple (inclou els esquemes).
	den := n*sxx - sx*sx
	mitjana := sx / n
	if len(ms) < 2 || den <= 0 || math.Sqrt(den)/n < 0.1*mitjana {
		return ratio, 0, true
	}
	a = (n*sxy - sx*sy) / den
	b = (sy - a*sx) / n
	if a < minPendentTokens || a > maxPendentTokens || b < 0 || b > sy/n {
		return ratio, 0, true
	}
	return a, b, true
}

func clampF(v, lo, hi float64) float64 {
	return math.Max(lo, math.Min(hi, v))
}

// EstimaCalibrat és EstimateTokens corregit amb el calibratge del model
// (igual que EstimateTokens si encara no n'hi ha).
func EstimaCalibrat(model string, msgs []llm.Message) int {
	est := llm.EstimateTokens(msgs)
	a, b, ok := ajustTokens(model)
	if !ok {
		return est
	}
	return int(a*float64(est) + b)
}

// WindowOf resol la finestra d'un rol amb el defecte sa.
func WindowOf(window int) int {
	if window <= 0 {
		return DefaultWindow
	}
	return window
}

// PromptBudget és l'espai real per al prompt: la finestra menys la reserva
// de resposta. Sense descomptar max_tokens, amb finestres petites el prompt
// pot omplir-la tota i el proveïdor respon error perquè no hi cap la
// sortida. La reserva es limita a un quart de la finestra: un max_tokens
// desproporcionat (més gran que la finestra) no ha de deixar el prompt a
// zero.
func PromptBudget(window, maxTokens int) int {
	window = WindowOf(window)
	if maxTokens <= 0 {
		return window
	}
	reserve := maxTokens
	if lim := window / 4; reserve > lim {
		reserve = lim
	}
	return window - reserve
}

var (
	reCtxTokens    = regexp.MustCompile(`(?i)(?:context size \(|"n_ctx"\s*:\s*|maximum context length is |limit is |context is )(\d+)`)
	rePromptTokens = regexp.MustCompile(`(?i)the prompt does not fit:\s*(\d+)\s*tokens`)
)

// ParseContextExceeded detecta si un error d'un provider indica que s'ha superat
// la finestra de context del model i extreu la mida real (n_ctx) si hi consta.
func ParseContextExceeded(err error) (bool, int) {
	ok, _, window := ParseContextUsage(err)
	return ok, window
}

// ParseContextUsage extreu les mides del missatge del provider quan són
// disponibles. promptTokens permet calibrar l'estimació local del context.
func ParseContextUsage(err error) (exceeded bool, promptTokens, window int) {
	if err == nil {
		return false, 0, 0
	}
	msg := err.Error()
	lower := strings.ToLower(msg)
	if !strings.Contains(lower, "exceed_context_size_error") &&
		!strings.Contains(lower, "exceeds the available context size") &&
		!strings.Contains(lower, "maximum context length") &&
		!strings.Contains(lower, "the prompt does not fit") &&
		!strings.Contains(lower, "context_length_exceeded") &&
		!strings.Contains(lower, "prompt is too long") &&
		!strings.Contains(lower, "too many tokens") {
		return false, 0, 0
	}
	if m := rePromptTokens.FindStringSubmatch(msg); len(m) > 1 {
		promptTokens, _ = strconv.Atoi(m[1])
	}
	if m := reCtxTokens.FindStringSubmatch(msg); len(m) > 1 {
		if val, e := strconv.Atoi(m[1]); e == nil && val > 0 {
			window = val
		}
	}
	return true, promptTokens, window
}

// TrimKeep retorna els darrers keep missatges (continuïtat recent).
func TrimKeep(convo []llm.Message, keep int) []llm.Message {
	if keep < 0 {
		keep = 0
	}
	if len(convo) <= keep {
		return convo
	}
	return append([]llm.Message(nil), convo[len(convo)-keep:]...)
}

type summaryRoomKey struct{}

// A running agent knows its actual context budget. When a local turn
// uses that same model for summaries, avoid several queued inferences for
// text that fits once. A different target may have a smaller context.
func localSummaryContext(ctx context.Context, prim llm.Target, fb *llm.Target, window int) context.Context {
	if !llm.LocalProfileApplies(prim.BaseURL) {
		return ctx
	}
	dest, fallback := targetsResum(ctx, prim, fb)
	if dest != prim || fallback != nil {
		return ctx
	}
	ctx = llm.WithAutoThink(ctx, "no")
	// Count bytes conservatively and leave room for instructions and
	// output even for tokenizers that split punctuation or multibyte text.
	room := min(96<<10, window-summarizeMaxTokens-4096)
	if room <= summarizeChunkRunes {
		return ctx
	}
	return context.WithValue(ctx, summaryRoomKey{}, room)
}

// Summarize demana al model un resum dens de la conversa per compactar.
// És una crida sense eines (amb failover si hi ha fallback).
//
// Si la conversa no cap en una sola crida, es resumeix per blocs (map) i es
// combinen els resums parcials (reduce). Abans, quan hi havia més de 25
// missatges, es descartava el mig («missatges intermedis omesos») i les
// decisions que hi vivien es perdien abans de resumir.
//
// lang és la llengua de la sessió (cfg.Lang(), o config.LangOfPrompt del
// system prompt): el resum torna al model i a vegades a la pantalla, i un
// resum en una altra llengua feia canviar la de les respostes.
func Summarize(ctx context.Context, client *llm.Client, prim llm.Target, fb *llm.Target, convo []llm.Message, lang string) (string, error) {
	// Hook pre_compact: abans de perdre el detall (lifecycle.go).
	hookPreCompact(ctx, len(convo), llm.EstimateTokens(convo))
	text := convoText(convo)
	room, _ := ctx.Value(summaryRoomKey{}).(int)
	parts := summaryParts(text, room)
	instr, capConvo := instrResum(summarizeInstr, lang, "Conversation")
	if len(parts) == 1 {
		return summarizeText(ctx, client, prim, fb, instr, capConvo+parts[0])
	}
	resums := make([]string, 0, len(parts))
	nOK := 0
	for i, p := range parts {
		capçalera := fmt.Sprintf("(part %d of %d)\n", i+1, len(parts))
		s, err := summarizeText(ctx, client, prim, fb, instr, capConvo+capçalera+p)
		if err != nil {
			// Una part que falla no ha de fer perdre la resta: es marca i
			// es continua; el resum combinat encara serveix.
			resums = append(resums, fmt.Sprintf("(part %d not summarized: %v)", i+1, err))
			continue
		}
		nOK++
		resums = append(resums, s)
	}
	if nOK == 0 {
		return "", fmt.Errorf("resum: cap bloc s'ha pogut resumir")
	}
	cos := capRunes(strings.Join(resums, "\n---\n"), 16000)
	instrComb, capComb := instrResum(combineInstr, lang, "Partial summaries")
	return summarizeText(ctx, client, prim, fb, instrComb, capComb+cos)
}

const (
	// summarizeChunkRunes és la mida objectiu de cada bloc que es resumeix
	// per separat; summarizeMaxParts, el nombre màxim de crides (map) abans
	// de fusionar blocs, perquè una conversa enorme no faci 80 crides.
	summarizeChunkRunes = 12000
	summarizeMaxParts   = 6
	// summarizeMaxTokens: amb 1.024 el traspàs d'una tasca llarga perdia
	// fitxers, decisions i errors oberts; 4.096 dona marge per a tot.
	summarizeMaxTokens = 4096
	// convoMsgRunes és el tros de cada missatge que veu el resumidor (abans
	// 2.000: una sortida de tests o un diff quedava sense l'error).
	convoMsgRunes = 6000
)

// El resum és un traspàs (handoff, com el de Codex): l'escriu qui deixa la
// feina perquè una altra instància la continuï sense rellegir res. Les
// seccions fixes fan que el pendent i els errors oberts no es perdin entre
// la narració, que és el que passava amb un «resum dens» lliure.
const handoffSeccions = "Use exactly these sections, in this order, and leave out the empty ones:\n" +
	"GOAL: what the user wants, in their words when possible.\n" +
	"DONE: what is finished, and how it was checked.\n" +
	"PENDING: what is left, in order; the next concrete step first.\n" +
	"DECISIONS: decisions made and why, and constraints the user set.\n" +
	"FILES: files touched or created and what changed in each (exact paths).\n" +
	"OPEN ERRORS: errors or failing tests that are still open, with the exact message.\n" +
	"Keep exact names, paths, commands and identifiers. No assessment and no questions."

const summarizeInstr = "Write a handoff note for this working conversation with a coding agent: another instance of the agent will continue the work from your note alone, without rereading anything. Be DENSE (at most about 100 lines).\n" +
	handoffSeccions + "\nReply ONLY with the note."

const combineInstr = "Combine these partial handoff notes of the same working conversation into a single DENSE handoff note (at most about 100 lines), without losing any decision, file, error or exact command; what a later part says is done is no longer pending.\n" +
	handoffSeccions + "\nReply ONLY with the combined note."

// instrResum tanca una consigna de resum amb la directiva d'idioma (va al
// system) i torna a part la capçalera del text que ve a continuació (va al
// missatge d'usuari, davant del text).
func instrResum(base, lang, capçalera string) (system, cap string) {
	return base + "\n" + config.LanguageDirective(lang), capçalera + ":\n"
}

// convoText renderitza la conversa a text pla amb capçalera de rol i les
// eines, retallant cada missatge per no menjar-se el context del resumidor.
func convoText(msgs []llm.Message) string {
	var b strings.Builder
	for _, m := range msgs {
		text := m.Content
		if len(m.ToolCalls) > 0 {
			var tcs []string
			for _, tc := range m.ToolCalls {
				tcs = append(tcs, tc.Function.Name+" "+tc.Function.Arguments)
			}
			text += "\n[tools: " + strings.Join(tcs, " · ") + "]"
		}
		if len(text) > convoMsgRunes {
			count := 0
			for pos := range text {
				if count == convoMsgRunes {
					text = text[:pos] + "…(truncated)"
					break
				}
				count++
			}
		}
		b.WriteString("\n[")
		b.WriteString(m.Role)
		b.WriteString("]\n")
		b.WriteString(text)
		b.WriteByte('\n')
	}
	return b.String()
}

// Avoid the cliff where one byte beyond the local window forced six
// small summaries and a merge. Use byte-bounded UTF-8 chunks with room for
// instructions and output. Keep the existing six-call cap and generic
// strategy on unknown targets and exceptionally long conversations.
func summaryParts(text string, room int) []string {
	if room > summarizeChunkRunes && len(text) <= room*summarizeMaxParts {
		var parts []string
		rest := text
		for len(rest) > room && len(parts) < summarizeMaxParts-1 {
			at := room
			// Prefer a nearby message boundary over a hard split.
			if i := strings.LastIndex(rest[:at], "\n["); i > room*3/4 && len(rest)-i <= room*(summarizeMaxParts-1-len(parts)) {
				at = i
			} else if i := strings.LastIndexByte(rest[:at], '\n'); i > room*3/4 && len(rest)-i-1 <= room*(summarizeMaxParts-1-len(parts)) {
				at = i + 1
			}
			for at > 0 && !utf8.RuneStart(rest[at]) {
				at--
			}
			if at == 0 {
				break
			}
			parts = append(parts, rest[:at])
			rest = rest[at:]
		}
		if len(rest) <= room {
			return append(parts, rest)
		}
	}
	size := max(summarizeChunkRunes, (utf8.RuneCountInString(text)+summarizeMaxParts-1)/summarizeMaxParts)
	parts := splitText(text, size)
	if len(parts) > summarizeMaxParts {
		parts[summarizeMaxParts-1] = strings.Join(parts[summarizeMaxParts-1:], "")
		parts = parts[:summarizeMaxParts]
	}
	return parts
}

// splitText parteix un text en trossos de ~size runes, procurant tallar en
// un salt de línia per no partir un missatge pel mig.
func splitText(s string, size int) []string {
	if size <= 0 || len(s) <= size {
		return []string{s}
	}
	var out []string
	// Track byte offsets for zero-copy slices while counting Unicode runes.
	start, count, last, lastCount := 0, 0, -1, 0
	for pos, r := range s {
		if r == '\n' && count > size/2 {
			last, lastCount = pos, count
		}
		if count == size {
			if last < 0 {
				last, lastCount = pos, count
			}
			out = append(out, s[start:last])
			start, count, last = last, count-lastCount, -1
		}
		count++
	}
	return append(out, s[start:])
}

// summarizeText fa una crida de resum: la consigna com a system i el text a
// resumir com a missatge d'usuari (abans tot anava en un sol missatge
// d'usuari i el model confonia les instruccions amb la conversa).
func summarizeText(ctx context.Context, client *llm.Client, prim llm.Target, fb *llm.Target, instr, cos string) (string, error) {
	cctx, cancel := context.WithTimeout(ctx, 180*time.Second)
	defer cancel()
	// P12: si hi ha un rol petit, resumeix ell (i el principal, de reserva).
	prim, fb = targetsResum(ctx, prim, fb)
	out, _, err := client.ChatFO(cctx, prim, fb,
		[]llm.Message{{Role: "system", Content: instr}, {Role: "user", Content: cos}}, 0.3, summarizeMaxTokens, nil)
	if err != nil {
		return "", fmt.Errorf("resum: %w", err)
	}
	if strings.TrimSpace(out) == "" {
		return "", fmt.Errorf("resum buit")
	}
	return strings.TrimSpace(out), nil
}
