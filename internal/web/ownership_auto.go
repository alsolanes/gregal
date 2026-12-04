package web

import (
	"context"
	"log"
	"strconv"
	"sync"
	"time"

	callreg "gregal/internal/crida"
	"gregal/internal/equip"
	"gregal/internal/ownership"
)

// Preguntes de defensa automàtiques (team.ownership.level: full): quan
// l'equip acaba un objectiu, Gregal en treu preguntes sobre el que ha fet
// i et crida perquè les responguis; i un cop al dia, si en tens de
// pendents de repassar, t'ho recorda. Mai bloqueja res: és una crida.

func (s *Server) ownershipFull() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cfg != nil && s.cfg.Team.Ownership.OwnershipLevel() == "full"
}

// ownershipAfterGoal genera les preguntes d'un objectiu acabat de l'equip.
func (s *Server) ownershipAfterGoal(id string) {
	if !s.ownershipFull() {
		return
	}
	chat, ok := s.ownershipChat()
	if !ok {
		return
	}
	st, err := equip.Load(s.ownershipRoot(), id)
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	diff, err := ownership.Diff(ctx, st.Integrate, st.Base)
	if err != nil || diff == "" {
		return
	}
	qs, err := ownership.GenerateQuestions(ctx, chat, st.Root, diff)
	if err != nil {
		log.Printf("preguntes de defensa (%s): %s", id, redactError(err))
		return
	}
	if len(qs) == 0 {
		return
	}
	_, _ = s.raiseCall(callreg.Call{From: "equip", To: s.usuari(), Kind: callreg.KindQuestion, Source: "ownership",
		Why:  "L'equip ha acabat «" + oneLineKeepBreaks(st.Goal, 120) + "». Tens " + strconv.Itoa(len(qs)) + " preguntes per poder defensar què ha fet i per què.",
		Link: "ownership:questions", Ref: "ownership:goal:" + id}, true)
}

var (
	ownershipDueMu  sync.Mutex
	ownershipDueDay string
)

// ownershipDueReminder recorda, un cop al dia, les preguntes per repassar.
func (s *Server) ownershipDueReminder(now time.Time) {
	if !s.ownershipFull() {
		return
	}
	day := now.Format("2006-01-02")
	ownershipDueMu.Lock()
	if ownershipDueDay == day {
		ownershipDueMu.Unlock()
		return
	}
	ownershipDueDay = day
	ownershipDueMu.Unlock()
	due, err := ownership.DueQuestions(s.ownershipRoot(), now)
	if err != nil || len(due) == 0 {
		return
	}
	_, _ = s.raiseCall(callreg.Call{From: "gregal", To: s.usuari(), Kind: callreg.KindQuestion, Source: "ownership",
		Why:  "Tens " + strconv.Itoa(len(due)) + " preguntes de defensa del projecte per repassar avui.",
		Link: "ownership:questions", Ref: "ownership:due:" + day}, true)
}
