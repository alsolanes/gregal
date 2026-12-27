package config

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
	"gregal/internal/jupyter"
	"gregal/internal/llm"
	"gregal/internal/privatefile"
	"gregal/internal/profile"
	"gregal/internal/sandbox"
	"gregal/internal/skills"
	"gregal/internal/tema"
	"gregal/internal/tools"
)

// Provider és un backend OpenAI-compatible (llama.cpp local, proxy, cloud...).
type Provider struct {
	// Type és el protocol: buit/openai (chat completions), anthropic
	// (Messages API) o openai-responses (Responses API). provider_type.go.
	Type    string `yaml:"type,omitempty"`
	BaseURL string `yaml:"base_url"`
	APIKey  string `yaml:"api_key"`
	// PromptCacheKey és opcional: els providers OpenAI-compatible que ho
	// suporten el fan servir per agrupar prefixes iguals. Buit = wire clàssic.
	PromptCacheKey       string `yaml:"prompt_cache_key"`
	PromptCacheRetention string `yaml:"prompt_cache_retention"`
	// Servidors locals (docs/local-models.md). NumCtx és el num_ctx fix
	// d'Ollama (type: ollama; 0 = el del model carregat o 32k). KeepAlive,
	// el keep_alive d'Ollama ("" = 30m, "-1" = sempre). Slot i SideSlot són
	// els id_slot de llama.cpp (type: llamacpp) per a la sessió i per a les
	// crides laterals (nil = 0 i l'últim slot; -1 = no fixar).
	NumCtx    int    `yaml:"num_ctx,omitempty"`
	KeepAlive string `yaml:"keep_alive,omitempty"`
	Slot      *int   `yaml:"slot,omitempty"`
	SideSlot  *int   `yaml:"side_slot,omitempty"`
	// Unlimited marca un proveïdor sense cost per crida (tarifa plana, un
	// servidor propi a una adreça que no sembla local). Els locals i els
	// llama-server/Ollama ja ho són sols. El mode autònom el recomana.
	Unlimited bool `yaml:"unlimited,omitempty"`
	// Local diu si és un servidor propi, per sobre del que se'n dedueix de
	// l'adreça (localhost, 10.x, 192.168.x, 172.16-31.x, *.local): true per
	// a un llama-server publicat amb un domini, false per a un proxy remot
	// a la LAN. Amb local, Gregal hi aplica el perfil de models locals
	// (docs/local-models.md). Nil = automàtic.
	Local *bool `yaml:"local,omitempty"`
}

// HasAPIKey reports an effective, nonblank credential, never an unresolved reference.
// It says configured, not that the remote provider has authenticated it.
func (p Provider) HasAPIKey() bool {
	key := strings.TrimSpace(p.APIKey)
	return key != "" && !strings.Contains(key, "${")
}

// MaskedKey resumeix la clau sense exposar-la: "(buida)", "${VAR}" o "sí".
func (p Provider) MaskedKey() string {
	switch {
	case strings.TrimSpace(p.APIKey) == "":
		return "(buida)"
	case strings.HasPrefix(strings.TrimSpace(p.APIKey), "${"):
		return strings.TrimSpace(p.APIKey)
	default:
		return "sí (oculta)"
	}
}

// Role lliga una feina (chat, codi, revisió...) a un provider + model + paràmetres.
type Role struct {
	Provider      string  `yaml:"provider"`
	Model         string  `yaml:"model"`
	LongRun       *bool   `yaml:"long_run,omitempty"`
	Temperature   float64 `yaml:"temperature"`
	MaxTokens     int     `yaml:"max_tokens"`
	ContextWindow int     `yaml:"context_window"`
	// Fallback: si el provider primari falla (xarxa, 429, 5xx), ho torna
	// a provar aquí. Buit = sense failover. P. ex. primari local-swap,
	// fallback cloud per quan el Strix és apagat (o a l'inrevés).
	FallbackProvider string `yaml:"fallback_provider,omitempty"`
	FallbackModel    string `yaml:"fallback_model"`
	// Think apaga el raonament del model quan el rol no el necessita. Un agent
	// de codi fa moltes peticions per tasca, i el pensament compta dins del
	// mateix temps: mesurat amb Halogen, cada pas amb raonament OF gastava
	// 2-3x més temps i tokens, i els passos llargs arribaven a 8 minuts
	// de pensament abans d'escriure res. «no» desactiva el raonament i low,
	// medium, high i max fixen la intensitat en proveïdors compatibles.
	// «auto» raona on aporta (planificar, decidir després de llegir, un
	// vermell) i no als passos mecànics (després d'una edició aplicada o
	// d'un verd, l'ampliació i la síntesi): agent.ThinkPerPas.
	// Buit = el que el model tingui per defecte.
	Think string `yaml:"think,omitempty"`
	// Prompt tria la mida del prompt i del conjunt d'eines: «compact»
	// (prompt curt i només les eines bàsiques, per a models locals petits),
	// «full», o buit = automàtic (compacte per a models locals ≤ 14B o amb
	// finestra < 32k).
	Prompt string `yaml:"prompt,omitempty"`
	// Language: només per als rols de veu de la web (internal/web/voice_api.go),
	// l'idioma que es fixa al model. Buit = el model el detecta.
	Language string `yaml:"language,omitempty"`
	// Només per a roles.speech (internal/web/voice_speech.go): Voice és la veu
	// per defecte i Instructions l'estil de lectura, que només s'envia als
	// models que l'admeten.
	Voice        string `yaml:"voice,omitempty"`
	Instructions string `yaml:"instructions,omitempty"`
	// Chosen: la persona ha triat aquest model. Fa tota la feina de text i no
	// n'entra cap altre, ni de reserva (vegeu Config.For). No es desa.
	Chosen bool `yaml:"-" json:"-"`
}

// CompactFor diu si un rol ha de fer servir el prompt i les eines
// compactes (vegeu Role.Prompt).
func (c *Config) CompactFor(r Role) bool {
	switch strings.ToLower(strings.TrimSpace(r.Prompt)) {
	case "compact":
		return true
	case "full":
		return false
	}
	if c == nil {
		return false
	}
	return llm.CompactFor(c.Providers[r.Provider].BaseURL, r.Model, r.ContextWindow)
}

// CompactCode és CompactFor del rol code (el que fa la feina amb eines).
func (c *Config) CompactCode() bool {
	if c == nil {
		return false
	}
	return c.CompactFor(c.Roles["code"])
}

// LongRunsAllowed opta aquest rol a les tasques llargues. Nil conserva el
// comportament de configs antigues; l'usuari pot desactivar-lo explícitament.
func (r Role) LongRunsAllowed() bool { return r.LongRun == nil || *r.LongRun }

func (c *Config) LongRunsAllowed(provider, model string) bool {
	if c == nil {
		return true
	}
	for _, r := range c.Roles {
		// When several roles point to one backend, an explicit opt-out
		// must not depend on Go's map iteration order.
		if r.Provider == provider && r.Model == model && !r.LongRunsAllowed() {
			return false
		}
	}
	return true
}

// FallbackTarget resol el fallback d'un rol: nil si no n'hi ha configurat
// o el provider no existeix (aleshores no hi ha failover, no error).
func (c *Config) FallbackTarget(r Role) *llm.Target {
	if strings.TrimSpace(r.FallbackProvider) == "" || strings.TrimSpace(r.FallbackModel) == "" {
		return nil
	}
	p, ok := c.Providers[r.FallbackProvider]
	if !ok {
		return nil
	}
	return &llm.Target{BaseURL: p.BaseURL, APIKey: p.APIKey, Model: r.FallbackModel}
}

// PrimTarget és el target primari d'un rol amb el seu provider.
func (c *Config) PrimTarget(p Provider, r Role) llm.Target {
	return llm.Target{BaseURL: p.BaseURL, APIKey: p.APIKey, Model: r.Model}
}

// ConfigureClient registra les opcions de cache dels providers al client
// compartit. Els camps només s'envien quan s'han configurat explícitament:
// així un endpoint local o un proxy antic no rep camps nous que no entengui.
func (c *Config) ConfigureClient(client *llm.Client) {
	if c == nil || client == nil {
		return
	}
	c.RegisterProviderTypes()
	for name, p := range c.Providers {
		if strings.TrimSpace(p.PromptCacheKey) == "" {
			continue
		}
		models := map[string]bool{}
		for _, r := range c.Roles {
			if r.Provider == name && r.Model != "" {
				models[r.Model] = true
			}
			if r.FallbackProvider == name && r.FallbackModel != "" {
				models[r.FallbackModel] = true
			}
		}
		for model := range models {
			client.SetPromptCache(p.BaseURL, model, p.PromptCacheKey, p.PromptCacheRetention)
		}
	}
}

// VerifyCfg controla el mode de verificació.
// mode: off | manual | auto | both | strict
// strict = auto + teeth: un CAL REVISAR bloqueja el pròxim torn d'agent
// web fins a aprovar-lo explícitament.
type VerifyCfg struct {
	Mode string `yaml:"mode"`
}

// AutonomousCfg controla el mode autònom de llarg abast. Els valors zero es
// completen amb defaults quan es carrega el config.
type AutonomousCfg struct {
	CheckpointEvery int      `yaml:"checkpoint_every"`
	ReviewEvery     int      `yaml:"review_every"`
	MaxMinutes      int      `yaml:"max_minutes"`
	MaxToolSteps    int      `yaml:"max_tool_steps"`
	MaxCostUSD      float64  `yaml:"max_cost_usd"`
	ReviewerRole    string   `yaml:"reviewer_role"`
	Verify          []string `yaml:"verify"`
}

// DrassanaCfg configura Drassana, el mode que recorre un pla peça a peça
// sobre GitHub (internal/drassana, docs/drassana.md). Tot és opcional:
// DrassanaConfig() hi posa els valors per defecte.
type DrassanaCfg struct {
	// WorkerRole implementa i arregla (pot ser un model local petit).
	WorkerRole string `yaml:"worker_role,omitempty"`
	// ReviewerRole revisa cada peça i fa d'explorador. Buit = el revisor
	// del mode autònom (agent.autonomous.reviewer_role).
	ReviewerRole string `yaml:"reviewer_role,omitempty"`
	// Checks són les comprovacions de cada peça. Buit = agent.autonomous.verify.
	Checks []string `yaml:"checks,omitempty"`
	// Tolerate són tests (o comandes senceres) que ja fallen a la base i
	// que no han d'aturar el merge.
	Tolerate []string `yaml:"tolerate,omitempty"`
	// Issues: les peces viuen com a issues de GitHub (per defecte, sí).
	Issues *bool `yaml:"issues,omitempty"`
	// Merge és rebase (per defecte), squash o merge.
	Merge string `yaml:"merge,omitempty"`
	// MergeAdmin passa --admin a gh pr merge (salta la protecció de branca).
	MergeAdmin bool `yaml:"merge_admin,omitempty"`
	// Release: Bump fa el canvi de versió a la PR de la release
	// ({version} i {title}); After corre després del merge (tag, build...).
	Release DrassanaReleaseCfg `yaml:"release,omitempty"`
	// MaxDiffLines és la mida màxima d'una peça (per defecte 800 línies).
	MaxDiffLines int `yaml:"max_diff_lines,omitempty"`
	// Protected són camins (glob) que el worker no pot tocar.
	Protected []string `yaml:"protected,omitempty"`
	// WorkerSteps i WorkerMinutes limiten cada tirada del worker (60, 45).
	WorkerSteps   int `yaml:"worker_steps,omitempty"`
	WorkerMinutes int `yaml:"worker_minutes,omitempty"`
	// NoProgressSteps: passos sense cap fitxer canviat abans d'aturar la
	// tirada (per defecte 25).
	NoProgressSteps int `yaml:"no_progress_steps,omitempty"`
	// CIMinutes és quant s'espera la CI d'una PR (per defecte 60).
	CIMinutes int `yaml:"ci_minutes,omitempty"`
	// Scout és l'explorador que obre issues noves quan la cua és buida.
	Scout DrassanaScoutCfg `yaml:"scout,omitempty"`
	// Forge és on viuen les issues i les PRs: auto (per defecte: Gitea si el
	// remot origin és a GiteaURL, si no GitHub amb gh), github o gitea.
	Forge string `yaml:"forge,omitempty"`
	// GiteaURL és l'adreça web de la instància de Gitea.
	GiteaURL string `yaml:"gitea_url,omitempty"`
	// GiteaTokenEnv és la variable d'entorn amb el token de Gitea (per
	// defecte GITEA_TOKEN): el token no es desa al config.
	GiteaTokenEnv string `yaml:"gitea_token_env,omitempty"`
}

// DrassanaReleaseCfg són les comandes de la release.
type DrassanaReleaseCfg struct {
	Bump  string   `yaml:"bump,omitempty"`
	After []string `yaml:"after,omitempty"`
}

// DrassanaScoutCfg configura l'explorador.
type DrassanaScoutCfg struct {
	Enabled    *bool `yaml:"enabled,omitempty"`
	PerDay     int   `yaml:"per_day,omitempty"`
	EveryHours int   `yaml:"every_hours,omitempty"`
}

// DrassanaConfig torna la configuració de Drassana amb els valors per defecte.
func (c *Config) DrassanaConfig() DrassanaCfg {
	d := c.Drassana
	t := true
	if d.Issues == nil {
		d.Issues = &t
	}
	if d.Scout.Enabled == nil {
		d.Scout.Enabled = &t
	}
	if d.ReviewerRole == "" {
		d.ReviewerRole = c.AutonomousConfig().ReviewerRole
	}
	if len(d.Checks) == 0 {
		d.Checks = c.AutonomousConfig().Verify
	}
	if d.Merge == "" {
		d.Merge = "rebase"
	}
	if d.WorkerSteps <= 0 {
		d.WorkerSteps = 60
	}
	if d.WorkerMinutes <= 0 {
		d.WorkerMinutes = 45
	}
	if d.NoProgressSteps <= 0 {
		d.NoProgressSteps = 25
	}
	if d.CIMinutes <= 0 {
		d.CIMinutes = 60
	}
	if d.Scout.PerDay <= 0 {
		d.Scout.PerDay = 5
	}
	if d.Scout.EveryHours <= 0 {
		d.Scout.EveryHours = 6
	}
	if d.Forge == "" {
		d.Forge = "auto"
	}
	if d.GiteaTokenEnv == "" {
		d.GiteaTokenEnv = "GITEA_TOKEN"
	}
	return d
}

func (d DrassanaCfg) validate(c *Config) error {
	switch d.Merge {
	case "", "rebase", "squash", "merge":
	default:
		return fmt.Errorf("drassana.merge=%q invalid (rebase|squash|merge)", d.Merge)
	}
	switch d.Forge {
	case "", "auto", "github":
	case "gitea":
		if strings.TrimSpace(d.GiteaURL) == "" {
			return fmt.Errorf("drassana.forge=gitea needs drassana.gitea_url")
		}
	default:
		return fmt.Errorf("drassana.forge=%q invalid (auto|github|gitea)", d.Forge)
	}
	for _, r := range []string{d.WorkerRole, d.ReviewerRole} {
		if r != "" {
			if _, ok := c.Roles[r]; !ok {
				return fmt.Errorf("drassana: unknown role %q", r)
			}
		}
	}
	if d.WorkerSteps < 0 || d.WorkerSteps > 500 || d.WorkerMinutes < 0 || d.WorkerMinutes > 600 {
		return fmt.Errorf("drassana.worker_steps (1-500) or worker_minutes (1-600) out of range")
	}
	if d.Scout.PerDay < 0 || d.Scout.PerDay > 50 {
		return fmt.Errorf("drassana.scout.per_day %d out of range (0-50)", d.Scout.PerDay)
	}
	return nil
}

// AgentCfg controla l'agent loop (/agent).
type AgentCfg struct {
	MaxSteps      int           `yaml:"max_steps"`
	Autonomous    AutonomousCfg `yaml:"autonomous"`
	ModelTimeoutS int           `yaml:"model_timeout_s,omitempty"`
	// ApprovalTimeoutS és quants segons espera la web una aprovació o una
	// pregunta abans de donar-la per denegada. 0 (sense posar) = 30 minuts;
	// negatiu = sense límit, fins que l'usuari respon o atura el torn.
	ApprovalTimeoutS int `yaml:"approval_timeout_s,omitempty"`
	// Bets: apostes de confiança abans de les comprovacions (on, per
	// defecte: dins de la crida; side: també crida lateral al rol chat si
	// el model no n'ha donat; off: res).
	Bets string `yaml:"bets,omitempty"`
	// Scout: auto (per defecte) fa que els torns de code/autonomous/debug
	// que demanen investigar comencin amb un subagent investigador de
	// només lectura; off ho desactiva.
	Scout string `yaml:"scout,omitempty"`
	// ScoutParallel: on (per defecte) fa que l'investigador d'inici de torn
	// corri ALHORA que el primer pas del coordinador i lliuri el seu resum
	// al torn en curs; off el torna a fer esperar abans del primer pas.
	// Les preguntes de mode inspect sempre esperen: allà el resum és la
	// resposta que el vent ha de donar.
	ScoutParallel string `yaml:"scout_parallel,omitempty"`
	// ParallelSubagents topa quants subagents (delegate i scouts) corren
	// alhora en un torn. 0 = automàtic: 4 amb proveïdors remots, 1 quan
	// els subagents van a un servidor local (un sol slot: en paral·lel
	// només farien cua dins del servidor).
	ParallelSubagents int `yaml:"parallel_subagents,omitempty"`
	// Subagents són els tipus de subagent amb nom que `delegate` pot triar
	// (`agent: <nom>`), cadascun amb el seu rol o model, eines, mode, passos
	// i temps. Els fitxers .gregal/agents/*.md amb el mateix nom els tapen.
	Subagents map[string]SubagentCfg `yaml:"subagents,omitempty"`
	// SubagentTimeoutS és el temps màxim d'un subagent (segons). 0 =
	// automàtic: 480 amb proveïdors remots, 240 amb un servidor local;
	// negatiu = sense límit. En passar-se, el fill tanca amb el que ha reunit.
	SubagentTimeoutS int `yaml:"subagent_timeout_s,omitempty"`
	// SubagentWarnS és el temps a partir del qual el pare rep un avís que el
	// subagent ha estat lent. 0 = automàtic: 90 amb un servidor local, sense
	// avís amb remots; negatiu = mai.
	SubagentWarnS int `yaml:"subagent_warn_s,omitempty"`
	// SubagentSingle: auto (per defecte) rebutja, amb un servidor local, una
	// crida delegate amb una sola tasca de lectura sense `agent` ni `files`
	// (en un sol slot el pare ho faria més de pressa); allow la deixa passar;
	// decline la rebutja sempre.
	SubagentSingle string `yaml:"subagent_single,omitempty"`
}

// SubagentCfg és un tipus de subagent definit al config. Role o Model trien
// amb quin model treballa (qualsevol proveïdor OpenAI-compatible, també
// local); sense cap dels dos, el rol delegate (o code).
type SubagentCfg struct {
	Description string   `yaml:"description"`
	Role        string   `yaml:"role,omitempty"`
	Model       string   `yaml:"model,omitempty"`
	Tools       []string `yaml:"tools,omitempty"`
	Mode        string   `yaml:"mode,omitempty"`
	MaxSteps    int      `yaml:"max_steps,omitempty"`
	// TimeoutS: temps màxim d'aquest tipus (0 = el d'agent.subagent_timeout_s).
	TimeoutS int    `yaml:"timeout_s,omitempty"`
	Prompt   string `yaml:"prompt,omitempty"`
}

// validateSubagents comprova els tipus de subagent i els límits de delegate.
func (c *Config) validateSubagents() error {
	switch strings.ToLower(strings.TrimSpace(c.Agent.SubagentSingle)) {
	case "", "auto", "allow", "decline":
	default:
		return fmt.Errorf("agent.subagent_single %q invalid (auto|allow|decline)", c.Agent.SubagentSingle)
	}
	for name, s := range c.Agent.Subagents {
		if strings.TrimSpace(name) == "" {
			return fmt.Errorf("agent.subagents: empty name")
		}
		if strings.TrimSpace(s.Description) == "" {
			return fmt.Errorf("agent.subagents.%s needs a description", name)
		}
		if s.Role != "" {
			if _, ok := c.Roles[s.Role]; !ok {
				return fmt.Errorf("agent.subagents.%s: role %q is not configured", name, s.Role)
			}
		}
		switch strings.ToLower(strings.TrimSpace(s.Mode)) {
		case "", "inspect", "code":
		default:
			return fmt.Errorf("agent.subagents.%s: mode %q invalid (inspect|code)", name, s.Mode)
		}
		if s.MaxSteps < 0 || s.TimeoutS < 0 {
			return fmt.Errorf("agent.subagents.%s: max_steps and timeout_s cannot be negative", name)
		}
	}
	return nil
}

// ScoutParallelOn diu si l'investigador corre en paral·lel amb el
// coordinador (per defecte, sí). Amb off, el torn l'espera com abans.
func (c *Config) ScoutParallelOn() bool {
	if c == nil {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(c.Agent.ScoutParallel)) {
	case "off", "false", "no", "never":
		return false
	}
	return true
}

// ScoutOn diu si l'investigador d'inici de torn és actiu (per defecte, sí).
func (c *Config) ScoutOn() bool {
	if c == nil {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(c.Agent.Scout)) {
	case "off", "false", "no", "never":
		return false
	}
	return true
}

// PlanCfg controla el flux de pla. Critic: on (per defecte) | off — el
// crític (rol reviewer) revisa el pla abans d'executar-lo.
type PlanCfg struct {
	Critic string `yaml:"critic,omitempty"`
	// Decision: el pas de decisió de disseny abans d'una tasca autònoma en
	// un projecte nou (per defecte, actiu; off l'apaga).
	Decision string `yaml:"decision,omitempty"`
}

// PlanDecisionOn diu si el pas de decisió de disseny és actiu.
func (c *Config) PlanDecisionOn() bool {
	if c == nil {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(c.Plan.Decision)) {
	case "off", "false", "no":
		return false
	}
	return true
}

// PlanCriticOn diu si el crític del pla és actiu (per defecte, sí).
func (c *Config) PlanCriticOn() bool {
	if c == nil {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(c.Plan.Critic)) {
	case "off", "false", "no":
		return false
	}
	return true
}

// ModelTimeout bounds one model step, including retries. Autonomous generation
// uses the same twenty-minute ceiling as the HTTP client; interactive modes
// retain their four-minute default. The overall run budget remains separate.
func (c *Config) ModelTimeout(mode string) time.Duration {
	if c != nil && c.Agent.ModelTimeoutS > 0 {
		return time.Duration(c.Agent.ModelTimeoutS) * time.Second
	}
	if mode == "autonomous" {
		return 20 * time.Minute
	}
	return 4 * time.Minute
}

// ModelIdleTimeout is how long a STREAMED model step may stay completely
// silent (no byte of reasoning, text or tool arguments) before it counts as
// stalled. It is not a duration limit: a slow model that keeps streaming
// is never cut. Silence only covers queueing and prompt prefill (a 120k
// token prompt prefills in ~90 s on the local qwen flash server), so five
// minutes is generous in every mode. The autonomous twenty minutes of
// ModelTimeout used to apply here too, and a request that never answered
// (2026-10-28, a headless run with mode: autonomous) sat 12 minutes doing
// nothing. agent.model_timeout_s still overrides both.
func (c *Config) ModelIdleTimeout(mode string) time.Duration {
	if c != nil && c.Agent.ModelTimeoutS > 0 {
		return time.Duration(c.Agent.ModelTimeoutS) * time.Second
	}
	if mode == "autonomous" {
		return 5 * time.Minute
	}
	return 4 * time.Minute
}

// ApprovalTimeout és l'espera efectiva d'una aprovació (0 = sense límit).
// Abans eren 120 s fixos: qui s'aixecava a fer un cafè tornava i trobava
// l'acció denegada i el model provant una altra cosa. El TUI i Telegram
// ja esperaven sense límit.
func (c *Config) ApprovalTimeout() time.Duration {
	switch s := c.Agent.ApprovalTimeoutS; {
	case s < 0:
		return 0
	case s == 0:
		return 30 * time.Minute
	default:
		return time.Duration(s) * time.Second
	}
}

// AutonomousConfig retorna els valors efectius encara que el Config s'hagi
// construït directament en un test o per una integració, sense passar per
// Load.
func (c *Config) AutonomousConfig() AutonomousCfg {
	a := c.Agent.Autonomous
	if a.CheckpointEvery <= 0 {
		a.CheckpointEvery = 10
	}
	if a.ReviewEvery <= 0 {
		a.ReviewEvery = 2
	}
	if a.MaxMinutes <= 0 {
		a.MaxMinutes = 600
	}
	if a.MaxToolSteps <= 0 {
		a.MaxToolSteps = 2000
	}
	if strings.TrimSpace(a.ReviewerRole) == "" {
		a.ReviewerRole = "reviewer"
	}
	return a
}

// CostPrice és USD per milió de tokens (clau: nom de model o provider/model).
type CostPrice struct {
	In  float64 `yaml:"in"`
	Out float64 `yaml:"out"`
	// CacheRead és el preu de l'entrada servida de la cache del proveïdor
	// (cache_read); sense, aquests tokens es cobren a in.
	CacheRead float64 `yaml:"cache_read"`
}

// HooksCfg controla els hooks post-eina (estil PostToolUse).
// post_edit: plantilla amb {file} que corre (sh -c, 30s) després de cada
// write/edit amb èxit; la sortida s'anota al resultat de l'eina.
// Exemples: "gofmt -w {file}", "ruff check {file}".
// Buit = desactivat. És config teva i de confiança: no hi posis res que no
// executaries tu mateix al terminal.
// GitCfg governa els checkpoints amb git (fotos del working tree en refs
// amagats refs/gregal/checkpoints/*: /rewind desfà també el que fa bash).
// checkpoints: on (per defecte) | off. checkpoint_keep: quants refs es
// guarden per repo (per defecte 50).
type GitCfg struct {
	Checkpoints    string `yaml:"checkpoints,omitempty"`
	CheckpointKeep int    `yaml:"checkpoint_keep,omitempty"`
}

// CheckpointsOn diu si s'han de fer fotos git (buit = sí).
func (g GitCfg) CheckpointsOn() bool {
	return strings.ToLower(strings.TrimSpace(g.Checkpoints)) != "off"
}

// LSPCfg configura l'eina lsp. Mode "off" la treu; per defecte s'ofereix
// si hi ha algun servidor de llenguatge conegut instal·lat (gopls,
// pyright-langserver, typescript-language-server, rust-analyzer, clangd).
// Servers en canvia o n'afegeix un per llenguatge.
type LSPCfg struct {
	Mode    string                  `yaml:"mode,omitempty"`
	Servers map[string]LSPServerCfg `yaml:"servers,omitempty"`
}

// LSPServerCfg és un servidor de llenguatge del config.
type LSPServerCfg struct {
	Command    []string `yaml:"command"`
	Extensions []string `yaml:"extensions"`
	LanguageID string   `yaml:"language_id,omitempty"`
}

type HooksCfg struct {
	PostEdit string `yaml:"post_edit"`
	// Diag és la comprovació després d'editar: "full" (defecte: sintaxi
	// en procés + go vet / py_compile / node --check / bash -n si són al
	// PATH) o "syntax" (només la sintaxi en procés, com abans).
	Diag string `yaml:"diag"`
	// Hooks del cicle de vida (vegeu agent/lifecycle.go): cada event és
	// una llista de comandes que reben un JSON per stdin. Buit = res.
	SessionStart []HookCmd `yaml:"session_start,omitempty"`
	UserPrompt   []HookCmd `yaml:"user_prompt,omitempty"`
	PreTool      []HookCmd `yaml:"pre_tool,omitempty"`
	PostTool     []HookCmd `yaml:"post_tool,omitempty"`
	Stop         []HookCmd `yaml:"stop,omitempty"`
	PreCompact   []HookCmd `yaml:"pre_compact,omitempty"`
	// StopMaxContinues és quantes vegades per torn un hook stop pot
	// demanar que l'agent continuï (0 = 3).
	StopMaxContinues int `yaml:"stop_max_continues,omitempty"`
}

// HookCmd és una comanda d'un event del cicle de vida. Matcher és una
// expressió regular (ancorada) sobre el nom de l'eina; només compta a
// pre_tool i post_tool, i buida vol dir totes. TimeoutS 0 = 10 s.
type HookCmd struct {
	Command  string `yaml:"command"`
	Matcher  string `yaml:"matcher,omitempty"`
	TimeoutS int    `yaml:"timeout_s,omitempty"`
}

// HookEvents retorna els events del cicle de vida amb les seves comandes
// (per validar i per mostrar-los).
func (h HooksCfg) HookEvents() map[string][]HookCmd {
	return map[string][]HookCmd{
		"session_start": h.SessionStart, "user_prompt": h.UserPrompt,
		"pre_tool": h.PreTool, "post_tool": h.PostTool,
		"stop": h.Stop, "pre_compact": h.PreCompact,
	}
}

// PermissionsCfg controla permisos d'eines (allow|ask|deny).
type PermissionsCfg struct {
	Tools     map[string]string `yaml:"tools"`
	BashAllow []string          `yaml:"bash_allow"`
	BashDeny  []string          `yaml:"bash_deny"`
	// Rules són patrons glob per eina (bash: «git *»; edit: «docs/**»);
	// Subagents, el que canvia per a un subagent amb nom. Vegeu permrules.go.
	Rules     PermRules               `yaml:"rules,omitempty"`
	Subagents map[string]PermOverride `yaml:"subagents,omitempty"`
	// Mode és el mode de permís inicial: "" o manual (es pregunta) o
	// auto-review (un model revisor decideix les accions que demanen
	// permís; vegeu agent/autoreview.go).
	Mode string `yaml:"mode,omitempty"`
	// ReviewTimeoutS és el temps màxim del revisor (per defecte 30 s). En
	// esgotar-se, la decisió torna a la persona.
	ReviewTimeoutS int `yaml:"review_timeout_s,omitempty"`
	// Access és el permís d'Actua (agent/access.go): "ask" (Demana abans
	// de canviar: també les edicions dins del projecte pregunten) o
	// "edits"/"" (Aprova les edicions del projecte, compatibilitat). L'Autonomia
	// total és el mode autonomous (mode: autonomous).
	Access string `yaml:"access,omitempty"`
}

// Permisos d'Actua del config.
const (
	AccessAsk   = "ask"
	AccessEdits = "edits"
)

// AskEdits diu si el config demana abans de cada canvi.
func (p PermissionsCfg) AskEdits() bool {
	return strings.EqualFold(strings.TrimSpace(p.Access), AccessAsk)
}

// Modes de permís del config.
const (
	PermModeManual     = "manual"
	PermModeAutoReview = "auto-review"
)

// AutoReview diu si el config arrenca amb el revisor automàtic.
func (p PermissionsCfg) AutoReview() bool {
	return strings.EqualFold(strings.TrimSpace(p.Mode), PermModeAutoReview)
}

// ReviewTimeout és el temps màxim d'una revisió.
func (p PermissionsCfg) ReviewTimeout() time.Duration {
	if p.ReviewTimeoutS > 0 {
		return time.Duration(p.ReviewTimeoutS) * time.Second
	}
	return 30 * time.Second
}

// MCPServerCfg és un servidor MCP: local per stdio (command) o remot per
// HTTP (url; Streamable HTTP amb SSE antic de reserva).
type MCPServerCfg struct {
	Command string            `yaml:"command,omitempty"`
	Args    []string          `yaml:"args,omitempty"`
	Env     map[string]string `yaml:"env,omitempty"`
	// URL d'un servidor remot. Transport: "" (stdio amb command; http
	// amb url, i sse si el servidor és dels antics), "stdio", "http" o
	// "sse". Headers admet ${VAR}, que s'expandeix en connectar.
	URL       string            `yaml:"url,omitempty"`
	Transport string            `yaml:"transport,omitempty"`
	Headers   map[string]string `yaml:"headers,omitempty"`
	// OAuth és opcional: sense client_id es fa registre dinàmic si el
	// servidor d'autorització l'ofereix.
	OAuth *MCPOAuthCfg `yaml:"oauth,omitempty"`
	// ReadOnly declara que les eines del servidor només llegeixen: la
	// política les deixa passar sense demanar permís (també als modes de
	// només lectura). Un permissions.tools explícit continua manant. La
	// base de dades de demostració (`gregal mcp demo`) el porta posat.
	ReadOnly bool `yaml:"readonly,omitempty"`
}

// MCPOAuthCfg fixa el client OAuth d'un servidor MCP remot.
type MCPOAuthCfg struct {
	ClientID     string   `yaml:"client_id,omitempty"`
	ClientSecret string   `yaml:"client_secret,omitempty"`
	Scopes       []string `yaml:"scopes,omitempty"`
}

// Config és l'arrel del config.yaml.
type Config struct {
	Providers map[string]Provider `yaml:"providers"`
	Roles     map[string]Role     `yaml:"roles"`
	Verify    VerifyCfg           `yaml:"verify"`
	Agent     AgentCfg            `yaml:"agent"`
	Plan      PlanCfg             `yaml:"plan,omitempty"`
	// Drassana és el mode de llarg recorregut sobre GitHub (docs/drassana.md).
	Drassana    DrassanaCfg          `yaml:"drassana,omitempty"`
	Router      RouterCfg            `yaml:"router"`
	Budget      BudgetCfg            `yaml:"budget"`
	Cost        map[string]CostPrice `yaml:"cost"`
	Hooks       HooksCfg             `yaml:"hooks"`
	Git         GitCfg               `yaml:"git"`
	System      string               `yaml:"system"`
	Permissions PermissionsCfg       `yaml:"permissions"`
	// Sandbox confina les ordres de shell a nivell de sistema (opt-in).
	Sandbox sandbox.Config `yaml:"sandbox,omitempty"`
	// Jupyter és el servidor dels notebooks (eina notebook): buit, el Gregal
	// n'engega un per projecte amb uv.
	Jupyter jupyter.Config `yaml:"jupyter,omitempty"`
	// Browser diu on corre el navegador de l'eina browser.
	Browser BrowserCfg `yaml:"browser,omitempty"`
	Mode    string     `yaml:"mode"`
	// Language és l'idioma de la interfície i de les respostes: ca o en.
	// Buit = en. Els comentaris i els tests del codi continuen en català;
	// això només és el que llegeix qui fa servir el programa.
	Language string `yaml:"lang"`
	// Theme és el tema del TUI: qualsevol de TemesSuportats (per
	// defecte, fosc). La finestra ja en tenia un, de tema, i el TUI era
	// fosc i prou: en un terminal de fons clar, els grisos apagats de la
	// paleta fosca no es llegeixen.
	Theme string `yaml:"theme"`
	// Brand és el paquet de branding actiu (id d'un paquet instal·lat a
	// <dades>/brands). Buit = cap: l'app fa servir Theme i els documents,
	// els temes de sempre. Quan n'hi ha un, mana a tot arreu: web,
	// escriptori, TUI i documents generats.
	Brand string `yaml:"brand,omitempty"`
	// Mouse és el ratolí del TUI: on (roda per desplaçar; bloqueja la
	// selecció nativa) o off (selecció nativa; sense roda). Buit = on.
	// Es commuta en calent amb /mouse i es desa.
	Mouse string `yaml:"mouse"`
	// Animacions són els moviments del TUI que no informen de res: la mar
	// de la capçalera, la mascota que respira i la marea del mesurador.
	// Buit o off = quietes (una eina on es passen hores no pot tenir res
	// que es mogui sol); on = com abans. El spinner de feina no compta:
	// aquell sí que diu una cosa, i es queda sempre.
	Animacions string `yaml:"animacions"`
	// Cockpit és la columna de la dreta del TUI (tasca, canvis, cua,
	// context, validació) quan el terminal fa 120 columnes o més. Buit o
	// on = hi és; off = amagada. Ctrl+T la commuta i ho desa aquí.
	Cockpit string `yaml:"cockpit"`
	// Salutacio és la via ràpida de cortesia: amb off, un "hola" no rep la
	// resposta fixa local sinó que va al model, que saluda naturalment (i
	// pot fer servir eines). "gràcies", "ok" i "adeu" es continuen
	// responent en local: no tenen feina a fer i no cremen res.
	// Buit = on.
	Salutacio string                  `yaml:"salutacio"`
	MCP       map[string]MCPServerCfg `yaml:"mcp"`
	Telegram  TelegramCfg             `yaml:"telegram"`
	// Memory és la higiene de la memòria persistent: revisió periòdica i
	// comprovació de contradiccions en desar (memory_cfg.go).
	Memory MemoryCfg `yaml:"memory,omitempty"`
	// Google és el client OAuth per connectar comptes de Google (docs/google.md).
	Google GoogleCfg `yaml:"google,omitempty"`
	// Users són els comptes que poden entrar al servidor web i a l'app
	// (nom → contrasenya i carpetes permeses). Sense secció `users:` tot
	// queda com abans: només el token únic de sempre.
	Users map[string]UserCfg `yaml:"users"`
	// Team: l'equip d'agents, les persones a qui crida, el pressupost i
	// l'automanteniment (team.go).
	Team TeamCfg `yaml:"team,omitempty"`
	// Knowledge: limits de les col·leccions de coneixement i embeddings
	// opcionals (knowledge.go).
	Knowledge KnowledgeCfg `yaml:"knowledge,omitempty"`
	// Skills són habilitats especialistes opcionals; els seus cossos només
	// entren al prompt quan l'agent n'obre una.
	Skills SkillsCfg `yaml:"skills,omitempty"`

	// rawKeys conserva les api_key TAL COM al fitxer (sense expandir ${VAR}),
	// perquè Save no congeli secrets ni variables d'entorn al disc.
	rawKeys map[string]string `yaml:"-"`
	// rawToken conserva el token de Telegram tal com és al fitxer (o ${VAR}).
	rawToken string `yaml:"-"`

	// LSP: servidors de llenguatge per a l'eina lsp.
	LSP LSPCfg `yaml:"lsp,omitempty"`

	// ModelsCatalog: "off" desactiva el catàleg de models.dev (finestres,
	// preus i capacitats dels models remots). Buit o "on" = actiu.
	ModelsCatalog string `yaml:"models_catalog,omitempty"`

	// Plugins encén o apaga les funcions opcionals del servidor web (arena,
	// games, corner…): id → on/off. Un id que no hi és fa servir el valor
	// per defecte del plugin (encès), així qui ja les tenia no perd res.
	Plugins map[string]bool `yaml:"plugins,omitempty"`

	// Publish configura les webs pròpies amb nom (B11): <nom>.<domain>.
	Publish PublishCfg `yaml:"publish,omitempty"`
}

// PublishCfg: el domini base de les webs publicades és configuració de la
// instal·lació, mai del codi. Buit = només xarxa local o /w/<nom>/.
type PublishCfg struct {
	// Domain és el domini base (example.org): les webs surten a
	// <nom>.<domain>, la previsualització a <nom>.preview.<domain> i la
	// xarxa local a <nom>.lan.<domain>. GREGAL_PUBLISH_DOMAIN el sobreescriu.
	Domain string `yaml:"domain,omitempty"`
	// Scheme de l'URL pública (https per defecte; http per a proves locals).
	Scheme string `yaml:"scheme,omitempty"`
	// Tunnel és el túnel amb nom de Cloudflare que porta *.<domain> cap a
	// aquest Gregal (regla d'ingress comodí). Buit = cap regla automàtica.
	Tunnel string `yaml:"tunnel,omitempty"`
	// Publishers són els comptes que poden publicar a més dels
	// administradors; "*" = tots.
	Publishers []string `yaml:"publishers,omitempty"`
}

// UserCfg és un compte del servidor web i de l'app.
//
// La contrasenya mai s'escriu en clar: es desa com
// `pbkdf2$sha256$iters$salt$hash` (vegeu web.HashPassword). `roots` són les
// carpetes on aquest usuari pot navegar, obrir i editar; a fora, l'API de
// fitxers diu que no. Un usuari sense `roots` només pot xatejar.
type UserCfg struct {
	Password string   `yaml:"password"`
	Roots    []string `yaml:"roots"`
	// Home és on comencen les sessions de codi d'aquest usuari (les seves
	// carpetes de treball). Buit = la primera de `roots`.
	Home  string `yaml:"home"`
	Admin bool   `yaml:"admin"`
	// TelegramID lliga aquest compte amb un usuari de Telegram: el bot li
	// dona sessió i carpeta pròpies (la seva `home`). 0 = sense lligam
	// (l'usuari entra per `telegram.allowed_users`, amb el projecte global).
	TelegramID int64 `yaml:"telegram_id"`
	// Unattended permet a aquest compte entrar al mode autònom (eines sense
	// cap aprovació). Per defecte només ho pot fer qui és a allowed_users.
	Unattended bool `yaml:"unattended"`
	// GitHub és el login d'aquest compte: «@login» en un xat, un comentari
	// de codi o una PR el crida (team.go).
	GitHub string `yaml:"github,omitempty"`
}

// TelegramCfg configura el bot de Telegram.
//
// BrowserCfg configura l'eina browser. mode: auto (per defecte: el panell
// de l'app d'escriptori si n'hi ha, si no headless), app, headless o window
// (finestra visible, per iniciar sessió a mà). GREGAL_BROWSER_HEADLESS=1
// força headless.
type BrowserCfg struct {
	Mode string `yaml:"mode,omitempty"`
}

// El token s'escriu al config (0600) o s'hi posa ${GREGAL_TELEGRAM_TOKEN}.
// allowed_users és la llista d'usuaris que poden fer servir el bot i aprovar
// eines; allow_groups permet fer-lo servir en grups on el bot sigui present.
// Amb la llista buida (i cap compte amb `telegram_id`) el bot no respon a
// ningú: a qui li escriu li diu el seu id perquè el pugui afegir aquí.
// GoogleCfg: el client OAuth que cada persona (o organització) crea un cop a
// Google Cloud: «Desktop app» per a l'escriptori i el terminal, «Web
// application» per a un servidor amb domini (docs/google.md). El secret pot
// ser ${VAR}: s'expandeix en fer-lo servir, així Save no el congela. Scopes
// buit = google.ReadScopes en connectar (les accions s'amplien a part).
// LoopbackPort fixa el port del login des del terminal (0 = un de lliure).
type GoogleCfg struct {
	ClientID     string   `yaml:"client_id,omitempty"`
	ClientSecret string   `yaml:"client_secret,omitempty"`
	Scopes       []string `yaml:"scopes,omitempty"`
	LoopbackPort int      `yaml:"loopback_port,omitempty"`
}

// StateDirFor és la carpeta d'estat compartit d'una instal·lació d'un sol
// usuari (vents, objectius, connexions): la del config, o la de configuració
// de l'usuari si no n'hi ha. El servidor web i el terminal hi comparteixen el
// registre de connexions.
func StateDirFor(cfgPath string) string {
	if cfgPath != "" {
		if dir := filepath.Dir(cfgPath); dir != "" && dir != "." {
			return dir
		}
	}
	if base, err := os.UserConfigDir(); err == nil {
		return filepath.Join(base, profile.DirName())
	}
	return "."
}

type TelegramCfg struct {
	Token        string  `yaml:"token"`
	AllowedUsers []int64 `yaml:"allowed_users"`
	AllowGroups  bool    `yaml:"allow_groups"`
}

// defaultSystem és la identitat del gregal quan el config no en defineix.
// No diu on viu (TUI, web, Telegram, headless): el mateix text va a totes
// les interfícies. Text per al model: en anglès com la resta del prompt (la
// llengua de resposta la fixa la directiva del final). L'avís d'una línia
// abans de fer servir eines viu a les regles de codi (agent.codeRules, 7a).
const defaultSystem = `You are gregal, a coding agent that works in the user's project through tools. You speak the language the user writes in, Catalan when that is unclear (informal and direct, no filler). Short answers: the solution first, then the minimum explanation.`

// defaultSystemEN és el mateix amb l'anglès com a llengua de resposta. Es
// tria amb `lang: en`. No és una traducció automàtica del de dalt: el
// prompt és el que decideix com respon el model i val més tenir-lo escrit
// a mà en cada llengua que passar-lo per una plantilla.
const defaultSystemEN = `You are gregal, a coding agent that works in the user's project through tools. You speak the language the user writes in, English when that is unclear (informal and direct, no filler). Short answers: the solution first, then the minimum explanation.`

// LanguageDirective és l'última línia del system prompt a tots els camins
// (TUI, web, headless, Telegram, subagents). La resta del prompt és en
// anglès per a totes dues llengües; aquesta línia és la que fixa en quina
// respon el model. Va al final perquè els models petits («flash») fan més
// cas del que llegeixen just abans de la conversa, i un AGENTS.md, un
// resum o la sortida d'una eina en una altra llengua els feia canviar.
//
// La llengua és la dels missatges de la persona; [lang] (la de la
// interfície) només és la reserva quan no n'hi ha cap de clara. Abans era
// fixa: amb la interfície en anglès, una pregunta en català es responia en
// anglès. Diu «els seus missatges» i no «l'últim missatge» perquè la síntesi
// i la compactació arriben com a missatges d'usuari en anglès.
func LanguageDirective(lang string) string {
	if lang == "ca" {
		return "LANGUAGE: Respon a l'usuari en la llengua en què escriu els seus missatges, no en la d'aquestes instruccions, dels fitxers, de la sortida de les eines, dels resums o de les notes del projecte. Si els seus missatges no en tenen cap de clara (només codi, una ruta o una ordre), respon en català."
	}
	return "LANGUAGE: Reply to the user in the language they write their own messages in, not the language of these instructions, files, tool output, summaries or project notes. If their messages have no clear language (only code, a path or a command), reply in English."
}

// SplitLanguageDirective separa la directiva d'idioma del final d'un
// prompt (la que hi posa SystemPrompt). Si no n'hi ha, torna el prompt
// sencer i "". Serveix per afegir blocs al prompt sense deixar-la al mig.
func SplitLanguageDirective(prompt string) (body, directive string) {
	for _, l := range LangsSuportats {
		d := LanguageDirective(l)
		if strings.HasSuffix(prompt, d) {
			return strings.TrimRight(strings.TrimSuffix(prompt, d), "\n"), d
		}
	}
	return prompt, ""
}

// LangOfPrompt diu la llengua de la directiva que tanca el prompt ("" si
// no en té). La compactació la fa servir per escriure el resum en la
// llengua de la sessió sense haver de rebre el config.
func LangOfPrompt(prompt string) string {
	for _, l := range LangsSuportats {
		if strings.HasSuffix(strings.TrimRight(prompt, "\n "), LanguageDirective(l)) {
			return l
		}
	}
	return ""
}

// LangsSuportats són els idiomes de la interfície i de les respostes.
var LangsSuportats = []string{"ca", "en"}

var TemesSuportats = tema.Noms()

// Tema torna el tema efectiu del TUI (per defecte, fosc). Amb un branding
// actiu i registrat, és el del branding.
func (c *Config) Tema() string {
	if b := strings.TrimSpace(c.Brand); b != "" && tema.Existeix(tema.PrefixBrand+b) {
		return tema.PrefixBrand + b
	}
	for _, t := range TemesSuportats {
		if c.Theme == t {
			return t
		}
	}
	// Un tema retirat (els que portaven el nom d'altres productes) cau al
	// de casa que més s'hi assembla, no al fosc per defecte.
	if vell := tema.Antic(c.Theme); vell != "" {
		return vell
	}
	return "fosc"
}

// Lang torna l'idioma efectiu (per defecte, anglès).
func (c *Config) Lang() string {
	for _, l := range LangsSuportats {
		if c.Language == l {
			return l
		}
	}
	return "en"
}

// MouseOn diu si el ratolí captura (roda per desplaçar) o deixa la
// selecció nativa del terminal. Per defecte activat; "off" el desactiva.
// Es commuta en calent amb /mouse.
func (c *Config) MouseOn() bool {
	return c.Mouse != "off"
}

// AnimacionsOn diu si els moviments decoratius del TUI estan encesos.
// Per defecte no: es demanen explícitament amb `animacions: on`.
func (c *Config) AnimacionsOn() bool {
	return c.Animacions == "on"
}

// CockpitOn diu si el cockpit va en columna quan el terminal és prou ample.
// Per defecte sí: s'amaga amb Ctrl+T o amb `cockpit: off`.
func (c *Config) CockpitOn() bool {
	return c.Cockpit != "off"
}

// SalutacioLocal diu si les salutacions planes ("hola", "bon dia") es
// responen en local sense model. Per defecte sí; `salutacio: off` les
// deixa anar al model. La resta de cortesia (gràcies, ok, adeu) no en
// depèn mai.
func (c *Config) SalutacioLocal() bool {
	return c.Salutacio != "off"
}

const defaultYAML = `# Gregal configuration. Choose any OpenAI-compatible provider and model.
lang: en
skills:
  enabled: [anti-ai-slop, data-science, statistics, ai-engineering, product-design, software-engineering]
# Public provider presets. Supply only your own API key, then select a provider.
# Keys are read from environment variables; no credentials are bundled.

providers:
  # Local servers: native Ollama API (fixed num_ctx/keep_alive) and llama.cpp
  # slots and prompt cache. See docs/local-models.md.
  ollama:
    type: ollama
    base_url: http://localhost:11434/v1
    api_key: ""
  lmstudio:
    base_url: http://localhost:1234/v1
    api_key: ""
  llamacpp:
    type: llamacpp
    base_url: http://localhost:8080/v1
    api_key: ""
  openai:
    base_url: https://api.openai.com/v1
    api_key: ${OPENAI_API_KEY}
  # Native protocols (type): Anthropic Messages API and OpenAI Responses API.
  anthropic:
    type: anthropic
    base_url: https://api.anthropic.com/v1
    api_key: ${ANTHROPIC_API_KEY}
  openai-responses:
    type: openai-responses
    base_url: https://api.openai.com/v1
    api_key: ${OPENAI_API_KEY}
  openrouter:
    base_url: https://openrouter.ai/api/v1
    api_key: ${OPENROUTER_API_KEY}
  groq:
    base_url: https://api.groq.com/openai/v1
    api_key: ${GROQ_API_KEY}
  deepseek:
    base_url: https://api.deepseek.com
    api_key: ${DEEPSEEK_API_KEY}
  mistral:
    base_url: https://api.mistral.ai/v1
    api_key: ${MISTRAL_API_KEY}
  together:
    base_url: https://api.together.xyz/v1
    api_key: ${TOGETHER_API_KEY}
  cerebras:
    base_url: https://api.cerebras.ai/v1
    api_key: ${CEREBRAS_API_KEY}
  zen:
    base_url: https://opencode.ai/zen/go/v1
    api_key: ${ZEN_API_KEY}

# context_window: 0 = la que declari el model a GET /models (es detecta a
# l'arrencada i s'aprèn dels errors de context). Posa un nombre fix només si
# el proveïdor no ho diu i te la saps.
# temperature: sense posar-la, el model fa servir la seva.
roles:
  chat:
    provider: openai
    model: gpt-4.1-mini
    max_tokens: 1024
  think:
    provider: openai
    model: gpt-4.1-mini
    temperature: 0.6
    max_tokens: 8192
  code:
    provider: openai
    model: gpt-4.1-mini
    max_tokens: 8192
    context_window: 0
    long_run: true
  reviewer:
    provider: openai
    model: gpt-4.1-mini
    temperature: 0.2
    max_tokens: 1024

verify:
  mode: both

# router: tria de rol per tasca (auto = pregunta→chat barat, pesada→strong_role).
router:
  mode: auto
  strong_role: ""
  escalate_after: 0

# budget: avís quan la sessió web supera N USD (0 = apagat).
budget:
  session_usd: 0

agent:
  # Steps per chunk. Interactive turns may extend it while there is progress;
  # Plan explorations use at least 25. Running out never loses the work: the
  # agent is warned 2 steps before and then answers without tools.
  max_steps: 40
  # Model inactivity limit per step: the step only fails when the provider
  # sends nothing for this long (0 = automatic: 240s interactive, 1200s
  # autonomous). A step that keeps streaming is never cut before 30 min (60 autonomous).
  # An explicit value must be between 1 and 1200 seconds.
  model_timeout_s: 0
  # Mode autònom: treballa per fites, verifica i reprèn mentre hi hagi progrés.
  autonomous:
    checkpoint_every: 10
    review_every: 2
    max_minutes: 600
    max_tool_steps: 2000
    max_cost_usd: 0
    reviewer_role: reviewer
    verify: []

# hooks: post_edit corre ({file}) després de cada write/edit amb èxit.
# diag: full (defecte: sintaxi + go vet / py_compile / node --check / bash -n
# sobre el fitxer editat, si l'eina és al PATH) o syntax (només sintaxi).
# Exemples: "gofmt -w {file}" · "ruff check --fix {file}" · "" = desactivat.
hooks:
  post_edit: ""
  # Lifecycle hooks: each command gets a JSON payload on stdin and runs in
  # the workspace (env GREGAL_EVENT, GREGAL_SESSION, GREGAL_WORKSPACE).
  # Exit 2 blocks (stderr = reason); stdout may be JSON
  # {"decision":"allow|deny|ask","reason":"...","continue":true,"context":"..."}.
  # Events: session_start, user_prompt, pre_tool, post_tool, stop, pre_compact.
  #pre_tool:
  #  - command: ./scripts/guard.sh
  #    matcher: "bash|write|edit"
  #    timeout_s: 10
  #stop_max_continues: 3

# cost: USD per milió de tokens (in/out) per model cloud. Sense entrada =
# sense cost (locals sempre $0 implícit: no cal llistar-los). Exemple amb
# preus orientatius — revisa els vigents del teu provider:
#cost:
#  kimi-k2.7-code: {in: 0.6, out: 2.5}

# system: custom instructions (empty = built-in prompt in the selected language).
system: ""

# permissions: allow|ask|deny per eina + llistes extra per bash. patch és
# edició atòmica; delegate/read_image són eines locals i gh_issue/gh_pr són
# consultes GitHub read-only (requereixen la CLI gh).
permissions:
  tools: {}
  # Ask before changing files, including edits inside the working folder.
  # Use "edits" to allow routine project changes.
  access: ask
  bash_allow: []
  bash_deny: []
  # mode: manual (default) or auto-review: a fast reviewer model (role
  # reviewer, else chat) decides actions that need approval; it can allow,
  # deny or hand the decision back to you. Denied tools are never reviewed.
  #mode: auto-review
  #review_timeout_s: 30

# sandbox: OS-level confinement for the bash/bash_background tools (opt-in).
# mode: off (default) | workspace (writes only in the workspace, temp and
# allow_write; warns and runs unsandboxed if no backend) | strict (refuses
# shell commands when no backend is available). backend: auto (Linux bwrap,
# then Landlock; macOS sandbox-exec) | bwrap | landlock | sandbox-exec |
# docker (the only option on Windows; image is the container image).
#sandbox:
#  mode: workspace
#  network: "on"
#  allow_write: []
#  backend: auto
#  image: alpine:3.20

# mode: code (accés total amb confirmacions) o chat (només lectura).
mode: code

# mouse: on (roda per desplaçar; bloqueja la selecció nativa) o off
# (selecció nativa del terminal; sense roda). Buit = on. També amb /mouse.
#mouse: "on"

# animacions: on encén la mar de la capçalera, la mascota i la marea del
# mesurador. Per defecte són quietes; el spinner de feina hi és sempre.
#animacions: "off"

# cockpit: la columna de la dreta del TUI (tasca, canvis, cua, context,
# validació) quan el terminal fa 120 columnes o més. Ctrl+T la commuta.
#cockpit: "on"

# mcp: servidors Model Context Protocol (stdio). Les seves tools arriben a
# l'agent com mcp_<servidor>_<eina> (per defecte demanen confirmació).
#mcp:
#  recordatoris:
#    command: /usr/bin/python3
#    args: [/path/to/mcp-server.py]
#  remot:
#    url: https://mcp.example.com/mcp   # Streamable HTTP (legacy SSE fallback)
#    headers: {X-Team: ${TEAM_ID}}
#    # OAuth 2.1 is automatic when the server asks for it (Connectors page,
#    # or /mcp connect remot in the TUI).

`

// DefaultPath retorna ~/.config/gregal/config.yaml.
func DefaultPath() string {
	return filepath.Join(profile.ConfigDir(), "config.yaml")
}

// DefaultYAML retorna la plantilla de configuració per defecte.
func DefaultYAML() string { return defaultYAML }

// Load carrega el config; si no existeix, el crea amb valors per defecte.
func Load(path string) (*Config, string, error) {
	if path == "" {
		path = DefaultPath()
	}
	// El config pot dur claus i la seva carpeta guarda les connexions: l'agent
	// ha de saber on és també quan no és al lloc de sempre (tools/secrets.go).
	tools.RegistraConfigSecret(path)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return nil, path, err
		}
		if err := os.WriteFile(path, []byte(defaultTemplate()), 0o600); err != nil {
			return nil, path, err
		}
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, path, err
	}
	var c Config
	if err := yaml.Unmarshal(raw, &c); err != nil {
		return nil, path, fmt.Errorf("yaml: %w", err)
	}
	// Expandeix ${VAR} a les api_keys (conserva l'original per Save).
	c.rawKeys = map[string]string{}
	for name, p := range c.Providers {
		c.rawKeys[name] = p.APIKey
		p.APIKey = os.ExpandEnv(p.APIKey)
		c.Providers[name] = p
	}
	// Claus desades fora del config (~/.config/gregal/auth.yaml): només
	// omplen les que el config deixa buides.
	c.aplicaAuth()
	// La clau d'Exa (cerca web) també pot viure al magatzem, com «exa»;
	// EXA_API_KEY, si hi és, mana.
	tools.SetExaAPIKey(LoadAuth()["exa"])
	c.rawToken = c.Telegram.Token
	c.Telegram.Token = os.ExpandEnv(c.Telegram.Token)
	if c.Agent.MaxSteps <= 0 {
		// 10 passos és poc per a una tasca de codi real: llegir quatre
		// fitxers, fer un grep i editar-ne dos ja te'ls menja, i el torn
		// s'acabava a mitges. Cap agent de referència posa un sostre tan
		// baix. 40 és marge per treballar; qui vulgui frenar-ho ho baixa al
		// config, i Esc atura el torn en qualsevol moment.
		c.Agent.MaxSteps = 40
	}
	if c.Agent.Autonomous.CheckpointEvery <= 0 {
		c.Agent.Autonomous.CheckpointEvery = 10
	}
	if c.Agent.Autonomous.ReviewEvery <= 0 {
		c.Agent.Autonomous.ReviewEvery = 2
	}
	if c.Agent.Autonomous.MaxMinutes <= 0 {
		c.Agent.Autonomous.MaxMinutes = 600
	}
	if c.Agent.Autonomous.MaxToolSteps <= 0 {
		c.Agent.Autonomous.MaxToolSteps = 2000
	}
	if strings.TrimSpace(c.Agent.Autonomous.ReviewerRole) == "" {
		c.Agent.Autonomous.ReviewerRole = "reviewer"
	}
	if err := c.Validate(); err != nil {
		return nil, path, err
	}
	if err := skills.DefineixHabilitades(c.Skills.Actives()); err != nil {
		return nil, path, err
	}
	c.RegisterProviderTypes()
	sandbox.Configure(c.Sandbox)
	jupyter.Configure(c.Jupyter)
	tools.SetBrowserMode(c.Browser.Mode)
	c.applyKnowledge()
	return &c, path, nil
}

// Save escriu el config al fitxer (restaura les api_key originals sense
// expandir, valida abans de guardar i conserva permisos 0600).
func (c *Config) Save(path string) error {
	if path == "" {
		path = DefaultPath()
	}
	cp := *c
	if c.rawToken != "" {
		cp.Telegram.Token = c.rawToken
	}
	cp.Providers = map[string]Provider{}
	for name, p := range c.Providers {
		if raw, ok := c.rawKeys[name]; ok {
			p.APIKey = raw
		} else if strings.TrimSpace(p.APIKey) != "" && !strings.HasPrefix(strings.TrimSpace(p.APIKey), "${") {
			// Clau nova escrita en calent: no la congelem al disc.
			p.APIKey = ""
		}
		cp.Providers[name] = p
	}
	if err := cp.Validate(); err != nil {
		return err
	}
	raw, err := yaml.Marshal(&cp)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	if err := privatefile.Write(path, raw); err != nil {
		return err
	}
	c.RegisterProviderTypes()
	return nil
}

// SetRawKey registra l'api_key original (sense expandir) d'un provider.
func (c *Config) SetRawKey(name, key string) {
	if c.rawKeys == nil {
		c.rawKeys = map[string]string{}
	}
	c.rawKeys[name] = key
}

// Validate comprova rols obligatoris, providers i mode de verificació.
func (c *Config) Validate() error {
	if err := c.ValidaTipusProviders(); err != nil {
		return err
	}
	if err := c.validateKnowledge(); err != nil {
		return err
	}
	if err := c.ValidateTeam(); err != nil {
		return err
	}
	if err := c.validateSubagents(); err != nil {
		return err
	}
	for _, name := range c.Skills.Actives() {
		if !skills.EsCurada(name) {
			return fmt.Errorf("skills.enabled: unknown specialist skill %q", name)
		}
	}
	for _, need := range []string{"chat", "code", "reviewer"} {
		r, ok := c.Roles[need]
		if !ok {
			return fmt.Errorf("falta el rol obligatori %q", need)
		}
		if _, ok := c.Providers[r.Provider]; !ok {
			return fmt.Errorf("el rol %q apunta al provider desconegut %q", need, r.Provider)
		}
		if strings.TrimSpace(r.Model) == "" {
			return fmt.Errorf("el rol %q no té model", need)
		}
		if r.ContextWindow < 0 {
			return fmt.Errorf("el rol %q té context_window negatiu", need)
		}
	}
	if c.Git.CheckpointKeep < 0 || c.Git.CheckpointKeep > 1000 {
		return fmt.Errorf("git.checkpoint_keep %d fora de rang (0-1000)", c.Git.CheckpointKeep)
	}
	switch strings.ToLower(strings.TrimSpace(c.Git.Checkpoints)) {
	case "", "on", "off":
	default:
		return fmt.Errorf("git.checkpoints ha de ser on o off (rebut %q)", c.Git.Checkpoints)
	}
	switch c.Verify.Mode {
	case "off", "manual", "auto", "both", "strict":
	default:
		return fmt.Errorf("verify.mode %q invàlid (off|manual|auto|both|strict)", c.Verify.Mode)
	}
	if c.Language != "" && c.Lang() != c.Language {
		return fmt.Errorf("lang %q invàlid (%s)", c.Language, strings.Join(LangsSuportats, "|"))
	}
	if c.Mouse != "" && c.Mouse != "on" && c.Mouse != "off" {
		return fmt.Errorf("mouse %q invàlid (on|off)", c.Mouse)
	}
	if c.Animacions != "" && c.Animacions != "on" && c.Animacions != "off" {
		return fmt.Errorf("animacions %q invàlid (on|off)", c.Animacions)
	}
	if c.Cockpit != "" && c.Cockpit != "on" && c.Cockpit != "off" {
		return fmt.Errorf("cockpit %q invàlid (on|off)", c.Cockpit)
	}
	switch c.Router.Mode {
	case "", "auto", "off":
		if c.Router.Mode == "" {
			c.Router.Mode = "auto"
		}
	default:
		return fmt.Errorf("router.mode %q invàlid (auto|off)", c.Router.Mode)
	}
	if c.Router.EscalateAfter < 0 {
		return fmt.Errorf("router.escalate_after %d invàlid (>=0)", c.Router.EscalateAfter)
	}
	if c.Budget.SessionUSD < 0 {
		return fmt.Errorf("budget.session_usd %v invàlid (>=0)", c.Budget.SessionUSD)
	}
	if s := c.Router.StrongRole; s != "" {
		if _, ok := c.Roles[s]; !ok {
			return fmt.Errorf("router.strong_role %q no és cap rol", s)
		}
	}
	if c.Mode == "" {
		c.Mode = "code"
	}
	switch c.Mode {
	case "code", "chat", "inspect", "goal", "autonomous", "debug", "plan":
	default:
		return fmt.Errorf("mode %q invàlid (chat|plan|code|autonomous|inspect|goal|debug)", c.Mode)
	}
	switch strings.ToLower(strings.TrimSpace(c.Agent.Bets)) {
	case "", "on", "off", "side":
	default:
		return fmt.Errorf("agent.bets %q invàlid (on|off|side)", c.Agent.Bets)
	}
	switch strings.ToLower(strings.TrimSpace(c.Plan.Critic)) {
	case "", "on", "off":
	default:
		return fmt.Errorf("plan.critic %q invàlid (on|off)", c.Plan.Critic)
	}
	if c.Agent.MaxSteps < 1 || c.Agent.MaxSteps > 200 {
		return fmt.Errorf("agent.max_steps %d fora de rang (1-200)", c.Agent.MaxSteps)
	}
	if c.Agent.ModelTimeoutS < 0 || c.Agent.ModelTimeoutS > 1200 {
		return fmt.Errorf("agent.model_timeout_s %d outside range (0-1200)", c.Agent.ModelTimeoutS)
	}
	if err := c.Drassana.validate(c); err != nil {
		return err
	}
	a := c.AutonomousConfig()
	if a.CheckpointEvery < 1 || a.CheckpointEvery > 200 {
		return fmt.Errorf("agent.autonomous.checkpoint_every %d fora de rang (1-200)", a.CheckpointEvery)
	}
	if a.ReviewEvery < 1 || a.ReviewEvery > 50 {
		return fmt.Errorf("agent.autonomous.review_every %d fora de rang (1-50)", a.ReviewEvery)
	}
	if a.MaxMinutes < 1 || a.MaxMinutes > 7*24*60 {
		return fmt.Errorf("agent.autonomous.max_minutes %d fora de rang (1-10080)", a.MaxMinutes)
	}
	if a.MaxToolSteps < 1 || a.MaxToolSteps > 10000 {
		return fmt.Errorf("agent.autonomous.max_tool_steps %d fora de rang (1-10000)", a.MaxToolSteps)
	}
	if a.MaxCostUSD < 0 {
		return fmt.Errorf("agent.autonomous.max_cost_usd %v invàlid (>=0)", a.MaxCostUSD)
	}
	switch strings.ToLower(strings.TrimSpace(c.Permissions.Access)) {
	case "", AccessAsk, AccessEdits:
	default:
		return fmt.Errorf("permissions.access=%q invalid (ask|edits)", c.Permissions.Access)
	}
	switch strings.ToLower(strings.TrimSpace(c.Permissions.Mode)) {
	case "", PermModeManual, PermModeAutoReview:
	default:
		return fmt.Errorf("permissions.mode=%q invalid (manual|auto-review)", c.Permissions.Mode)
	}
	if c.Permissions.ReviewTimeoutS < 0 || c.Permissions.ReviewTimeoutS > 600 {
		return fmt.Errorf("permissions.review_timeout_s %d outside range (0-600)", c.Permissions.ReviewTimeoutS)
	}
	if !tools.ValidBrowserMode(c.Browser.Mode) {
		return fmt.Errorf("browser.mode %q invalid (%s)", c.Browser.Mode, strings.Join(tools.BrowserModes, "|"))
	}
	if err := c.Sandbox.Validate(); err != nil {
		return err
	}
	if err := c.Jupyter.Validate(); err != nil {
		return err
	}
	for name, d := range c.Permissions.Tools {
		// El registre canònic és tools.Noms(): abans aquí hi havia una
		// còpia curta, i posar-hi office_edit o bash_background feia
		// fallar la càrrega d'un config que l'agent executava sense cap
		// problema.
		if !tools.EsMCP(name) && !tools.EsNativa(name) {
			return fmt.Errorf("permissions.tools.%s: eina desconeguda", name)
		}
		switch d {
		case "allow", "ask", "deny":
		default:
			return fmt.Errorf("permissions.tools.%s=%q invàlid (allow|ask|deny)", name, d)
		}
	}
	if err := c.Permissions.validateRules(); err != nil {
		return err
	}
	for name, s := range c.MCP {
		if err := ValidaMCP(name, s); err != nil {
			return err
		}
	}
	for ev, cmds := range c.Hooks.HookEvents() {
		for i, h := range cmds {
			if strings.TrimSpace(h.Command) == "" {
				return fmt.Errorf("hooks.%s[%d]: falta command", ev, i)
			}
			if h.TimeoutS < 0 || h.TimeoutS > 600 {
				return fmt.Errorf("hooks.%s[%d].timeout_s %d fora de rang (0-600)", ev, i, h.TimeoutS)
			}
			if h.Matcher != "" {
				if _, err := regexp.Compile(h.Matcher); err != nil {
					return fmt.Errorf("hooks.%s[%d].matcher: %v", ev, i, err)
				}
			}
		}
	}
	if c.Hooks.StopMaxContinues < 0 || c.Hooks.StopMaxContinues > 50 {
		return fmt.Errorf("hooks.stop_max_continues %d fora de rang (0-50)", c.Hooks.StopMaxContinues)
	}
	return nil
}

// ValidaMCP comprova un servidor MCP (també el fa servir la web abans
// d'afegir-ne un des de la pàgina de connectors).
func ValidaMCP(name string, s MCPServerCfg) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("mcp: falta el nom")
	}
	switch s.Transport {
	case "", "stdio", "http", "sse":
	default:
		return fmt.Errorf("mcp.%s.transport %q invàlid (stdio|http|sse)", name, s.Transport)
	}
	remot := strings.TrimSpace(s.URL) != ""
	if s.Transport == "http" || s.Transport == "sse" || (s.Transport == "" && remot) {
		u, err := url.Parse(strings.TrimSpace(s.URL))
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return fmt.Errorf("mcp.%s: url invàlida (cal http:// o https://)", name)
		}
		return nil
	}
	if strings.TrimSpace(s.Command) == "" {
		return fmt.Errorf("mcp.%s: falta command (o url)", name)
	}
	return nil
}

// SystemPrompt retorna el prompt d'identitat (custom o per defecte) amb la
// memòria d'usuari i, al final, la directiva d'idioma. agent.PromptFor la
// torna a deixar al final després d'afegir-hi els fets i les regles.
func (c *Config) SystemPrompt() string {
	base := defaultSystem
	if c.Lang() == "en" {
		base = defaultSystemEN
	}
	if strings.TrimSpace(c.System) != "" {
		base = c.System
	}
	return base + userMemoryBlock() + "\n\n" + LanguageDirective(c.Lang())
}

// RoleNames retorna els noms de rol ordenats, per --check-config.
func (c *Config) RoleNames() string {
	names := make([]string, 0, len(c.Roles))
	for n := range c.Roles {
		names = append(names, n)
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}

// InitialRole tria el rol que correspon al mode inicial en tots els clients.
// Evita que una configuració en mode code/inspect acabi consultant el model
// barat de xat per defecte; si la plantilla és mínima, fa un fallback segur.
func (c *Config) InitialRole() string {
	if c == nil {
		return "chat"
	}
	preferred := []string{"chat"}
	switch c.Mode {
	case "code", "autonomous", "debug":
		preferred = []string{"code", "chat", "think"}
	case "inspect":
		preferred = []string{"think", "chat", "code"}
	case "goal":
		preferred = []string{"chat", "think", "code"}
	}
	for _, name := range preferred {
		if r, ok := c.Roles[name]; ok && strings.TrimSpace(r.Model) != "" {
			return name
		}
	}
	names := make([]string, 0, len(c.Roles))
	for name, r := range c.Roles {
		if name != "reviewer" && strings.TrimSpace(r.Model) != "" {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	if len(names) > 0 {
		return names[0]
	}
	return "chat"
}
