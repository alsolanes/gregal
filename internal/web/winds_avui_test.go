package web

import (
	"testing"
	"time"
)

func TestAvuiQuietHoursWrapMidnight(t *testing.T) {
	at := func(h, m int) time.Time { return time.Date(2026, 11, 10, h, m, 0, 0, time.UTC) }
	for _, tc := range []struct {
		t    time.Time
		want bool
	}{{at(23, 0), true}, {at(7, 59), true}, {at(8, 0), false}, {at(13, 0), false}, {at(22, 0), true}} {
		if got := inQuietHours(tc.t, "22:00", "08:00"); got != tc.want {
			t.Fatalf("%s: got %v", tc.t.Format("15:04"), got)
		}
	}
	if inQuietHours(at(13, 0), "13:00", "13:00") {
		t.Fatal("an empty window is never quiet")
	}
}
