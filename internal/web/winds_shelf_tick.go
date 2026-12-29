package web

import (
	"context"
	"errors"
	"strings"
	"time"

	"gregal/internal/companion"
	"gregal/internal/jobs"
)

func (s *Server) queueShelfNews(id string, e shelfEvidence) {
	agendaMu.Lock()
	defer agendaMu.Unlock()
	a, _, err := s.readAgenda()
	if err != nil || a.Limit == 0 {
		return
	}
	t := a.find(e.Interest)
	if t != nil && t.Wind == id && t.Public && t.Topic == e.Topic {
		t.Next = 0
		_ = s.saveAgenda(a)
	}
}

func shelfJobID(owner string) string { return "avui-shelf-" + respHash(owner) }
func (s *Server) ensureShelf() error {
	owner := s.localOwner()
	id := shelfJobID(owner)
	if s.jobs == nil || s.jobs.Has(id) {
		return nil
	}
	w, ok := s.localWind("")
	if !ok {
		return nil
	}
	_, err := s.jobs.Save(jobs.Job{ID: id, Wind: w.ID, WindOwner: owner, Enabled: true, Kind: "interval", IntervalH: 0.5,
		Name: s.tr("Bibliotecari", "Librarian"), Prompt: s.tr("Revisa la vigència del coneixement dels vents", "Review saved wind knowledge")})
	return err
}
func (s *Server) executeShelf(ctx context.Context, j jobs.Job) (jobs.Run, error) {
	r := jobs.Run{Wind: j.Wind, WindOwner: j.WindOwner, JobID: j.ID, JobName: j.Name, StartedAt: time.Now(), Status: "ok"}
	err := s.shelfTick(ctx, r.StartedAt.In(s.loadConnections().zone()))
	if err != nil {
		r.Status = "error"
		r.Error = "knowledge review incomplete"
	}
	r.FinishedAt = time.Now()
	return r, errors.Join(err, s.jobs.MarkRun(j.ID, r.FinishedAt, r.Status))
}
func (s *Server) shelfTick(ctx context.Context, now time.Time) error {
	winds, err := s.winds.List()
	if err != nil {
		return err
	}
	var result error
	for _, w := range winds {
		pending, e := s.expireShelf(w.ID, now)
		if e == nil && (pending || now.Hour() >= 2 && now.Hour() < 6) {
			child, cancel := context.WithTimeout(ctx, 75*time.Second)
			e = s.reviewShelf(child, w.ID, "", now, false)
			cancel()
		}
		result = errors.Join(result, e)
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
	return result
}
func (s *Server) expireShelf(id string, now time.Time) (bool, error) {
	windLibraryMu.Lock()
	defer windLibraryMu.Unlock()
	b, err := s.readShelf(id, now)
	if err != nil {
		return false, err
	}
	pending := false
	if err = s.collapseShelfBullets(id, b, now); err != nil {
		return false, err
	}
	for _, n := range b.Notes {
		if n.Pinned {
			continue
		}
		if n.Kind == "pending" || n.Kind == "conflict" && n.Due > 0 && n.Due <= now.Unix() {
			pending = true
		}
		if n.Kind == "temporary" && n.Due > 0 && n.Due <= now.Unix() {
			if err = s.changeShelf(id, b, n, "expire", "", now); err != nil {
				return false, err
			}
			b, err = s.readShelf(id, now)
			if err != nil {
				return false, err
			}
		}
	}
	if (len(b.Notes) > 0 || len(b.Activity) > 0) && now.Hour() >= 2 && now.Hour() < 6 && now.Unix()-b.Learning.Reviewed >= 20*3600 {
		b.reviewLearning(now)
	}
	if len(b.Notes) == 0 && len(b.Activity) == 0 && !b.Learning.Automatic && b.Learning.Reviewed == 0 {
		return pending, nil
	}
	return pending, s.storeShelf(id, b)
}

// Repeated flat bullets have one ID. Keep the first copy in the Markdown too.
func (s *Server) collapseShelfBullets(id string, b *windShelf, now time.Time) error {
	lines := shelfLines(b.raw)
	seen := map[string]bool{}
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		key := respHash(id, "", line)
		if seen[key] && line != "" && !b.Marks[key].Pinned {
			b.record("duplicate", key, now)
			continue
		}
		seen[key] = true
		kept = append(kept, line)
	}
	if len(kept) == len(lines) {
		return nil
	}
	b.raw = strings.Join(kept, "\n")
	return companion.ReplaceWindBrain(s.windStateDir(), id, b.raw)
}
