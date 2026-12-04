// Package crida és el registre de «l'equip et necessita»: una decisió, una
// revisió o una pregunta que un agent (o una menció @persona) adreça a una
// persona. Cada crida té qui la fa, per què, on mirar i, quan es respon, què
// s'ha decidit i per què: la resposta és una decisió de la persona, no una
// aprovació (docs/pla-equip-autonomia-ownership.ca.md).
package crida

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Estats d'una crida.
const (
	StateOpen      = "open"
	StateAnswered  = "answered"
	StateDismissed = "dismissed"
)

// Tipus de crida.
const (
	KindDecision = "decision" // triar entre opcions, amb una raó
	KindReview   = "review"   // revisar una PR o un canvi
	KindQuestion = "question" // una dada que només sap la persona
	KindMention  = "mention"  // algú l'ha mencionat amb @
)

// Option és una branca d'una decisió amb el que costa triar-la.
type Option struct {
	Label    string `json:"label"`
	Tradeoff string `json:"tradeoff,omitempty"`
}

// Call és una crida a una persona.
type Call struct {
	ID      string   `json:"id"`
	At      int64    `json:"at"`
	From    string   `json:"from"`         // l'agent, el rol o el vent que crida
	To      string   `json:"to,omitempty"` // el nom de la persona ("" = qualsevol)
	Kind    string   `json:"kind"`
	Why     string   `json:"why"`
	Options []Option `json:"options,omitempty"`
	Link    string   `json:"link,omitempty"`
	Source  string   `json:"source,omitempty"` // team | github | code | chat | maintenance
	// Ref evita repetir la mateixa crida mentre és oberta (un comentari de
	// GitHub, un fitxer:línia, un lot d'un objectiu).
	Ref    string `json:"ref,omitempty"`
	Urgent bool   `json:"urgent,omitempty"`
	State  string `json:"state"`
	// Resposta: què ha decidit la persona i per què (la raó és el que
	// després permet defensar la decisió).
	Answer     string `json:"answer,omitempty"`
	Reason     string `json:"reason,omitempty"`
	AnsweredBy string `json:"answered_by,omitempty"`
	AnsweredAt int64  `json:"answered_at,omitempty"`
}

// ErrNotFound: la crida no existeix.
var ErrNotFound = errors.New("crida no trobada")

// ErrClosed: la crida ja no és oberta.
var ErrClosed = errors.New("la crida ja està tancada")

// maxKept és quantes crides tancades es guarden (les obertes, totes).
const maxKept = 500

// Store desa les crides en un sol fitxer JSON.
type Store struct {
	path string
	mu   sync.Mutex
	// now es pot substituir a les proves.
	now func() time.Time
}

// Open obre (o prepara) el registre de crides del directori.
func Open(dir string) *Store {
	return &Store{path: filepath.Join(dir, "crides.json"), now: time.Now}
}

func (s *Store) load() ([]Call, error) {
	raw, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var calls []Call
	if err := json.Unmarshal(raw, &calls); err != nil {
		return nil, fmt.Errorf("crides.json: %w", err)
	}
	return calls, nil
}

func (s *Store) save(calls []Call) error {
	// Les obertes sempre; de les tancades, les més recents.
	var open, closed []Call
	for _, c := range calls {
		if c.State == StateOpen {
			open = append(open, c)
		} else {
			closed = append(closed, c)
		}
	}
	if len(closed) > maxKept {
		sort.Slice(closed, func(i, j int) bool { return closed[i].At > closed[j].At })
		closed = closed[:maxKept]
	}
	calls = append(open, closed...)
	sort.Slice(calls, func(i, j int) bool { return calls[i].At < calls[j].At })
	raw, err := json.MarshalIndent(calls, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func newID() string {
	var b [6]byte
	_, _ = rand.Read(b[:])
	return "c-" + hex.EncodeToString(b[:])
}

// Raise registra una crida. Si n'hi ha una d'oberta amb la mateixa Ref (i el
// mateix destinatari), la torna sense duplicar-la: isNew diu si és nova.
func (s *Store) Raise(c Call) (Call, bool, error) {
	c.Why = strings.TrimSpace(c.Why)
	if c.Why == "" {
		return Call{}, false, errors.New("una crida necessita un per què")
	}
	switch c.Kind {
	case KindDecision, KindReview, KindQuestion, KindMention:
	case "":
		c.Kind = KindQuestion
	default:
		return Call{}, false, fmt.Errorf("tipus de crida desconegut: %q", c.Kind)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	calls, err := s.load()
	if err != nil {
		return Call{}, false, err
	}
	if c.Ref != "" {
		for _, old := range calls {
			if old.State == StateOpen && old.Ref == c.Ref && strings.EqualFold(old.To, c.To) {
				return old, false, nil
			}
		}
	}
	c.ID, c.At, c.State = newID(), s.now().Unix(), StateOpen
	c.Answer, c.Reason, c.AnsweredBy, c.AnsweredAt = "", "", "", 0
	calls = append(calls, c)
	if err := s.save(calls); err != nil {
		return Call{}, false, err
	}
	return c, true, nil
}

// List torna les crides en un estat ("" = totes), les més antigues primer.
// Amb to != "", només les d'aquesta persona i les adreçades a qualsevol.
func (s *Store) List(state, to string) ([]Call, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	calls, err := s.load()
	if err != nil {
		return nil, err
	}
	var out []Call
	for _, c := range calls {
		if state != "" && c.State != state {
			continue
		}
		if to != "" && c.To != "" && !strings.EqualFold(c.To, to) {
			continue
		}
		out = append(out, c)
	}
	return out, nil
}

// Get torna una crida.
func (s *Store) Get(id string) (Call, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	calls, err := s.load()
	if err != nil {
		return Call{}, err
	}
	for _, c := range calls {
		if c.ID == id {
			return c, nil
		}
	}
	return Call{}, ErrNotFound
}

func (s *Store) close(id, by, state, answer, reason string) (Call, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	calls, err := s.load()
	if err != nil {
		return Call{}, err
	}
	for i := range calls {
		if calls[i].ID != id {
			continue
		}
		if calls[i].State != StateOpen {
			return calls[i], ErrClosed
		}
		calls[i].State, calls[i].Answer, calls[i].Reason = state, answer, reason
		calls[i].AnsweredBy, calls[i].AnsweredAt = by, s.now().Unix()
		if err := s.save(calls); err != nil {
			return Call{}, err
		}
		return calls[i], nil
	}
	return Call{}, ErrNotFound
}

// Answer tanca una crida amb la decisió de la persona. Una decisió amb
// opcions demana una raó: és el que després permet defensar-la.
func (s *Store) Answer(id, by, answer, reason string) (Call, error) {
	answer, reason = strings.TrimSpace(answer), strings.TrimSpace(reason)
	if answer == "" {
		return Call{}, errors.New("cal una resposta")
	}
	c, err := s.Get(id)
	if err != nil {
		return Call{}, err
	}
	if c.Kind == KindDecision && reason == "" {
		return Call{}, errors.New("una decisió necessita una raó en una línia")
	}
	return s.close(id, by, StateAnswered, answer, reason)
}

// Dismiss tanca una crida sense resposta (ja no cal).
func (s *Store) Dismiss(id, by string) (Call, error) {
	return s.close(id, by, StateDismissed, "", "")
}

// Wait espera que una crida es tanqui (respondre o descartar).
func (s *Store) Wait(ctx context.Context, id string, every time.Duration) (Call, error) {
	if every <= 0 {
		every = 2 * time.Second
	}
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		c, err := s.Get(id)
		if err != nil || c.State != StateOpen {
			return c, err
		}
		select {
		case <-ctx.Done():
			return c, ctx.Err()
		case <-t.C:
		}
	}
}

// Text és la crida en una frase per a una notificació.
func (c Call) Text() string {
	var b strings.Builder
	switch c.Kind {
	case KindDecision:
		b.WriteString("Cal que decideixis: ")
	case KindReview:
		b.WriteString("Cal que revisis: ")
	case KindMention:
		b.WriteString("T'han mencionat: ")
	default:
		b.WriteString("L'equip et pregunta: ")
	}
	b.WriteString(c.Why)
	for i, o := range c.Options {
		fmt.Fprintf(&b, "\n%d. %s", i+1, o.Label)
		if o.Tradeoff != "" {
			b.WriteString(" (" + o.Tradeoff + ")")
		}
	}
	if c.Link != "" {
		b.WriteString("\n" + c.Link)
	}
	return b.String()
}
