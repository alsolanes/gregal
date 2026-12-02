package agent

// Peces compartides del mode autònom. El loop principal continua sent el
// mateix per no duplicar permisos, compactació ni recuperació d'errors; aquí
// només hi ha els límits i els checkpoints que fan possible una tasca llarga.

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/tools"
	"gregal/internal/verify"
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

// AutonomousReview fa una revisió curta i independent del context recent i
// del diff. Si no hi ha un rol reviewer configurat, la revisió es considera
// omesa i la feina pot continuar: el gate mecànic continua tenint prioritat.
func AutonomousReview(ctx context.Context, client *llm.Client, cfg *config.Config, transcript, diff string) (verify.Verdict, string, error) {
	if client == nil || cfg == nil {
		return verify.Verdict{Approved: true, Summary: "revisió omesa"}, "", nil
	}
	a := cfg.AutonomousConfig()
	roleName := a.ReviewerRole
	r, ok := cfg.Roles[roleName]
	if !ok || strings.TrimSpace(r.Provider) == "" || strings.TrimSpace(r.Model) == "" {
		return verify.Verdict{Approved: true, Summary: "revisió omesa (sense rol reviewer)"}, "", nil
	}
	p, ok := cfg.Providers[r.Provider]
	if !ok {
		return verify.Verdict{}, "", fmt.Errorf("revisor: provider desconegut: %s", r.Provider)
	}
	return verify.Run(ctx, client, p, r, transcript, diff, cfg.Lang())
}

// RenderCheckpoint converteix les dades del checkpoint en una nota curta que
// es pot afegir a l'historial sense omplir-lo amb sortides senceres.
func RenderCheckpoint(checks []AutonomousCheck, verdict string) string {
	var b strings.Builder
	b.WriteString("AUTONOMOUS CHECKPOINT:\n")
	if len(checks) == 0 {
		b.WriteString("- no checks configured\n")
	}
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
	if verdict != "" {
		b.WriteString("- review: " + verdict + "\n")
	}
	b.WriteString("Continue with the next milestone; if a check fails, fix it before considering the task done.")
	return b.String()
}

// AutonomousDiff és una versió retallada del diff per al revisor de
// checkpoints. El revisor final continua rebent el diff complet.
func AutonomousDiff(dir string) string {
	return AutonomousDiffSince(dir, tools.GitBase{})
}

// AutonomousDiffSince és AutonomousDiff des de la base del torn: només el
// que ha fet aquest torn, no la feina sense commit que ja hi havia.
func AutonomousDiffSince(dir string, base tools.GitBase) string {
	d := tools.GitDiffSince(dir, base)
	if len([]rune(d)) <= 12000 {
		return d
	}
	r := []rune(d)
	return string(r[:12000]) + "\n…(diff truncated at the checkpoint)"
}

// CheckpointReviewer és el que el revisor de checkpoints recorda d'un torn:
// d'on parteix (perquè el diff no barregi la feina d'una altra sessió en el
// mateix directori) i l'últim diff revisat (perquè no repeteixi la mateixa
// queixa sobre un diff que no ha canviat).
type CheckpointReviewer struct {
	dir      string
	base     tools.GitBase
	reviewed string
}

// NewCheckpointReviewer pren la base en arrencar el torn autònom.
func NewCheckpointReviewer(dir string) *CheckpointReviewer {
	return &CheckpointReviewer{dir: dir, base: tools.GitSnapshot(dir)}
}

// Diff torna el diff del torn i si cal revisar-lo: no si és buit ni si és
// el mateix que ja es va revisar.
func (c *CheckpointReviewer) Diff() (string, bool) {
	if c == nil {
		return "", false
	}
	d := AutonomousDiffSince(c.dir, c.base)
	if strings.TrimSpace(d) == "" || d == c.reviewed {
		return d, false
	}
	c.reviewed = d
	return d, true
}

// AutonomousTranscript retorna només els missatges textuals recents, sense
// abocar totes les sortides d'eines al prompt del revisor.
func AutonomousTranscript(hist []llm.Message) string {
	var rows []string
	for i := len(hist) - 1; i >= 0 && len(rows) < 8; i-- {
		m := hist[i]
		if (m.Role != "user" && m.Role != "assistant") || strings.TrimSpace(m.Content) == "" {
			continue
		}
		rows = append(rows, strings.TrimSpace(m.Role+": "+m.Content))
	}
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	// Sense les sortides de les comprovacions, el revisor no veia mai que
	// l'agent havia passat els tests i ho tornava a demanar a cada checkpoint.
	if checks := recentChecks(hist, 4); checks != "" {
		rows = append(rows, "Verification commands the agent ran (most recent last):\n"+checks)
	}
	return strings.Join(rows, "\n\n")
}

// recentChecks torna les últimes n comprovacions (go test, npm test…) que
// l'agent ha corregut, amb la cua de la sortida de cadascuna.
func recentChecks(hist []llm.Message, n int) string {
	outputs := map[string]string{}
	for _, m := range hist {
		if m.Role == "tool" && m.ToolCallID != "" {
			outputs[m.ToolCallID] = m.Content
		}
	}
	var rows []string
	for i := len(hist) - 1; i >= 0 && len(rows) < n; i-- {
		calls := hist[i].ToolCalls
		for j := len(calls) - 1; j >= 0 && len(rows) < n; j-- {
			c := calls[j]
			if c.Function.Name != "bash" || !esComprovacioCrida(c) {
				continue
			}
			if out, ok := outputs[c.ID]; ok {
				rows = append(rows, "$ "+checkCommand(c)+"\n"+tailRunes(strings.TrimSpace(out), 600))
			}
		}
	}
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	return strings.Join(rows, "\n\n")
}

func checkCommand(c llm.ToolCall) string {
	var a struct {
		Command string `json:"command"`
	}
	_ = json.Unmarshal([]byte(c.Function.Arguments), &a)
	return strings.TrimSpace(a.Command)
}

func tailRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return "…" + string(r[len(r)-n:])
}

// AutonomousCost calcula el cost estimat del context actual si hi ha preus
// declarats per al provider/model. Retorna known=false per a models locals o
// sense preu, de manera que no inventa cap import.
func AutonomousCost(hist []llm.Message, provider, model string) (cost float64, known bool) {
	_, _, cost, known = HistCost(hist, provider, model)
	return cost, known
}
