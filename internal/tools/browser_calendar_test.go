package tools

import (
	"errors"
	"testing"
)

func TestCalendarGuard(t *testing.T) {
	for _, test := range []struct {
		status string
		ok     bool
	}{{"ok", true}, {"blocked", false}, {"locked", false}, {"invalid", false}, {"rejected", false}, {"unfocused", false}, {"", false}} {
		err := fillCalendar(true, func() (string, error) { return test.status, nil })
		if (err == nil) != test.ok || test.status == "blocked" && !errors.Is(err, ErrCredentialField) {
			t.Errorf("%q %v", test.status, err)
		}
	}
	if err := fillCalendar(false, func() (string, error) { t.Fatal("append attempted"); return "ok", nil }); err == nil {
		t.Fatal("allowed append")
	}
	if !axInteractive["Date"] || !axLeaf["Date"] || !axInteractive["DateTime"] || !axLeaf["DateTime"] || !axInteractive["InputTime"] || !axLeaf["InputTime"] {
		t.Fatal("picker fragments or absent ref")
	}
	if BrowserCallSegura(map[string]any{"action": "type", "target": "e3", "text": "2032-02-29"}) {
		t.Fatal("calendar input is an action")
	}
}
