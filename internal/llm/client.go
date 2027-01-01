package llm

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"gregal/internal/profile"
)

// Message és un missatge de chat (system, user, assistant, tool).
// Images (URLs o data: URLs) només tenen sentit a user/tool: en el wire
// OpenAI-compat el content passa a ser array de parts (text + image_url).
type Message struct {
	// ExactOutput marks a disposable, tightly constrained answer request.
	// This is sampling metadata. Never persist it in history or send it as a field.
	ExactOutput bool `json:"-"`
	// JSONFormat applies only to explicit machine-readable answer requests.
	JSONFormat JSONFormat `json:"-"`
	Role       string     `json:"role"`
	Content    string     `json:"content,omitempty"`
	Images     []string   `json:"-"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	Name       string     `json:"-"`
	// Speaker metadata belongs to durable companion history, not provider wire.
	SpeakerID   string `json:"speaker_id,omitempty"`
	SpeakerName string `json:"speaker_name,omitempty"`
	// Kind marca missatges especials d'un fil de colla: "debate" (discussió
	// i progrés, que l'app plega), "question" (la colla espera resposta) i
	// "result" (el resultat final). No s'envia mai al model.
	Kind string `json:"kind,omitempty"`
	// CrewRunID identifies an idempotent terminal result in durable crew history.
	// It is stripped from provider requests with the other UI metadata.
	CrewRunID string `json:"crew_run_id,omitempty"`
	// Ts és el moment (segons Unix) en què el missatge ha entrat a la
	// conversa: l'hora de la bombolla i el rellotge de la safata. Els
	// missatges antics no el porten (0 = desconegut). Forma part de la
	// història durable del company, no del cable cap al provider: a
	// marshalMessage amb sanitize es treu igual que els parlants.
	Ts int64 `json:"ts,omitempty"`
	// Resolved at send time, so replaying a short turn keeps its language tag.
	ReplyLanguage string `json:"replyLanguage,omitempty"`
	// ID és l'identificador estable del missatge dins la seva conversa: el
	// fan servir les novetats, les notificacions i els enllaços per apuntar
	// al missatge exacte en lloc de copiar-ne el text. Buit als missatges
	// antics (qui el mostra en deriva un de determinista). Com Ts, no viatja
	// mai al provider.
	ID string `json:"id,omitempty"`
	// RelatedRunID i ResultRefs lliguen un missatge proactiu (B6) al run que
	// l'ha preparat i als resultats que en van sortir (contracte de
	// l'assistent: relatedRunId, resultRefs). Com ID, no viatgen mai al
	// provider.
	RelatedRunID int64    `json:"relatedRunId,omitempty"`
	ResultRefs   []string `json:"resultRefs,omitempty"`
	// Shots són les captures del que l'assistent ha fet a l'ordinador en
	// aquest torn (la UI les ensenya sota la resposta). Com ResultRefs, no
	// viatgen mai al provider.
	Shots []MessageShot `json:"shots,omitempty"`
	// Work és el que l'assistent ha fet en aquest torn (cada eina amb els
	// arguments i el resultat retallats, i quant ha trigat): la UI el mostra
	// plegat damunt la resposta. Com Shots, no viatja mai al provider.
	Work *MessageWork `json:"work,omitempty"`
	// ReasoningContent és el raonament que el proveïdor ha tornat amb
	// aquesta crida d'eina (reasoning_content). Els models de raonament que
	// criden eines l'exigeixen de tornada dins de la mateixa cadena de
	// crides (vegeu reasoning.go). Només surt pel cable cap al proveïdor; la
	// persistència (MarshalJSON) no el desa. Buit = el proveïdor no en fa
	// servir i el camp no s'envia mai.
	ReasoningContent string `json:"reasoning_content,omitempty"`
	reasoning        *reasoningReceipt
}

// MessageWork és la feina d'un torn: quant ha durat, les eines que ha cridat
// (les últimes, si eren moltes) i quantes n'ha cridat en total.
type MessageWork struct {
	Ms    int64      `json:"ms"`
	Total int        `json:"total"`
	Steps []WorkStep `json:"steps,omitempty"`
}

// WorkStep és una crida d'eina tal com es pot ensenyar: el nom, els
// arguments i el resultat retallats, i si ha fallat.
type WorkStep struct {
	Tool   string `json:"tool"`
	Args   string `json:"args,omitempty"`
	Result string `json:"result,omitempty"`
	Failed bool   `json:"failed,omitempty"`
	// Before is a copy of the file from before the turn first changed it.
	Before string `json:"before,omitempty"`
}

// MessageShot és una captura d'un torn: l'identificador (servit a
// /api/ordinador/accions/captura?id=) i on era.
type MessageShot struct {
	ID    string `json:"id"`
	Title string `json:"title,omitempty"`
	URL   string `json:"url,omitempty"`
}

// MarshalJSON manté el format string clàssic sense imatges (cap canvi
// de wire per als providers actuals) i emet parts amb imatges quan n'hi ha.
// En l'especificació d'OpenAI i en proveïdors com Console Go/Zen, el camp
// "name" és rebutjat amb HTTP 400 invalid_request_error si s'envia a
// missatges de tool o endpoints estrictes. Amb json:"-" Name no s'emet mai.
func (m Message) MarshalJSON() ([]byte, error) {
	return marshalMessage(m, false)
}

// UnmarshalJSON llegeix el que MarshalJSON escriu: el content com a text o,
// quan el missatge porta imatges, com a parts (text + image_url). Abans
// només s'acceptava el text, i un encàrrec que havia mirat una captura
// (read_image) ja no es podia tornar a llegir del disc: no arrencava en
// segon pla i el vent responia «apuntat» a tot sense fer res.
func (m *Message) UnmarshalJSON(b []byte) error {
	type wire Message
	var aux struct {
		*wire
		Content json.RawMessage `json:"content,omitempty"`
	}
	aux.wire = (*wire)(m)
	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}
	m.Content, m.Images = "", nil
	raw := bytes.TrimSpace(aux.Content)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return nil
	}
	if raw[0] == '"' {
		return json.Unmarshal(raw, &m.Content)
	}
	var parts []struct {
		Type     string `json:"type"`
		Text     string `json:"text"`
		ImageURL *struct {
			URL string `json:"url"`
		} `json:"image_url"`
	}
	if err := json.Unmarshal(raw, &parts); err != nil {
		return err
	}
	var texts []string
	for _, p := range parts {
		switch {
		case p.ImageURL != nil && p.ImageURL.URL != "":
			m.Images = append(m.Images, p.ImageURL.URL)
		case p.Text != "":
			texts = append(texts, p.Text)
		}
	}
	m.Content = strings.Join(texts, "\n")
	return nil
}

// marshalMessage construeix el missatge wire. sanitize només s'activa per a
// la petició al provider; la persistència de sessions ha de conservar els
// arguments originals encara que siguin invàlids.
// No MarshalJSON method: encode all text messages in a single traversal.
type wireMessage Message

// Some gateways require content even for an assistant tool call.
type requestText struct {
	wireMessage
	Content string `json:"content"`
}

func textFields(m Message) requestText {
	w := messageFields(m, true)
	if m.Role == "tool" && m.Content == "" {
		w.Content = "(no output)"
	}
	return requestText{wireMessage: w, Content: w.Content}
}

func messageFields(m Message, sanitize bool) wireMessage {
	w := wireMessage(m)
	if sanitize {
		w.SpeakerID, w.SpeakerName = "", ""
		w.Ts = 0
		w.ReplyLanguage = ""
		w.ID = ""
		w.RelatedRunID = 0
		w.ResultRefs = nil
		w.Shots = nil
		w.Work = nil
		w.Kind = ""
		w.CrewRunID = ""
		w.ToolCalls = safeToolCalls(m.ToolCalls)
	} else {
		// El raonament és d'aquesta cadena de crides: no es desa a les
		// converses ni es reenvia en torns posteriors.
		w.ReasoningContent = ""
	}
	return w
}

func marshalMessage(m Message, sanitize bool) ([]byte, error) {
	if len(m.Images) == 0 {
		if sanitize {
			return json.Marshal(textFields(m))
		}
		return json.Marshal(messageFields(m, false))
	}
	parts := make([]any, 0, len(m.Images)+1)
	if m.Content != "" {
		parts = append(parts, map[string]any{"type": "text", "text": m.Content})
	}
	for _, u := range m.Images {
		parts = append(parts, map[string]any{
			"type":      "image_url",
			"image_url": map[string]string{"url": u},
		})
	}
	type imgWire struct {
		Role          string     `json:"role"`
		Content       any        `json:"content"`
		ToolCalls     []ToolCall `json:"tool_calls,omitempty"`
		ToolCallID    string     `json:"tool_call_id,omitempty"`
		Ts            int64      `json:"ts,omitempty"`
		ReplyLanguage string     `json:"replyLanguage,omitempty"`
		ID            string     `json:"id,omitempty"`
	}
	iw := imgWire{
		Role: m.Role, Content: parts,
		ToolCalls: m.ToolCalls, ToolCallID: m.ToolCallID, Ts: m.Ts, ID: m.ID, ReplyLanguage: m.ReplyLanguage,
	}
	if sanitize {
		iw.Ts = 0
		iw.ReplyLanguage = ""
		iw.ID = ""
	}
	if sanitize {
		iw.ToolCalls = safeToolCalls(m.ToolCalls)
	}
	return json.Marshal(iw)
}

// safeToolCalls protegeix la conversa que es torna a enviar al provider.
// Alguns models retornen una cadena de arguments inacabada (sobretot quan
// conté un heredoc Python). L'execució local encara rep la cadena original i
// pot produir un error útil, però mai no enviem al provider un
// function.arguments que no sigui JSON vàlid: molts proxies responen 500 i
// deixen el torn atrapat en reintents.
func safeToolCalls(in []ToolCall) []ToolCall {
	if len(in) == 0 {
		return nil
	}
	out := in
	copied := false
	for i := range out {
		raw := strings.TrimSpace(out[i].Function.Arguments)
		if raw == "" || !json.Valid([]byte(raw)) || !strings.HasPrefix(raw, "{") {
			if !copied {
				out = append([]ToolCall(nil), in...)
				copied = true
			}
			out[i].Function.Arguments = "{}"
		}
	}
	return out
}

func hasMalformedToolArguments(messages []Message) bool {
	for _, msg := range messages {
		for _, call := range msg.ToolCalls {
			raw := strings.TrimSpace(call.Function.Arguments)
			if raw == "" || !json.Valid([]byte(raw)) || !strings.HasPrefix(raw, "{") {
				return true
			}
		}
	}
	return false
}

// ToolCall és una crida d'eina del model (format OpenAI).
type ToolCall struct {
	reasoning *reasoningReceipt
	ID        string `json:"id"`
	Type      string `json:"type"`
	Function  struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

// ToolSpec descriu una eina disponible (format OpenAI).
type ToolSpec struct {
	Name        string
	Description string
	Parameters  map[string]any
}

type chatRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature,omitempty"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
	// MaxCompletionTokens substitueix max_tokens als models que el rebutgen
	// (OpenAI/Azure de raonament: o-series, gpt-5…). El posa postCompat.
	MaxCompletionTokens  int    `json:"max_completion_tokens,omitempty"`
	Stream               bool   `json:"stream"`
	Tools                []any  `json:"tools,omitempty"`
	PromptCacheKey       string `json:"prompt_cache_key,omitempty"`
	PromptCacheRetention string `json:"prompt_cache_retention,omitempty"`
	EnableThinking       *bool  `json:"enable_thinking,omitempty"`
	// Thinking apaga el raonament a l'API directa de DeepSeek (compat.go).
	Thinking *thinkingSwitch `json:"thinking,omitempty"`
	// ChatTemplateKwargs va on el passador local espera l'ordre de pensar:
	// el prompt-injector escriu chat_template_kwargs.enable_thinking i amb
	// setdefault respecta el que porti el client. El camp del nivell de dalt
	// (enable_thinking) serveix per als endpoints directes.
	ChatTemplateKwargs map[string]any `json:"chat_template_kwargs,omitempty"`
	// StreamOptions només el posa postStream (vegeu usage.go).
	StreamOptions *streamOptions `json:"stream_options,omitempty"`
	// ReasoningEffort és l'ordre de no pensar de les API que segueixen
	// OpenAI (opencode zen): vegeu compat.go.
	ReasoningEffort string `json:"reasoning_effort,omitempty"`
	// CachePrompt i IDSlot només van a llama-server (llamacpp.go).
	CachePrompt *bool `json:"cache_prompt,omitempty"`
	IDSlot      *int  `json:"id_slot,omitempty"`
	// Mostreig recomanat per família (perfils.go). Només cap a servidors
	// locals; es negocia com un camp opcional (campSampling).
	TopP              *float64 `json:"top_p,omitempty"`
	TopK              int      `json:"top_k,omitempty"`
	MinP              *float64 `json:"min_p,omitempty"`
	PresencePenalty   *float64 `json:"presence_penalty,omitempty"`
	RepetitionPenalty *float64 `json:"repetition_penalty,omitempty"`
	RepeatPenalty     *float64 `json:"repeat_penalty,omitempty"`
}

type thinkingSwitch struct {
	Type string `json:"type"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content          string     `json:"content"`
			ReasoningContent string     `json:"reasoning_content"`
			Reasoning        string     `json:"reasoning"`
			Thought          string     `json:"thought"`
			Thinking         string     `json:"thinking"`
			ToolCalls        []ToolCall `json:"tool_calls"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage Usage `json:"usage"`
	// Timings és el rendiment de llama-server (cache_n, prompt_n…).
	Timings *llamaTimings `json:"timings"`
	Error   *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// Usage és el consum real que declaren els proveïdors (OpenAI-compatibles).
// No tots l'envien: quan hi és, val més que l'heurístic EstimateTokens.
type Usage struct {
	PromptTokens        int `json:"prompt_tokens"`
	CompletionTokens    int `json:"completion_tokens"`
	TotalTokens         int `json:"total_tokens"`
	PromptTokensDetails struct {
		CachedTokens int `json:"cached_tokens"`
	} `json:"prompt_tokens_details"`
	// PromptCacheHitTokens és com DeepSeek declara els encerts de la cache de
	// prefix (prompt_cache_hit_tokens): passa a CachedTokens (UnmarshalJSON).
	PromptCacheHitTokens int `json:"prompt_cache_hit_tokens,omitempty"`
	// CacheWriteTokens són els tokens d'entrada escrits a la cache del
	// proveïdor (Anthropic: cache_creation_input_tokens). Ja compten dins de
	// PromptTokens; no surt pel cable OpenAI.
	CacheWriteTokens int `json:"-"`
}

// Buida diu si el proveïdor no ha declarat consum en aquesta resposta.
// UnmarshalJSON llegeix l'usage i hi posa els encerts de cache de DeepSeek
// (prompt_cache_hit_tokens) com a cached_tokens si el proveïdor no n'ha donat.
func (u *Usage) UnmarshalJSON(b []byte) error {
	type plana Usage
	var p plana
	if err := json.Unmarshal(b, &p); err != nil {
		return err
	}
	if p.PromptTokensDetails.CachedTokens == 0 && p.PromptCacheHitTokens > 0 {
		p.PromptTokensDetails.CachedTokens = p.PromptCacheHitTokens
	}
	*u = Usage(p)
	return nil
}

func (u Usage) Buida() bool {
	return u.PromptTokens == 0 && u.CompletionTokens == 0 && u.TotalTokens == 0
}

type streamEvent struct {
	Choices []struct {
		Delta struct {
			Content          string `json:"content"`
			ReasoningContent string `json:"reasoning_content"`
			Reasoning        string `json:"reasoning"`
			Thought          string `json:"thought"`
			Thinking         string `json:"thinking"`
			// ToolCalls arriba a trossos: el primer delta d'un índex porta id
			// i nom, els següents afegeixen bocins d'arguments. S'acumula per
			// Index, no per posició, que alguns proveïdors intercalen crides
			// (i novaCrida separa les que comparteixen índex).
			ToolCalls []struct {
				Index    int    `json:"index"`
				ID       string `json:"id"`
				Type     string `json:"type"`
				Function struct {
					Name      string `json:"name"`
					Arguments string `json:"arguments"`
				} `json:"function"`
			} `json:"tool_calls"`
		} `json:"delta"`
		// FinishReason arriba a l'últim event. Sense mirar-lo, un torn que
		// s'ha quedat sense tokens enmig del raonament torna una resposta
		// buida i cap error: la interfície pinta un blanc i no saps per què.
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	// Alguns proveïdors envien el consum a l'últim event (choices buides).
	Usage Usage `json:"usage"`
	// llama-server posa timings a l'últim event.
	Timings *llamaTimings `json:"timings"`
	// Error: alguns proveïdors informen d'un error a mig stream amb HTTP 200,
	// com a objecte ({"message":...}) o com a text.
	Error json.RawMessage `json:"error"`
}

// streamErr torna l'error d'un event d'stream que porta "error", o nil si no
// n'hi ha. Sense això l'error es perdia i el stream sortia buit o interromput.
func streamErr(baseURL string, ev *streamEvent) error {
	raw := bytes.TrimSpace(ev.Error)
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	msg := string(raw)
	var obj struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	}
	var s string
	if json.Unmarshal(raw, &obj) == nil && obj.Message != "" {
		msg = obj.Message
	} else if json.Unmarshal(raw, &s) == nil && s != "" {
		msg = s
	}
	err := fmt.Errorf("provider %s: stream error: %s", baseURL, truncate(msg, 500))
	// The server broke, not the request (a local model restarting): ask again,
	// as with Anthropic's api_error and the Responses server_error.
	if obj.Type == "server_error" {
		return errors.Join(err, &StreamInterruptedError{})
	}
	return err
}

// ssePayload torna el contingut d'una línia "data:" (amb o sense l'espai
// després dels dos punts, tots dos són SSE vàlid).
func ssePayload(t string) (string, bool) {
	rest, ok := strings.CutPrefix(t, "data:")
	if !ok {
		return "", false
	}
	return strings.TrimSpace(rest), true
}

// Client és un client HTTP minimalista OpenAI-compatible (/chat/completions).
// Serveix per llama.cpp, proxies OpenAI-compatibles i passarel·les cloud.
type Client struct {
	hc *http.Client

	sessionOnce sync.Once
	session     string

	// usageMu protegeix lastUsage: l'últim consum declarat pel proveïdor.
	// Cada crida el neteja i, si la resposta en porta, el desa: així
	// LastUsage no arrossega el consum d'una crida anterior quan el
	// proveïdor no en declara cap.
	usageMu   sync.Mutex
	lastUsage Usage
	// raonamentMu protegeix lastReasoning: el raonament de la darrera
	// resposta. Zen/deepseek l'exigeixen de tornada al següent pas; el
	// client el desa aquí perquè el motor el pengi al missatge
	// d'assistant (OpcionsTorn.Raonament).
	raonamentMu   sync.Mutex
	lastReasoning string
	// campsOff: «endpoint|camp» dels camps opcionals que un proveïdor ha
	// rebutjat (compat.go). També sota usageMu.
	campsOff map[string]bool
	// effortFixes: valor de reasoning_effort que admet cada endpoint|model (compat.go).
	effortFixes map[string]string
	cacheMu     sync.RWMutex
	cache       map[string]promptCacheConfig
	// natius guarda els blocs de pensament (Anthropic) i els items de
	// raonament (Responses) que s'han de tornar intactes (provider_type.go).
	natius blocsNatius
	// lastTimings és el rendiment de l'última crida a un servidor local
	// (llamacpp.go, ollama.go). Sota usageMu.
	lastTimings *LocalTimings
}

// LastReasoning torna el raonament de la darrera resposta (buit si no n'hi
// havia). El motor el posa al missatge d'assistant per als proveïdors que
// l'exigeixen de tornada (zen thinking).
func (c *Client) LastReasoning() string {
	if c == nil {
		return ""
	}
	c.raonamentMu.Lock()
	defer c.raonamentMu.Unlock()
	return c.lastReasoning
}

type promptCacheConfig struct {
	key       string
	retention string
}

// LastUsage torna el consum real de l'última crida (ok=false si el
// proveïdor no el declara). Serveix per calibrar l'estimació heurística.
func (c *Client) LastUsage() (Usage, bool) {
	c.usageMu.Lock()
	defer c.usageMu.Unlock()
	if c.lastUsage.Buida() {
		return Usage{}, false
	}
	return c.lastUsage, true
}

func (c *Client) clearUsage() {
	c.usageMu.Lock()
	c.lastUsage = Usage{}
	c.lastTimings = nil
	c.usageMu.Unlock()
}

func (c *Client) setUsage(u Usage) {
	if u.Buida() {
		return
	}
	c.usageMu.Lock()
	c.lastUsage = u
	c.usageMu.Unlock()
}

// New crea un client amb timeout de 600s (els models locals que raonen triguen).
func New() *Client {
	// 600 s i no 180: un model local que raona pot trigar molt més que un de
	// núvol (el pensament compta dins del mateix temps), i amb 180 s el client
	// avortava a mig generar i el reintent tornava a començar de zero, de
	// manera que la tasca no avançava mai. El que ha de tallar una petició
	// penjada és /stop, no el rellotge.
	// 1200 s i no 600: una sola generació llarga (un write de 32k tokens a
	// ~35-40 t/s) pot durar 10-13 min. Amb 600 el client avortava el pas
	// just quan el write gegant anava ple i el reintent començava de zero.
	// 60 min i no 1200 s: el que acota un pas és el context del pas (fins a
	// 30 min, 60 en autònom); això és només un sostre d'últim recurs per a qui
	// crida sense deadline, i no pot quedar per sota del límit de l'agent.
	return &Client{hc: &http.Client{Timeout: 60 * time.Minute}, cache: map[string]promptCacheConfig{}}
}

// WithThink marca al context si el model ha de raonar. Si el rol té think: no,
// la petició s'envia amb enable_thinking: false i el model no gasta tokens ni
// temps pensant. És la mateixa tècnica que els avisos de reintent: el valor
// viatja amb el context i cap firma canvia.
func WithThink(ctx context.Context, mode string) context.Context {
	if mode == "" {
		return ctx
	}
	return context.WithValue(ctx, thinkKey{}, mode)
}

type thinkKey struct{}

// AutoThinking reports whether a caller left reasoning effort to the agent.
func AutoThinking(ctx context.Context) bool {
	mode, _ := ctx.Value(thinkKey{}).(string)
	return mode == "" || mode == "auto"
}

// WithAutoThink leaves an explicit choice (including a mechanical step) intact.
func WithAutoThink(ctx context.Context, effort string) context.Context {
	if !AutoThinking(ctx) {
		return ctx
	}
	return WithThink(ctx, effort)
}

func (c *Client) chatRequestExtra(ctx context.Context) *bool {
	if v, ok := ctx.Value(thinkKey{}).(string); ok && v == "no" {
		fals := false
		return &fals
	}
	return nil
}

// thinkKwargs és la via que el passador local respecta: chat_template_kwargs.
func (c *Client) thinkKwargs(ctx context.Context) map[string]any {
	if v, ok := ctx.Value(thinkKey{}).(string); ok && v == "no" {
		return map[string]any{"enable_thinking": false}
	}
	return nil
}

// SetPromptCache activa els camps opcionals de prompt caching per a un
// provider/model. No s'envien per defecte perquè els endpoints locals i els
// proxies antics poden rebutjar camps desconeguts.
func (c *Client) SetPromptCache(baseURL, model, key, retention string) {
	key = strings.TrimSpace(key)
	if c == nil || key == "" || strings.TrimSpace(baseURL) == "" || strings.TrimSpace(model) == "" {
		return
	}
	c.cacheMu.Lock()
	if c.cache == nil {
		c.cache = map[string]promptCacheConfig{}
	}
	c.cache[cacheKey(baseURL, model)] = promptCacheConfig{key: key, retention: strings.TrimSpace(retention)}
	c.cacheMu.Unlock()
}

func (c *Client) promptCache(baseURL, model string) promptCacheConfig {
	if c == nil {
		return promptCacheConfig{}
	}
	c.cacheMu.RLock()
	defer c.cacheMu.RUnlock()
	return c.cache[cacheKey(baseURL, model)]
}

func cacheKey(baseURL, model string) string {
	return strings.TrimSuffix(strings.TrimSpace(baseURL), "/") + "\x00" + strings.TrimSpace(model)
}

func (c *Client) post(ctx context.Context, baseURL, apiKey string, reqBody chatRequest) (*http.Response, error) {
	url := endpointURL(baseURL, "/chat/completions")
	if cache := c.promptCache(baseURL, reqBody.Model); cache.key != "" {
		reqBody.PromptCacheKey = cache.key
		reqBody.PromptCacheRetention = cache.retention
	}
	reqBody.Messages = reasoningFor(reqBody.Messages, baseURL, apiKey, reqBody.Model)
	body, err := marshalChatRequest(reqBody)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	queueHeaders(ctx, req.Header, reqBody)
	setAuth(req, baseURL, apiKey) // Bearer, o api-key a Azure (azure.go)
	// opencode.ai/zen/go encamina per sessió: sense aquesta capçalera respon
	// "MissingSessionID". Hermes fa el mateix amb totes les seves crides.
	if strings.Contains(baseURL, "opencode.ai") {
		req.Header.Set("x-opencode-session", c.sessionID())
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, err
	}
	// Dump de peticions fallides: sense el cos sencer és impossible saber
	// QUÈ rebutja exactament l'endpoint (el 400 de zen arriba buit,
	// {"model":"..."}). Escriu només en error ≥400; capçaleres mai.
	if resp.StatusCode >= 400 && !bytes.Contains(body, []byte(`"reasoning_content":`)) {
		dumpFailedRequest(baseURL, body, resp)
	}
	return resp, nil
}

// reqDumpDir és on van els dumps: la carpeta de dades de Gregal si n'hi ha, si no
// la del perfil de l'usuari. Mai un camí relatiu (a Windows HOME és buit i els
// dumps acabaven al directori on corria el procés).
func reqDumpDir() string {
	if d := os.Getenv("GREGAL_DATA_DIR"); d != "" {
		return filepath.Join(d, "req-dumps")
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(profile.DefaultDataDirFor(profile.Product()), "req-dumps")
}

// dumpFailedRequest desa la petició i la resposta d'una crida fallida per
// poder reproduir-la exactament. Cap clau ni capçalera: només el cos JSON.
// Mida limitada (els històrics poden ser de MB) i neteja per edat.
func dumpFailedRequest(baseURL string, reqBody []byte, resp *http.Response) {
	dir := reqDumpDir()
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return
	}
	// Neteja: només els últims 20 dumps.
	if entries, err := os.ReadDir(dir); err == nil && len(entries) > 20 {
		for _, e := range entries[:len(entries)-20] {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
	// Keep the full error body and its Close method for the caller.
	original := resp.Body
	respBody, _ := io.ReadAll(io.LimitReader(original, 8<<10))
	resp.Body = struct {
		io.Reader
		io.Closer
	}{io.MultiReader(bytes.NewReader(respBody), original), original}
	stamp := time.Now().Format("20060102-150405")
	name := fmt.Sprintf("%s-%d.json", stamp, resp.StatusCode)
	d := struct {
		URL      string          `json:"url"`
		Status   int             `json:"status"`
		Request  json.RawMessage `json:"request"`
		Response string          `json:"response"`
	}{baseURL, resp.StatusCode, json.RawMessage(reqBody), string(respBody)}
	b, err := json.MarshalIndent(d, "", " ")
	if err != nil {
		return
	}
	if len(b) > 4<<20 { // sostre: no omplim el disc amb històrics gegants
		b = append([]byte("// TRUNCATED\n"), b[:4<<20]...)
	}
	_ = os.WriteFile(filepath.Join(dir, name), b, 0o600)
}

// marshalChatRequest és el wire específic del provider. No usa directament
// json.Marshal(chatRequest), perquè això passaria per Message.MarshalJSON i
// faria que la sanitització d'arguments afectés també la persistència.
func marshalChatRequest(req chatRequest) ([]byte, error) {
	return encodeChatRequest(req, true)
}

func requestMessages(msgs []Message, trace bool) (any, error) {
	if !trace {
		textOnly := true
		for i := range msgs {
			if len(msgs[i].Images) > 0 {
				textOnly = false
				break
			}
		}
		if textOnly {
			fields := make([]requestText, len(msgs))
			for i := range msgs {
				fields[i] = textFields(msgs[i])
			}
			return fields, nil
		}
	}
	messages := make([]json.RawMessage, len(msgs))
	for i, msg := range msgs {
		raw, err := marshalMessage(msg, true)
		if err != nil {
			return nil, err
		}
		messages[i] = raw
	}
	return messages, nil
}

func encodeChatRequest(req chatRequest, trace bool) ([]byte, error) {
	msgs := imatgesEinaComUsuari(normalitzaOrdreEines(req.Messages))
	trace = trace && cacheTrace.on
	messages, err := requestMessages(msgs, trace)
	if err != nil {
		return nil, err
	}
	type requestWire struct {
		Model                string         `json:"model"`
		Messages             any            `json:"messages"`
		Temperature          float64        `json:"temperature,omitempty"`
		MaxTokens            int            `json:"max_tokens,omitempty"`
		MaxCompletionTokens  int            `json:"max_completion_tokens,omitempty"`
		Stream               bool           `json:"stream"`
		Tools                []any          `json:"tools,omitempty"`
		PromptCacheKey       string         `json:"prompt_cache_key,omitempty"`
		PromptCacheRetention string         `json:"prompt_cache_retention,omitempty"`
		StreamOptions        *streamOptions `json:"stream_options,omitempty"`
		// L'ordre de no pensar (rol amb think: no). Sense aquests dos camps
		// aquí, chatRequest els portava però mai sortien pel cable: el
		// think: no del commit d423b12 no tenia cap efecte.
		Thinking           *thinkingSwitch `json:"thinking,omitempty"`
		EnableThinking     *bool           `json:"enable_thinking,omitempty"`
		ChatTemplateKwargs map[string]any  `json:"chat_template_kwargs,omitempty"`
		ReasoningEffort    string          `json:"reasoning_effort,omitempty"`
		CachePrompt        *bool           `json:"cache_prompt,omitempty"`
		IDSlot             *int            `json:"id_slot,omitempty"`
		// El mostreig del perfil (perfils.go). Sense aquests camps aquí,
		// applyProfile omplia chatRequest però al cable només hi arribava
		// la temperatura: Qwen3.8 anava amb el top_k i el min_p del servidor.
		TopP              *float64 `json:"top_p,omitempty"`
		TopK              int      `json:"top_k,omitempty"`
		MinP              *float64 `json:"min_p,omitempty"`
		PresencePenalty   *float64 `json:"presence_penalty,omitempty"`
		RepetitionPenalty *float64 `json:"repetition_penalty,omitempty"`
		RepeatPenalty     *float64 `json:"repeat_penalty,omitempty"`
	}
	if trace {
		traceCachePrefix(req.Model, messages.([]json.RawMessage), req.Tools)
	}
	return json.Marshal(requestWire{
		Model: req.Model, Messages: messages, Temperature: req.Temperature,
		MaxTokens: req.MaxTokens, MaxCompletionTokens: req.MaxCompletionTokens, Stream: req.Stream, Tools: req.Tools,
		PromptCacheKey: req.PromptCacheKey, PromptCacheRetention: req.PromptCacheRetention,
		StreamOptions: req.StreamOptions,
		Thinking:      req.Thinking, EnableThinking: req.EnableThinking, ChatTemplateKwargs: req.ChatTemplateKwargs,
		ReasoningEffort: req.ReasoningEffort,
		CachePrompt:     req.CachePrompt, IDSlot: req.IDSlot,
		TopP: req.TopP, TopK: req.TopK, MinP: req.MinP, PresencePenalty: req.PresencePenalty,
		RepetitionPenalty: req.RepetitionPenalty, RepeatPenalty: req.RepeatPenalty,
	})
}

// sessionID retorna l'identificador de sessió estable del client (una sola
// vegada per procés, perquè l'encaminament del provider sigui coherent).
func (c *Client) sessionID() string {
	c.sessionOnce.Do(func() {
		var b [12]byte
		if _, err := rand.Read(b[:]); err == nil {
			c.session = hex.EncodeToString(b[:])
		} else {
			c.session = fmt.Sprintf("gregal-%d", time.Now().UnixNano())
		}
	})
	return c.session
}

// Chat fa una petició no-streaming i retorna el contingut del primer choice.
// Si el torn queda buit per length, ho torna a provar una vegada amb el
// doble de pressupost (retryLength) abans de donar l'error per bo.
func (c *Client) Chat(ctx context.Context, baseURL, apiKey, model string, msgs []Message, temp float64, maxTokens int) (string, error) {
	out, _, err := continuaTallat(ctx, msgs, maxTokens, false, nil, func(ctx context.Context, msgs []Message, maxTokens int, _ func(string)) (string, []ToolCall, error) {
		var out string
		err := retryFit(ctx, maxTokens, func(budget int) error {
			var err error
			out, err = c.chatInner(ctx, baseURL, apiKey, model, msgs, temp, budget)
			return err
		})
		return out, nil, err
	})
	return out, err
}

func (c *Client) chatInner(ctx context.Context, baseURL, apiKey, model string, msgs []Message, temp float64, maxTokens int) (string, error) {
	if text, _, ok, err := c.nativeChat(ctx, baseURL, apiKey, model, msgs, temp, maxTokens, nil, false, nil, nil); ok {
		return text, err
	}
	if streamObligat(baseURL) {
		return c.chatStreamInner(ctx, baseURL, apiKey, model, msgs, temp, maxTokens, nil, nil)
	}
	c.clearUsage()
	resp, err := c.postCompat(ctx, baseURL, apiKey, chatRequest{
		Model: model, Messages: msgs,
		Temperature: temp, MaxTokens: maxTokens,
		EnableThinking: c.chatRequestExtra(ctx), ChatTemplateKwargs: c.thinkKwargs(ctx), ReasoningEffort: c.reasoningEffort(ctx), Stream: false,
	})
	if ot := (*OriginTimeoutError)(nil); errors.As(err, &ot) {
		marcaStreamObligat(baseURL)
		return c.chatStreamInner(ctx, baseURL, apiKey, model, msgs, temp, maxTokens, nil, nil)
	}
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("provider %s: HTTP %d: %s%s", baseURL, resp.StatusCode, truncate(string(raw), 2000), zenHint(baseURL, resp.StatusCode, string(raw)))
	}
	// Una resposta 2xx ja és una crida feta (i facturada): compta al
	// comptador del context encara que després sigui buida o tallada.
	rec := c.usageCall(ctx)
	defer rec.done()
	var out chatResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", fmt.Errorf("resposta no JSON: %w", err)
	}
	rec.timings(out.Timings)
	rec.see(out.Usage)
	if out.Error != nil {
		return "", fmt.Errorf("provider: %s", out.Error.Message)
	}
	if len(out.Choices) == 0 {
		return "", fmt.Errorf("provider: sense choices a la resposta")
	}
	ch := out.Choices[0]
	// Buit inclou només-espais: un model que torna "\n\n" amb finish=stop
	// passava com a resposta bona i el TUI pintava un GREGAL › en blanc
	// sense cap error. Retallat: si no queda res, és torn buit.
	ch.Message.Content = senseThink(ch.Message.Content)
	if strings.TrimSpace(ch.Message.Content) == "" {
		finish := ch.FinishReason
		// Una crida d'eina en una via sense eines: no és un tall, i
		// reintentar-la (reintentaBuida) donaria el mateix.
		if len(ch.Message.ToolCalls) > 0 {
			finish = "tool_calls"
		}
		return "", emptyReplyErr(finish, len([]rune(ch.Message.ReasoningContent+ch.Message.Reasoning+ch.Message.Thought+ch.Message.Thinking)), maxTokens)
	}
	if ch.FinishReason == "length" {
		return "", (&LengthError{MaxTokens: maxTokens}).amb(ch.Message.Content, nil)
	}
	return ch.Message.Content, nil
}

// ChatWithTools crida amb specs d'eines i retorna contingut + tool_calls.
// Amb el mateix reintent per length que Chat.
func (c *Client) ChatWithTools(ctx context.Context, baseURL, apiKey, model string, msgs []Message, temp float64, maxTokens int, specs []ToolSpec) (string, []ToolCall, error) {
	return continuaTallatDe(ctx, clauLimit(baseURL, model), msgs, maxTokens, len(specs) > 0, nil, func(ctx context.Context, msgs []Message, maxTokens int, _ func(string)) (string, []ToolCall, error) {
		return c.chatWithToolsOnce(ctx, baseURL, apiKey, model, msgs, temp, maxTokens, specs)
	})
}

func (c *Client) chatWithToolsOnce(ctx context.Context, baseURL, apiKey, model string, msgs []Message, temp float64, maxTokens int, specs []ToolSpec) (string, []ToolCall, error) {
	var text string
	var calls []ToolCall
	err := retryFit(ctx, maxTokens, func(budget int) error {
		var err error
		text, calls, err = c.chatWithToolsInner(ctx, baseURL, apiKey, model, msgs, temp, budget, specs)
		return err
	})
	if err != nil {
		text, calls = "", nil
	}
	return text, calls, err
}

func (c *Client) chatWithToolsInner(ctx context.Context, baseURL, apiKey, model string, msgs []Message, temp float64, maxTokens int, specs []ToolSpec) (string, []ToolCall, error) {
	if text, calls, ok, err := c.nativeChat(ctx, baseURL, apiKey, model, msgs, temp, maxTokens, specs, false, nil, nil); ok {
		return text, calls, err
	}
	if streamObligat(baseURL) {
		return c.chatStreamWithToolsInner(ctx, baseURL, apiKey, model, msgs, temp, maxTokens, specs, nil, nil)
	}
	c.clearUsage()
	var tos []any
	for _, s := range specs {
		tos = append(tos, map[string]any{
			"type": "function",
			"function": map[string]any{
				"name": s.Name, "description": s.Description, "parameters": s.Parameters,
			},
		})
	}
	resp, err := c.postCompat(ctx, baseURL, apiKey, chatRequest{
		Model: model, Messages: msgs,
		Temperature: temp, MaxTokens: maxTokens,
		EnableThinking: c.chatRequestExtra(ctx), ChatTemplateKwargs: c.thinkKwargs(ctx), ReasoningEffort: c.reasoningEffort(ctx), Stream: false, Tools: tos,
	})
	if ot := (*OriginTimeoutError)(nil); errors.As(err, &ot) {
		marcaStreamObligat(baseURL)
		return c.chatStreamWithToolsInner(ctx, baseURL, apiKey, model, msgs, temp, maxTokens, specs, nil, nil)
	}
	if err != nil {
		return "", nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", nil, err
	}
	if resp.StatusCode >= 300 {
		return "", nil, fmt.Errorf("provider %s: HTTP %d: %s%s", baseURL, resp.StatusCode, truncate(string(raw), 2000), zenHint(baseURL, resp.StatusCode, string(raw)))
	}
	rec := c.usageCall(ctx)
	defer rec.done()
	var out chatResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", nil, fmt.Errorf("resposta no JSON: %w", err)
	}
	rec.timings(out.Timings)
	rec.see(out.Usage)
	if out.Error != nil {
		return "", nil, fmt.Errorf("provider: %s", out.Error.Message)
	}
	if len(out.Choices) == 0 {
		return "", nil, fmt.Errorf("provider: sense choices a la resposta")
	}
	m := out.Choices[0].Message
	for i := range m.ToolCalls {
		if m.ToolCalls[i].Type == "" {
			m.ToolCalls[i].Type = "function"
		}
	}
	// Proxy que no tradueix el DSML de DeepSeek o el format <tool_call> de models locals a tool_calls:
	// la crida ve dins de content. La recuperem en comptes d'ensenyar-la a l'usuari.
	m.Content, m.ToolCalls = RecoverCalls(m.Content, m.ToolCalls, specs)
	// Aquí el contingut buit és normal si el torn és una crida d'eina; el que
	// no pot ser és acabar sense text ni eines i fer com si res (inclòs
	// només-espais: vegeu chatInner).
	if strings.TrimSpace(m.Content) == "" && len(m.ToolCalls) == 0 {
		return "", nil, emptyReplyErr(out.Choices[0].FinishReason, len([]rune(m.ReasoningContent+m.Reasoning+m.Thought+m.Thinking)), maxTokens)
	}
	if out.Choices[0].FinishReason == "length" {
		// The whole response is still private to this call. It travels in
		// the error so continuaTallat can keep the text and decide what to
		// do with possibly incomplete tool calls.
		return "", nil, (&LengthError{MaxTokens: maxTokens}).amb(senseThink(m.Content), m.ToolCalls)
	}
	noteReasoning(ctx, baseURL, apiKey, model, m.ToolCalls, m.ReasoningContent)
	return senseThink(m.Content), m.ToolCalls, nil
}

// ChatStream crida amb stream:true, envia cada token a onToken (i el
// raonament a onReason) i retorna el text sencer. Amb el mateix reintent
// per length que Chat (només si no s'ha emès ni una lletra).
func (c *Client) ChatStream(ctx context.Context, baseURL, apiKey, model string, msgs []Message, temp float64, maxTokens int, onToken, onReason func(string)) (string, error) {
	out, _, err := continuaTallat(ctx, msgs, maxTokens, false, onToken, func(ctx context.Context, msgs []Message, maxTokens int, onToken func(string)) (string, []ToolCall, error) {
		var out string
		err := retryFit(ctx, maxTokens, func(budget int) error {
			var err error
			out, err = c.chatStreamInner(ctx, baseURL, apiKey, model, msgs, temp, budget, onToken, onReason)
			return err
		})
		return out, nil, err
	})
	return out, err
}

func (c *Client) chatStreamInner(ctx context.Context, baseURL, apiKey, model string, msgs []Message, temp float64, maxTokens int, onToken, onReason func(string)) (string, error) {
	if text, _, ok, err := c.nativeChat(ctx, baseURL, apiKey, model, msgs, temp, maxTokens, nil, true, onToken, onReason); ok {
		return text, err
	}
	c.clearUsage()
	resp, err := c.postStream(ctx, baseURL, apiKey, chatRequest{
		Model: model, Messages: msgs,
		Temperature: temp, MaxTokens: maxTokens,
		EnableThinking: c.chatRequestExtra(ctx), ChatTemplateKwargs: c.thinkKwargs(ctx), ReasoningEffort: c.reasoningEffort(ctx), Stream: true,
	})
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2000))
		return "", fmt.Errorf("provider %s: HTTP %d: %s%s", baseURL, resp.StatusCode, truncate(string(raw), 2000), zenHint(baseURL, resp.StatusCode, string(raw)))
	}
	rec := c.usageCall(ctx)
	defer rec.done()
	prog := nouProgres(ctx)
	var full strings.Builder
	reasoned, finish := 0, ""
	sawDone := false
	br := bufio.NewReader(resp.Body)
	var guard repGuard
	repetit := false
	var queue queueReader
	for {
		line, rerr := br.ReadString('\n')
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, ": gregal-") {
			if err := queue.read(ctx, baseURL, model, t); err != nil {
				return "", err
			}
		}
		payload, isData := ssePayload(t)
		if isData {
			prog.tros()
		}
		if t != "" {
			// Cada línia (comentaris SSE inclosos) prova que el servidor és viu.
			prog.viu()
		}
		if isData {
			if payload == "[DONE]" {
				sawDone = true
				break
			}
			var ev streamEvent
			if jerr := json.Unmarshal([]byte(payload), &ev); jerr == nil {
				if err := streamErr(baseURL, &ev); err != nil {
					return "", err
				}
				rec.timings(ev.Timings)
				rec.see(ev.Usage)
				for _, ch := range ev.Choices {
					if d := ch.Delta.Content; d != "" {
						full.WriteString(d)
						prog.delta(ProgressText, d)
						if onToken != nil {
							onToken(d)
						}
						if full.Len()-guard.revisat >= repBloc && guard.veu(full.String()) {
							repetit = true
						}
					}
					if r := ch.Delta.ReasoningContent + ch.Delta.Reasoning + ch.Delta.Thought + ch.Delta.Thinking; r != "" {
						reasoned += len([]rune(r))
						prog.delta(ProgressReasoning, r)
						if onReason != nil {
							onReason(r)
						}
					}
					if ch.FinishReason != "" {
						finish = ch.FinishReason
					}
				}
			}
		}
		if repetit {
			break
		}
		if rerr != nil {
			break
		}
	}
	if repetit {
		finish = "stop"
	}
	if !sawDone && finish == "" {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		return "", &StreamInterruptedError{}
	}
	text := full.String()
	if repetit {
		text = guard.talla(text)
	}
	if strings.Contains(text, "think>") {
		cl, th := extractThinkTags(text)
		text = cl
		reasoned += len([]rune(th))
		if onReason != nil && th != "" {
			onReason(th)
		}
	}
	// Aquesta via no porta eines. Si el model hi ha respost amb una crida en
	// DSML (DeepSeek sense esquema de tools), no s'imprimeix el markup: es
	// treu del text i s'explica què ha passat.
	if hasDSML(text) {
		clean, calls := parseDSML(text)
		if len(calls) > 0 {
			return clean, dsmlLeakErr(calls)
		}
		text = clean
	}
	if strings.TrimSpace(text) == "" {
		return "", emptyReplyErr(finish, reasoned, maxTokens)
	}
	if finish == "length" {
		visible := len([]rune(text))
		if onToken == nil {
			visible = 0
		}
		return "", lengthTallat(reasoned, maxTokens, visible).amb(text, nil)
	}
	return text, nil
}

// emptyReplyErr explica un torn que acaba sense ni una lletra de resposta.
// El cas típic és un model de raonament amb max_tokens curt: el pensament
// es menja tot el pressupost i la resposta ja no hi cap. Abans això era una
// línia en blanc i cap pista. Els casos de length tornen *LengthError
// (recuperable amb més pressupost: vegeu retryLength); la resta, error pla.
func emptyReplyErr(finish string, reasoned, maxTokens int) error {
	if finish == "length" {
		return &LengthError{Reasoned: reasoned, MaxTokens: maxTokens}
	}
	return &EmptyReplyError{Finish: finish, Reasoned: reasoned}
}

// EmptyReplyError és un torn acabat sense ni una lletra ni cap crida d'eina
// que no ve del pressupost (aquest és *LengthError). Sol ser un tall del
// proveïdor (stream que es tanca sense finish_reason) o un model que
// s'encalla un cop: continuaTallat el torna a demanar (vegeu reintentaBuida)
// abans de donar el torn per acabat.
type EmptyReplyError struct {
	Finish   string
	Reasoned int
}

func (e *EmptyReplyError) Error() string {
	if e.Reasoned > 0 {
		return fmt.Sprintf("el model ha pensat %d caràcters però no ha escrit cap resposta (finish_reason %q)", e.Reasoned, e.Finish)
	}
	return fmt.Sprintf("el model ha tornat una resposta buida (finish_reason %q)", e.Finish)
}

// toolsWire converteix els specs al format OpenAI de `tools`.
func toolsWire(specs []ToolSpec) []any {
	var tos []any
	for _, s := range specs {
		tos = append(tos, map[string]any{
			"type": "function",
			"function": map[string]any{
				"name": s.Name, "description": s.Description, "parameters": s.Parameters,
			},
		})
	}
	return tos
}

// ChatStreamWithTools és ChatWithTools amb stream:true: el text arriba en
// directe a onToken (i el raonament a onReason) i les tool_calls es
// reconstrueixen dels deltes. Amb això totes les vies porten eines i cap
// prompt pot prometre'n unes que la crida no dona (1.1.3): abans el xat
// anava sense `tools` per poder fer streaming, i DeepSeek escrivia la crida
// en DSML com a text.
func (c *Client) ChatStreamWithTools(ctx context.Context, baseURL, apiKey, model string, msgs []Message, temp float64, maxTokens int, specs []ToolSpec, onToken, onReason func(string)) (string, []ToolCall, error) {
	return continuaTallatDe(ctx, clauLimit(baseURL, model), msgs, maxTokens, len(specs) > 0, onToken, func(ctx context.Context, msgs []Message, maxTokens int, onToken func(string)) (string, []ToolCall, error) {
		return c.chatStreamWithToolsOnce(ctx, baseURL, apiKey, model, msgs, temp, maxTokens, specs, onToken, onReason)
	})
}

func (c *Client) chatStreamWithToolsOnce(ctx context.Context, baseURL, apiKey, model string, msgs []Message, temp float64, maxTokens int, specs []ToolSpec, onToken, onReason func(string)) (string, []ToolCall, error) {
	var text string
	var calls []ToolCall
	buffer := recoverTruncation(ctx)
	restart := streamRestartFrom(ctx)
	shown := false // l'intent en curs ja ha ensenyat text
	var reasoned strings.Builder
	err := retryFit(ctx, maxTokens, func(budget int) error {
		// Sense callbacks (agent headless) no s'ha ensenyat res a ningú: reintentar és igual de segur.
		return retryInterruptedStream(ctx, buffer || restart != nil || (onToken == nil && onReason == nil), func() error {
			var err error
			if buffer {
				reasoned.Reset()
			}
			if shown {
				restart()
				shown = false
			}
			tokenFn, reasonFn := onToken, onReason
			if buffer {
				tokenFn = nil
				reasonFn = func(s string) { reasoned.WriteString(s) }
			} else if restart != nil && onToken != nil {
				tokenFn = func(s string) { shown = true; onToken(s) }
			}
			text, calls, err = c.chatStreamWithToolsInner(ctx, baseURL, apiKey, model, msgs, temp, budget, specs, tokenFn, reasonFn)
			return err
		})
	})
	if err == nil && buffer {
		if onToken != nil && text != "" {
			onToken(text)
		}
		if onReason != nil && reasoned.Len() > 0 {
			onReason(reasoned.String())
		}
	}
	if err != nil {
		text, calls = "", nil
	}
	return text, calls, err
}

func (c *Client) chatStreamWithToolsInner(ctx context.Context, baseURL, apiKey, model string, msgs []Message, temp float64, maxTokens int, specs []ToolSpec, onToken, onReason func(string)) (string, []ToolCall, error) {
	if text, calls, ok, err := c.nativeChat(ctx, baseURL, apiKey, model, msgs, temp, maxTokens, specs, true, onToken, onReason); ok {
		return text, calls, err
	}
	c.clearUsage()
	resp, err := c.postStream(ctx, baseURL, apiKey, chatRequest{
		Model: model, Messages: msgs,
		Temperature: temp, MaxTokens: maxTokens,
		EnableThinking: c.chatRequestExtra(ctx), ChatTemplateKwargs: c.thinkKwargs(ctx), ReasoningEffort: c.reasoningEffort(ctx), Stream: true, Tools: toolsWire(specs),
	})
	if err != nil {
		return "", nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2000))
		return "", nil, fmt.Errorf("provider %s: HTTP %d: %s%s", baseURL, resp.StatusCode, truncate(string(raw), 2000), zenHint(baseURL, resp.StatusCode, string(raw)))
	}
	rec := c.usageCall(ctx)
	defer rec.done()
	prog := nouProgres(ctx)
	// Alguns proxies ignoren stream:true i tornen el JSON sencer d'una vegada
	// (i els fakes dels tests també). Es llegeix com a resposta normal: el
	// text arriba a onToken d'un sol cop i les tool_calls ja vénen muntades.
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "text/event-stream") {
		raw, err := io.ReadAll(resp.Body)
		if err != nil {
			return "", nil, err
		}
		var out chatResponse
		if err := json.Unmarshal(raw, &out); err != nil {
			return "", nil, fmt.Errorf("resposta no JSON ni SSE: %w", err)
		}
		if out.Error != nil {
			return "", nil, fmt.Errorf("provider: %s", out.Error.Message)
		}
		if len(out.Choices) == 0 {
			return "", nil, fmt.Errorf("provider: sense choices a la resposta")
		}
		rec.timings(out.Timings)
		rec.see(out.Usage)
		m := out.Choices[0].Message
		// Tot arriba d'un cop: un sol avís per tipus, amb el total.
		prog.tros()
		prog.delta(ProgressReasoning, m.ReasoningContent+m.Reasoning+m.Thought+m.Thinking)
		prog.delta(ProgressText, m.Content)
		for i := range m.ToolCalls {
			prog.eina(m.ToolCalls[i].Function.Name, m.ToolCalls[i].Function.Arguments)
			if m.ToolCalls[i].Type == "" {
				m.ToolCalls[i].Type = "function"
			}
		}
		text, calls := m.Content, m.ToolCalls
		text, calls = RecoverCalls(text, calls, specs)
		if strings.TrimSpace(text) == "" && len(calls) == 0 {
			return "", nil, emptyReplyErr(out.Choices[0].FinishReason, len([]rune(m.ReasoningContent+m.Reasoning+m.Thought+m.Thinking)), maxTokens)
		}
		if out.Choices[0].FinishReason == "length" {
			// El retorn és abans de cridar onToken: la resposta no s'ha
			// ensenyat, així que un tall aquí encara es pot reintentar.
			return "", nil, lengthTallat(len([]rune(m.ReasoningContent+m.Reasoning+m.Thought+m.Thinking)), maxTokens, 0).amb(text, calls)
		}
		if text != "" && onToken != nil {
			onToken(text)
		}
		if onReason != nil {
			reason := m.ReasoningContent + m.Reasoning + m.Thought + m.Thinking
			if reason != "" {
				onReason(reason)
			}
		}
		noteReasoning(ctx, baseURL, apiKey, model, calls, m.ReasoningContent)
		return text, calls, nil
	}
	var full strings.Builder
	// roundTrip és només el reasoning_content (el camp que cal tornar).
	var roundTrip strings.Builder
	reasoned, finish := 0, ""
	sawDone := false
	// Acumulació per índex: l'ordre d'arribada no és l'ordre de les crides.
	// obertes diu quina crida de muntades s'està omplint a cada índex: un
	// índex pot portar més d'una crida (vegeu novaCrida).
	obertes := map[int]int{}
	muntades := []*ToolCall{}
	// Keep one builder per call, even when the provider reuses an index.
	// Pointers stay stable while the slice grows.
	var arguments []*strings.Builder
	br := bufio.NewReader(resp.Body)
	var guard repGuard
	repetit := false
	onToken = senseCridaCrua(onToken)
	var queue queueReader
	for {
		line, rerr := br.ReadString('\n')
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, ": gregal-") {
			if err := queue.read(ctx, baseURL, model, t); err != nil {
				return "", nil, err
			}
		}
		payload, isData := ssePayload(t)
		if isData {
			prog.tros()
		}
		if t != "" {
			prog.viu()
		}
		if isData {
			if payload == "[DONE]" {
				sawDone = true
				break
			}
			var ev streamEvent
			if jerr := json.Unmarshal([]byte(payload), &ev); jerr == nil {
				if err := streamErr(baseURL, &ev); err != nil {
					return "", nil, err
				}
				rec.timings(ev.Timings)
				rec.see(ev.Usage)
				for _, ch := range ev.Choices {
					if d := ch.Delta.Content; d != "" {
						full.WriteString(d)
						prog.delta(ProgressText, d)
						if onToken != nil {
							onToken(d)
						}
						if full.Len()-guard.revisat >= repBloc && guard.veu(full.String()) {
							repetit = true
						}
					}
					if r := ch.Delta.ReasoningContent + ch.Delta.Reasoning + ch.Delta.Thought + ch.Delta.Thinking; r != "" {
						reasoned += len([]rune(r))
						prog.delta(ProgressReasoning, r)
						if onReason != nil {
							onReason(r)
						}
					}
					roundTrip.WriteString(ch.Delta.ReasoningContent)
					for _, tc := range ch.Delta.ToolCalls {
						pos, ok := obertes[tc.Index]
						if !ok || novaCrida(muntades[pos], tc.ID, tc.Function.Name) {
							muntades = append(muntades, &ToolCall{Type: "function"})
							arguments = append(arguments, new(strings.Builder))
							pos = len(muntades) - 1
							obertes[tc.Index] = pos
						}
						cur := muntades[pos]
						if tc.ID != "" {
							cur.ID = tc.ID
						}
						if tc.Type != "" {
							cur.Type = tc.Type
						}
						if tc.Function.Name != "" {
							cur.Function.Name += tc.Function.Name
						}
						arguments[pos].WriteString(tc.Function.Arguments)
						cur.Function.Arguments = arguments[pos].String()
						prog.eina(cur.Function.Name, tc.Function.Arguments)
					}
					if ch.FinishReason != "" {
						finish = ch.FinishReason
					}
				}
			}
		}
		if repetit {
			break
		}
		if rerr != nil {
			break
		}
	}
	if repetit {
		finish = "stop"
	}
	if !sawDone && finish == "" {
		if err := ctx.Err(); err != nil {
			return "", nil, err
		}
		return "", nil, &StreamInterruptedError{}
	}
	calls := make([]ToolCall, 0, len(muntades))
	for _, tc := range muntades {
		calls = append(calls, *tc)
	}
	text := full.String()
	if repetit {
		text = guard.talla(text)
	}
	if strings.Contains(text, "think>") {
		cl, th := extractThinkTags(text)
		text = cl
		reasoned += len([]rune(th))
		if onReason != nil && th != "" {
			onReason(th)
		}
	}
	// Proxy que no tradueix el DSML: la crida ve dins del text.
	text, calls = RecoverCalls(text, calls, specs)
	if strings.TrimSpace(text) == "" && len(calls) == 0 {
		return "", nil, emptyReplyErr(finish, reasoned, maxTokens)
	}
	// Hi ha proxies OpenAI-compatibles que diuen tool_calls encara que el
	// model hagi gastat tot el pressupost: arriba una crida amb el JSON tancat
	// però sense els arguments que faltaven (un write sense content).
	exhaurit := finish != "length" && maxTokens > 0 && rec.last.CompletionTokens >= maxTokens
	if finish == "length" || exhaurit {
		// Text callbacks have already escaped in the ordinary streaming mode.
		// The opt-in recovery mode buffers them, so the discarded attempt is
		// safe to retry even when it included partial answer text.
		visible := len([]rune(text))
		if onToken == nil {
			visible = 0
		}
		le := lengthTallat(reasoned, maxTokens, visible).amb(text, calls)
		le.Exhaurit = exhaurit
		return "", nil, le
	}
	noteReasoning(ctx, baseURL, apiKey, model, calls, roundTrip.String())
	return text, calls, nil
}

// novaCrida diu si un delta de tool_calls comença una crida nova encara que
// porti l'índex d'una que ja s'està muntant. Hi ha servidors que posen
// index 0 a totes les crides, o que no n'envien cap (i es llegeix com a 0):
// acumulant només per índex, dues crides senceres es fonien en una de sola
// amb els noms enganxats («readgrep») i dos objectes JSON seguits als
// arguments, i sense cap error. És una crida nova quan:
//
//   - el delta porta un id diferent del que ja té la crida i, a més, un nom
//     o la crida ja és sencera. Un id que canvia a mig argument, sense nom,
//     és el mateix bocí de sempre (servidors que generen un id per tros);
//   - el delta porta un nom i la crida ja té nom i arguments que són un
//     objecte JSON sencer: no hi ha res més a afegir-hi. Amb el mateix id
//     no: és la mateixa crida repetida, i partir-la l'executaria dos cops.
//
// Un stream normal (id i nom només al primer delta de cada índex, arguments
// a trossos) no hi entra mai: els trossos següents no porten ni id ni nom.
func novaCrida(cur *ToolCall, id, name string) bool {
	if name == "" && (id == "" || id == cur.ID || cur.ID == "") {
		return false
	}
	if cur.Function.Name == "" && cur.Function.Arguments == "" {
		return false // encara no hi ha res: aquest delta l'omple
	}
	sencera := cur.Function.Name != "" && argsComplets(cur.Function.Arguments)
	if id != "" && cur.ID != "" {
		return id != cur.ID && (name != "" || sencera)
	}
	return name != "" && sencera
}

// zenHint afegeix guia quan el Zen rebutja amb 500 genèric: el model
// consta a /models però el workspace el té desactivat (Model access,
// típic en models sense zero data retention). És consentiment de
// l'admin al dashboard i cap client ho pot activar per API.
func zenHint(baseURL string, status int, body string) string {
	if status == 500 && strings.Contains(baseURL, "opencode.ai") &&
		strings.Contains(body, "Internal server error") {
		return " — el model consta però el workspace el rebutja: activa'l a Model access al dashboard (cal admin)"
	}
	return ""
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// EstimateTokens aproxima tokens (caràcters/4 + 8 per missatge). És una
// estimació (~), no un recompte del tokenizer. Les imatges per URL que no
// coneixem compten 1000 tokens (conservador, estil OpenAI vision de baixa
// resolució); els data URLs es calculen per mida (bytes/750), perquè una
// captura de 8 MB no costa 1000 tokens sinó deu vegades més, i
// infraestimar-les retardava la compactació fins a rebentar la finestra.
// MARGE: l'error típic és ±30%. No feu servir aquest nombre per retallar al
// límit de la finestra: CompactThreshold (agent/compact.go, 0.75) deixa un
// 25% de coixí precisament per aquest error.
func EstimateTokens(msgs []Message) int {
	n := 0
	for _, m := range msgs {
		n += len([]rune(m.Role)) / 4
		n += len([]rune(m.Content)) / 4
		for _, img := range m.Images {
			n += imageTokens(img)
		}
		for _, c := range m.ToolCalls {
			n += len([]rune(c.Function.Arguments)) / 4
		}
		n += len([]rune(m.ReasoningContent)) / 4
		n += 8
	}
	return n
}

// imageTokens estima una imatge: sòl de 1000 (baixa resolució) o mida
// real per a data URLs (base64 → bytes → ~750 bytes per token).
func imageTokens(img string) int {
	const perToken = 750
	const terra = 1000
	if i := strings.Index(img, ";base64,"); i >= 0 {
		if by := (len(img) - i - len(";base64,")) * 3 / 4; by/perToken > terra {
			return by / perToken
		}
	}
	return terra
}

// FmtCount humanitza: 999 → "999", 1500 → "1.5k".
func FmtCount(n int) string {
	if n < 1000 {
		return itoa(n)
	}
	k := float64(n) / 1000
	if k >= 100 {
		return itoa(n/1000) + "k"
	}
	return trimZero(k) + "k"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

func trimZero(k float64) string {
	s := fmt.Sprintf("%.1f", k)
	return strings.TrimSuffix(s, ".0")
}

func extractThinkTags(s string) (clean, think string) {
	var cleanB, thinkB strings.Builder
	// «</think>» sense cap «<think>» al davant: la plantilla del model ja
	// obre el bloc de raonament dins del prompt, i el que arriba és el
	// final del pensament i el tancament. Amb think: no, glm-5.3-flash
	// (opencode zen) tornava «</think>Arreglat…» i l'etiqueta sortia a la
	// resposta de l'usuari.
	if end := strings.Index(s, "</think>"); end >= 0 {
		if start := strings.Index(s, "<think>"); start == -1 || end < start {
			thinkB.WriteString(s[:end])
			s = s[end+len("</think>"):]
		}
	}
	for {
		start := strings.Index(s, "<think>")
		if start == -1 {
			cleanB.WriteString(s)
			break
		}
		cleanB.WriteString(s[:start])
		s = s[start+len("<think>"):]
		end := strings.Index(s, "</think>")
		if end == -1 {
			thinkB.WriteString(s)
			break
		}
		thinkB.WriteString(s[:end])
		s = s[end+len("</think>"):]
	}
	return cleanB.String(), thinkB.String()
}

// senseThink és el text sense les etiquetes de raonament (les crides sense
// streaming, que no tenen on enviar el pensament).
func senseThink(s string) string {
	if !strings.Contains(s, "think>") {
		return s
	}
	cl, _ := extractThinkTags(s)
	return strings.TrimLeft(cl, "\r\n")
}
