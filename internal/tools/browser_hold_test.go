package tools

import (
	"strings"
	"testing"
)

// Mantenir una tecla: la captura es fa entre que baixa i que puja.
func TestBrowserPressHoldsAndCapturesWhileDown(t *testing.T) {
	f := ambNavegadorFals(t)
	if _, _, err := BrowserAction(t.Context(), "open", map[string]any{"url": "http://exemple.cat/"}); err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	abans := len(f.calls)
	f.mu.Unlock()
	out, imgs, err := BrowserAction(t.Context(), "press", map[string]any{"key": "ArrowRight", "seconds": 0.05})
	if err != nil || len(imgs) != 1 || !strings.Contains(out, "held ArrowRight") {
		t.Fatalf("press: %v %d %q", err, len(imgs), out)
	}
	f.mu.Lock()
	calls := strings.Join(f.calls[abans:], ",")
	f.mu.Unlock()
	baixa := strings.Index(calls, "Input.dispatchKeyEvent")
	foto := strings.Index(calls, "Page.captureScreenshot")
	puja := strings.LastIndex(calls, "Input.dispatchKeyEvent")
	if baixa >= foto || foto >= puja {
		t.Fatalf("la captura no és amb la tecla premuda: %s", calls)
	}
	if out, imgs, err = BrowserAction(t.Context(), "press", map[string]any{"key": "Enter"}); err != nil || len(imgs) != 0 || !strings.Contains(out, "pressed Enter") {
		t.Fatalf("toc: %v %d %q", err, len(imgs), out)
	}
}
