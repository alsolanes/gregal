package web

import (
	"context"
	"errors"
	"slices"
	"time"

	"gregal/internal/companion"
	"gregal/internal/jobs"
)

func curiosityJobID(owner string) string { return "avui-curiosity-" + respHash(owner) }
func (s *Server) ensureCuriosity() error {
	if err := s.ensureShelf(); err != nil {
		return err
	}
	owner := s.localOwner()
	id := curiosityJobID(owner)
	if s.jobs == nil || s.jobs.Has(id) {
		return nil
	}
	w, ok := s.localWind("")
	if !ok {
		return nil
	}
	_, err := s.jobs.Save(jobs.Job{ID: id, Wind: w.ID, WindOwner: owner, Enabled: true, Kind: "interval", IntervalH: 0.5,
		Name: s.tr("Interessos dels vents", "Wind interests"), Prompt: s.tr("Revisa si hi ha alguna cosa que valgui la pena explicar", "Check for worthwhile updates")})
	return err
}
func (s *Server) executeCuriosity(ctx context.Context, j jobs.Job) (jobs.Run, error) {
	r := jobs.Run{Wind: j.Wind, WindOwner: j.WindOwner, JobID: j.ID, JobName: j.Name, StartedAt: time.Now(), Status: "ok"}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	err := s.agendaTick(ctx, r.StartedAt.In(s.loadConnections().zone()))
	if err != nil {
		r.Status = "error"
		r.Error = err.Error()
	}
	r.FinishedAt = time.Now()
	if e := s.jobs.MarkRun(j.ID, r.FinishedAt, r.Status); e != nil && err == nil {
		err = e
	}
	// No duplicate alerts from the job scheduler or log entries for empty polls.
	if err != nil {
		_ = s.jobs.AddRun(r)
	}
	return r, err
}

func (s *Server) agendaTick(ctx context.Context, now time.Time) error {
	a, version, err := s.readAgenda()
	if err != nil || a.Limit == 0 || s.winds == nil {
		return err
	}
	st := s.avuiSettings()
	if inQuietHours(now, st.QuietFrom, st.QuietTo) {
		return nil
	}
	winds, err := s.winds.List()
	if err != nil {
		return err
	}
	winds = slices.DeleteFunc(winds, func(w companion.Wind) bool { return w.Followups == "off" })
	active := map[string]companion.Wind{}
	for _, w := range winds {
		active[w.ID] = w
	}
	if len(active) == 0 {
		return nil
	}
	before := agendaJSON(a)
	a.Sent = slices.DeleteFunc(a.Sent, func(m initiative) bool { return now.Unix()-m.At > 30*86400 })
	avuiMu.ReadLock()
	cards := loadAvui(s)
	avuiMu.ReadUnlock()
	a.feedback(cards, now)
	studyErr := s.studyAgenda(ctx, &a, winds, now)
	pick, err := s.nextInitiative(ctx, &a, active, now)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if before == agendaJSON(a) && pick.Item == "" {
		return studyErr
	}
	if e := s.publishInitiative(&a, active, pick, version, now); e != nil {
		return e
	}
	return errors.Join(studyErr, err)
}

func (s *Server) nextInitiative(ctx context.Context, a *windAgenda, active map[string]companion.Wind, now time.Time) (agendaCandidate, error) {
	var err error
	var due *interest
	for i := range a.Items {
		t := &a.Items[i]
		if _, ok := active[t.Wind]; ok && t.Next <= now.Unix() && (due == nil || due.Next > t.Next) {
			due = t
		}
	}
	var pick agendaCandidate
	if due != nil {
		due.Next = now.Add(due.delay()).Unix()
		pick, err = s.discover(ctx, a, due, active[due.Wind], now)
		if err != nil {
			due.Next = now.Add(time.Hour).Unix()
		}
	}
	if pick.Item == "" {
		pick = a.question(now, active)
	}
	return pick, err
}

func (s *Server) publishInitiative(a *windAgenda, active map[string]companion.Wind, pick agendaCandidate, version string, now time.Time) error {
	st := s.avuiSettings()
	if inQuietHours(now, st.QuietFrom, st.QuietTo) {
		return nil
	}
	// No account lock over network/model calls. Ignore stale results after
	// another process published, or the user edited or disabled the agenda.
	agendaMu.Lock()
	_, current, e := s.readAgenda()
	if e != nil || current != version {
		agendaMu.Unlock()
		return e
	}
	var card *avuiCard
	var w companion.Wind
	direct := false
	if t := a.find(pick.Item); t != nil {
		w = active[t.Wind]
		if w.ID != "" && !a.duplicate(pick.Key) {
			direct = pick.Score >= 75 && a.canSend(now, pick.Score)
			if pick.Ask {
				a.LastAsk = now.Unix()
				a.LastWind = w.ID
				t.Question = ""
			}
			card = &avuiCard{ID: avuiID(), Wind: w.ID, WindName: w.Name, Source: curiositySource, Section: avuiFYI, Title: cardTitle(pick.Text), Body: pick.Text, Why: t.Topic, State: avuiOpen, Created: now.Unix(), Updated: now.Unix(), Held: st.Level == "calm" || !direct}
			if card.Title == card.Body {
				card.Body = ""
			}
			card.Actions = s.avuiDefaultActions(card.Source, card.Title)
			a.Sent = append(a.Sent, initiative{Card: card.ID, Interest: t.ID, Key: pick.Key, Text: pick.Text, At: now.Unix(), Direct: direct, Asked: pick.Ask})
		}
	}
	e = s.saveAgenda(*a)
	agendaMu.Unlock()
	if e != nil {
		return e
	}
	if card != nil {
		avuiMu.Lock()
		e = saveAvui(s, append(loadAvui(s), *card))
		avuiMu.Unlock()
		if e != nil {
			return e
		}
		if direct {
			postWindMessageLinked(s, w, curiositySource, "", pick.Text, windMessageLinks{Card: card.ID, Hold: card.Held})
		}
	}
	return nil
}
