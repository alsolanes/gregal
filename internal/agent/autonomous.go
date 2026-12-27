package agent

// Peces compartides del mode autònom. El loop principal continua sent el
// mateix per no duplicar permisos, compactació ni recuperació d'errors; aquí
// només hi ha els límits i els checkpoints que fan possible una tasca llarga.

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"gregal/internal/llm"
	"gregal/internal/tools"
)

// AutonomousCheck executa una comprovació declarada al contracte.
type AutonomousCheck struct {
	Command string `json:"command"`
	Code    int    `json:"code"`
	Output  string `json:"output,omitempty"`
}

// RunAutonomousCheck corre una comanda amb el mateix shell i entorn que el
// gate --verify. És exportada perquè TUI, web i headless comparteixin el
// comportament de verificació.
func RunAutonomousCheck(ctx context.Context, workdir, command string) AutonomousCheck {
	code, output := execVerificacio(ctx, workdir, command)
	return AutonomousCheck{Command: command, Code: code, Output: output}
}

// RunAutonomousChecks corre totes les comprovacions en ordre i s'atura en la
// primera fallada: la sortida serveix de guia per a la iteració següent.
func RunAutonomousChecks(ctx context.Context, workdir string, commands []string) []AutonomousCheck {
	var out []AutonomousCheck
	for _, command := range commands {
		if strings.TrimSpace(command) == "" {
			continue
		}
		check := RunAutonomousCheck(ctx, workdir, command)
		out = append(out, check)
		if check.Code != 0 {
			break
		}
	}
	return out
}

// RenderCheckpoint converteix les dades del checkpoint en una nota curta que
// es pot afegir a l'historial sense omplir-lo amb sortides senceres.
func RenderCheckpoint(checks []AutonomousCheck) string {
	var b strings.Builder
	b.WriteString("AUTONOMOUS CHECKPOINT:\n")
	for _, c := range checks {
		status := "PASS"
		if c.Code != 0 {
			status = fmt.Sprintf("FAIL (exit code %d)", c.Code)
		}
		fmt.Fprintf(&b, "- %s: %s", c.Command, status)
		if strings.TrimSpace(c.Output) != "" {
			b.WriteString("\n  " + strings.TrimSpace(c.Output))
		}
		b.WriteByte('\n')
	}
	b.WriteString("Continue with the next milestone; if a check fails, fix it before considering the task done.")
	return b.String()
}

// AutonomousDiff és una versió retallada del diff del workspace, per a
// l'evidència dels verificadors i les apostes.
func AutonomousDiff(dir string) string {
	d := tools.GitDiffSince(dir, tools.GitBase{})
	if len([]rune(d)) <= 12000 {
		return d
	}
	r := []rune(d)
	return string(r[:12000]) + "\n…(diff truncated at the checkpoint)"
}

func checkCommand(c llm.ToolCall) string {
	var a struct {
		Command string `json:"command"`
	}
	_ = json.Unmarshal([]byte(c.Function.Arguments), &a)
	return strings.TrimSpace(a.Command)
}

// AutonomousCost calcula el cost estimat del context actual si hi ha preus
// declarats per al provider/model. Retorna known=false per a models locals o
// sense preu, de manera que no inventa cap import.
func AutonomousCost(hist []llm.Message, provider, model string) (cost float64, known bool) {
	_, _, cost, known = HistCost(hist, provider, model)
	return cost, known
}
