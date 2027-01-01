package web

import (
	"context"
	"errors"
	"sync"
	"time"

	"gregal/internal/agent"
	"gregal/internal/tools"
)

// Decide collects replies before a batch starts. RunTool may consume them
// concurrently. Handoffs are single-use, answers can be read more than once.
type windReplies[T any] struct {
	mu     sync.Mutex
	values map[string]T
}

func (r *windReplies[T]) store(key string, value T) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.values == nil {
		r.values = make(map[string]T)
	}
	r.values[key] = value
}

func (r *windReplies[T]) get(key string) T {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.values[key]
}

func (r *windReplies[T]) take(key string) (T, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	value, ok := r.values[key]
	delete(r.values, key)
	return value, ok
}

func (r *windReplies[T]) clear() {
	r.mu.Lock()
	r.values = nil
	r.mu.Unlock()
}

// Called between batches. A new request must never inherit an unspent
// approval for a superseded action, even with identical arguments.
func (r *windLoopTools) discardBatchReplies() {
	r.answers.clear()
	r.handoffs.clear()
	r.connWaits.clear()
	r.approvedAccounts.clear()
	r.approvedSkills.clear()
	r.browserReviews.clear()
	if r.sudo != nil {
		r.sudo.close()
	}
}

type windLoopTools struct {
	server                   *Server
	workspace                string
	events                   *windLoopEvents
	times                    *loopTemps
	loader                   *windToolLoader
	sudo                     *windSudoSession
	steer                    *windSteerBox
	canAsk, plan, bashDetach bool
	answers                  windReplies[string]
	handoffs                 windReplies[windHandoffOutcome]
	connWaits                windReplies[connexioWaitOutcome]
	approvedAccounts         windReplies[string]
	approvedSkills           windReplies[windSkillProposal]
	browserReviews           windReplies[tools.BrowserReview]
	sites                    windSiteChecks
	siteEdit                 *windSiteEdit
}

func (r *windLoopTools) run(ctx context.Context, name, args string) (string, []string, error) {
	if name == loadToolName && r.loader != nil {
		return r.loader.Load(args), nil, nil
	}
	if name == "bash" && r.bashDetach {
		ctx = agent.WithBashDetach(ctx)
	}
	// Bound the wait, not the process. ExecCtx returns its handle and tail.
	if name == "bash_output" && windEncarrecOf(ctx) == nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
	}
	if name == "bash_output" && r.steer != nil {
		wait, done := r.steer.interruptible(ctx)
		defer done()
		ctx = wait
	}
	ctx, finish := r.events.startTool(ctx, name, args, r.plan)
	defer finish()

	if agent.IsSkillSave(name, args) {
		proposal, ok := r.approvedSkills.take(args)
		if !ok {
			return "", nil, errSkillApproval
		}
		out, err := r.server.applyWindSkill(ctx, r.workspace, proposal)
		return out, nil, err
	}
	switch name {
	case "question":
		if r.canAsk {
			if _, _, err := tools.ParseQuestion(args); err != nil {
				return "", nil, err
			}
			return r.answers.get(args), nil, nil
		}
	case "secret":
		return r.answers.get(args), nil, nil
	case "browser":
		if result, ok := r.handoffs.take(args); ok {
			return r.server.windHandoffText(ctx, result), nil, nil
		}
		if review := r.browserReviews.get(args); review.Decision != "" {
			ctx = review.WithContext(ctx)
		}
	case "connector":
		if result, ok := r.connWaits.take(args); ok {
			return r.server.connexioWaitText(ctx, result), nil, nil
		}
		if agent.ConnectorAction(args) == "act" {
			account := r.approvedAccounts.get(args)
			if account == "" {
				return "", nil, errors.New("missing approval for this account action")
			}
			ctx = context.WithValue(ctx, windAccountApprovalKey{}, account)
		}
	}
	start := time.Now()
	defer func() { r.times.addEina(toolTimeKey(name, args), time.Since(start)) }()
	return r.execute(ctx, name, args)
}

func (r *windLoopTools) execute(ctx context.Context, name, args string) (string, []string, error) {
	s := r.server
	switch name {
	case "browser":
		resolved, err := r.sites.prepare(ctx, s, args)
		if err != nil {
			return "", nil, err
		}
		args = resolved
	case "wind":
		if windIsMainCtx(ctx) {
			out, err := gregalWindTool(s, ctx, args)
			return out, nil, err
		}
	case "app", "publish", "tunnel", "calendar", "mail", "notes", "connector":
		out, err := s.runBuildTool(ctx, r.workspace, name, args)
		if err == nil {
			s.noteWindOutput(ctx, name, args, out)
		}
		return out, nil, err
	}

	cwd := r.workspace
	if dir := windDocsOf(ctx); dir != "" {
		if name == "doc" {
			out, imgs, err := s.windDocExec(ctx, dir, args, r.events.emit)
			if err == nil {
				s.noteWindOutput(ctx, name, args, out)
			}
			return out, imgs, err
		}
		if windDocTool(name) {
			cwd = dir
		}
	}
	if out, ok, err := windSudoRun(ctx, r.sudo, cwd, args); ok {
		return out, nil, err
	}
	made := newPageDir(cwd, name, args)
	out, imgs, err := s.runWindWorkspaceTool(ctx, cwd, name, args)
	if err == nil && made != "" {
		r.sites.noteMade(ctx, made)
	}
	if err == nil && windDocTool(name) {
		s.noteWindOutput(ctx, name, args, out)
	}
	return out, imgs, err
}

// Keep secret expansion and redaction together. Callers only see masked output.
func (s *Server) runWindWorkspaceTool(ctx context.Context, cwd, name, args string) (string, []string, error) {
	if agent.IsSkillSave(name, args) {
		return "", nil, errSkillApproval
	}
	if notes, ok := s.windKnowledgeTool(ctx, name, args); ok {
		return notes, nil, nil
	}
	if id := s.windOfTurn(ctx); id != "" && name == "memory" {
		menu, _ := ctx.Value(windChatMenuKey{}).(windChatMenu)
		out, err := s.windMemoryTool(id, args, menu.windID == id)
		return out, nil, err
	}
	dirs := append([]string{}, agent.SkillsDirsOf(ctx)...)
	dirs = append(dirs, s.userSkillsDirs()...)
	if name == "skill" {
		if id := s.windOfTurn(ctx); id != "" {
			ctx = agentSkills(ctx, s, id)
		}
		if out, ok := s.searchWindSkills(ctx, cwd, args, dirs); ok {
			return out, nil, nil
		}
	}
	ctx, args, secrets, err := s.withSecrets(ctx, name, args)
	if err != nil {
		return "", nil, err
	}
	out, imgs, err := windToolExec(agent.WithSkillsDirs(ctx, dirs...), s.id, cwd, name, args)
	if len(secrets) > 0 {
		out = maskSecrets(out, secrets)
		if err != nil {
			err = errors.New(maskSecrets(err.Error(), secrets))
		}
	}
	return out, imgs, err
}
