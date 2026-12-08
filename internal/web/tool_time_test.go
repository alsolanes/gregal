package web

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestToolTimeIsSplitByToolAndBrowserAction(t *testing.T) {
	var lt loopTemps
	lt.addEina(toolTimeKey("browser", `{"action":"screenshot","mobile":true}`), 4*time.Second)
	lt.addEina(toolTimeKey("browser", `{"action":"screenshot"}`), 2*time.Second)
	lt.addEina(toolTimeKey("bash", `{"command":"npm test"}`), 3*time.Second)
	lt.addEina(toolTimeKey("browser", `{"action":"type the password hunter2"}`), time.Second)
	tt := tempsTorn{passos: 3, eines: lt.eines, perEina: lt.perEina}
	if got := tt.perEina["browser.screenshot"]; got != 6*time.Second {
		t.Fatalf("browser.screenshot = %v", got)
	}
	if _, leaked := tt.perEina["browser.type the password hunter2"]; leaked {
		t.Fatal("free text from the arguments went into the key")
	}
	s := tt.String()
	if !strings.Contains(s, "(browser.screenshot 6.0s, bash 3.0s, browser 1.0s)") {
		t.Fatalf("String() = %q", s)
	}
}

func TestScreenshotBudgetNudgesAfterThreeShots(t *testing.T) {
	b := &shotBudget{}
	run := b.wrap(func(_ context.Context, name, _ string) (string, []string, error) {
		if name == "browser" {
			return "captura", []string{"data:image/jpeg;base64,AA"}, nil
		}
		return "fet", nil, nil
	})
	for i := 1; i <= 4; i++ {
		out, _, _ := run(context.Background(), "browser", `{"action":"screenshot"}`)
		nudged := strings.Contains(out, "already seen the page")
		if nudged != (i > shotBudgetFree) {
			t.Fatalf("captura %d: avís=%v (%q)", i, nudged, out)
		}
		if i == 4 && !strings.Contains(out, "Screenshot 4") {
			t.Fatalf("l'avís ha de dir quantes en porta: %q", out)
		}
	}
	if out, _, _ := run(context.Background(), "read", `{}`); out != "fet" {
		t.Fatalf("les altres eines no es toquen: %q", out)
	}
}

func TestBrowserBudgetNudgesAfterSixCalls(t *testing.T) {
	b := &shotBudget{}
	run := b.wrap(func(_ context.Context, _, _ string) (string, []string, error) {
		return "fet", nil, nil
	})
	for i := 1; i <= browserBudgetFree+1; i++ {
		out, _, _ := run(context.Background(), "browser", `{"action":"click"}`)
		nudged := strings.Contains(out, "tested enough")
		if nudged != (i > browserBudgetFree) {
			t.Fatalf("crida %d: avís=%v (%q)", i, nudged, out)
		}
	}
}
