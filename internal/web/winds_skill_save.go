package web

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"gregal/internal/agent"
	"gregal/internal/redaction"
	"gregal/internal/skills"
)

// The consent is for a particular wind and version, once. Never send the
// existing procedure to the rules reviewer or back to the model.
type windSkillProposal struct {
	wind, owner, before string
	skill               skills.Skill
}

var errSkillApproval = errors.New("saving a skill requires an interactive review for this wind")
var errPrivateSkill = errors.New("the procedure cannot be shown safely. Remove private data and credentials")
var errProtectedSkill = errors.New("protected or duplicate skill: choose another name or ask the user to edit it in Skills")

func (c windPermissionCall) reviewSkillSave() (string, string) {
	s, ctx := c.runner.server, c.ctx
	if !c.interactive || !c.runner.canAsk || agent.ReadOnlyMode(c.scope.mode) {
		return "deny", errSkillApproval.Error()
	}
	if d, why := c.scope.policy.Decide(c.scope.mode, c.name, c.args); d == "deny" {
		return d, why
	}
	sk, err := agent.SkillToSave(c.args)
	if err != nil {
		return "deny", err.Error()
	}
	if !s.safeSkillReview(sk) || usesWindSecret(c.name, c.args) {
		return "deny", errPrivateSkill.Error()
	}
	rv := s.windRulesReview(ctx, c.name, c.args)
	if rv.Kind == "blocked" || rv.Kind == "never" {
		return "deny", "not saved: disallowed or unverified user rules"
	}
	proposal, what, detail, err := s.previewWindSkill(ctx, c.scope.workspace, sk)
	if err != nil {
		return "deny", err.Error()
	}
	why := s.tr("Revisa quan es farà servir i quins passos seguirà en converses futures.", "Review when it will be used and the steps for future conversations.")
	if rv.Kind == "ask" && rv.Rule != "" {
		why += s.tr(" Regla: ", " Rule: ") + rv.Rule
	}
	if ok, msg := s.windApproveDetails(ctx, c.runner.events.emit, c.name, c.args, "skill_save", what, why, detail); !ok {
		return "deny", msg
	}
	c.runner.approvedSkills.store(c.args, proposal)
	return "allow", "approved for this wind"
}

func (s *Server) safeSkillReview(sk skills.Skill) bool {
	return s.safeDraft(skillDraft{sk.Nom, sk.Descripcio, sk.Cos}) &&
		!redaction.ForConfig(s.cfg).ContainsCredential(sk.Nom+" "+sk.Descripcio+" "+sk.Cos)
}

func (s *Server) previewWindSkill(ctx context.Context, workspace string, sk skills.Skill) (windSkillProposal, string, string, error) {
	windLibraryMu.Lock()
	defer windLibraryMu.Unlock()
	userSkillsMu.Lock()
	defer userSkillsMu.Unlock()
	p, _, n, err := s.checkWindSkill(ctx, workspace, sk)
	if err != nil {
		return p, "", "", err
	}
	what := s.tr("Desa la skill", "Save skill")
	detail := sk.Descripcio + "\n\n" + sk.Cos
	if n.Card != nil {
		what = s.tr("Actualitza la skill", "Update skill")
		detail = s.tr("Proposta", "Proposed") + "\n" + detail + "\n\n" + s.tr("Versió anterior · recuperable durant 30 dies", "Previous version · recoverable for 30 days") + "\n" + n.Card.Descripcio + "\n\n" + n.Text
	}
	return p, fmt.Sprintf("%s «%s» · %s", what, sk.Nom, p.owner), detail, nil
}

// Caller holds both library locks. Recheck under the same locks at execution
// time, without holding either lock while waiting for the person.
func (s *Server) checkWindSkill(ctx context.Context, workspace string, sk skills.Skill) (windSkillProposal, *windShelf, shelfNote, error) {
	p := windSkillProposal{wind: s.windOfTurn(ctx), skill: sk}
	var old shelfNote
	w, ok := s.winds.ByID(p.wind)
	if !ok || p.wind == "" || ctx.Err() != nil {
		return p, nil, old, errSkillApproval
	}
	p.owner = w.Name
	if _, exists := skills.Per(sk.Nom, agent.DirsSkillsWith(s.userSkillsDirs(), workspace)...); exists {
		return p, nil, old, errProtectedSkill
	}
	dir := s.windSkillsDir(p.wind)
	path, err := agent.SkillDestination([]string{dir}, sk.Nom)
	if err != nil || path != filepath.Join(dir, sk.Nom+".md") {
		return p, nil, old, errProtectedSkill
	}
	b, err := s.readShelf(p.wind, time.Now())
	if err != nil {
		return p, nil, old, errShelfConflict
	}
	for _, n := range b.Notes {
		if n.Card == nil || n.Card.Nom != sk.Nom {
			continue
		}
		if n.Pinned || !s.safeSkillReview(*n.Card) {
			return p, nil, old, errProtectedSkill
		}
		if n.Text == sk.Cos && n.Card.Descripcio == sk.Descripcio {
			return p, nil, old, errors.New("identical skill already saved, do not repeat")
		}
		old, p.before = n, n.ID
		break
	}
	return p, b, old, nil
}

func (s *Server) applyWindSkill(ctx context.Context, workspace string, approved windSkillProposal) (string, error) {
	windLibraryMu.Lock()
	defer windLibraryMu.Unlock()
	userSkillsMu.Lock()
	defer userSkillsMu.Unlock()
	sk := approved.skill
	p, b, n, err := s.checkWindSkill(ctx, workspace, sk)
	if err != nil || p != approved || !s.safeSkillReview(sk) {
		return "", errShelfConflict
	}
	now := time.Now()
	if n.Card != nil {
		if err := s.archiveBeforeEdit(p.wind, b, n, now); err != nil {
			return "", errShelfConflict
		}
	}
	if _, err := agent.DesaSkill([]string{s.windSkillsDir(p.wind)}, sk.Nom, sk.Descripcio, sk.Cos); err != nil {
		return "", errors.New("the skill could not be saved")
	}
	s.invalidateWindSkillIndex()
	delete(b.Marks, p.before)
	b.record("skill-save", respHash(p.wind, respHash(sk.Nom, sk.Titol, sk.Descripcio), sk.Cos), now)
	out := "Saved the skill " + sk.Nom + " for " + p.owner + ". Available from the next message."
	if err := s.storeShelf(p.wind, b); err != nil {
		out += " The skill was saved, but activity could not be recorded. Do not retry."
	}
	return out, nil
}
