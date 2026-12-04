package drassana

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitT(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func writeT(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// repoAmbOrigin fa un origin nu amb main i un clon de treball.
func repoAmbOrigin(t *testing.T) (root, origin string) {
	t.Helper()
	for k, v := range map[string]string{"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@t", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@t"} {
		t.Setenv(k, v)
	}
	base := t.TempDir()
	origin = filepath.Join(base, "origin.git")
	gitT(t, base, "init", "--bare", "-b", "main", origin)
	root = filepath.Join(base, "work")
	gitT(t, base, "clone", "-q", origin, root)
	gitT(t, root, "checkout", "-q", "-b", "main")
	gitT(t, root, "config", "core.autocrlf", "false")
	writeT(t, filepath.Join(root, "a.txt"), "u\n")
	gitT(t, root, "add", ".")
	gitT(t, root, "commit", "-q", "-m", "init")
	gitT(t, root, "push", "-q", "origin", "main")
	return root, origin
}

// provaGit és l'estat que es passen les fases de TestExecGit.
type provaGit struct {
	ctx          context.Context
	g            ExecGit
	root, origin string
	sha, dir, br string
}

func TestExecGit(t *testing.T) {
	root, origin := repoAmbOrigin(t)
	p := &provaGit{ctx: context.Background(), g: ExecGit{}, root: root, origin: origin}
	p.base(t)
	p.worktree(t)
	p.commitIPush(t)
	p.fusio(t)
	p.explorador(t)
}

// base crea la branca d'integració a origin i en llegeix el sha.
func (p *provaGit) base(t *testing.T) {
	t.Helper()
	ctx, g, root, origin := p.ctx, p.g, p.root, p.origin
	if err := g.EnsureBase(ctx, root, "drassana", "main"); err != nil {
		t.Fatal(err)
	}
	if out := gitT(t, origin, "branch", "--list", "drassana"); !strings.Contains(out, "drassana") {
		t.Fatalf("la branca d'integració no és a origin: %q", out)
	}
	// Una segona vegada no fa res (no reescriu la branca).
	if err := g.EnsureBase(ctx, root, "drassana", "main"); err != nil {
		t.Fatal(err)
	}
	sha, err := g.Fetch(ctx, root, "drassana")
	if err != nil || len(sha) < 40 {
		t.Fatalf("fetch: %q %v", sha, err)
	}
	p.sha = sha
}

// worktree fa el worktree de la peça; reprendre'l no en fa un altre.
func (p *provaGit) worktree(t *testing.T) {
	t.Helper()
	ctx, g, root, sha := p.ctx, p.g, p.root, p.sha
	dir, br, err := g.Worktree(ctx, root, "drassana-p1", sha, false)
	if err != nil || br != "gregal/drassana-p1" {
		t.Fatalf("worktree: %s %s %v", dir, br, err)
	}
	// Reprendre el mateix worktree el torna, no en fa un altre.
	if dir2, _, err := g.Worktree(ctx, root, "drassana-p1", sha, false); err != nil || dir2 != dir {
		t.Fatalf("reprendre: %s %v", dir2, err)
	}
	p.dir, p.br = dir, br
}

// commitIPush canvia fitxers, en fa commit i empeny la branca (però no main).
func (p *provaGit) commitIPush(t *testing.T) {
	t.Helper()
	ctx, g, origin, sha, dir, br := p.ctx, p.g, p.origin, p.sha, p.dir, p.br
	writeT(t, filepath.Join(dir, "a.txt"), "u\ndos\n")
	writeT(t, filepath.Join(dir, "nou.txt"), "x\ny\n")
	info, err := g.Diff(ctx, dir, sha)
	if err != nil || len(info.Files) != 2 || info.Added < 3 {
		t.Fatalf("diff: %+v %v", info, err)
	}
	if ok, err := g.CommitAll(ctx, dir, "canvi"); !ok || err != nil {
		t.Fatalf("commit: %v %v", ok, err)
	}
	if ok, _ := g.CommitAll(ctx, dir, "res"); ok {
		t.Fatal("un commit sense canvis")
	}
	if info, _ := g.Diff(ctx, dir, sha); len(info.Files) != 2 {
		t.Fatalf("el diff ha de comptar els commits: %+v", info)
	}
	if err := g.Push(ctx, dir, "main"); err == nil {
		t.Fatal("ha empès main")
	}
	if err := g.Push(ctx, dir, br); err != nil {
		t.Fatal(err)
	}
	if out := gitT(t, origin, "branch", "--list", br); !strings.Contains(out, br) {
		t.Fatalf("la branca no és a origin: %q", out)
	}
}

// fusio fa avançar la base des d'un altre clon, primer sense conflicte i després amb.
func (p *provaGit) fusio(t *testing.T) {
	t.Helper()
	ctx, g, root, origin, dir := p.ctx, p.g, p.root, p.origin, p.dir
	// La base avança sense conflicte: la fusió és neta.
	other := filepath.Join(filepath.Dir(root), "other")
	gitT(t, filepath.Dir(root), "clone", "-q", "-b", "drassana", origin, other)
	writeT(t, filepath.Join(other, "b.txt"), "b\n")
	gitT(t, other, "add", ".")
	gitT(t, other, "commit", "-q", "-m", "b")
	gitT(t, other, "push", "-q", "origin", "drassana")
	clean, sha, err := g.MergeBase(ctx, dir, "drassana")
	if !clean || err != nil {
		t.Fatalf("fusió neta: %v %v", clean, err)
	}
	if want := gitT(t, origin, "rev-parse", "drassana"); sha != want {
		t.Fatalf("MergeBase torna %q, la base fusionada és %q", sha, want)
	}
	if info, err := g.Diff(ctx, dir, sha); err != nil || strings.Contains(strings.Join(info.Files, " "), "b.txt") {
		t.Fatalf("contra la base fusionada, el diff no ha de portar el que ha fet la base: %+v %v", info, err)
	}
	// Ara un conflicte a a.txt: la fusió s'avorta i ho diu.
	writeT(t, filepath.Join(other, "a.txt"), "u\naltre\n")
	gitT(t, other, "commit", "-q", "-am", "conflicte")
	gitT(t, other, "push", "-q", "origin", "drassana")
	if clean, _, err := g.MergeBase(ctx, dir, "drassana"); clean || err != nil {
		t.Fatalf("conflicte: %v %v", clean, err)
	}
	if st := gitT(t, dir, "status", "--porcelain"); st != "" {
		t.Fatalf("la fusió no s'ha avortat: %q", st)
	}
}

// Un fitxer mogut cap a un camí protegit surt amb el camí sencer al diff
// (amb la detecció de canvis de nom sortia «{a => .github/workflows}/x.yml»
// i el camí protegit no casava), i els noms amb accents surten tal qual.
func TestExecGitDiffCanvisDeNom(t *testing.T) {
	root, _ := repoAmbOrigin(t)
	ctx, g := context.Background(), ExecGit{}
	sha, err := g.Fetch(ctx, root, "main")
	if err != nil {
		t.Fatal(err)
	}
	dir, _, err := g.Worktree(ctx, root, "drassana-mou", sha, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, ".github", "workflows"), 0o755); err != nil {
		t.Fatal(err)
	}
	gitT(t, dir, "mv", "a.txt", ".github/workflows/x.yml")
	writeT(t, filepath.Join(dir, "nou é.txt"), "x\n")
	info, err := g.Diff(ctx, dir, sha)
	if err != nil {
		t.Fatal(err)
	}
	files := strings.Join(info.Files, "|")
	for _, f := range []string{"a.txt", ".github/workflows/x.yml", "nou é.txt"} {
		if !strings.Contains("|"+files+"|", "|"+f+"|") {
			t.Fatalf("falta %q al diff: %q", f, files)
		}
	}
	d := &Driver{Opts: Options{}.WithDefaults()}
	if stop := d.guard(info); !strings.Contains(stop, "protected path") {
		t.Fatalf("el moviment cap a .github/workflows no s'atura: %q", stop)
	}
}

// explorador: worktree sense branca, que es mou al commit nou.
func (p *provaGit) explorador(t *testing.T) {
	t.Helper()
	ctx, g, root := p.ctx, p.g, p.root
	sdir, sbr, err := g.Worktree(ctx, root, "drassana-scout", p.sha, true)
	if err != nil || sbr != "" {
		t.Fatalf("scout: %s %v", sbr, err)
	}
	nou, _ := g.Fetch(ctx, root, "drassana")
	if _, _, err := g.Worktree(ctx, root, "drassana-scout", nou, true); err != nil {
		t.Fatal(err)
	}
	if h := gitT(t, sdir, "rev-parse", "HEAD"); h != nou {
		t.Fatalf("scout a %s, esperava %s", h, nou)
	}
	if err := g.RemoveWorktree(ctx, root, "drassana-scout"); err != nil {
		t.Fatal(err)
	}
}
