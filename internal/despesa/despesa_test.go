package despesa

import (
	"errors"
	"testing"
	"time"

	"gregal/internal/config"
)

func TestCheckBlocksAtEachLimit(t *testing.T) {
	l := Open(t.TempDir())
	now := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	l.now = func() time.Time { return now }
	b := config.TeamBudget{DailyUSD: 5, PerRoleUSD: 2, PerGoalUSD: 3}
	if err := l.Check(b, "g1", "seguretat"); err != nil {
		t.Fatalf("empty ledger: %v", err)
	}
	_ = l.Charge("g1", "seguretat", 2)
	if err := l.Check(b, "g1", "seguretat"); !errors.Is(err, ErrBudget) {
		t.Fatalf("role limit: %v", err)
	}
	if err := l.Check(b, "g1", "estetica"); err != nil {
		t.Fatalf("another role still has budget: %v", err)
	}
	// L'objectiu compta tots els dies.
	now = now.Add(24 * time.Hour)
	_ = l.Charge("g1", "estetica", 1)
	if err := l.Check(b, "g1", "arquitectura"); !errors.Is(err, ErrBudget) {
		t.Fatalf("goal limit across days: %v", err)
	}
	_ = l.Charge("g2", "arquitectura", 4)
	if err := l.Check(b, "g3", "x"); !errors.Is(err, ErrBudget) {
		t.Fatalf("daily limit: %v", err)
	}
	if err := l.Check(config.TeamBudget{}, "g3", "x"); err != nil {
		t.Fatalf("no limits configured: %v", err)
	}
}

func TestStopSwitch(t *testing.T) {
	l := Open(t.TempDir())
	if err := l.Stop(true, "massa PR obertes"); err != nil {
		t.Fatal(err)
	}
	if err := l.Check(config.TeamBudget{}, "g", "r"); !errors.Is(err, ErrStopped) {
		t.Fatalf("stopped: %v", err)
	}
	_ = l.Stop(false, "")
	if err := l.Check(config.TeamBudget{}, "g", "r"); err != nil {
		t.Fatalf("resumed: %v", err)
	}
}
