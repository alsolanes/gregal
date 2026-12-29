package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/crida"
	"gregal/internal/despesa"
	"gregal/internal/equip"
	"gregal/internal/llm"
	"gregal/internal/lsp"
	"gregal/internal/mcp"
	"gregal/internal/profile"
	"gregal/internal/tools"
)

// runEquip: `gregal equip "objectiu"` fa treballar l'equip (un cap per rol,
// cadascú a la seva branca) fins que l'objectiu es compleix, s'atura o
// espera una persona; `--resume <id>` el reprèn i `--list` els llista.
func runEquip(args []string) {
	fs := flag.NewFlagSet("equip", flag.ContinueOnError)
	cfgPath := fs.String("config", "", "configuration path")
	resume := fs.String("resume", "", "resume the goal with this id")
	list := fs.Bool("list", false, "list the team's goals in this repository")
	maintain := fs.Bool("maintain", false, "one maintenance pass: work a labelled GitHub issue into a draft PR (team.maintenance)")
	rounds := fs.Int("rounds", 0, "maximum rounds (0 = 4)")
	approve := fs.Bool("auto-approve", false, "approve the actions that need permission (shell commands)")
	jsonOut := fs.Bool("json", false, "print the final state as JSON")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: gregal equip [flags] \"goal\"\n       gregal equip --resume <id>\n       gregal equip --list\n       gregal equip --maintain")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		os.Exit(exitUsage)
	}
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "gregal:", err)
		os.Exit(1)
	}
	if *list {
		listEquipGoals(cwd)
		return
	}
	goal := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if goal == "" && *resume == "" && !*maintain {
		fs.Usage()
		os.Exit(exitUsage)
	}
	cfg, _, err := config.Load(*cfgPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gregal:", err)
		os.Exit(1)
	}
	mcp.Setup(toMCPServers(cfg))
	agent.SetPostEditHook(cfg.Hooks.PostEdit)
	agent.SetLifecycleHooks(cfg.Hooks)
	agent.SetupPrices(cfg)
	defer lsp.Default.Close()
	client := llm.New()
	cfg.ConfigureClient(client)
	agent.SetupDelegate(cfg, client)

	r := equip.NewRunner(client, cfg, crida.Open(profile.DataDir()), despesa.Open(profile.DataDir()),
		equip.AgentWorker{AutoApprove: *approve})
	r.Opts.MaxRounds = *rounds
	r.Opts.OnEvent = func(ev equip.Event) {
		fmt.Fprintf(os.Stderr, "[%s] %s: %s\n", ev.Who, ev.Kind, ev.Text)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if *maintain {
		runEquipMaintain(ctx, r, cwd, cfg)
		return
	}
	st, err := loadOrStartGoal(ctx, r, cwd, *resume, goal)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gregal:", err)
		os.Exit(1)
	}
	runErr := r.Run(ctx, st)
	tools.StopOwnedBrowsers()
	printEquipState(st, *jsonOut)
	if runErr != nil {
		fmt.Fprintln(os.Stderr, "gregal:", runErr)
		os.Exit(1)
	}
}

// listEquipGoals escriu els objectius de l'equip d'aquest repo.
func listEquipGoals(cwd string) {
	goals, err := equip.List(cwd)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gregal:", err)
		os.Exit(1)
	}
	if len(goals) == 0 {
		fmt.Println("L'equip encara no té cap objectiu en aquest repo.")
	}
	for _, g := range goals {
		fmt.Printf("%-32s %-9s volta %d · $%.2f · %s\n", g.ID, g.Status, g.Round, g.CostUSD, firstLineCLI(g.Goal))
	}
}

// runEquipMaintain fa una passada de manteniment (i, si cal, de propostes)
// i n'escriu l'informe en JSON.
func runEquipMaintain(ctx context.Context, r *equip.Runner, cwd string, cfg *config.Config) {
	var people []string
	for _, p := range cfg.TeamPeople() {
		people = append(people, p.Name)
	}
	rep, err := r.Maintain(ctx, cwd, cfg, people)
	if err == nil && cfg.Team.Maintenance.Propose {
		rep.Proposed, err = r.Propose(ctx, cwd, cfg)
	}
	tools.StopOwnedBrowsers()
	raw, _ := json.MarshalIndent(rep, "", "  ")
	fmt.Println(string(raw))
	if err != nil {
		fmt.Fprintln(os.Stderr, "gregal:", err)
		os.Exit(1)
	}
}

// loadOrStartGoal reprèn l'objectiu `resume` o n'enceta un de nou amb `goal`.
func loadOrStartGoal(ctx context.Context, r *equip.Runner, cwd, resume, goal string) (*equip.State, error) {
	if resume == "" {
		return r.Start(ctx, cwd, goal)
	}
	st, err := equip.Load(cwd, resume)
	if err == nil && (st.Status == equip.StatusStopped || st.Status == equip.StatusFailed) {
		st.Status = equip.StatusWorking // reprendre és demanar-li que continuï
	}
	return st, err
}

// printEquipState escriu l'estat final, en JSON o resumit per a una persona.
func printEquipState(st *equip.State, jsonOut bool) {
	if jsonOut {
		raw, _ := json.MarshalIndent(st, "", "  ")
		fmt.Println(string(raw))
		return
	}
	fmt.Printf("\nObjectiu %s: %s", st.ID, st.Status)
	if st.Why != "" {
		fmt.Printf(" (%s)", st.Why)
	}
	fmt.Printf("\nBranca: %s · criteris complerts %d/%d · $%.2f\n", st.Branch, len(st.Met), len(st.Contract.Criteria), st.CostUSD)
	if st.Status == equip.StatusWaiting {
		fmt.Println("L'equip espera una decisió: respon les crides obertes i torna-hi amb --resume " + st.ID)
	}
}

func firstLineCLI(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if r := []rune(s); len(r) > 60 {
		s = string(r[:60]) + "…"
	}
	return s
}
