package cli

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"

	"gregal/internal/backlog"
	"gregal/internal/config"
	"gregal/internal/drassana"
	"gregal/internal/llm"
	"gregal/internal/profile"
	"gregal/internal/tools"
)

const drassanaUsage = `usage:
  gregal drassana validate <plan.md>          check a plan and print its pieces
  gregal drassana run [<plan.md>] [--dry-run]  start a plan (or resume the open run) here, in the foreground
  gregal drassana status                       show the run of this project and the end of its log

Drassana works through a plan piece by piece on GitHub or Gitea: issue, branch,
worker model, checks, review, PR, CI and merge into the integration branch.
Ctrl+C stops it; "run" without a plan resumes where it was. See docs/drassana.md.
`

// runDrassana és `gregal drassana …`. El servidor web fa el mateix des del
// panell; aquí és per a màquines sense web o per seguir-lo al terminal.
func runDrassana(args []string) {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		fmt.Print(drassanaUsage)
		return
	}
	cwd, _ := os.Getwd()
	root := backlog.Root(cwd)
	switch args[0] {
	case "validate":
		if len(args) < 2 {
			fmt.Fprint(os.Stderr, drassanaUsage)
			os.Exit(2)
		}
		drassanaValidate(args[1])
	case "status":
		drassanaStatus(root)
	case "run":
		drassanaRun(root, args[1:])
	default:
		fmt.Fprint(os.Stderr, drassanaUsage)
		os.Exit(2)
	}
}

func drassanaValidate(path string) {
	p := mustPlan(path)
	fmt.Printf("OK  %s: %d pieces, PRs into %s (from %s)\n", p.Title, len(p.Pieces), p.Base, p.From)
	for _, pc := range p.Pieces {
		deps := ""
		if len(pc.DependsOn) > 0 {
			deps = "  ← " + strings.Join(pc.DependsOn, ", ")
		}
		rel := ""
		if pc.Release != nil {
			rel = "  → release v" + pc.Release.Version
		}
		fmt.Printf("  %-6s %s (%d criteria)%s%s\n", pc.Key, pc.Title, len(pc.Criteria), deps, rel)
	}
}

func drassanaStatus(root string) {
	dir := drassana.StateDir(profile.DataDir(), root)
	st, err := drassana.Load(dir)
	if err != nil {
		fmt.Println("No Drassana run in", root)
		return
	}
	alive := ""
	if drassana.Alive(dir) {
		alive = " (running now)"
	}
	fmt.Printf("%s — %s%s\nbase %s · state in %s\n", st.PlanTitle, st.Status, alive, st.Base, dir)
	if st.Reason != "" {
		fmt.Println("  " + st.Reason)
	}
	for _, p := range st.Pieces {
		extra := ""
		if p.PR > 0 {
			extra += fmt.Sprintf("  PR #%d", p.PR)
		}
		if p.Blocked != "" {
			extra += "  — " + p.Blocked
		}
		fmt.Printf("  %-12s %-10s %s%s\n", p.Piece.Key, p.Phase, p.Piece.Title, extra)
	}
	fmt.Println("\nLog:")
	for _, e := range drassana.ReadLog(dir, 15) {
		fmt.Printf("  %s %s %s %s\n", e.At.Local().Format("01-02 15:04"), e.Piece, e.Phase, e.Text)
	}
}

func drassanaRun(root string, args []string) {
	fs := flag.NewFlagSet("drassana run", flag.ExitOnError)
	dry := fs.Bool("dry-run", false, "local branches and commits only: nothing is pushed, no issue or PR")
	cfgPath := fs.String("config", "", "configuration path")
	_ = fs.Parse(reorderFlags(args))
	cfg, _, err := config.Load(*cfgPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gregal: config:", err)
		os.Exit(1)
	}
	client := llm.New()
	cfg.ConfigureClient(client)
	d := drassana.New(drassana.StateDir(profile.DataDir(), root), root, cfg, client)
	d.Notify = func(kind, text string) { fmt.Fprintf(os.Stderr, "drassana: %s: %s\n", kind, text) }
	if fs.NArg() > 0 {
		if err := d.Start(root, mustPlan(fs.Arg(0)), *dry); err != nil {
			fmt.Fprintln(os.Stderr, "gregal drassana:", err)
			os.Exit(1)
		}
	} else if err := d.Load(); err != nil {
		fmt.Fprintln(os.Stderr, "gregal drassana: no run to resume here; give a plan")
		os.Exit(1)
	} else if st := d.Snapshot(); st != nil && (st.Status == drassana.StatusPaused || st.Status == drassana.StatusWaiting) {
		_ = d.Resume()
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	fmt.Fprintf(os.Stderr, "drassana: working in %s with the %s forge (Ctrl+C stops; `gregal drassana run` resumes)\n", root, d.ForgeName())
	err = d.Run(ctx)
	tools.StopOwnedBrowsers()
	if err != nil {
		fmt.Fprintln(os.Stderr, "gregal drassana:", err)
		os.Exit(1)
	}
	if st := d.Snapshot(); st != nil {
		fmt.Fprintf(os.Stderr, "drassana: %s %s\n", st.Status, st.Reason)
	}
}

func mustPlan(path string) drassana.Plan {
	raw, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gregal drassana:", err)
		os.Exit(1)
	}
	p, err := drassana.ParsePlan(string(raw))
	if err != nil {
		fmt.Fprintln(os.Stderr, "gregal drassana: invalid plan:", err)
		os.Exit(1)
	}
	return p
}

// reorderFlags posa els flags davant dels arguments: `run plan.md --dry-run`
// i `run --dry-run plan.md` han de voler dir el mateix.
func reorderFlags(args []string) []string {
	var flags, rest []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") {
			flags = append(flags, a)
			if a == "--config" || a == "-config" {
				if i+1 < len(args) {
					flags = append(flags, args[i+1])
					i++
				}
			}
			continue
		}
		rest = append(rest, a)
	}
	return append(flags, rest...)
}
