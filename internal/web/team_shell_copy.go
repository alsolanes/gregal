package web

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"gregal/internal/procs"
	"gregal/internal/shell"
	"gregal/internal/tools"
)

// Without bubblewrap permit a small, literal set of operations in os.Root.
// Running an actual command requires explicit one-shot user approval. The
// unattended reviewer cannot grant it, nor can a saved project permission.
func (b crewToolBoundary) shellInCopy(ctx context.Context, command string, timeout time.Duration) (string, []string, error) {
	command = shell.NormalitzaPathsWindows(command)
	if pat := tools.DeniedCommand(command); pat != "" {
		return "", nil, fmt.Errorf("ordre prohibida a la colla (%s)", pat)
	}
	// Ni les claus del Gregal ni les credencials de la persona: aquest shell no
	// està aïllat del disc, i a una colla ningú pot aprovar-ho.
	if classe, on, _ := tools.SecretsDeLOrdre(command, b.workspace); classe != tools.SecretCap {
		return "", nil, fmt.Errorf("NOT RUN: %s; a crew cannot ask for it: do without it or say what is missing", tools.MotiuSecret(classe, on))
	}
	home, _ := os.UserHomeDir()
	if r, risky := tools.Risky(command, b.workspace, home); risky {
		return "", nil, fmt.Errorf("NOT RUN: %s (%s) needs the user's approval and a crew cannot ask for it; do without it or say what is missing", r.Kind, r.What)
	}
	if plan, ok := copyPlan(command); ok {
		local, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		out, err := runCopyPlan(local, b.workspace, plan)
		return out, nil, err
	}
	if b.confirmHost == nil || !b.confirmHost(ctx, command, timeout) {
		return "", nil, errors.New("confined shell failed: NOT RUN. This computer has no isolated shell and the user has not approved this host command. Use file tools or report the missing check")
	}
	if err := ctx.Err(); err != nil {
		return "", nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	prog, args := shell.Argv(command)
	// procs.Run mata tot l'arbre en esgotar el temps: amb CommandContext, a
	// Windows el fill (un sleep, un cargo) mantenia la sortida oberta i
	// l'espera durava fins que acabava sol.
	cmd := exec.Command(prog, args...)
	cmd.Dir = b.workspace
	cmd.Env = crewShellEnv(os.Environ())
	var out limitedBuffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := procs.Run(ctx, cmd); err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return out.String(), nil, fmt.Errorf("shell timed out after %s (pass a larger timeout, up to 600 seconds, for a long build)", timeout)
		}
		return out.String(), nil, fmt.Errorf("shell failed: %w", err)
	}
	return out.String(), nil, nil
}

// crewShellEnv treu de l'entorn tot el que sembli una credencial.
func crewShellEnv(env []string) []string {
	out := make([]string, 0, len(env))
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		up := strings.ToUpper(name)
		if strings.Contains(up, "KEY") || strings.Contains(up, "TOKEN") || strings.Contains(up, "SECRET") ||
			strings.Contains(up, "PASSWORD") || strings.Contains(up, "PASSWD") || strings.Contains(up, "CREDENTIAL") ||
			strings.HasPrefix(up, "GREGAL_") || up == "GH_ENTERPRISE_TOKEN" {
			continue
		}
		out = append(out, kv)
	}
	return out
}

// crewShellConfined diu si aquesta màquina pot fer servir el shell aïllat.
func crewShellConfined() bool {
	if runtime.GOOS != "linux" {
		return false
	}
	_, err := exec.LookPath("bwrap")
	return err == nil
}
