package equip

import (
	"context"
	"errors"
	"strings"
	"time"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/crida"
	"gregal/internal/despesa"
	"gregal/internal/llm"
)

// LLMBrain fa les crides de pensar amb un rol del config (per defecte
// "code"): és el mateix model que treballa, sense eines.
type LLMBrain struct {
	Client *llm.Client
	Cfg    *config.Config
	Role   string
	// OnCost rep el cost de cada crida (si el model té preu).
	OnCost func(usd float64)
}

func (b LLMBrain) role() (config.Provider, config.Role, error) {
	name := b.Role
	if name == "" {
		name = "code"
	}
	r, ok := b.Cfg.Roles[name]
	if !ok {
		return config.Provider{}, config.Role{}, errors.New("no hi ha el rol " + name + " al config")
	}
	p, ok := b.Cfg.Providers[r.Provider]
	if !ok {
		return config.Provider{}, config.Role{}, errors.New("el rol " + name + " no té provider")
	}
	return p, r, nil
}

// Ask fa una crida sense eines.
func (b LLMBrain) Ask(ctx context.Context, system, user string) (string, error) {
	if b.Client == nil || b.Cfg == nil {
		return "", errors.New("equip sense model")
	}
	p, r, err := b.role()
	if err != nil {
		return "", err
	}
	meter := &llm.UsageMeter{}
	cctx, cancel := context.WithTimeout(llm.WithUsage(ctx, meter), 5*time.Minute)
	defer cancel()
	msgs := []llm.Message{{Role: "system", Content: system}, {Role: "user", Content: user}}
	maxTokens := r.MaxTokens
	if maxTokens < 4000 {
		maxTokens = 4000
	}
	out, _, err := b.Client.ChatFO(cctx, b.Cfg.PrimTarget(p, r), b.Cfg.FallbackTarget(r), msgs, r.Temperature, maxTokens, nil)
	if b.OnCost != nil {
		if u, _, _ := meter.Total(); u.PromptTokens+u.CompletionTokens > 0 {
			if usd, ok := agent.CostUSD(r.Provider, r.Model, u.PromptTokens, u.PromptTokensDetails.CachedTokens, u.CompletionTokens); ok {
				b.OnCost(usd)
			}
		}
	}
	return strings.TrimSpace(out), err
}

// RolesFrom són els rols permanents de team.roles.
func RolesFrom(cfg *config.Config) []RoleSpec {
	if cfg == nil {
		return nil
	}
	var out []RoleSpec
	for _, r := range cfg.Team.Roles {
		out = append(out, RoleSpec{Name: r.Name, Zone: r.Zone, Model: r.Model, Prompt: r.Prompt})
	}
	return out
}

// NewRunner munta un equip amb el model del config: el registre de crides i
// el compte de la despesa són els de dataDir (els mateixos que la web).
func NewRunner(client *llm.Client, cfg *config.Config, calls *crida.Store, ledger *despesa.Ledger, w AgentWorker) *Runner {
	brain := LLMBrain{Client: client, Cfg: cfg}
	if ledger != nil {
		brain.OnCost = func(usd float64) { _ = ledger.Charge("equip", "coordinador", usd) }
	}
	w.Client, w.Cfg = client, cfg
	return &Runner{Brain: brain, Worker: w, Opts: Options{
		Roles: RolesFrom(cfg), Budget: cfg.Team.Budget, Calls: calls, Ledger: ledger,
	}}
}

// AgentWorker fa treballar un cap de rol amb el motor normal: un torn no
// interactiu en mode code dins del worktree del lot, amb totes les eines
// (també delegate, per fer spin de subagents).
type AgentWorker struct {
	Client *llm.Client
	Cfg    *config.Config
	// MaxSteps per torn (0 = 80).
	MaxSteps int
	// AutoApprove aprova les accions que demanen permís (el CLI amb
	// --auto-approve). Les escriptures dins del worktree ja passen soles.
	AutoApprove bool
	// Approve decideix les accions que demanen permís (nil = denegades).
	Approve func(ctx context.Context, call llm.ToolCall, reason string) bool
	// OnEvent rep els events del motor de cada cap de rol.
	OnEvent func(role string, ev agent.Event)
}

// Work fa la feina del lot.
func (w AgentWorker) Work(ctx context.Context, lot Lot, dir, prompt string) (WorkResult, error) {
	if w.Client == nil || w.Cfg == nil {
		return WorkResult{}, errors.New("equip sense model")
	}
	steps := w.MaxSteps
	if steps <= 0 {
		steps = 80
	}
	role := ""
	if _, ok := w.Cfg.Roles[lot.Model]; ok && lot.Model != "" {
		role = lot.Model
	}
	o := agent.RunOpts{Task: prompt, Mode: agent.ModeCode, MaxSteps: steps, HardStepLimit: true,
		Dir: dir, Role: role, Approve: w.Approve, AutoApprove: w.AutoApprove,
		System: "You are the " + lot.Role + " lead of a software team. " + lot.Prompt}
	if w.OnEvent != nil {
		o.OnEvent = func(ev agent.Event) { w.OnEvent(lot.Role, ev) }
	}
	o.Prior = loadConvo(dir)
	res, err := agent.RunNonInteractiveOpts(ctx, w.Client, w.Cfg, o)
	if err == nil {
		saveConvo(dir, res.Convo)
	}
	out := WorkResult{Summary: res.Answer}
	if res.CostUSD != nil {
		out.CostUSD = *res.CostUSD
	}
	return out, err
}
