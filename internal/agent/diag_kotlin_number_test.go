package agent

import (
	"encoding/json"
	"strings"
	"testing"
)

const numericDemo = `private fun advance(seconds: Double) {
    val hours = seconds * AMOUNT * speed
    opacity = (opacity - .04f * hours).coerceIn(0f, 1f)
}`

func TestKotlinClampInEdit(t *testing.T) {
	for _, src := range []string{
		numericDemo, strings.ReplaceAll(numericDemo, "\n", "\r\n"),
		strings.Replace(numericDemo, ".04f * hours", "seconds", 1),
		strings.Replace(numericDemo, ".04f * hours", "0.5 * rate", 1),
		strings.Replace(numericDemo, "seconds: Double", "p: Double, seconds: Double", 1),
	} {
		note := kotlinBoundsHint([]byte(src), []string{src})
		if !strings.Contains(note, "line 3") || !strings.Contains(note, "Double") || strings.Contains(note, "opacity") {
			t.Fatal(note, src)
		}
	}
	for _, src := range []string{
		"/*\n" + numericDemo + "\n*/",
		"val note=\"\"\"\n" + numericDemo + "\n\"\"\"",
		strings.Replace(numericDemo, "Double", "Float", 1),
		strings.Replace(numericDemo, "Double", "Double?", 1),
		strings.Replace(numericDemo, "seconds * AMOUNT", "seconds.toFloat() * AMOUNT", 1),
		strings.Replace(numericDemo, "hours).", "hours).toFloat().", 1),
		strings.Replace(numericDemo, "0f, 1f", "0.0, 1.0", 1),
		strings.Replace(numericDemo, "opacity =", "// opacity =", 1),
		strings.Replace(numericDemo, "hours).", "user.hours).", 1),
		strings.Replace(numericDemo, "opacity =", "}\nfun other(hours: Float){\nopacity =", 1),
		"val t = (1.0 * x).coerceIn(0f,1f)",
		strings.Repeat("x", 130<<10) + "\n" + numericDemo,
	} {
		if note := kotlinBoundsHint([]byte(src), []string{src}); note != "" {
			t.Error(src[:min(125, len(src))], note)
		}
	}
	if kotlinBoundsHint([]byte(numericDemo), []string{"seconds: Double"}) != "" {
		t.Error("stale")
	}
	if kotlinBoundsHint([]byte(numericDemo+"\n"+numericDemo), []string{numericDemo}) != "" {
		t.Error("ambiguous")
	}
}

func TestKotlinClampAttachedToRealEdit(t *testing.T) {
	old := getDiagMode()
	t.Cleanup(func() { SetDiagMode(old) })
	dir := t.TempDir()
	invoke := func(path string) string {
		t.Helper()
		arg, err := json.Marshal(map[string]string{"path": path, "content": numericDemo})
		if err != nil {
			t.Fatal(err)
		}
		note, _, err := ExecIn(t.Name(), dir, "write", string(arg))
		if err != nil {
			t.Fatal(err)
		}
		return note
	}
	SetDiagMode("full")
	if !strings.Contains(invoke("frame.kt"), "[diagnòstic] Kotlin line 3") {
		t.Error("missing note")
	}
	SetDiagMode("syntax")
	if strings.Contains(invoke("frame.kts"), "Float bounds") {
		t.Error("not a syntax error")
	}
}
