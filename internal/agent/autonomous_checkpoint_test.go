package agent

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/llm"
)

// El revisor dels checkpoints veu les comprovacions que l'agent ha corregut:
// sense elles, a l'execució 551 va demanar «evidència de go test» cinc cops.
func TestAutonomousTranscriptPortaLesComprovacions(t *testing.T) {
	call := func(id, cmd string) llm.ToolCall {
		c := llm.ToolCall{ID: id}
		c.Function.Name = "bash"
		c.Function.Arguments = `{"command":"` + cmd + `"}`
		return c
	}
	hist := []llm.Message{
		{Role: "user", Content: "arregla-ho"},
		{Role: "assistant", ToolCalls: []llm.ToolCall{call("1", "cat motor.go"), call("2", "go test ./internal/web")}},
		{Role: "tool", ToolCallID: "1", Content: "package web"},
		{Role: "tool", ToolCallID: "2", Content: "ok  \tgregal/internal/web\t0.3s"},
		{Role: "assistant", Content: "fet"},
	}
	got := AutonomousTranscript(hist)
	if !strings.Contains(got, "$ go test ./internal/web") || !strings.Contains(got, "ok  \tgregal/internal/web") {
		t.Fatalf("hi falta la comprovació:\n%s", got)
	}
	if strings.Contains(got, "cat motor.go") {
		t.Fatalf("una lectura no és una comprovació:\n%s", got)
	}
}

// El revisor només veu el que ha fet el torn i no torna a revisar un diff
// que no ha canviat.
func TestCheckpointDiffNomesElTornISenseRepetir(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) {
		c := exec.Command("git", append([]string{"-C", dir, "-c", "user.email=t@t", "-c", "user.name=t"}, args...)...)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q")
	write("tui.go", "package tui\n")
	write("web.go", "package web\n")
	git("add", ".")
	git("commit", "-qm", "inici")
	write("tui.go", "package tui\n\n// una altra sessió\n")

	torn := NouTorn(OpcionsTorn{Mode: ModeAutonomous, Workspace: dir})
	if _, nou := torn.CheckpointDiff(dir); nou {
		t.Fatal("sense feina del torn no hi ha res a revisar")
	}
	write("web.go", "package web\n\n// el torn\n")
	d, nou := torn.CheckpointDiff(dir)
	if !nou || !strings.Contains(d, "// el torn") || strings.Contains(d, "una altra sessió") {
		t.Fatalf("nou=%v diff:\n%s", nou, d)
	}
	if _, nou := torn.CheckpointDiff(dir); nou {
		t.Fatal("el mateix diff no s'ha de tornar a revisar")
	}
}
