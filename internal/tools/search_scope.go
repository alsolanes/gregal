package tools

import "strings"

// RecursiveSearch classifies a foreground search for latency budgeting only.
// Never rewrite shell syntax or shorten a build in a mixed command.
func RecursiveSearch(cmd string) bool {
	search := false
	for _, stage := range etapesDeLOrdre(cmd) {
		prog, i := programaDeLEtapa(stage)
		switch prog {
		case "cd", "head", "tail", "cut", "sort", "uniq", "wc":
		case "find":
			if !etapaSenseLectura(prog, stage) {
				return false
			}
			search = true
		case "rg", "fd":
			search = true
		case "grep":
			for _, w := range stage[i+1:] {
				if w.text == "--" {
					break
				}
				if w.text == "--recursive" || w.text == "--dereference-recursive" || (strings.HasPrefix(w.text, "-") && !strings.HasPrefix(w.text, "--") && strings.ContainsAny(w.text, "rR")) {
					search = true
				}
			}
		default:
			return false
		}
	}
	return search
}
