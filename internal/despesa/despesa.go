// Package despesa porta el compte del que gasta l'equip i l'atura quan
// arriba al límit: el pressupost bloqueja, no avisa. També guarda
// l'interruptor que ho atura tot.
package despesa

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"gregal/internal/config"
)

// ErrBudget: s'ha arribat a un límit.
var ErrBudget = errors.New("pressupost exhaurit")

// ErrStopped: l'interruptor general és activat.
var ErrStopped = errors.New("l'equip està aturat")

// day és el que s'ha gastat un dia.
type day struct {
	Total float64            `json:"total"`
	Roles map[string]float64 `json:"roles,omitempty"`
	Goals map[string]float64 `json:"goals,omitempty"`
}

type state struct {
	Days    map[string]*day `json:"days"`
	Stopped bool            `json:"stopped,omitempty"`
	Why     string          `json:"why,omitempty"`
}

// keepDays és quants dies es guarden.
const keepDays = 31

// Ledger és el compte del que es gasta, en un fitxer JSON.
type Ledger struct {
	path string
	mu   sync.Mutex
	now  func() time.Time
}

// Open obre el compte del directori.
func Open(dir string) *Ledger {
	return &Ledger{path: filepath.Join(dir, "despesa-equip.json"), now: time.Now}
}

func (l *Ledger) load() (*state, error) {
	st := &state{Days: map[string]*day{}}
	raw, err := os.ReadFile(l.path)
	if errors.Is(err, os.ErrNotExist) {
		return st, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(raw, st); err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(l.path), err)
	}
	if st.Days == nil {
		st.Days = map[string]*day{}
	}
	return st, nil
}

func (l *Ledger) save(st *state) error {
	if len(st.Days) > keepDays {
		keys := make([]string, 0, len(st.Days))
		for k := range st.Days {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys[:len(keys)-keepDays] {
			delete(st.Days, k)
		}
	}
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(l.path), 0o700); err != nil {
		return err
	}
	tmp := l.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, l.path)
}

func (l *Ledger) today() string { return l.now().Format("2006-01-02") }

// Charge apunta una despesa d'avui.
func (l *Ledger) Charge(goal, role string, usd float64) error {
	if usd <= 0 {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	st, err := l.load()
	if err != nil {
		return err
	}
	d := st.Days[l.today()]
	if d == nil {
		d = &day{}
		st.Days[l.today()] = d
	}
	d.Total += usd
	if role != "" {
		if d.Roles == nil {
			d.Roles = map[string]float64{}
		}
		d.Roles[role] += usd
	}
	if goal != "" {
		if d.Goals == nil {
			d.Goals = map[string]float64{}
		}
		d.Goals[goal] += usd
	}
	return l.save(st)
}

// Spent és el que s'ha gastat avui: en total, en el rol i en l'objectiu.
// L'objectiu compta tots els dies (un objectiu pot durar més d'un dia).
func (l *Ledger) Spent(goal, role string) (total, byRole, byGoal float64, err error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	st, err := l.load()
	if err != nil {
		return 0, 0, 0, err
	}
	if d := st.Days[l.today()]; d != nil {
		total, byRole = d.Total, d.Roles[role]
	}
	for _, d := range st.Days {
		byGoal += d.Goals[goal]
	}
	return total, byRole, byGoal, nil
}

// Check diu si encara es pot gastar per a aquest objectiu i rol.
func (l *Ledger) Check(b config.TeamBudget, goal, role string) error {
	stopped, why, err := l.Stopped()
	if err != nil {
		return err
	}
	if stopped {
		if why != "" {
			return fmt.Errorf("%w: %s", ErrStopped, why)
		}
		return ErrStopped
	}
	total, byRole, byGoal, err := l.Spent(goal, role)
	if err != nil {
		return err
	}
	switch {
	case b.DailyUSD > 0 && total >= b.DailyUSD:
		return fmt.Errorf("%w: avui l'equip ja ha gastat %.2f $ de %.2f $", ErrBudget, total, b.DailyUSD)
	case b.PerRoleUSD > 0 && role != "" && byRole >= b.PerRoleUSD:
		return fmt.Errorf("%w: el rol %s ja ha gastat %.2f $ de %.2f $ avui", ErrBudget, role, byRole, b.PerRoleUSD)
	case b.PerGoalUSD > 0 && goal != "" && byGoal >= b.PerGoalUSD:
		return fmt.Errorf("%w: l'objectiu ja ha gastat %.2f $ de %.2f $", ErrBudget, byGoal, b.PerGoalUSD)
	}
	return nil
}

// Stop activa o desactiva l'interruptor general.
func (l *Ledger) Stop(on bool, why string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	st, err := l.load()
	if err != nil {
		return err
	}
	st.Stopped, st.Why = on, ""
	if on {
		st.Why = why
	}
	return l.save(st)
}

// Stopped diu si l'interruptor general és activat.
func (l *Ledger) Stopped() (bool, string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	st, err := l.load()
	if err != nil {
		return false, "", err
	}
	return st.Stopped, st.Why, nil
}
