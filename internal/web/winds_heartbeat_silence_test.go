package web

import (
	"testing"
	"time"
)

// TestWindClampNext (F02): una data passada, massa propera o d'aquí a anys
// no pot fer córrer el cor en bucle ni deixar-lo mut indefinidament.
func TestWindClampNext(t *testing.T) {
	now := time.Date(2026, 11, 11, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name string
		at   time.Time
		ok   bool
		want time.Time
	}{
		{"sense NEXT", time.Time{}, false, now.Add(windNextDefault)},
		{"passat", now.Add(-48 * time.Hour), true, now.Add(windNextMin)},
		{"ara mateix", now, true, now.Add(windNextMin)},
		{"d'aquí a 5 min", now.Add(5 * time.Minute), true, now.Add(windNextMin)},
		{"raonable", now.Add(36 * time.Hour), true, now.Add(36 * time.Hour)},
		{"d'aquí a anys", now.AddDate(3, 0, 0), true, now.Add(windNextMax)},
	}
	for _, c := range cases {
		if got := windClampNext(c.at, c.ok, now); !got.Equal(c.want) {
			t.Errorf("%s: windClampNext = %v; want %v", c.name, got, c.want)
		}
	}
}
