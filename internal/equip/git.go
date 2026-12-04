package equip

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"gregal/internal/shell"
)

// Operacions de git de l'equip. Cada objectiu té la seva branca
// (gregal/eq-<id>) i un worktree d'integració; cada lot, una branca
// gregal/eq-<id>-<rol> i el seu worktree. Els worktrees viuen a
// .gregal/worktrees, que git ja ignora (internal/tools/worktree.go).

// AgentTrailer marca els commits que fa l'equip (el mapa de teoria els
// distingeix dels de la persona).
const AgentTrailer = "Co-Authored-By: Gregal <noreply@gregal.invalid>"

func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_EDITOR=true")
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	text := strings.TrimSpace(out.String())
	if err != nil {
		return text, fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, clip(text, 400))
	}
	return text, nil
}

// RepoRoot és l'arrel del repo principal (no la d'un worktree).
func RepoRoot(dir string) (string, error) {
	common, err := git(dir, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return "", err
	}
	return filepath.Dir(filepath.Clean(common)), nil
}

func goalBranch(id string) string      { return "gregal/eq-" + id }
func lotBranch(id, role string) string { return "gregal/eq-" + id + "-" + role }
func worktreePath(root, name string) string {
	return filepath.Join(root, ".gregal", "worktrees", name)
}

func branchExists(root, branch string) bool {
	_, err := git(root, "rev-parse", "-q", "--verify", "refs/heads/"+branch)
	return err == nil
}

// ensureWorktree deixa una branca en un worktree: la crea des de from si cal.
func ensureWorktree(root, path, branch, from string) error {
	if _, err := os.Stat(filepath.Join(path, ".git")); err == nil {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	excludeWorktrees(root)
	if branchExists(root, branch) {
		_, err := git(root, "worktree", "add", path, branch)
		return err
	}
	_, err := git(root, "worktree", "add", "-b", branch, path, from)
	return err
}

// excludeWorktrees afegeix els worktrees i l'estat de l'equip al
// .git/info/exclude, perquè no apareguin com a canvis del repo.
func excludeWorktrees(root string) {
	p := filepath.Join(root, ".git", "info", "exclude")
	raw, _ := os.ReadFile(p)
	var add string
	for _, l := range []string{".gregal/worktrees/", ".gregal/equip/"} {
		if !strings.Contains(string(raw), l) {
			add += l + "\n"
		}
	}
	if add == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()
	if len(raw) > 0 && !bytes.HasSuffix(raw, []byte("\n")) {
		_, _ = f.WriteString("\n")
	}
	_, _ = f.WriteString(add)
}

// commitAll fa un commit amb tot el que hi ha al worktree. false = res a desar.
func commitAll(dir, msg string) (bool, error) {
	if _, err := git(dir, "add", "-A"); err != nil {
		return false, err
	}
	if out, _ := git(dir, "status", "--porcelain"); strings.TrimSpace(out) == "" {
		return false, nil
	}
	_, err := git(dir, "-c", "user.name=Gregal", "-c", "user.email=noreply@gregal.invalid",
		"commit", "-q", "--no-verify", "-m", msg+"\n\n"+AgentTrailer)
	return err == nil, err
}

// diffSince és el diff de la branca respecte de base, retallat.
func diffSince(dir, base string, max int) string {
	out, err := git(dir, "diff", "--no-color", base+"...HEAD")
	if err != nil {
		return ""
	}
	return clip(out, max)
}

// revertOutside desfà els fitxers de fora de la zona: tornen a com eren a
// base (o s'esborren si són nous). Torna els que ha desfet.
// Mira també el que encara no té commit (l'agent no en fa).
func revertOutside(dir, base string, zone []string) ([]string, error) {
	mb, err := git(dir, "merge-base", base, "HEAD")
	if err != nil {
		return nil, err
	}
	if _, err := git(dir, "add", "-A"); err != nil {
		return nil, err
	}
	out, err := git(dir, "diff", "--cached", "--name-only", "--no-renames", mb)
	if err != nil {
		return nil, err
	}
	var undone []string
	for _, f := range strings.Split(out, "\n") {
		if f = strings.TrimSpace(f); f == "" || InZone(f, zone) {
			continue
		}
		if _, err := git(dir, "cat-file", "-e", mb+":"+f); err == nil {
			if _, err := git(dir, "checkout", mb, "--", f); err != nil {
				return undone, err
			}
		} else if _, err := git(dir, "rm", "-q", "-f", "--", f); err != nil {
			return undone, err
		}
		undone = append(undone, f)
	}
	return undone, nil
}

// mergeInto fusiona from a la branca del worktree. Si hi ha conflicte
// l'avorta i torna els fitxers en conflicte.
func mergeInto(dir, from, msg string) (conflicts []string, err error) {
	_, err = git(dir, "-c", "user.name=Gregal", "-c", "user.email=noreply@gregal.invalid",
		"merge", "--no-ff", "--no-edit", "-m", msg+"\n\n"+AgentTrailer, from)
	if err == nil {
		return nil, nil
	}
	out, _ := git(dir, "diff", "--name-only", "--diff-filter=U")
	for _, l := range strings.Split(out, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			conflicts = append(conflicts, l)
		}
	}
	_, _ = git(dir, "merge", "--abort")
	if len(conflicts) == 0 {
		return nil, err
	}
	return conflicts, nil
}

// syncFromGoal porta la feina integrada al worktree d'un lot. Amb conflicte
// la fusió queda a mitges perquè el cap de rol la resolgui.
func syncFromGoal(dir, goal string) ([]string, error) {
	_, err := git(dir, "-c", "user.name=Gregal", "-c", "user.email=noreply@gregal.invalid",
		"merge", "--no-edit", "-m", "integra la feina de l'equip\n\n"+AgentTrailer, goal)
	if err == nil {
		return nil, nil
	}
	out, _ := git(dir, "diff", "--name-only", "--diff-filter=U")
	var conflicts []string
	for _, l := range strings.Split(out, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			conflicts = append(conflicts, l)
		}
	}
	if len(conflicts) == 0 {
		return nil, err
	}
	return conflicts, nil
}

// runCheck executa una comprovació al worktree d'integració.
func runCheck(ctx context.Context, dir, command string, limit time.Duration) (bool, string) {
	if limit <= 0 {
		limit = 10 * time.Minute
	}
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	name, args := shell.Argv(command)
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = shell.ChildEnv()
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	text := shell.DecodeOutput(out.Bytes())
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return false, "temps esgotat\n" + tail(text, 3000)
	}
	return err == nil, tail(text, 3000)
}

func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "\n…"
	}
	return s
}

func tail(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return "…\n" + string(r[len(r)-n:])
	}
	return s
}
