package agent

import (
	"encoding/json"
	"strings"
	"testing"
)

const sampleClock = `data class Simulation(val clockMinutes: Float = 400f)
fun advance(s: Simulation, gameMinutes: Float): Simulation {
    return s.copy(
        clockMinutes = s.clockMinutes + gameMinutes,
    )
}`
const sampleTick = `class Controller {
    fun tick() {
        val elapsed = readTimer()
        if (elapsed <= 0L) return
        val updated = advance(elapsed)
        GameSerializer.save(context, updated)
    }
}`

func TestKotlinClockPrecision(t *testing.T) {
	var elapsed float32 = 43200
	for range 12000 {
		elapsed += 0.05
	}
	if elapsed-43200 != 609.375 {
		t.Fatal(elapsed)
	}
	for _, src := range []string{sampleClock, strings.ReplaceAll(sampleClock, "\n", "\r\n"), "var totalSeconds: Float = 0f\ntotalSeconds += deltaSeconds", "var simTime: Float = 4f\nthis.simTime += dt"} {
		hint := kotlinLoopHint([]byte(src), []string{src})
		if !strings.Contains(hint, "609.375") || strings.Contains(hint, "clockMinutes") {
			t.Fatal(hint, src)
		}
	}
	for _, src := range []string{
		"/*\n" + sampleClock + "\n*/",
		"val doc=\"\"\"\n" + sampleClock + "\n\"\"\"",
		strings.ReplaceAll(sampleClock, "Float", "Double"),
		strings.ReplaceAll(sampleClock, "clockMinutes", "screenHeight"),
		strings.ReplaceAll(sampleClock, "s.clockMinutes", "s.offset"),
		strings.ReplaceAll(sampleClock, "s.clockMinutes + gameMinutes", "(s.clockMinutes + gameMinutes) % 1440f"),
		strings.ReplaceAll(sampleClock, "s.clockMinutes + gameMinutes", "s.clockMinutes + gameMinutes.roundToInt()"),
		strings.ReplaceAll(sampleClock, "s.clockMinutes + gameMinutes", "s.clockMinutes + errorCompensated"),
		strings.ReplaceAll(sampleClock, "clockMinutes =", "// clockMinutes ="),
		strings.Repeat("x", 130<<10) + "\n" + sampleClock,
	} {
		if hint := kotlinLoopHint([]byte(src), []string{src}); hint != "" {
			t.Error(src[:min(120, len(src))], hint)
		}
	}
	if kotlinLoopHint([]byte(sampleClock), []string{"val clockMinutes: Float"}) != "" {
		t.Fatal("unmodified increment")
	}
}

func TestKotlinTickSave(t *testing.T) {
	for _, src := range []string{
		sampleTick, strings.ReplaceAll(sampleTick, "\n", "\r\n"),
		"fun doFrame(frameTimeNanos: Long) {\n saveGame(model)\n}",
		"override fun onFrame() {\n stateStore.persist(snapshot)\n}",
	} {
		hint := kotlinLoopHint([]byte(src), []string{src})
		if !strings.Contains(hint, "update loop") || strings.Contains(hint, "GameSerializer") {
			t.Error(src, hint)
		}
	}
	for _, src := range []string{
		strings.Replace(sampleTick, "tick()", "onStop()", 1),
		strings.Replace(sampleTick, "GameSerializer.save", "if (changes) GameSerializer.save", 1),
		strings.Replace(sampleTick, "GameSerializer.save", "if (changes)\n        GameSerializer.save", 1),
		strings.Replace(sampleTick, "GameSerializer.save", "if (cooldown > 0) return\n        GameSerializer.save", 1),
		strings.Replace(sampleTick, "GameSerializer.save", "}\n    fun onPause() {\n        GameSerializer.save", 1),
		strings.Replace(sampleTick, "GameSerializer.save", "canvas.save", 1),
		strings.Replace(sampleTick, "GameSerializer.save", "// GameSerializer.save", 1),
		"val note=\"\"\"\n" + sampleTick + "\n\"\"\"",
		"/*\n" + sampleTick + "\n*/",
	} {
		if s := kotlinLoopHint([]byte(src), []string{src}); s != "" {
			t.Error(src, s)
		}
	}
	if kotlinLoopHint([]byte(sampleTick), []string{"val elapsed = readTimer()"}) != "" {
		t.Fatal("unmodified save")
	}
}

func TestKotlinTickOnWrite(t *testing.T) {
	old := getDiagMode()
	t.Cleanup(func() { SetDiagMode(old) })
	dir := t.TempDir()
	invoke := func(file, content, mode string) string {
		t.Helper()
		SetDiagMode(mode)
		arg, err := json.Marshal(map[string]string{"path": file, "content": content})
		if err != nil {
			t.Fatal(err)
		}
		result, _, err := ExecIn(t.Name(), dir, "write", string(arg))
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	if !strings.Contains(invoke("update.kt", sampleTick, "full"), "[diagnòstic] Kotlin line 6") {
		t.Fatal("missed save")
	}
	if !strings.Contains(invoke("clock.kt", sampleClock, "full"), "Kotlin line 4") {
		t.Fatal("missed clock")
	}
	if strings.Contains(invoke("plain.kt", sampleTick, "syntax"), "update loop") {
		t.Fatal("not a syntax error")
	}
}
