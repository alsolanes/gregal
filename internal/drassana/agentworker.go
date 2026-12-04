package drassana

import (
	"context"
	"errors"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"time"

	"gregal/internal/agent"
	"gregal/internal/backlog"
	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/tools"
)

// workerBashDeny són les ordres que el worker no pot fer: git i GitHub
// són cosa del conductor. Els patrons «deny» del config són subcadenes.
var workerBashDeny = []string{
	"git push", "git commit", "git reset", "git rebase", "git checkout", "git switch",
	"git branch", "git merge", "git stash", "git worktree", "git tag", "git clean",
	"--force", "gh ",
}

// workerDenyTools són les eines natives que el worker no veu servir.
var workerDenyTools = []string{"git_commit", "gh_pr_create", "gh_issue", "gh_pr", "backlog", "question"}

// workerTools són les úniques eines que el worker pot fer servir: llegir,
// canviar fitxers i provar-los. Totes les altres es deneguen. Abans es
// denegava una llista tancada, i el worker podia fer servir (aprovades
// soles) les eines MCP que la persona tingui configurades: un servidor MCP
// de GitHub pot fusionar o empènyer. Es deneguen al config i no amb
// RunOpts.Tools, que treu les regles de les natives que no hi són (i amb
// elles el «deny» de git_commit si el model se la inventa).
var workerTools = []string{
	"read", "write", "edit", "patch", "grep", "glob", "symbols",
	"bash", "bash_background", "bash_output", "bash_kill",
	"web_search", "web_fetch", "read_image", "screenshot", "office_read", "pdf_read",
	"todowrite", "todoread", "knowledge_search",
}

// workerConfig és una còpia del config amb els permisos del worker. No
// toca el config de la persona: les llistes es copien abans d'afegir-hi.
func workerConfig(base *config.Config) *config.Config {
	cfg := *base
	p := base.Permissions
	p.BashDeny = append(append([]string(nil), base.Permissions.BashDeny...), workerBashDeny...)
	p.Tools = map[string]string{}
	for k, v := range base.Permissions.Tools {
		p.Tools[k] = v
	}
	for _, t := range workerDenyTools {
		p.Tools[t] = "deny"
	}
	permeses := map[string]bool{}
	for _, t := range workerTools {
		permeses[t] = true
	}
	for _, s := range agent.SpecsAll() {
		if !permeses[s.Name] {
			p.Tools[s.Name] = "deny"
		}
	}
	cfg.Permissions = p
	return &cfg
}

// AgentWorker és el Worker sobre el loop de l'agent (mode code).
type AgentWorker struct {
	Client          *llm.Client
	Cfg             *config.Config
	Role            string
	MaxSteps        int
	Timeout         time.Duration
	NoProgressSteps int
}

// Work fa una tirada. Un vigilant mira cada pocs passos si el worker ja ha
// canviat algun fitxer: si després de NoProgressSteps passos no n'ha canviat
// cap, l'atura (és el que va passar quan una tirada es va passar 47 minuts
// mirant al lloc equivocat perquè l'encàrrec la hi enviava).
func (w AgentWorker) Work(ctx context.Context, dir, task string) (WorkResult, error) {
	tctx, cancel := context.WithTimeout(ctx, w.Timeout)
	defer cancel()
	var noProgress atomic.Bool
	onStep := func(step int, _ []string) {
		if w.NoProgressSteps > 0 && step >= w.NoProgressSteps && step%5 == 0 && !hasChanges(dir) {
			noProgress.Store(true)
			cancel()
		}
	}
	res, err := agent.RunNonInteractiveOpts(tctx, w.Client, workerConfig(w.Cfg), agent.RunOpts{
		Task: task, Mode: agent.ModeCode, MaxSteps: w.MaxSteps, HardStepLimit: true,
		AutoApprove: true, Dir: dir, Role: w.Role, OnStep: onStep,
	})
	out := WorkResult{Answer: res.Answer, Steps: res.Steps, NoProgress: noProgress.Load()}
	if ctx.Err() != nil {
		return out, ctx.Err()
	}
	if err != nil && (noProgress.Load() || errors.Is(tctx.Err(), context.DeadlineExceeded) || tctx.Err() != nil) {
		// Límit de temps o vigilant: no és una avaria, el conductor mira el diff.
		return out, nil
	}
	return out, err
}

// hasChanges corre dins del pas del worker: un git penjat (un index.lock, un
// antivirus) el deixava penjat sense límit, perquè el temps de la tirada no
// arriba a una ordre sense context. Com els altres git interns, tools.GitTimeout.
func hasChanges(dir string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), tools.GitTimeout)
	defer cancel()
	c := exec.CommandContext(ctx, "git", "-C", dir, "status", "--porcelain")
	out, err := c.Output()
	return err == nil && strings.TrimSpace(string(out)) != ""
}

// AgentReviewer fa servir la revisió del backlog (agent/backlog_review.go)
// amb el rol revisor de Drassana i les comprovacions ja corregudes.
type AgentReviewer struct {
	Client *llm.Client
	Cfg    *config.Config
	Role   string
}

func (r AgentReviewer) Review(ctx context.Context, root string, item int, checks []CheckResult) (backlog.Item, error) {
	cfg := *r.Cfg
	if r.Role != "" {
		cfg.Agent.Autonomous.ReviewerRole = r.Role
	}
	ac := make([]agent.AutonomousCheck, 0, len(checks))
	for _, c := range checks {
		ac = append(ac, agent.AutonomousCheck{Command: c.Command, Code: c.Code, Output: c.Output})
	}
	return agent.ReviewBacklogItemChecked(ctx, r.Client, &cfg, root, item, ac)
}

// AgentScout és l'explorador: el rol revisor en mode inspecció (només
// lectura) dins d'un worktree a la base.
type AgentScout struct {
	Client   *llm.Client
	Cfg      *config.Config
	Role     string
	MaxSteps int
}

func (s AgentScout) Propose(ctx context.Context, dir, prompt string) (string, error) {
	steps := s.MaxSteps
	if steps <= 0 {
		steps = 60
	}
	ctx, cancel := context.WithTimeout(ctx, 40*time.Minute)
	defer cancel()
	res, err := agent.RunNonInteractiveOpts(ctx, s.Client, s.Cfg, agent.RunOpts{
		Task: prompt, Mode: agent.ModeInspect, MaxSteps: steps, HardStepLimit: true, Dir: dir, Role: s.Role,
	})
	if err != nil {
		return "", err
	}
	if strings.EqualFold(strings.TrimSpace(res.Answer), "NONE") {
		return "", nil
	}
	return res.Answer, nil
}

// ForgeFor tria la forja del projecte: Gitea si el config ho diu o si, en
// mode auto, el remot origin és a la instància de gitea_url; si no, GitHub
// amb la CLI gh.
func ForgeFor(ctx context.Context, dc config.DrassanaCfg, root string) (GitHub, string) {
	gitea := func() (GitHub, string) {
		return NewGitea(dc.GiteaURL, os.Getenv(dc.GiteaTokenEnv)), "gitea"
	}
	switch dc.Forge {
	case "gitea":
		return gitea()
	case "github":
		return &ExecGitHub{}, "github"
	}
	if dc.GiteaURL != "" {
		if u, err := url.Parse(dc.GiteaURL); err == nil && u.Hostname() != "" {
			if remote, err := GiteaOriginURL(ctx, root); err == nil {
				if _, _, host, err := GiteaRepoFromRemote(remote); err == nil && strings.EqualFold(stripPort(host), u.Hostname()) {
					return gitea()
				}
			}
		}
	}
	return &ExecGitHub{}, "github"
}

func stripPort(h string) string {
	if i := strings.LastIndex(h, ":"); i > 0 && !strings.Contains(h[i:], "]") {
		return h[:i]
	}
	return h
}

// New munta un conductor amb les peces de debò a partir del config.
func New(stateDir, root string, cfg *config.Config, client *llm.Client) *Driver {
	dc := cfg.DrassanaConfig()
	// Un rol que no és al config deixa triar el per defecte (code/inspect).
	for _, r := range []*string{&dc.WorkerRole, &dc.ReviewerRole} {
		if rr, ok := cfg.Roles[*r]; !ok || strings.TrimSpace(rr.Model) == "" {
			*r = ""
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	gh, forge := ForgeFor(ctx, dc, root)
	return &Driver{
		Dir: stateDir,
		Opts: Options{
			Checks: dc.Checks, Tolerate: dc.Tolerate, Issues: *dc.Issues,
			MergeMethod: dc.Merge, MergeAdmin: dc.MergeAdmin,
			ReleaseBump: dc.Release.Bump, ReleaseAfter: dc.Release.After,
			MaxDiffLines: dc.MaxDiffLines, Protected: dc.Protected,
			CITimeout:    time.Duration(dc.CIMinutes) * time.Minute,
			ScoutEnabled: *dc.Scout.Enabled, ScoutPerDay: dc.Scout.PerDay,
			ScoutEvery: time.Duration(dc.Scout.EveryHours) * time.Hour,
		}.WithDefaults(),
		Git:   ExecGit{},
		GH:    gh,
		Forge: forge,
		Worker: AgentWorker{
			Client: client, Cfg: cfg, Role: dc.WorkerRole, MaxSteps: dc.WorkerSteps,
			Timeout: time.Duration(dc.WorkerMinutes) * time.Minute, NoProgressSteps: dc.NoProgressSteps,
		},
		Reviewer: AgentReviewer{Client: client, Cfg: cfg, Role: dc.ReviewerRole},
		Scout:    AgentScout{Client: client, Cfg: cfg, Role: dc.ReviewerRole},
		Checks:   ShellChecker{},
	}
}
