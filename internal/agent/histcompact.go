package agent

// Fer lloc a l'historial de l'agent a mig torn, per aquest ordre:
//
//  1. Emmascarar les sortides d'eina VELLES (P5): la sortida d'un `read`
//     del pas tres es canvia per «[output of `read foo.go` cleared …; call
//     the tool again if you need it]». Es pot recuperar (tornant a cridar
//     l'eina), no perd cap decisió i acostuma a recuperar la major part del
//     context. Es fa PER BLOCS i amb histèresi: quan es passa el llindar,
//     s'emmascara tot fins a les últimes KeepRecentToolOutputs d'un sol
//     cop, i encara més si cal per baixar a MaskLowWater. Així la caché de
//     prefix només es trenca de tant en tant, no a cada pas (abans es
//     retallava a 600 caràcters tot el que no fos dels sis últims i la
//     frontera es movia a cada pas).
//  2. Només si emmascarar no basta, resumir amb el model (Summarize) tot
//     el que no siguin els últims passos i continuar amb «resum + cua»: el
//     resum és un traspàs (objectiu, fet, pendent, decisions, fitxers,
//     errors oberts).
//  3. Si el resum falla (model local penjat, timeout), retall segur: mai
//     es comença la cua per un missatge tool sense la crida que el demana,
//     que és un 400 en molts proveïdors.
//
// Cap etapa no separa mai una crida d'eina del seu resultat: emmascarar
// canvia el contingut però deixa els dos missatges, i els talls passen
// per SafeCut.
//
// L'historial pot dur el missatge system al davant (headless, web) o no
// (TUI, que l'afegeix a cada pas): es conserva on és i no es toca.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/redaction"
	"gregal/internal/tools"
)

const (
	// KeepRecentToolOutputs són els últims resultats d'eina que queden
	// sencers quan s'emmascara un bloc; els anteriors es canvien per una
	// nota recuperable (els de delegate, que no es poden recuperar, es
	// retallen a OldToolOutputMax).
	KeepRecentToolOutputs = 10
	OldToolOutputMax      = 600
	// MinKeepHisteresi és el mínim de resultats recents que es conserven
	// per baixar fins a MaskLowWater; per cabre a la finestra, si cal, se
	// n'emmascaren fins a deixar-ne dos. No baixa de 6: `read` pot respondre
	// «sense canvis» a un rang llegit fa poques crides, i aquella sortida ha
	// de seguir sencera.
	MinKeepHisteresi = 6
	// MaskLowWater és la fracció del llindar de compactació on es vol
	// deixar l'historial després d'emmascarar: prou lluny perquè el pas
	// següent no hi torni a arribar i hagi de moure la frontera.
	MaskLowWater = 0.75
	// MaskMinChars: una sortida més curta no val la pena emmascarar-la (la
	// nota ja fa uns 150 caràcters i la caché es trencaria per res).
	MaskMinChars = 400
	// KeepRecentOnCompact són els missatges de cua que sobreviuen sencers
	// a un resum (a més del resum i la tasca).
	KeepRecentOnCompact = 6
)

// errResACompactar: la capçalera només té la tasca; no hi ha passos a resumir.
var errResACompactar = errors.New("res a resumir")

// notaRetall és la nota d'abans (cap de 600 caràcters): les sessions
// desades encara en porten i no es tornen a tocar.
const notaRetall = "\n…[old output truncated to make room in the context: call the tool again if you need it in full]"

// notaRetallFill és la poda per a resums de subagents: re-delegar executa
// una altra cerca, no la mateixa, així que "torna a cridar" seria mentida.
const notaRetallFill = "\n…[subagent summary truncated to make room in the context: it cannot be fetched again; continue with the summary]"

// Les notes d'abans (en català) encara són a sessions desades: una sortida
// que ja en porta una no es torna a retallar.
const (
	notaRetallCA     = "\n…[sortida antiga retallada per fer lloc al context: torna a cridar l'eina si la necessites sencera]"
	notaRetallFillCA = "\n…[resum de subagent retallat per fer lloc al context: no es pot reobtenir; continua amb el resum]"
)

// Nota que substitueix una sortida emmascarada.
const (
	maskedCheckFailure = "ERROR: This verification step reported a failure. Details were cleared to free context. Check later results before drawing conclusions."
	maskedToolFailure  = "ERROR: This tool reported a failure. Details were cleared to free context. Check later results before retrying."
	maskedNotRun       = "NOT EXECUTED: Details were cleared to free context."
	maskedAction       = "[Tool output cleared to free context. Verify the current state before repeating an action.]"
	prefixEmmascarada  = "[output of `"
	sufixEmmascarada   = "call the tool again if you need it]"
)

func notaEmmascarada(desc string, mida int) string {
	return fmt.Sprintf("%s%s` cleared to free context (%d characters); %s", prefixEmmascarada, desc, mida, sufixEmmascarada)
}

// jaPodada diu si una sortida ja porta una nota (emmascarada o retallada).
func jaPodada(c string) bool {
	switch c {
	case maskedCheckFailure, maskedToolFailure, maskedNotRun, maskedAction:
		return true
	}
	return strings.HasSuffix(c, "\n"+maskedAction) || strings.HasSuffix(c, "\n"+maskedToolFailure) ||
		strings.HasPrefix(c, prefixEmmascarada) && strings.HasSuffix(c, sufixEmmascarada) ||
		strings.HasSuffix(c, notaRetall) || strings.HasSuffix(c, notaRetallFill) ||
		strings.HasSuffix(c, notaRetallCA) || strings.HasSuffix(c, notaRetallFillCA)
}

// descCrida és «read foo.go», «bash go test ./...»: el que cal per saber
// què es va demanar i tornar-ho a demanar.
func descCrida(name, args string) string {
	var v map[string]any
	if json.Unmarshal([]byte(args), &v) == nil {
		for _, k := range []string{"path", "file_path", "command", "pattern", "url", "query", "name"} {
			if s, ok := v[k].(string); ok && strings.TrimSpace(s) != "" {
				return name + " " + truncaRunes(strings.Join(strings.Fields(s), " "), 80)
			}
		}
	}
	return name
}

// PruneToolOutputs emmascara les sortides d'eina velles (totes menys les
// últimes KeepRecentToolOutputs) d'un sol cop. Torna l'historial nou
// (còpia) i quantes n'ha tocat.
func PruneToolOutputs(hist []llm.Message) ([]llm.Message, int) {
	return pruneToolOutputs(hist, KeepRecentToolOutputs)
}

// PruneToolOutputsUntil emmascara primer el bloc vell i, si fits encara
// diu que no, va emmascarant també les recents de la més antiga a la més
// nova fins a deixar-ne només dues de senceres. Passa quan un sol pas
// porta quatre lectures grosses: cap és «vella» i tot i així no hi caben.
func PruneToolOutputsUntil(hist []llm.Message, fits func([]llm.Message) bool) ([]llm.Message, int) {
	return pruneAmbHisteresi(hist, fits, nil)
}

// pruneAmbHisteresi és PruneToolOutputsUntil amb una segona meta: un cop
// es toca l'historial, continua fins que baix (si n'hi ha) també diu que
// sí, sense deixar menys de MinKeepHisteresi sortides recents per aquesta
// raó. Així el bloc emmascarat queda prou lluny del llindar.
func pruneAmbHisteresi(hist []llm.Message, fits, baix func([]llm.Message) bool) ([]llm.Message, int) {
	out, n := pruneToolOutputs(hist, KeepRecentToolOutputs)
	ok := func(h []llm.Message, keep int) bool {
		if !fits(h) {
			return false
		}
		return baix == nil || n == 0 || keep <= MinKeepHisteresi || baix(h)
	}
	for keep := KeepRecentToolOutputs - 1; keep >= 2 && !ok(out, keep+1); keep-- {
		var m int
		out, m = pruneToolOutputs(out, keep)
		n += m
	}
	return out, n
}

// Tool IDs are local to the assistant batch. A provider can reuse them
// on the next step. Do not infer identity from a later or ambiguous call.
func callsByResult(hist []llm.Message) map[int]llm.ToolCall {
	pairs := make(map[int]llm.ToolCall)
	batch := make(map[string]llm.ToolCall)
	for i, m := range hist {
		if m.Role != "tool" {
			clear(batch)
			if m.Role == "assistant" {
				for _, c := range m.ToolCalls {
					if _, duplicate := batch[c.ID]; duplicate {
						batch[c.ID] = llm.ToolCall{}
						continue
					}
					batch[c.ID] = c
				}
			}
			continue
		}
		c, ok := batch[m.ToolCallID]
		if !ok || c.ID == "" || (m.Name != "" && c.Function.Name != m.Name) {
			continue
		}
		pairs[i] = c
		delete(batch, m.ToolCallID)
	}
	return pairs
}

func pruneToolOutputs(hist []llm.Message, keepRecent int) ([]llm.Message, int) {
	return pruneToolOutputsIf(hist, keepRecent, callsByResult(hist), func(int) bool { return true })
}

func maskResult(m llm.Message, call llm.ToolCall) string {
	// Use the same evidence as transcript review. A failed or skipped
	// action must not become an invitation to run it again after pruning.
	result := newOutcome(call, 0)
	result.record(m)
	switch {
	case result.state == notRun:
		return maskedNotRun
	case result.Failed() && result.IsCheck():
		return maskedCheckFailure
	case result.Failed():
		return maskedToolFailure
	}
	name := call.Function.Name
	if name == "" {
		name = m.Name
	}
	if !IsReadOnlyTool(name) {
		return fmt.Sprintf("%s%s` cleared to free context]\n%s", prefixEmmascarada, descCrida(name, call.Function.Arguments), maskedAction)
	}
	return notaEmmascarada(descCrida(name, call.Function.Arguments), len(m.Content))
}

func pruneOldOutput(hist, out []llm.Message, i int, crides map[int]llm.ToolCall, processMasks *map[int]string) bool {
	changed := false
	if len(out[i].Images) > 0 {
		out[i].Images = nil
		changed = true
	}
	c := out[i].Content
	switch {
	case jaPodada(c):
	case out[i].Name == "delegate":
		// El resum d'un subagent no es pot tornar a demanar: se'n
		// queda el principi, com abans.
		if r := []rune(c); len(r) > OldToolOutputMax {
			out[i].Content = string(r[:OldToolOutputMax]) + fmt.Sprintf(" (%d characters in total)", len(c)) + notaRetallFill
			changed = true
		}
	case len([]rune(c)) > MaskMinChars:
		call := crides[i]
		name := call.Function.Name
		if *processMasks == nil && (name == "bash_background" || name == "bash_output" || name == "bash" && unfinishedCommand(c)) {
			masks := make(map[int]string)
			toolOutcomes(hist, masks)
			*processMasks = masks
		}
		var mask string
		if *processMasks != nil {
			mask = (*processMasks)[i]
		}
		if mask != "" && call.ID != "" {
			if len(mask) < len(c) {
				out[i].Content = mask
			}
		} else {
			out[i].Content = maskResult(out[i], call)
		}
		changed = true
	}
	return changed
}

func pruneToolOutputsIf(hist []llm.Message, keepRecent int, crides map[int]llm.ToolCall, eligible func(int) bool) ([]llm.Message, int) {
	out := append([]llm.Message(nil), hist...)
	recents := 0
	var processMasks map[int]string
	pruned := 0
	for i := len(out) - 1; i >= 0; i-- {
		if out[i].Role != "tool" {
			continue
		}
		recents++
		if recents <= keepRecent || !eligible(i) {
			continue
		}
		if pruneOldOutput(hist, out, i, crides, &processMasks) {
			pruned++
		}
	}
	return out, pruned
}

// SafeCut torna l'índex a partir del qual la cua té almenys keep
// missatges i no comença per un tool ni per un assistant amb tool_calls
// sense els seus resultats a dins (sí que pot començar per un assistant
// amb tool_calls, perquè els tool que el segueixen queden a la cua).
// Amb el system al davant, la cua mai l'inclou (es tracta a part).
func SafeCut(hist []llm.Message, keep int) int {
	inici := 0
	if len(hist) > 0 && hist[0].Role == "system" {
		inici = 1
	}
	cut := len(hist) - keep
	if cut < inici {
		cut = inici
	}
	// keep 0 deixa la cua buida (cut == len(hist)): no hi ha res a mirar.
	for cut > inici && cut < len(hist) && hist[cut].Role == "tool" {
		cut--
	}
	return cut
}

// tascaDe troba l'última consigna real de l'usuari al tros que es
// resumeix (no les guies internes), per repetir-la literal sota el resum:
// el resum pot parafrasejar-la i el model ha de tenir la petició exacta.
// Les guies i capçaleres es reconeixen en anglès i en el català d'abans
// (sessions desades abans que els prompts passessin a l'anglès).
//
// Una tirada llarga compacta més d'una vegada, i a la segona la consigna ja
// no és cap missatge: viu dins del resum anterior (o sota la capçalera d'un
// retall). Es recupera d'allà; abans es perdia la literal i només en quedava
// la paràfrasi del resum. I entre la consigna i el tall hi ha missatges
// d'usuari que no ho són (checkpoints autònoms, guies, interjeccions): no
// poden passar per la tasca.
func tascaDe(cap []llm.Message) string {
	for i := len(cap) - 1; i >= 0; i-- {
		m := cap[i]
		if m.Role != "user" {
			continue
		}
		c := strings.TrimSpace(m.Content)
		if t, ok := tascaDinsResum(c); ok {
			if t != "" {
				return t
			}
			continue
		}
		if c == "" || EsGuiaInterna(c) || strings.HasPrefix(c, "[Summary") || strings.HasPrefix(c, "[Resum") {
			continue
		}
		return c
	}
	return ""
}

const (
	capTascaResum  = "\n\nOriginal user task:\n"
	capTascaRetall = "[Task in progress — earlier steps were trimmed to fit the context]\n"
)

// tascaDinsResum llegeix la consigna que CompactHist o TrimKeepSafe van
// deixar escrita. ok diu si c és un d'aquests missatges; la tasca pot ser
// buida (un resum de sessió, que no en porta).
func tascaDinsResum(c string) (tasca string, ok bool) {
	if t, hi := strings.CutPrefix(c, strings.TrimSpace(capTascaRetall)); hi {
		return strings.TrimSpace(t), true
	}
	if !strings.HasPrefix(c, MarcaResum) {
		return "", false
	}
	_, t, hi := strings.Cut(c, capTascaResum)
	if !hi {
		return "", true
	}
	t, _, _ = strings.Cut(t, "\n"+MarcaResumFinal)
	return strings.TrimSpace(t), true
}

// guiesInternes són els missatges d'usuari que escriu el motor, no la
// persona, reconeguts pel principi (uns quants porten dades al final).
var guiesInternes = []string{
	avisAutomatic,
	GuiaTodosPendents, GuiaEinaText, GuiaVerificacioFallida, DoomGuide, GuiaFracasRepetit, AvisRespondre,
	GuiaCanviSenseComprovar, missingCheckGuidance, GuiaAnunciSenseFer, guideEmptyReply, guideFailedBatches, GuiaEdicioFallida, GuiaLotRepetit, GuiaCicleRepetit,
	PrefixErrorServidor, "La crida al model ha fallat", prefixCridaTallada,
	"STEP BUDGET:", "AUTONOMOUS CHECKPOINT:", "DEBUG MODE CHECK:",
	"The user sent this message while you were working:", "A stop hook asked you to keep working",
}

// EsGuiaInterna diu si un missatge «de l'usuari» l'ha escrit el motor.
func EsGuiaInterna(c string) bool {
	for _, g := range guiesInternes {
		if strings.HasPrefix(c, g) {
			return true
		}
	}
	return false
}

// CompactHist resumeix tot menys els últims keep missatges i torna
// «(system) + resum + tasca + cua». Si el resum falla, torna l'error i
// l'historial intacte: qui crida decideix el retall de recanvi. lang és la
// llengua del resum (la de la sessió).
func CompactHist(ctx context.Context, client *llm.Client, prim llm.Target, fb *llm.Target, hist []llm.Message, keep int, lang string) ([]llm.Message, error) {
	cut := SafeCut(hist, keep)
	inici := 0
	if len(hist) > 0 && hist[0].Role == "system" {
		inici = 1
	}
	if cut <= inici+1 {
		return hist, errResACompactar
	}
	capçalera := hist[inici:cut]
	resum, err := Summarize(ctx, client, prim, fb, capçalera, lang)
	if err != nil {
		return hist, err
	}
	var b strings.Builder
	b.WriteString(MarcaResum + "\n[Handoff note of the work done so far in this turn — continue from here without repeating finished work]\n")
	b.WriteString(resum)
	if t := tascaDe(capçalera); t != "" {
		// La tasca va sencera: retallada a 1.500 caràcters, una consigna
		// llarga perdia els requisits del final just en compactar.
		b.WriteString(capTascaResum + SenseMapa(t))
	}
	b.WriteString("\n" + MarcaResumFinal)
	out := make([]llm.Message, 0, len(hist)-cut+2)
	out = append(out, hist[:inici]...)
	out = append(out, llm.Message{Role: "user", Content: b.String()})
	// La cua perd els mapes vells (tots de cop, ara que la compactació ja
	// reescriu el principi): el torn següent en posarà un de sencer.
	out = append(out, senseMapesVells(hist[cut:])...)
	return out, nil
}

// TrimKeepSafe és TrimKeep amb tall segur: conserva el system i, si el
// tall es menja la consigna de l'usuari, la torna a posar davant de la
// cua (sense cap missatge user molts servidors responen 400 «No user
// query found», vist en viu amb llama.cpp).
func TrimKeepSafe(hist []llm.Message, keep int) []llm.Message {
	cut := SafeCut(hist, keep)
	inici := 0
	if len(hist) > 0 && hist[0].Role == "system" {
		inici = 1
	}
	out := make([]llm.Message, 0, len(hist)-cut+inici+1)
	out = append(out, hist[:inici]...)
	if t := tascaDe(hist[inici:cut]); t != "" && !teUser(hist[cut:]) {
		// Sencera, com a CompactHist: la tasca és el que no es pot perdre.
		out = append(out, llm.Message{Role: "user", Content: capTascaRetall + t})
	}
	return append(out, hist[cut:]...)
}

// senseMapesVells treu els mapes del projecte de tots els missatges menys
// el més nou, si aquest és un mapa sencer (un delta sense el seu mapa base
// no serveix i també se'n va).
func senseMapesVells(h []llm.Message) []llm.Message {
	darrer := -1
	for i := len(h) - 1; i >= 0; i-- {
		if h[i].Role == "user" && SenseMapa(h[i].Content) != h[i].Content {
			darrer = i
			break
		}
	}
	out := SenseMapesAntics(h)
	if darrer >= 0 && !strings.Contains(h[darrer].Content, " delta] ") {
		out[darrer] = h[darrer]
	}
	return out
}

func teUser(h []llm.Message) bool {
	for _, m := range h {
		if m.Role == "user" {
			return true
		}
	}
	return false
}

// RoomResult diu què ha calgut fer per fer lloc.
type RoomResult struct {
	Hist       []llm.Message
	Before     int // tokens estimats abans
	After      int // tokens estimats després
	Pruned     int // sortides d'eina retallades
	Summarized bool
	Trimmed    bool // retall de recanvi (el resum ha fallat)
	Err        error
}

// Changed diu si s'ha tocat res.
func (r RoomResult) Changed() bool { return r.Pruned > 0 || r.Summarized || r.Trimmed }

// Note és una línia per a la UI ("" si no s'ha fet res).
func (r RoomResult) Note() string {
	if !r.Changed() {
		return ""
	}
	parts := []string{}
	if r.Pruned > 0 {
		parts = append(parts, fmt.Sprintf("%d sortides velles retallades", r.Pruned))
	}
	if r.Summarized {
		parts = append(parts, "passos anteriors resumits")
	}
	if r.Trimmed {
		motiu := "sense model per resumir"
		if r.Err != nil {
			motiu = "el resum ha fallat: " + truncaRunes(r.Err.Error(), 120)
		}
		parts = append(parts, "retall dels passos més antics ("+motiu+")")
	}
	return fmt.Sprintf("context de l'agent %s → %s: %s", llm.FmtCount(r.Before), llm.FmtCount(r.After), strings.Join(parts, ", "))
}

// MakeRoom aplica les tres etapes fins que l'historial cap a la finestra.
// sys és el system prompt si NO és dins de hist (TUI); buit si ja hi és.
// client pot ser nil: aleshores no hi ha resum i es passa al retall. La
// mida es calcula amb el calibratge del model de prim (EstimaCalibrat).
func MakeRoom(ctx context.Context, client *llm.Client, prim llm.Target, fb *llm.Target, sys string, hist []llm.Message, window int) RoomResult {
	est := func(h []llm.Message) int {
		if sys != "" {
			h = append([]llm.Message{{Role: "system", Content: sys}}, h...)
		}
		return EstimaCalibrat(prim.Model, h)
	}
	res := RoomResult{Hist: hist}
	res.Before = est(hist)
	res.After = res.Before
	window = WindowOf(window)
	fits := func(h []llm.Message) bool { return !NeedsCompact(est(h), window) }
	if fits(hist) {
		return res
	}
	baix := func(h []llm.Message) bool {
		return float64(est(h)) <= float64(window)*CompactThreshold*MaskLowWater
	}
	// 1. Emmascarar per blocs, amb histèresi: és recuperable i barat.
	res.Hist, res.Pruned = pruneAmbHisteresi(hist, fits, baix)
	if fits(res.Hist) || client == nil && len(res.Hist) <= KeepRecentOnCompact+1 {
		res.After = est(res.Hist)
		return res
	}
	// 2. Resum dels passos anteriors amb el model (darrer recurs), en la
	// llengua de la directiva que tanca el system prompt (sigui a sys o
	// dins de hist).
	if client != nil && len(res.Hist) > KeepRecentOnCompact+1 {
		lang := config.LangOfPrompt(sys)
		if sys == "" && len(res.Hist) > 0 && res.Hist[0].Role == "system" {
			lang = config.LangOfPrompt(res.Hist[0].Content)
		}
		// Tria quanta cua recent cap amb el resum: si les últimes eines són
		// grosses, conservar-ne sis deixava el resultat al límit i la eina
		// següent tornava a compactar a cada pas.
		keep := KeepRecentOnCompact
		if low := int(float64(window) * CompactThreshold * MaskLowWater); low > 0 {
			tailBudget := max(0, low-6144)
			for keep > 1 && EstimaCalibrat(prim.Model, res.Hist[SafeCut(res.Hist, keep):]) > tailBudget {
				keep--
			}
		}
		if h, err := CompactHist(ctx, client, prim, fb, res.Hist, keep, lang); err == nil {
			res.Hist, res.Summarized = h, true
			oblidaLectures(ctx) // les lectures resumides ja no hi són
			// Deixa marge per sota del llindar: quedar-se just a prop feia
			// que la propera eina tornés a disparar la compactació a cada pas.
			if !baix(res.Hist) {
				var n int
				res.Hist, n = PruneToolOutputsUntil(res.Hist, baix)
				res.Pruned += n
			}
			if !fits(res.Hist) {
				var n int
				res.Hist, n = PruneToolOutputsUntil(res.Hist, fits)
				res.Pruned += n
			}
			res.After = est(res.Hist)
			return res
		} else if !errors.Is(err, errResACompactar) {
			res.Err = err
		}
	}
	// 3. Retall segur de recanvi (només si hi ha passos vells a treure).
	if len(res.Hist) > KeepRecentOnCompact+1 && (res.Err != nil || client == nil) {
		res.Hist = TrimKeepSafe(res.Hist, KeepRecentOnCompact)
		res.Trimmed = true
		oblidaLectures(ctx)
	}
	if !fits(res.Hist) {
		var n int
		res.Hist, n = PruneToolOutputsUntil(res.Hist, fits)
		res.Pruned += n
	}
	res.After = est(res.Hist)
	return res
}

type seguimentSessioKey struct{}

// WithSeguimentSessio diu a la compactació de quina sessió són les lectures
// que es resumeixen (la mateixa que rep ExecCtx). Sense, oblidar-les
// esborrava el seguiment de TOTES les sessions del procés.
func WithSeguimentSessio(ctx context.Context, sessio string) context.Context {
	return context.WithValue(ctx, seguimentSessioKey{}, sessio)
}

// oblidaLectures esborra el seguiment de lectures de la sessió del torn: la
// del context, la del subagent (que comparteix la del pare) o la del procés
// ("" a ExecCtx, com fan el TUI, el Telegram i el headless).
func oblidaLectures(ctx context.Context) {
	sessio, _ := ctx.Value(seguimentSessioKey{}).(string)
	if sessio == "" {
		sessio = delegateScopeFromContext(ctx).session
	}
	if sessio == "" {
		sessio = procSession
	}
	tools.OblidaSeguiment(sessio)
}

// CallPlan és la decisió prèvia sobre una crida d'eina d'un pas: resposta
// fixa (bloquejada o repetida), cal permís, o s'executa.
type CallPlan struct {
	Fixed  string // si no és buit, és la resposta i no s'executa
	Ask    bool   // cal permís de l'usuari (o --auto-approve)
	Reason string
	// ForceAsk: un hook pre_tool ha demanat confirmació; una aprovació
	// recordada de la sessió no la salta.
	ForceAsk bool
	// Persona: la crida toca una credencial de la persona (secrets.go). El
	// permís només el pot donar ella: ni recordat, ni aprovació automàtica,
	// ni revisor, ni un hook «allow».
	Persona bool
}

// Providers can omit the object for argumentless tools. All supplied tool
// parameters must be one complete object before any approval or side effect.
func validToolArgs(args string) bool {
	raw := strings.TrimSpace(args)
	return raw == "" || raw[0] == '{' && redaction.ValidObject(raw)
}

// PlanInspection is the no-prompt path used by terminal and Telegram
// planning. Return a result for each skipped call, including an unresolved ask.
func PlanInspection(pol *Policy, calls []llm.ToolCall) []CallPlan {
	plans := PlanCalls(pol, ModeInspect, nil, calls)
	count := 0
	for i := range plans {
		p := &plans[i]
		switch {
		case p.Fixed != "":
			continue
		case p.Ask:
			p.Fixed = "TOOL NOT AVAILABLE (read-only exploration): " + p.Reason
		case count >= MaxCridesPerPas:
			p.Fixed = deferredToolCall()
		default:
			count++
		}
	}
	return plans
}

// PlanCalls aplica, en ordre i d'una sola manera per a tots els bucles, la
// política i el detector de repeticions a les crides d'un pas. doom pot
// ser nil (subagents). La pregunta (question) no es planifica: cada UI la
// tracta a la seva manera.
func PlanCalls(pol *Policy, mode string, doom *DoomTracker, calls []llm.ToolCall) []CallPlan {
	out := make([]CallPlan, len(calls))
	for i, c := range calls {
		// Arguments que no són JSON (tallats o mal escapats): cada eina en
		// deia una cosa diferent («unexpected end of JSON input») i el model
		// tornava a enviar el mateix. Res s'executa i se li diu què ha passat.
		if !validToolArgs(c.Function.Arguments) {
			out[i] = CallPlan{Fixed: GuiaArgumentsTrencats(c.Function.Name), Reason: "arguments que no són JSON"}
			continue
		}
		dec, reason, persona := pol.DecideAmbPersona(mode, c.Function.Name, c.Function.Arguments)
		switch dec {
		case "deny":
			out[i] = CallPlan{Fixed: "TOOL BLOCKED: " + reason, Reason: reason}
			// Un nom que no existeix (d'un altre arnès, o inventat) no és
			// una eina prohibida: «blocked» feia que el model busqués una
			// altra manera de saltar-se el bloqueig en lloc de triar bé.
			if strings.HasPrefix(reason, motiuEinaDesconeguda) {
				out[i].Fixed = GuiaEinaDesconeguda(c.Function.Name)
			}
			continue
		case "ask":
			out[i] = CallPlan{Ask: true, Reason: reason, ForceAsk: persona, Persona: persona}
		case "allow":
		default:
			out[i] = CallPlan{Fixed: "TOOL BLOCKED: no explicit permission", Reason: "no explicit permission"}
			continue
		}
		if doom != nil && doom.Note(DoomSig(c.Function.Name, c.Function.Arguments)) {
			out[i] = CallPlan{Fixed: DoomGuide, Reason: "repetida"}
		}
	}
	return out
}
