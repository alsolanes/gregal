package web

import (
	"context"
	"net/http"
	"path/filepath"

	"gregal/internal/agent"
	"gregal/internal/skills"
)

// Called with the persistent jobs lock held. Bind only the account's wind ID
// and creation stamp. A queued task cannot migrate to a recreated namesake.
func (s *Server) bindDraftWind(d *persistentDetail, req persistentRequest, c *persistentContext) *persistentProblem {
	if req.Action == "start" {
		d.Wind = req.Wind
	}
	if req.Wind != "" && req.Wind != d.Wind || d.Wind != "" && d.Spec.Scope != "draft" {
		return &persistentProblem{http.StatusBadRequest, "invalid"}
	}
	if d.Wind == "" {
		return nil
	}
	changed := &persistentProblem{http.StatusConflict, "wind_changed"}
	if s.winds == nil || !validWindSkillName(d.Wind) {
		return changed
	}
	w, ok := s.winds.ByID(d.Wind)
	if !ok || w.ID != d.Wind {
		return changed
	}
	if req.Action == "start" {
		d.WindCreated = w.Created
	}
	if w.Created != d.WindCreated {
		return changed
	}
	d.WindName = w.Name
	c.draftWind = s.draftSource(w.ID, w.Created, c.dir)
	return nil
}

// Resolve again when the queue actually runs and before each additional
// round. Neither body text nor persona is written to the job checkpoint.
func (s *Server) draftSource(id, created, dir string) agent.DraftWind {
	return func(ctx context.Context, query string, room int) (agent.DraftReference, bool) {
		if ctx.Err() != nil || s.winds == nil || filepath.Join(s.windStateDir(), "persistent") != dir {
			return agent.DraftReference{}, false
		}
		w, ok := s.winds.ByID(id)
		if !ok || w.ID != id || w.Created != created {
			return agent.DraftReference{}, false
		}
		ref := agent.DraftReference{Name: trimTrace(w.Name, 160), Role: trimTrace(w.Role, 256)}
		room -= len(ref.Name) + len(ref.Role) + 256
		if room < 512 {
			return ref, true
		}
		ref.Voice = trimTrace(w.Persona, min(2048, room/3))
		room -= len(ref.Voice)
		ref.Guide = trimTrace(skills.ProductBrief(query), min(1536, room/3))
		room -= len(ref.Guide)
		// A text-only draft has no project workspace or interactive permissions.
		ctx = s.withWindQuery(ctx, id, query)
		probe := windLoopPermissions{scope: s.windLoopScope(), runner: &windLoopTools{server: s, events: &windLoopEvents{}}}
		probe.scope.workspace = ""
		for _, h := range s.relevantProcedures(id, "", query) {
			if ctx.Err() != nil || room < 512 {
				break
			}
			if _, allowed := probe.permittedProcedure(ctx, h.Nom); !allowed {
				continue
			}
			sk, ok := s.openProcedure(id, h)
			if !ok {
				continue
			}
			limit := room - 96 - len(sk.Nom)
			body := trimTrace(sk.Cos, limit)
			ref.Skills = append(ref.Skills, agent.DraftProcedure{Name: sk.Nom, Text: body, Partial: len(sk.Cos) > limit})
			room -= len(body) + len(sk.Nom) + 96
		}
		return ref, ctx.Err() == nil
	}
}
