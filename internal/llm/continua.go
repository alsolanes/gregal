package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// MaxContinuacions és el sostre de torns «continua» automàtics quan una
// resposta es talla per max_tokens amb feina feta (text o crides). Cada
// continuació torna a enviar l'historial sencer: més enllà d'aquest nombre
// el model segurament està en bucle i és millor lliurar el que hi ha.
const MaxContinuacions = 3

// MaxReintentsCridaTallada és quants cops es torna a demanar una crida
// d'eina tallada per max_tokens abans de rendir-s'hi. Variable pels tests.
var MaxReintentsCridaTallada = 1

// MaxDuradaReintentDoblat: si l'intent tallat ha trigat més de la meitat
// d'això, el reintent no dobla max_tokens. Variable pels tests.
var MaxDuradaReintentDoblat = 120 * time.Second

// TruncationNotice és l'avís que es passa pel RetryHook quan una resposta
// tallada per max_tokens es continua o es reintenta. No és un error de
// debò: és el canal que totes les superfícies (TUI, -p, web, Telegram) ja
// pinten, i RetryNote el reconeix per mostrar-lo tal qual.
type TruncationNotice struct {
	N, Max    int    // continuació en curs i sostre
	Tool      string // eina amb arguments incomplets (buit = text tallat)
	Budget    int    // max_tokens de la continuació
	Exhausted bool   // s'ha arribat al sostre: es lliura el que hi ha
}

func (n *TruncationNotice) Error() string {
	switch {
	case n.Exhausted:
		return fmt.Sprintf("resposta tallada per max_tokens %d cops: es conserva el text parcial", n.Max+1)
	case n.Tool != "":
		return fmt.Sprintf("crida a %s tallada per max_tokens (no s'executa) · reintent %d/%d amb max_tokens %d", n.Tool, n.N, n.Max, n.Budget)
	default:
		return fmt.Sprintf("resposta tallada per max_tokens · continuant %d/%d", n.N, n.Max)
	}
}

// teSortida diu si el tall porta feina que no es pot llençar: text de
// resposta o crides d'eina (encara que siguin a mitges).
func (e *LengthError) teSortida() bool {
	return e != nil && (strings.TrimSpace(e.Text) != "" || len(e.Calls) > 0)
}

// amb adjunta al tall el que el model havia arribat a escriure.
func (e *LengthError) amb(text string, calls []ToolCall) *LengthError {
	e.Text, e.Calls = text, calls
	return e
}

// argsComplets diu si els arguments d'una crida són un objecte JSON sencer.
// Un tall per max_tokens a mig argument deixa JSON invàlid; buit també
// compta com a incomplet, perquè amb length vol dir que el tall ha arribat
// just després del nom.
func argsComplets(raw string) bool {
	raw = strings.TrimSpace(raw)
	return strings.HasPrefix(raw, "{") && json.Valid([]byte(raw))
}

const promptContinua = "Your previous reply was cut off by the output token limit. Continue exactly where you stopped: do not repeat anything you already wrote and do not add any preamble. If you stopped inside a code block, do not open a new one: write the rest of its content directly, then close it."

func promptCridaTallada(tool string, raonat bool) string {
	p := fmt.Sprintf("Your previous reply hit the output token limit while you were writing a call to the tool `%s`. The call was cut off and was NOT executed; no tool call from that reply was executed. Do not repeat the text you already wrote. Issue the tool call again, and if its arguments are large (for example a long file), split the work into several smaller calls so each call fits in the output limit: write the first part with `write`, then the rest with `write` and `append: true`, each call under ~3,000 tokens (about 150 lines). A call that is cut off again will not be retried.", tool)
	if raonat {
		p += " Most of that output went into your thinking: do not draft the file (or any large argument) in your thinking. Write the first part now with `write` and continue with `append: true`."
	}
	return p
}

// promptLimitPujat és la consigna quan el reintent ja porta un límit més alt:
// no cal partir res, només tornar a fer la crida sencera.
func promptLimitPujat(tool string, raonat bool) string {
	p := "Your previous reply hit the output token limit and was cut off; nothing from it was executed. The limit is higher for this reply: "
	if tool != "" {
		p += fmt.Sprintf("issue the call to `%s` again, complete, without repeating the text you already wrote.", tool)
	} else {
		p += "act now (write the file or make the call) instead of planning it in your thinking."
	}
	if raonat {
		p += " Do not draft the file (or any large argument) in your thinking: write it directly in the call."
	}
	return p
}

const promptRaonamentTallat = "Your previous reply hit the output token limit while you were still thinking: nothing was written and no tool call was made. Do not draft the file (or any large argument) in your thinking. Act now: if you need to write a large file, write the first part now with `write`, then the rest with `write` and `append: true`, each call under ~3,000 tokens."

// raonatSobretot diu si el tall s'ha menjat el pressupost pensant: el
// pensament passa de tot el que ha arribat de text i arguments. És el cas
// del model que redacta el fitxer sencer dins del raonament.
func (e *LengthError) raonatSobretot() bool {
	sortida := len([]rune(e.Text))
	for _, c := range e.Calls {
		sortida += len([]rune(c.Function.Arguments))
	}
	return e.Reasoned > sortida
}

// continuaTallat embolcalla una crida al model perquè una resposta tallada
// per max_tokens no es perdi mai:
//
//   - el text parcial es conserva i es demana un torn «continua» que
//     l'allarga, fins a MaxContinuacions cops;
//   - una crida d'eina amb arguments incomplets no s'executa mai: es
//     descarta i es torna a demanar amb el doble de pressupost (fins al
//     sostre) i la indicació de partir la feina en trossos;
//   - si el tall arriba amb totes les crides senceres, es donen per bones;
//   - si s'esgoten les continuacions, o una continuació falla, es lliura
//     el text acumulat amb una nota, en comptes d'un error que el llençaria.
//
// onToken rep el text dels trossos que la crida no havia ensenyat (mode
// recuperació o resposta no-streaming) perquè la pantalla i el retorn
// coincideixin. Cada pas s'avisa pel RetryHook amb un *TruncationNotice.
//
// eines diu si la crida porta eines: només llavors un tall que és tot
// pensament (cap text, cap crida) es continua amb la consigna d'escriure
// ja i per parts. Sense eines, aquest tall puja tal qual com a error.
//
// Un tall que se l'ha menjat el pensament es reintenta amb un graó menys
// de raonament (menysRaonament): el do rep el context de cada intent.
func continuaTallat(ctx context.Context, msgs []Message, maxTokens int, eines bool, onToken func(string), do cridaModel) (string, []ToolCall, error) {
	return continuaTallatDe(ctx, "", msgs, maxTokens, eines, onToken, do)
}

// continuaTallatDe és continuaTallat amb la clau del proveïdor i el model
// (clau): un pas d'agent (amb eines) sense límit al rol demana des del primer
// intent el límit que aquest proveïdor accepta (limitPerDefecte), en comptes
// del límit per defecte del servidor (4.096 tokens a DeepSeek, el que tingui
// configurat un llama.cpp), que tallava cada fitxer llarg al primer intent.
func continuaTallatDe(ctx context.Context, clau string, msgs []Message, maxTokens int, eines bool, onToken func(string), do cridaModel) (string, []ToolCall, error) {
	do = reintentaBuida(do)
	var acc strings.Builder
	cur, budget, dctx := msgs, maxTokens, ctx
	posat := false
	if budget <= 0 && eines && clau != "" {
		if d := limitPerDefecte(clau); d > 0 {
			budget, posat = d, true
		}
	} else if room := reasoningRoom(ctx, clau); eines && room > budget {
		budget, posat = room, true
	}
	emet := func(s string) {
		if s != "" && onToken != nil {
			onToken(s)
		}
	}
	trencades := 0
	// posat: el pressupost de l'intent l'hem posat nosaltres (el rol no en
	// tenia), no el rol; si el proveïdor el rebutja, es baixa al que diu
	// que accepta o es torna a 0, i es recorda per a la clau.
	for n := 0; ; n++ {
		// Una continuació que comença un bloc nou a dins del bloc que el tall
		// ha deixat obert el tancaria a mitja paraula (vegeu juntaTros).
		tok, junta, buida := onToken, func(s string) string { return s }, func() {}
		if n > 0 {
			if prev := acc.String(); blocObert(prev) {
				f := &filtreTros{acc: prev, out: onToken}
				if onToken != nil {
					tok, buida = f.token, f.buida
				}
				junta = func(s string) string { return juntaTros(prev, s) }
			}
		}
		inici := time.Now()
		text, calls, err := do(dctx, cur, budget, tok)
		if err != nil && posat && budget > 0 && !hiHaTall(err) && ctx.Err() == nil && limitRebutjat(err) {
			// El proveïdor no accepta el pressupost que hi hem posat nosaltres
			// (un model amb sortida més curta): es baixa al màxim que diu
			// l'error o, si no en diu cap, es torna al seu límit.
			limit := limitDeLError(err, budget)
			budget = max(limit, maxTokens)
			text, calls, err = do(dctx, cur, budget, tok)
			// Si amb menys pressupost també el refusa, el problema era un altre.
			if limit > 0 || err == nil || hiHaTall(err) {
				recordaLimit(clau, limit)
			}
		}
		durada := time.Since(inici)
		buida()
		if err == nil {
			acc.WriteString(junta(text))
			return acc.String(), calls, nil
		}
		le := tallContinuable(err, eines)
		if le == nil {
			return lliuraFallada(ctx, acc.String(), text, calls, err, emet)
		}
		if eines {
			le.Text, le.Calls = cridesCrues(le.Text, le.Calls)
		}
		le.Text = junta(le.Text)
		if !le.Partial {
			emet(le.Text)
		}
		acc.WriteString(le.Text)
		trencada := cridaTrencada(le)
		if len(le.Calls) > 0 && trencada == "" {
			// Tallat just després de crides senceres: són executables.
			return acc.String(), le.Calls, nil
		}
		if trencada != "" {
			trencades++
		}
		// Una crida que ja s'ha tornat a tallar després d'una consigna de
		// partir-la no millorarà amb un tercer intent igual: cada un són
		// minuts en un model lent. Es deixa de reintentar i es diu al model.
		if n >= MaxContinuacions || ctx.Err() != nil || trencades > MaxReintentsCridaTallada {
			return alSostre(ctx, acc.String(), err, n, budget, trencada, emet)
		}
		var prompt string
		abans := budget
		prompt, budget = reintent(le, trencada, budget, durada)
		posat = abans <= 0 && budget > 0
		if le.raonatSobretot() {
			dctx = menysRaonament(ctx)
		}
		if hook := retryHookFrom(ctx); hook != nil {
			hook(n+1, MaxContinuacions, 0, &TruncationNotice{N: n + 1, Max: MaxContinuacions, Tool: trencada, Budget: budget})
		}
		cur = conversaReintent(msgs, acc.String(), prompt)
	}
}

// PresupostSenseLimit és el max_tokens del reintent d'un tall quan el rol no
// en té cap.
const PresupostSenseLimit = 16384

type reasoningRoomKey struct{}

// WithReasoningRoom diu quants tokens de sortida caben en aquest pas. El
// max_tokens del rol mesura la resposta, però el proveïdor hi compta també el
// raonament: un model que rumia un joc sencer abans d'escriure'l se'l menjava
// tot i el pas es tallava. Només val per a passos amb eines que raonen.
func WithReasoningRoom(ctx context.Context, room int) context.Context {
	return context.WithValue(ctx, reasoningRoomKey{}, room)
}

func reasoningRoom(ctx context.Context, clau string) int {
	room, _ := ctx.Value(reasoningRoomKey{}).(int)
	if mode := thinkMode(ctx); clau == "" || mode == "no" || mode == "none" {
		return 0
	}
	if v, ok := limitsAcceptats.Load(clau); ok {
		room = min(room, v.(int))
	}
	return room
}

// clauLimit és la clau de limitsAcceptats, o "" (no posar cap límit) per als
// protocols natius, que ja tenen el seu per defecte (Anthropic, 8.192).
func clauLimit(baseURL, model string) string {
	switch ProviderTypeFor(baseURL) {
	case ProviderAnthropic, ProviderOpenAIResponses, ProviderOllama:
		return ""
	}
	return baseURL + "|" + model
}

// limitsAcceptats recorda, per proveïdor i model, el max_tokens que es posa
// quan el rol no en té: PresupostSenseLimit si no s'ha rebutjat mai, el
// màxim que ha dit l'error, o -1 (no posar-ne cap).
var limitsAcceptats sync.Map

func limitPerDefecte(clau string) int {
	if v, ok := limitsAcceptats.Load(clau); ok {
		return v.(int)
	}
	return PresupostSenseLimit
}

func recordaLimit(clau string, budget int) {
	if clau == "" {
		return
	}
	if budget <= 0 {
		budget = -1
	}
	limitsAcceptats.Store(clau, budget)
}

// reMaxSortida treu el màxim de sortida que diu l'error d'un proveïdor:
// DeepSeek «the valid range of max_tokens is [1, 8192]», OpenAI «supports at
// most 4096 completion tokens», Anthropic «> 8192, which is the maximum».
var reMaxSortida = regexp.MustCompile(`(?i)(?:range of max_tokens is \[\s*1\s*,\s*(\d+)\s*\]|at most (\d+) (?:completion|output) tokens|> ?(\d+), which is the maximum)`)

// limitDeLError és el pressupost per tornar a provar després que el
// proveïdor rebutgi el nostre: el que diu que accepta, o 0 (el seu límit).
func limitDeLError(err error, provat int) int {
	m := reMaxSortida.FindStringSubmatch(err.Error())
	for _, g := range m[min(1, len(m)):] {
		if n, e := strconv.Atoi(g); e == nil && n > 0 && n < provat {
			return n
		}
	}
	return 0
}

// rePeticioRebutjada: el proveïdor ha refusat la petició tal com era.
var rePeticioRebutjada = regexp.MustCompile(`HTTP (?:400|422)\b`)

// limitRebutjat diu si l'error pot ser el proveïdor refusant el pressupost de
// sortida: una petició invàlida (400 o 422) o un missatge que diu el seu
// màxim. Una clau dolenta, un 5xx o la xarxa caiguda no en diuen res, i
// prendre'ls per un rebuig deixava el model sense pressupost fins a reiniciar
// i repetia la crida sencera.
func limitRebutjat(err error) bool {
	s := err.Error()
	return rePeticioRebutjada.MatchString(s) || reMaxSortida.MatchString(s)
}

// hiHaTall diu si l'error és un tall per longitud.
func hiHaTall(err error) bool {
	_, ok := AsLengthError(err)
	return ok
}

// cridaModel és una crida al model amb el context, la conversa i el
// pressupost de l'intent.
// onToken és on la crida ha d'ensenyar el text que va arribant (pot ser nil).
type cridaModel func(ctx context.Context, msgs []Message, budget int, onToken func(string)) (string, []ToolCall, error)

// nomesRaonat diu si el tall és tot pensament: ni text ni crida.
func (e *LengthError) nomesRaonat() bool {
	return e.Reasoned > 0 && !e.teSortida()
}

// tallContinuable torna el tall si continuaTallat el pot continuar (porta
// text o crides, o, amb eines, és tot pensament), o nil si no.
func tallContinuable(err error, eines bool) *LengthError {
	le, ok := AsLengthError(err)
	if ok && (le.teSortida() || eines && le.nomesRaonat()) {
		return le
	}
	return nil
}

// conversaReintent és la conversa original, el que ja s'ha escrit com a
// missatge de l'assistent (si n'hi ha) i la consigna del reintent.
func conversaReintent(msgs []Message, acc, prompt string) []Message {
	cur := append([]Message(nil), msgs...)
	if strings.TrimSpace(acc) != "" {
		cur = append(cur, Message{Role: "assistant", Content: acc})
	}
	return append(cur, Message{Role: "user", Content: prompt})
}

// cridaTrencada torna el nom de la primera crida del tall que no es pot
// executar, o "" si totes són senceres.
func cridaTrencada(le *LengthError) string {
	for _, c := range le.Calls {
		if le.Exhaurit || !argsComplets(c.Function.Arguments) {
			if c.Function.Name == "" {
				return "(sense nom)"
			}
			return c.Function.Name
		}
	}
	return ""
}

// reintent tria la consigna i el pressupost del torn que segueix un tall:
// continuar el text tal qual, o, si s'ha perdut una crida (o tot ha estat
// pensament), tornar-la a demanar per parts amb el doble de pressupost.
func reintent(le *LengthError, trencada string, budget int, durada time.Duration) (string, int) {
	// A shell command already filling a large generation is better split
	// than retried with twice the budget. Never execute the partial call.
	if trencada == "bash" && budget >= 8192 && !le.raonatSobretot() {
		return "The shell call exceeded the output limit. Nothing from this reply ran. Issue one short command for the next missing fact. Avoid enumerating data inline. Split larger work into separate steps.", budget
	}
	prompt := promptContinua
	switch {
	case trencada != "":
		prompt = promptCridaTallada(trencada, le.raonatSobretot())
	case le.nomesRaonat():
		prompt = promptRaonamentTallat
	default:
		return prompt, budget
	}
	// Sense límit al rol, el tall l'ha posat el servidor (llama.cpp, un
	// proxy o DeepSeek tenen un límit per defecte quan no se'n demana cap):
	// doblar 0 és 0 i el model havia de partir el fitxer en quatre crides.
	// Es demana un límit explícit, com fan altres agents.
	if budget <= 0 && (trencada != "" || le.nomesRaonat()) {
		return promptLimitPujat(trencada, le.raonatSobretot()), PresupostSenseLimit
	}
	// Doblar el límit només té sentit si l'intent doblat és ràpid: a un
	// model local de 30 tokens/s, 16384 tokens són vuit minuts i el model
	// segueix tallant-se (el problema és la crida gegant, no el límit).
	if durada*2 <= MaxDuradaReintentDoblat {
		if d := dobla(budget); d > budget {
			budget = d
		}
	}
	return prompt, budget
}

// menysRaonament baixa un graó el raonament del rol per al reintent: a
// low, o sense raonament si el rol ja era low (no n'hi ha de més baix).
func menysRaonament(ctx context.Context) context.Context {
	mode := "low"
	switch thinkMode(ctx) {
	case "no", "none":
		return ctx
	case "low":
		mode = "no"
	}
	return context.WithValue(WithThink(ctx, mode), esforcRebaixatKey{}, true)
}

type esforcRebaixatKey struct{}

// esforcRebaixat diu si l'esforç del context és el d'un reintent
// (menysRaonament) i no el del rol: un rebuig d'aquest valor no s'ha de
// recordar per a les peticions del rol.
func esforcRebaixat(ctx context.Context) bool {
	v, _ := ctx.Value(esforcRebaixatKey{}).(bool)
	return v
}

// lliuraFallada decideix què es torna quan un intent falla per una cosa que
// no és un tall que es pugui continuar.
func lliuraFallada(ctx context.Context, acc, text string, calls []ToolCall, err error, emet func(string)) (string, []ToolCall, error) {
	if acc == "" {
		// Primer intent: el que digui la crida, tal qual (algunes vies
		// tornen text útil al costat de l'error).
		return text, calls, err
	}
	if ctx.Err() != nil {
		return acc, nil, err
	}
	// Una continuació ha fallat però ja hi ha feina: es lliura amb el
	// motiu, no es llença.
	nota := fmt.Sprintf("\n\n[resposta incompleta: la continuació ha fallat (%v)]", err)
	emet(nota)
	return acc + nota, nil, nil
}

// alSostre lliura el que hi ha quan s'acaben les continuacions. Si no hi ha
// res (tots els intents han estat pensament), puja el tall com a error.
func alSostre(ctx context.Context, acc string, err error, n, budget int, trencada string, emet func(string)) (string, []ToolCall, error) {
	if ctx.Err() != nil {
		return acc, nil, ctx.Err()
	}
	if acc == "" && trencada == "" {
		return "", nil, err
	}
	if hook := retryHookFrom(ctx); hook != nil {
		hook(n, MaxContinuacions, 0, &TruncationNotice{N: n, Max: MaxContinuacions, Exhausted: true})
	}
	nota := fmt.Sprintf("\n\n[resposta tallada: s'ha arribat al límit de sortida (max_tokens %d) després de %d continuacions]", budget, n)
	if trencada != "" {
		nota = fmt.Sprintf("\n\n[resposta tallada: la crida a %s ha quedat incompleta per max_tokens i no s'ha executat]", trencada)
	}
	emet(nota)
	if trencada != "" {
		// Un èxit sense crides el llegiria el bucle de l'agent com la
		// resposta final i acabaria la tasca amb una eina a mitges.
		return acc + nota, nil, &CallTruncatedError{Tool: trencada, MaxTokens: budget}
	}
	return acc + nota, nil, nil
}

// CallTruncatedError diu que una crida d'eina continuava tallada per
// max_tokens després de totes les continuacions: no s'ha executat. Es puja
// com a error (i no com a resposta sense crides) perquè qui crida no la
// confongui amb la resposta final del model.
type CallTruncatedError struct {
	Tool      string
	MaxTokens int
}

func (e *CallTruncatedError) Error() string {
	return fmt.Sprintf("the call to %s was cut by the output limit (max_tokens %d) and was not executed", e.Tool, e.MaxTokens)
}

// MaxEmptyRetries és quants cops es torna a demanar una resposta buida
// (sense text ni crides d'eina, i no per pressupost) abans de rendir-s'hi.
// EmptyRetryWait és la primera espera; es dobla a cada intent, i entre totes
// no passen d'EmptyRetryMaxWait: una resposta buida no és una caiguda del
// servidor, i esperar-hi més no l'arregla (abans eren 2+4+8 s per acabar
// tornant el mateix error). Variables perquè els tests les escurcin.
var (
	MaxEmptyRetries   = 3
	EmptyRetryWait    = 500 * time.Millisecond
	EmptyRetryMaxWait = 4 * time.Second
)

// promptBuida és la consigna dels reintents d'una resposta buida a partir
// del segon: demanar exactament el mateix a un model que s'ha quedat pensant
// i no ha escrit res sol donar el mateix.
const promptBuida = "Your previous reply was empty. Answer now: either call a tool or write your reply."

// esperaBuida espera d abans d'un reintent de resposta buida, o torna
// l'error del context si es cancel·la abans. Variable perquè els tests no
// dormin de debò.
var esperaBuida = func(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// reintentaBuida torna a fer la crida quan el model torna una resposta
// buida. Abans un sol stream tallat pel proveïdor («finish_reason ""»)
// acabava el torn a mitja tasca amb una resposta parcial. No es repeteix
// res que l'usuari hagi vist: una resposta buida no ha emès cap text (el
// pensament, si n'hi havia, sí que es pot repetir). Cada intent s'avisa
// pel RetryHook, com la resta de reintents.
//
// El primer reintent és la mateixa petició (un tall del proveïdor es cura
// sol). Els següents hi afegeixen promptBuida com a últim missatge d'usuari:
// només a la petició del reintent, mai a la conversa de qui crida. Si el
// servidor rebutja la petició amb la consigna (plantilles que no admeten dos
// missatges d'usuari seguits), es deixa de posar i es conserva l'error de
// resposta buida, que és el que qui crida sap tractar.
func reintentaBuida(do cridaModel) cridaModel {
	return func(ctx context.Context, msgs []Message, budget int, onToken func(string)) (string, []ToolCall, error) {
		text, calls, err := do(ctx, msgs, budget, onToken)
		wait, esperat := EmptyRetryWait, time.Duration(0)
		consigna := true
		for i := 1; i <= MaxEmptyRetries; i++ {
			var buida *EmptyReplyError
			if err == nil || !errors.As(err, &buida) || ctx.Err() != nil {
				break
			}
			// El model ha volgut cridar una eina en una crida que no en
			// porta (síntesi final): tornar-ho a demanar tal qual donaria el
			// mateix. Només es reintenten els talls (finish "" o stop).
			if f := strings.ToLower(buida.Finish); f == "tool_calls" || f == "function_call" {
				break
			}
			if wait > EmptyRetryMaxWait-esperat {
				wait = max(EmptyRetryMaxWait-esperat, 0)
			}
			if hook := retryHookFrom(ctx); hook != nil {
				hook(i, MaxEmptyRetries+1, wait, err)
			}
			if esperaBuida(ctx, wait) != nil {
				return text, calls, err
			}
			esperat += wait
			wait *= 2
			if i == 1 || !consigna {
				text, calls, err = do(ctx, msgs, budget, onToken)
				continue
			}
			vist, tok := false, onToken
			if onToken != nil {
				tok = func(s string) { vist = true; onToken(s) }
			}
			t, cs, e := do(ctx, conversaReintent(msgs, "", promptBuida), budget, tok)
			if e != nil && !vist && ctx.Err() == nil && !hiHaTall(e) && !errors.As(e, &buida) {
				// La petició amb la consigna ha fallat d'una altra manera i
				// sense ensenyar res: pot ser la consigna mateixa, així que no
				// es torna a posar i l'error que queda és el de la resposta
				// buida.
				consigna = false
				continue
			}
			text, calls, err = t, cs, e
		}
		return text, calls, err
	}
}
