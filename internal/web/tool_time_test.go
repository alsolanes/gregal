package web

import (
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
