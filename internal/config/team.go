package config

import (
	"fmt"
	"strings"
)

// TeamCfg configura l'equip d'agents (docs/pla-equip-autonomia-ownership.ca.md).
//
//	team:
//	  people:
//	    - {name: aleix, github: aleixsolanes}
//	  budget: {daily_usd: 5, per_role_usd: 2}
//	  roles:
//	    - {name: seguretat, zone: ["internal/web/auth*", "internal/identity/"], model: "", prompt: "..."}
//	  maintenance: {label: gregal, max_open_prs: 3, interval_minutes: 30}
type TeamCfg struct {
	// People: a qui pot cridar l'equip. Amb `users:` cada compte hi suma el
	// seu `github`; sense comptes, aquesta llista és qui fa servir Gregal.
	People []PersonCfg `yaml:"people,omitempty"`
	Budget TeamBudget  `yaml:"budget,omitempty"`
	// Roles: els rols permanents de l'equip, cadascun amb la seva zona.
	Roles       []TeamRoleCfg  `yaml:"roles,omitempty"`
	Maintenance MaintenanceCfg `yaml:"maintenance,omitempty"`
	// Ownership: com l'equip torna les decisions a la persona.
	Ownership OwnershipCfg `yaml:"ownership,omitempty"`
}

// PersonCfg és una persona de l'equip humà.
type PersonCfg struct {
	Name   string `yaml:"name"`
	GitHub string `yaml:"github,omitempty"`
	// Telegram: l'id de Telegram on li arriben les crides (0 = cap).
	Telegram int64 `yaml:"telegram,omitempty"`
}

// TeamBudget és el límit que atura l'equip, no un avís. 0 = sense límit.
type TeamBudget struct {
	DailyUSD   float64 `yaml:"daily_usd,omitempty"`
	PerRoleUSD float64 `yaml:"per_role_usd,omitempty"`
	PerGoalUSD float64 `yaml:"per_goal_usd,omitempty"`
}

// TeamRoleCfg és un rol permanent: qui és, quina part del codi li pertany
// (globs relatius al projecte) i, opcionalment, quin model fa servir.
type TeamRoleCfg struct {
	Name   string   `yaml:"name"`
	Zone   []string `yaml:"zone,omitempty"`
	Model  string   `yaml:"model,omitempty"` // nom d'un rol de `roles:`
	Prompt string   `yaml:"prompt,omitempty"`
}

// MaintenanceCfg és l'automanteniment amb issues i PR.
type MaintenanceCfg struct {
	// Repo: owner/name. Buit = el remot del projecte.
	Repo string `yaml:"repo,omitempty"`
	// Label: només es treballen issues amb aquesta etiqueta (posada per una
	// persona). Per defecte "gregal".
	Label           string `yaml:"label,omitempty"`
	MaxOpenPRs      int    `yaml:"max_open_prs,omitempty"`
	IntervalMinutes int    `yaml:"interval_minutes,omitempty"`
	// Propose: cada rol obre propostes de millora (com a issues sense
	// l'etiqueta: una persona decideix si s'hi treballa).
	Propose bool `yaml:"propose,omitempty"`
	// WebhookSecret: el secret dels webhooks de GitHub (/api/v2/github/webhook).
	WebhookSecret string `yaml:"webhook_secret,omitempty"`
}

// OwnershipCfg: les ajudes perquè la persona continuï sent qui porta el projecte.
type OwnershipCfg struct {
	// Level: off | light | full. light (per defecte): decisions abans del
	// codi i explicació al diff. full: també predir abans de veure i
	// preguntes de defensa.
	Level string `yaml:"level,omitempty"`
}

// MaintenanceLabel és l'etiqueta efectiva.
func (m MaintenanceCfg) MaintenanceLabel() string {
	if l := strings.TrimSpace(m.Label); l != "" {
		return l
	}
	return "gregal"
}

// MaxPRs és el màxim de PR obertes per l'equip alhora.
func (m MaintenanceCfg) MaxPRs() int {
	if m.MaxOpenPRs > 0 {
		return m.MaxOpenPRs
	}
	return 3
}

// OwnershipLevel és el nivell efectiu.
func (o OwnershipCfg) OwnershipLevel() string {
	switch l := strings.ToLower(strings.TrimSpace(o.Level)); l {
	case "off", "full":
		return l
	}
	return "light"
}

// TeamPeople ajunta `team.people` i el `github` dels comptes de `users:`.
func (c *Config) TeamPeople() []PersonCfg {
	out := append([]PersonCfg(nil), c.Team.People...)
	seen := map[string]bool{}
	for _, p := range out {
		seen[strings.ToLower(p.Name)] = true
	}
	for name, u := range c.Users {
		if u.GitHub == "" || seen[strings.ToLower(name)] {
			continue
		}
		out = append(out, PersonCfg{Name: name, GitHub: u.GitHub, Telegram: u.TelegramID})
	}
	return out
}

// ValidateTeam comprova la secció team.
func (c *Config) ValidateTeam() error {
	seen := map[string]bool{}
	for _, p := range c.Team.People {
		if strings.TrimSpace(p.Name) == "" {
			return fmt.Errorf("team.people: every person needs a name")
		}
		if seen[strings.ToLower(p.Name)] {
			return fmt.Errorf("team.people: %q appears twice", p.Name)
		}
		seen[strings.ToLower(p.Name)] = true
	}
	b := c.Team.Budget
	if b.DailyUSD < 0 || b.PerRoleUSD < 0 || b.PerGoalUSD < 0 {
		return fmt.Errorf("team.budget: limits cannot be negative")
	}
	roles := map[string]bool{}
	for _, r := range c.Team.Roles {
		if strings.TrimSpace(r.Name) == "" {
			return fmt.Errorf("team.roles: every role needs a name")
		}
		if roles[strings.ToLower(r.Name)] {
			return fmt.Errorf("team.roles: %q appears twice", r.Name)
		}
		roles[strings.ToLower(r.Name)] = true
		if r.Model != "" {
			if _, ok := c.Roles[r.Model]; !ok {
				return fmt.Errorf("team.roles: %q uses unknown model role %q", r.Name, r.Model)
			}
		}
	}
	return nil
}
