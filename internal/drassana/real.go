package drassana

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"gregal/internal/agent"
	"gregal/internal/tools"
)

// Les implementacions de debò: git i gh executats sense shell, amb
// arguments tancats. Cap camí passa --force, i el push només accepta les
// branques del conductor (gregal/drassana-*).

// BranchPrefix és el prefix de les branques que el conductor pot empènyer.
const BranchPrefix = "gregal/drassana-"

// ExecGit és Git sobre el binari git.
type ExecGit struct{}

func runGit(ctx context.Context, dir string, args ...string) (string, error) {
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 5*time.Minute)
		defer cancel()
	}
	c := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
	c.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	out, err := c.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("git %s: %s: %w", strings.Join(args, " "), strings.TrimSpace(string(out)), err)
	}
	return strings.TrimSpace(string(out)), nil
}

func (ExecGit) EnsureBase(ctx context.Context, root, base, from string) error {
	if base == from {
		return nil
	}
	out, err := runGit(ctx, root, "ls-remote", "--heads", "origin", base)
	if err != nil {
		return err
	}
	if strings.Contains(out, "refs/heads/"+base) {
		return nil
	}
	if _, err := runGit(ctx, root, "fetch", "--quiet", "origin", from); err != nil {
		return err
	}
	// Una branca nova al remot, des de la de partida: mai sobre una que hi és.
	_, err = runGit(ctx, root, "push", "origin", "refs/remotes/origin/"+from+":refs/heads/"+base)
	return err
}

func (ExecGit) Fetch(ctx context.Context, root, base string) (string, error) {
	if _, err := runGit(ctx, root, "fetch", "--quiet", "origin", base); err != nil {
		return "", err
	}
	return runGit(ctx, root, "rev-parse", "refs/remotes/origin/"+base)
}

func (ExecGit) Worktree(ctx context.Context, root, name, sha string, detached bool) (string, string, error) {
	wt, err := tools.WorktreeCreateAt(root, name, sha, detached)
	if err != nil {
		return "", "", err
	}
	if detached && wt.Head != sha {
		// L'explorador reutilitza el seu worktree: el porta al commit nou.
		if _, err := runGit(ctx, wt.Path, "checkout", "--quiet", "--detach", sha); err != nil {
			return "", "", err
		}
	}
	return wt.Path, wt.Branch, nil
}

func (ExecGit) RemoveWorktree(ctx context.Context, root, name string) error {
	_, err := tools.WorktreeRemove(root, name, false)
	return err
}

func (ExecGit) Diff(ctx context.Context, dir, baseSHA string) (DiffInfo, error) {
	var info DiffInfo
	// --no-renames: un fitxer mogut surt amb els dos camins sencers. Amb la
	// detecció de canvis de nom, numstat escrivia «{a => .github/workflows}/x.yml»
	// i el camí protegit no casava. -z: els camins tal qual, sense cometes.
	out, err := runGit(ctx, dir, "diff", "--numstat", "--no-renames", "-z", baseSHA)
	if err != nil {
		return info, err
	}
	for _, l := range strings.Split(out, "\x00") {
		f := strings.SplitN(strings.TrimLeft(l, "\r\n"), "\t", 3)
		if len(f) < 3 {
			continue
		}
		a, _ := strconv.Atoi(f[0])
		d, _ := strconv.Atoi(f[1])
		info.Added += a
		info.Deleted += d
		info.Files = append(info.Files, filepath.ToSlash(f[2]))
	}
	nous, err := runGit(ctx, dir, "ls-files", "-z", "--others", "--exclude-standard")
	if err != nil {
		return info, err
	}
	for _, f := range strings.Split(nous, "\x00") {
		if f = strings.TrimSpace(f); f == "" {
			continue
		}
		info.Files = append(info.Files, filepath.ToSlash(f))
		if raw, err := os.ReadFile(filepath.Join(dir, f)); err == nil {
			info.Added += bytes.Count(raw, []byte("\n")) + 1
		}
	}
	return info, nil
}

func (ExecGit) CommitAll(ctx context.Context, dir, msg string) (bool, error) {
	if _, err := runGit(ctx, dir, "add", "-A"); err != nil {
		return false, err
	}
	if _, err := runGit(ctx, dir, "diff", "--cached", "--quiet"); err == nil {
		return false, nil // res a fer
	}
	_, err := runGit(ctx, dir, "commit", "--quiet", "-m", msg)
	return err == nil, err
}

func (ExecGit) Head(ctx context.Context, dir string) (string, error) {
	return runGit(ctx, dir, "rev-parse", "HEAD")
}

func (ExecGit) Push(ctx context.Context, dir, branch string) error {
	if !strings.HasPrefix(branch, BranchPrefix) {
		return fmt.Errorf("refusing to push %q: only %s* branches are pushed", branch, BranchPrefix)
	}
	_, err := runGit(ctx, dir, "push", "--quiet", "-u", "origin", branch+":refs/heads/"+branch)
	return err
}

func (ExecGit) MergeBase(ctx context.Context, dir, base string) (bool, string, error) {
	if _, err := runGit(ctx, dir, "fetch", "--quiet", "origin", base); err != nil {
		return false, "", err
	}
	// Es fusiona un commit fix, el que es torna: la referència remota la pot
	// moure un altre fetch mentrestant.
	sha, err := runGit(ctx, dir, "rev-parse", "--verify", "refs/remotes/origin/"+base+"^{commit}")
	if err != nil {
		return false, "", err
	}
	if _, err := runGit(ctx, dir, "merge", "--no-edit", "--quiet", "-m", "Merge "+base+" into "+filepath.Base(dir), sha); err != nil {
		conflicts, _ := runGit(ctx, dir, "diff", "--name-only", "--diff-filter=U")
		_, _ = runGit(ctx, dir, "merge", "--abort")
		if strings.TrimSpace(conflicts) != "" {
			return false, "", nil
		}
		return false, "", err
	}
	return true, sha, nil
}

// ExecGitHub és GitHub sobre la CLI gh, al directori del repo.
type ExecGitHub struct {
	labels sync.Map // root → true quan ja s'han creat
}

// GHRun és injectable per als tests de l'adaptador.
var GHRun = func(ctx context.Context, dir string, args ...string) (stdout string, code int, err error) {
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 3*time.Minute)
		defer cancel()
	}
	c := exec.CommandContext(ctx, "gh", args...)
	c.Dir = dir
	c.Env = append(os.Environ(), "GH_PROMPT_DISABLED=1", "NO_COLOR=1")
	var out, errb bytes.Buffer
	c.Stdout, c.Stderr = &out, &errb
	err = c.Run()
	code = 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
		err = fmt.Errorf("gh %s: %s", args[0], strings.TrimSpace(errb.String()+" "+out.String()))
	} else if err != nil {
		code = -1
	}
	return out.String(), code, err
}

func gh(ctx context.Context, dir string, args ...string) (string, error) {
	out, _, err := GHRun(ctx, dir, args...)
	return out, err
}

var reNumFinal = regexp.MustCompile(`/(\d+)\s*$`)

func numberFromURL(out string) (int, error) {
	m := reNumFinal.FindStringSubmatch(strings.TrimSpace(out))
	if m == nil {
		return 0, fmt.Errorf("gh did not return a URL: %s", oneLine(out, 200))
	}
	return strconv.Atoi(m[1])
}

func (g *ExecGitHub) EnsureLabels(ctx context.Context, root string) error {
	if _, ok := g.labels.Load(root); ok {
		return nil
	}
	for _, l := range Labels {
		if _, err := gh(ctx, root, "label", "create", l[0], "--color", l[1], "--description", l[2], "--force"); err != nil {
			return err
		}
	}
	g.labels.Store(root, true)
	return nil
}

type ghIssue struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	Body   string `json:"body"`
	Labels []struct {
		Name string `json:"name"`
	} `json:"labels"`
}

func (g *ExecGitHub) Issues(ctx context.Context, root, label string) ([]Issue, error) {
	args := []string{"issue", "list", "--state", "open", "--limit", "100", "--json", "number,title,body,labels"}
	if label != "" {
		args = append(args, "--label", label)
	}
	out, err := gh(ctx, root, args...)
	if err != nil {
		return nil, err
	}
	var raw []ghIssue
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		return nil, fmt.Errorf("gh issue list: %w", err)
	}
	res := make([]Issue, 0, len(raw))
	for _, r := range raw {
		is := Issue{Number: r.Number, Title: r.Title, Body: r.Body, Labels: []string{}}
		for _, l := range r.Labels {
			is.Labels = append(is.Labels, l.Name)
		}
		res = append(res, is)
	}
	return res, nil
}

func (g *ExecGitHub) CreateIssue(ctx context.Context, root, title, body string, labels []string) (int, error) {
	args := []string{"issue", "create", "--title", title, "--body", body}
	for _, l := range labels {
		args = append(args, "--label", l)
	}
	out, err := gh(ctx, root, args...)
	if err != nil {
		return 0, err
	}
	return numberFromURL(out)
}

func (g *ExecGitHub) Label(ctx context.Context, root string, n int, add, remove []string) error {
	args := []string{"issue", "edit", strconv.Itoa(n)}
	for _, l := range add {
		args = append(args, "--add-label", l)
	}
	for _, l := range remove {
		args = append(args, "--remove-label", l)
	}
	_, err := gh(ctx, root, args...)
	return err
}

func (g *ExecGitHub) Comment(ctx context.Context, root string, n int, body string) error {
	_, err := gh(ctx, root, "issue", "comment", strconv.Itoa(n), "--body", body)
	return err
}

func (g *ExecGitHub) CloseIssue(ctx context.Context, root string, n int, comment string) error {
	_, err := gh(ctx, root, "issue", "close", strconv.Itoa(n), "--comment", comment)
	return err
}

type ghPR struct {
	Number     int    `json:"number"`
	URL        string `json:"url"`
	State      string `json:"state"`
	HeadRefOid string `json:"headRefOid"`
	Mergeable  string `json:"mergeable"`
	MergeState string `json:"mergeStateStatus"`
}

func (p ghPR) pr() PR {
	return PR{Number: p.Number, URL: p.URL, State: p.State, HeadSHA: p.HeadRefOid, Mergeable: p.Mergeable, MergeState: p.MergeState}
}

func (g *ExecGitHub) FindPR(ctx context.Context, root, branch string) (PR, bool, error) {
	out, err := gh(ctx, root, "pr", "list", "--head", branch, "--state", "all", "--limit", "1",
		"--json", "number,url,state,headRefOid,mergeable,mergeStateStatus")
	if err != nil {
		return PR{}, false, err
	}
	var raw []ghPR
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		return PR{}, false, fmt.Errorf("gh pr list: %w", err)
	}
	if len(raw) == 0 {
		return PR{}, false, nil
	}
	return raw[0].pr(), true, nil
}

func (g *ExecGitHub) CreatePR(ctx context.Context, root, branch, base, title, body string) (PR, error) {
	out, err := gh(ctx, root, "pr", "create", "--head", branch, "--base", base, "--title", title, "--body", body)
	if err != nil {
		return PR{}, err
	}
	n, err := numberFromURL(out)
	if err != nil {
		return PR{}, err
	}
	return g.PR(ctx, root, n)
}

func (g *ExecGitHub) PR(ctx context.Context, root string, n int) (PR, error) {
	out, err := gh(ctx, root, "pr", "view", strconv.Itoa(n), "--json", "number,url,state,headRefOid,mergeable,mergeStateStatus")
	if err != nil {
		return PR{}, err
	}
	var raw ghPR
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		return PR{}, fmt.Errorf("gh pr view: %w", err)
	}
	return raw.pr(), nil
}

func (g *ExecGitHub) Checks(ctx context.Context, root string, n int) ([]CICheck, error) {
	out, code, err := GHRun(ctx, root, "pr", "checks", strconv.Itoa(n), "--json", "name,bucket,link")
	// gh pr checks surt amb 1 (falla) o 8 (pendent) i igualment escriu el JSON.
	if strings.TrimSpace(out) == "" {
		if err != nil && strings.Contains(strings.ToLower(err.Error()), "no checks") {
			return []CICheck{}, nil
		}
		if err != nil {
			return nil, err
		}
		return []CICheck{}, nil
	}
	var res []CICheck
	if jerr := json.Unmarshal([]byte(out), &res); jerr != nil {
		if err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("gh pr checks (exit %d): %w", code, jerr)
	}
	return res, nil
}

var reRun = regexp.MustCompile(`/actions/runs/(\d+)`)

func (g *ExecGitHub) FailedLogs(ctx context.Context, root string, checks []CICheck) string {
	seen := map[string]bool{}
	var b strings.Builder
	for _, c := range checks {
		m := reRun.FindStringSubmatch(c.Link)
		if m == nil || seen[m[1]] {
			continue
		}
		seen[m[1]] = true
		out, _ := gh(ctx, root, "run", "view", m[1], "--log-failed")
		fmt.Fprintf(&b, "=== %s (run %s)\n%s\n", c.Name, m[1], tail(out, 3000))
	}
	if b.Len() == 0 {
		return "(no logs available: the failing checks are not GitHub Actions runs)"
	}
	return b.String()
}

func (g *ExecGitHub) Merge(ctx context.Context, root string, n int, method string, admin bool, sha string) error {
	switch method {
	case "rebase", "squash", "merge":
	default:
		return fmt.Errorf("unknown merge method %q", method)
	}
	if strings.TrimSpace(sha) == "" {
		return errors.New("refusing to merge without the checked head commit")
	}
	args := []string{"pr", "merge", strconv.Itoa(n), "--" + method, "--match-head-commit", sha}
	if admin {
		args = append(args, "--admin")
	}
	_, err := gh(ctx, root, args...)
	return err
}

// ShellChecker corre comandes amb el shell i l'entorn del gate de
// verificació, amb temps de sobres (un go test ./... en triga uns quants).
type ShellChecker struct {
	Timeout time.Duration
}

func (c ShellChecker) Run(ctx context.Context, dir, command string) CheckResult {
	t := c.Timeout
	if t <= 0 {
		t = 30 * time.Minute
	}
	code, out := agent.RunLongCheck(ctx, dir, command, t, 20000)
	return CheckResult{Command: command, Code: code, Output: out}
}
