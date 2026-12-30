package tools

import (
	"context"
	"testing"
	"time"
)

func TestCommandExitReportsProcessStatusOnly(t *testing.T) {
	for _, tc := range []struct {
		cmd  string
		want int
	}{
		{"echo ERROR", 0},
		{"echo success; exit 7", 7},
	} {
		var got []int
		ctx := WithCommandExit(context.Background(), func(code int) { got = append(got, code) })
		output, err := BashCtx(ctx, t.TempDir(), tc.cmd, 10*time.Second)
		if len(got) != 1 || got[0] != tc.want || (err != nil) != (tc.want != 0) {
			t.Fatalf("%q: exits %v, output %q, err %v", tc.cmd, got, output, err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	ctx = WithCommandExit(ctx, func(code int) { t.Errorf("cancelled command reported exit %d", code) })
	if _, err := BashCtx(ctx, t.TempDir(), "echo ok", time.Second); err == nil {
		t.Fatal("command unexpectedly ran")
	}
}
