package cli

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/term"

	"gregal/internal/config"
	"gregal/internal/skillimport"
)

// runSkills implementa `gregal skills import`: porta les skills de Hermes
// Agent a les de la persona (~/.config/gregal/skills), on les veuen Codi i
// els vents. Ensenya què faria i només escriu si la persona ho confirma (o
// amb --yes).
func runSkills(args []string) {
	if len(args) == 0 || args[0] != "import" {
		fmt.Fprintln(os.Stderr, "usage: gregal skills import [--from DIR] [--all] [--only a,b] [--dry-run] [--yes]")
		os.Exit(2)
	}
	fs := flag.NewFlagSet("skills import", flag.ContinueOnError)
	from := fs.String("from", "", "Hermes folder (default $HERMES_HOME, %LOCALAPPDATA%\\hermes or ~/.hermes)")
	all := fs.Bool("all", false, "also import the skills that come with Hermes")
	only := fs.String("only", "", "import only these skill names (comma separated)")
	yes := fs.Bool("yes", false, "write without asking")
	dry := fs.Bool("dry-run", false, "only show what would be imported")
	if err := fs.Parse(args[1:]); err != nil {
		os.Exit(2)
	}
	hermes := hermesHome(*from)
	found, err := skillimport.Discover(hermes)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gregal:", err)
		os.Exit(1)
	}
	dest := filepath.Join(filepath.Dir(config.DefaultPath()), "skills")
	plan := skillimport.MakePlan(found, dest, *all)
	fmt.Print(skillimport.Report(hermes, plan))
	if len(plan.Add) == 0 {
		fmt.Println("\nNothing to import.")
		return
	}
	if *dry {
		return
	}
	var pick []string
	if s := strings.TrimSpace(*only); s != "" {
		pick = strings.Split(s, ",")
	}
	if !*yes && !confirmImport(dest) {
		fmt.Println("Cancelled; nothing written.")
		return
	}
	done, err := skillimport.Apply(plan, dest, pick)
	if len(done) > 0 {
		fmt.Printf("Imported %d skill(s) into %s: %s\nCodi and the winds see them from their next message.\n", len(done), dest, strings.Join(done, ", "))
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "gregal: stopped:", err)
		os.Exit(1)
	}
	if len(done) == 0 {
		fmt.Println("None of the --only names matched; nothing written.")
	}
}

// hermesHome és la carpeta de Hermes: la de --from o la primera que es
// troba amb skills/ a dins.
func hermesHome(from string) string {
	if from != "" {
		return from
	}
	home, _ := os.UserHomeDir()
	if homes := skillimport.Homes(home); len(homes) > 0 {
		return homes[0]
	}
	fmt.Fprintln(os.Stderr, "No Hermes skills folder found; pass --from with the Hermes folder (the one that has skills/ inside).")
	os.Exit(1)
	return ""
}

// confirmImport demana el sí a la terminal; sense terminal no escriu res.
func confirmImport(dest string) bool {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		fmt.Fprintln(os.Stderr, "\nNot writing anything: run in a terminal to confirm, or pass --yes.")
		os.Exit(2)
	}
	fmt.Printf("\nCopy these into %s? Nothing in Hermes changes. [y/N] ", dest)
	return readYes()
}
