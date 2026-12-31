package llm

import (
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

// Perfils de família de model.
//
// Les model cards recomanen un mostreig concret i alguns models en
// depenen molt (Qwen3 amb greedy entra en bucles infinits; Devstral vol
// temperatura 0,15). Als servidors locals (llama.cpp, Ollama, LM Studio,
// vLLM) ningú no posa aquests valors si no els posa el client, així que
// s'apliquen allà. Als proveïdors remots no: ja serveixen el model amb els
// seus valors. La temperatura del rol, si n'hi ha, sempre mana.

// Profile descriu una família.
type Profile struct {
	Family            string
	Temperature       float64 // 0 = no s'envia
	TopP              float64
	TopK              int
	MinP              *float64
	PresencePenalty   float64
	RepetitionPenalty float64
	// NoThink és el mostreig quan la petició demana no raonar (si la model
	// card en recomana un altre).
	NoThink *Profile
	// Strict fa que la temperatura del perfil mani sobre la del rol: la
	// model card de Qwen3.8 avisa que amb temperatures baixes entra en bucles.
	Strict bool
}

type profileRule struct {
	re *regexp.Regexp
	p  Profile
}

func f64(v float64) *float64 { return &v }

// L'ordre importa: el primer que coincideix guanya (qwen3-coder abans de qwen3).
var profileRules = []profileRule{
	// Qwen3.8 (model card de Qwen3.8-Flash-Next): raonant 1.0 / 0.95 / 20 sense
	// penalització; sense raonar 0.7 / 0.8 / 20 amb presence 1.5 (contra les
	// repeticions; més amunt barreja idiomes).
	{regexp.MustCompile(`qwen-?4(?:[^0-9]|$)`), Profile{Family: "qwen4", Temperature: 1, TopP: .95, TopK: 20, MinP: f64(0), RepetitionPenalty: 1,
		NoThink: &Profile{Temperature: .7, TopP: .8, TopK: 20, MinP: f64(0), PresencePenalty: 1.5, RepetitionPenalty: 1}}},
	{regexp.MustCompile(`qwen-?3\.8`), Profile{Family: "qwen3.8", Temperature: 1.0, TopP: 0.95, TopK: 20, MinP: f64(0), Strict: true,
		NoThink: &Profile{Temperature: 0.7, TopP: 0.8, TopK: 20, MinP: f64(0), PresencePenalty: 1.5}}},
	{regexp.MustCompile(`qwen3[\w.\-]*coder|qwen-?3-?coder`), Profile{Family: "qwen3-coder", Temperature: 0.7, TopP: 0.8, TopK: 20, RepetitionPenalty: 1.05}},
	{regexp.MustCompile(`qwen2\.5[\w.\-]*coder|qwen-?2\.5-?coder`), Profile{Family: "qwen2.5-coder", Temperature: 0.7, TopP: 0.8, TopK: 20, RepetitionPenalty: 1.05}},
	{regexp.MustCompile(`qwq|qwen3`), Profile{Family: "qwen3", Temperature: 0.6, TopP: 0.95, TopK: 20, MinP: f64(0), PresencePenalty: 0.5}},
	{regexp.MustCompile(`qwen`), Profile{Family: "qwen", Temperature: 0.7, TopP: 0.8, TopK: 20, RepetitionPenalty: 1.05}},
	{regexp.MustCompile(`deepseek[\w.\-]*r1|r1-distill`), Profile{Family: "deepseek-r1", Temperature: 0.6, TopP: 0.95}},
	{regexp.MustCompile(`deepseek`), Profile{Family: "deepseek", Temperature: 0.3}},
	{regexp.MustCompile(`gpt-oss`), Profile{Family: "gpt-oss", Temperature: 1.0, TopP: 1.0}},
	{regexp.MustCompile(`glm`), Profile{Family: "glm", Temperature: 0.7, TopP: 0.95, TopK: 40}},
	{regexp.MustCompile(`devstral`), Profile{Family: "devstral", Temperature: 0.15}},
	{regexp.MustCompile(`magistral`), Profile{Family: "magistral", Temperature: 0.7, TopP: 0.95}},
	// Mistral 5 Nano (95B MoE, 6.7B active): use Crucible's model defaults
	// rather than the generic Mistral/Devstral 0.15 temperature. Its card uses
	// temperature 1, top_p 1 and min_p 0.005; an explicit role temperature
	// still wins.
	{regexp.MustCompile(`mistral[-_. ]?5[-_. ]?nano|nemochonk|nanochonk`), Profile{Family: "mistral-5-nano", Temperature: 1, TopP: 1, MinP: f64(0.005)}},
	{regexp.MustCompile(`mistral|codestral|ministral`), Profile{Family: "mistral", Temperature: 0.15}},
	{regexp.MustCompile(`gemma`), Profile{Family: "gemma", Temperature: 1.0, TopP: 0.95, TopK: 64, MinP: f64(0)}},
	{regexp.MustCompile(`llama`), Profile{Family: "llama", Temperature: 0.6, TopP: 0.9}},
	{regexp.MustCompile(`phi-?4|phi4`), Profile{Family: "phi", Temperature: 0.6, TopP: 0.95}},
	{regexp.MustCompile(`kimi`), Profile{Family: "kimi", Temperature: 0.6}},
}

// selfHosted diu si l'endpoint és un servidor que algú allotja pel seu compte
// (llama-server, Ollama): no posa cap mostreig si no el posa el client.
func selfHosted(base string) bool {
	switch ProviderTypeFor(base) {
	case ProviderLlamaCpp, ProviderOllama:
		return true
	}
	return false
}

// SelfHosted diu si l'endpoint és un llama-server o un Ollama que allotges
// tu: una sola màquina, on dues crides alhora fan cua i es trepitgen la cache.
func SelfHosted(baseURL string) bool { return selfHosted(normBase(baseURL)) }

// thinkingOff diu si la petició demana explícitament no raonar.
func thinkingOff(req chatRequest) bool {
	if req.EnableThinking != nil && !*req.EnableThinking {
		return true
	}
	if v, ok := req.ChatTemplateKwargs["enable_thinking"].(bool); ok && !v {
		return true
	}
	return req.ReasoningEffort == "none"
}

// ProfileFor torna el perfil d'un model (Family "" si no se'n coneix cap).
func ProfileFor(model string) Profile {
	m := strings.ToLower(model)
	for _, r := range profileRules {
		if r.re.MatchString(m) {
			return r.p
		}
	}
	return Profile{}
}

var sizeRe = regexp.MustCompile(`(?:^|[^a-z0-9.])(\d+(?:\.\d+)?)\s*b(?:$|[^a-z0-9])`)

// ModelSizeB torna la mida (milers de milions de paràmetres) si el nom la
// porta («qwen2.5-coder:7b», «Qwen3-30B-A3B» → 30), o 0.
func ModelSizeB(model string) float64 {
	m := strings.ToLower(model)
	best := 0.0
	for _, g := range sizeRe.FindAllStringSubmatch(m, -1) {
		if v, err := strconv.ParseFloat(g[1], 64); err == nil && v > best {
			best = v
		}
	}
	return best
}

// localOverrides: base_url → el que diu `local:` del proveïdor al config.
var localOverrides sync.Map

// RegisterLocal fixa si un endpoint compta com a servidor local, per sobre
// de l'adreça: un llama-server propi publicat amb un domini
// (https://llm.exemple.cat) és local a efectes de mostreig i de subagents, i
// un proxy remot a la LAN pot no ser-ho. nil esborra la tria.
func RegisterLocal(baseURL string, local *bool) {
	base := normBase(baseURL)
	if base == "" {
		return
	}
	if local == nil {
		localOverrides.Delete(base)
		return
	}
	localOverrides.Store(base, *local)
}

// IsLocalBase diu si l'URL apunta a un servidor de la mateixa màquina o de
// la xarxa local (llama.cpp, Ollama, LM Studio, vLLM casolà), o si el config
// ho diu amb `local:` (RegisterLocal).
func IsLocalBase(base string) bool {
	if v, ok := localOverrides.Load(normBase(base)); ok {
		return v.(bool)
	}
	u, err := url.Parse(strings.TrimSpace(base))
	if err != nil || u.Host == "" {
		return false
	}
	h := strings.ToLower(u.Hostname())
	switch {
	case h == "localhost", h == "::1", strings.HasPrefix(h, "127."), strings.HasSuffix(h, ".local"), strings.HasSuffix(h, ".localhost"), h == "host.docker.internal":
		return true
	case strings.HasPrefix(h, "10."), strings.HasPrefix(h, "192.168."):
		return true
	case strings.HasPrefix(h, "172."):
		parts := strings.Split(h, ".")
		if len(parts) > 1 {
			if n, err := strconv.Atoi(parts[1]); err == nil && n >= 16 && n <= 31 {
				return true
			}
		}
	}
	return false
}

// esMistralNano reconeix les variants locals de Mistral 5 Nano / NemoChonk.
func esMistralNano(model string) bool {
	return regexp.MustCompile(`(?i)mistral[-_. ]?5[-_. ]?nano|nemochonk|nanochonk`).MatchString(model)
}

// CompactFor diu si convé el mode compacte (prompt curt i menys eines):
// models locals petits (≤ 14B) o finestres de context petites (< 32k).
// Mistral 5 Nano també hi entra: tot i ser un MoE de 95B, només activa 6,7B
// i la seva qualitat depèn molt del harness; un perfil amb poques eines i
// prompt curt és més estable i molt més ràpid. El rol ho pot forçar amb
// prompt: full.
func CompactFor(base, model string, window int) bool {
	if !IsLocalBase(base) {
		return false
	}
	if esMistralNano(model) {
		return true
	}
	if window > 0 && window < 32768 {
		return true
	}
	if s := ModelSizeB(model); s > 0 && s <= 14 {
		return true
	}
	return false
}

// LocalProfileApplies diu si el perfil de models locals (el mostreig de la
// model card) s'aplica a aquest endpoint: servidor local o de la LAN,
// llama-server o Ollama declarats, o `local: true` al config.
func LocalProfileApplies(baseURL string) bool {
	b := normBase(baseURL)
	return IsLocalBase(b) || selfHosted(b)
}

// Summary resumeix el mostreig del perfil («temperature 1, top_p 0.95,
// top_k 20, min_p 0»), i el de no pensar si n'hi ha un altre.
func (p Profile) Summary() string {
	var parts []string
	if p.Temperature > 0 {
		parts = append(parts, "temperature "+strconv.FormatFloat(p.Temperature, 'g', -1, 64))
	}
	if p.TopP > 0 {
		parts = append(parts, "top_p "+strconv.FormatFloat(p.TopP, 'g', -1, 64))
	}
	if p.TopK > 0 {
		parts = append(parts, "top_k "+strconv.Itoa(p.TopK))
	}
	if p.MinP != nil {
		parts = append(parts, "min_p "+strconv.FormatFloat(*p.MinP, 'g', -1, 64))
	}
	if p.PresencePenalty > 0 {
		parts = append(parts, "presence_penalty "+strconv.FormatFloat(p.PresencePenalty, 'g', -1, 64))
	}
	if p.RepetitionPenalty > 0 {
		parts = append(parts, "repetition_penalty "+strconv.FormatFloat(p.RepetitionPenalty, 'g', -1, 64))
	}
	s := strings.Join(parts, ", ")
	if p.NoThink != nil {
		s += " (think: no → " + p.NoThink.Summary() + ")"
	}
	return s
}

// applyProfile posa el mostreig recomanat a les peticions cap a servidors
// locals o allotjats per tu (llama-server, Ollama), sense trepitjar el que
// ja porti la petició. Un llama-server amb adreça pública
// (https://llm.exemple.cat) tampoc no posa el mostreig del model: sense això
// Qwen3.8 anava amb els valors per defecte del servidor.
func applyProfile(base string, req chatRequest) chatRequest {
	if !IsLocalBase(base) && !selfHosted(base) {
		return req
	}
	p := ProfileFor(req.Model)
	if p.Family == "" {
		return req
	}
	// Família amb mostreig diferent segons si raona (Qwen3.8).
	// Local profiles favor variety. For short, no-tools extraction and
	// strict final formats use greedy decoding without the repetition bias
	// that can change the case of labels copied from the question. Preserve
	// reasoning and general chat/code defaults, including tool selection.
	if n := len(req.Messages); n > 0 && req.Messages[n-1].ExactOutput && len(req.Tools) == 0 &&
		thinkingOff(req) && (p.Family == "qwen3.8" || p.Family == "qwen4") {
		req.Temperature = .1
		req.TopK = 1
		req.PresencePenalty = f64(0)
		return req
	}
	if p.NoThink != nil && thinkingOff(req) {
		nt := *p.NoThink
		nt.Family, nt.Strict = p.Family, p.Strict
		p = nt
	}
	if (req.Temperature == 0 || p.Strict) && p.Temperature > 0 {
		req.Temperature = p.Temperature
	}
	if req.TopP == nil && p.TopP > 0 {
		req.TopP = f64(p.TopP)
	}
	if req.TopK == 0 && p.TopK > 0 {
		req.TopK = p.TopK
	}
	if req.MinP == nil && p.MinP != nil {
		req.MinP = p.MinP
	}
	if req.PresencePenalty == nil && p.PresencePenalty > 0 {
		req.PresencePenalty = f64(p.PresencePenalty)
	}
	if req.RepetitionPenalty == nil && p.RepetitionPenalty > 0 {
		req.RepetitionPenalty = f64(p.RepetitionPenalty)
		req.RepeatPenalty = f64(p.RepetitionPenalty) // nom de llama.cpp
	}
	return req
}
