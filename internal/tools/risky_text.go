package tools

import (
	"regexp"
	"slices"
	"strings"
)

var reGrep = regexp.MustCompile(`^\s*[ezf]?grep\s`)

// systemctlReads: la subordre és una consulta. Una opció curta davant seu pot
// portar un valor (-H host) i aleshores no se sap: no compta.
func systemctlReads(args []string) bool {
	for _, a := range args {
		if !strings.HasPrefix(a, "--") {
			return slices.Contains([]string{"show", "status", "cat", "is-active", "is-enabled", "is-failed", "list-units", "list-unit-files", "list-timers"}, a)
		}
		if !slices.Contains([]string{"--user", "--system", "--no-pager", "--all", "--full", "--quiet"}, a) {
			return false
		}
	}
	return false
}

// WithoutSearchText buida el patró entre cometes d'un grep: «grep -E
// 'restart|shutdown'» busca aquestes paraules, no les executa. Segueix les
// cometes com la shell; si alguna cosa no quadra, torna l'ordre tal com era.
func WithoutSearchText(cmd string) string {
	if !strings.Contains(cmd, "grep") {
		return cmd
	}
	out := []byte(cmd)
	start, done := 0, false // principi del tros; ja n'ha buidat el patró
	for i := 0; i < len(cmd); i++ {
		switch c := cmd[i]; c {
		case '\\':
			i++
		case '#':
			if i == 0 || strings.IndexByte(" \t\n;", cmd[i-1]) >= 0 {
				return cmd
			}
		case '|', ';', '&', '\n', '(', ')', '`':
			start, done = i+1, false
		case '>', '<':
			done = true // el que ve és un fitxer
		case '\'', '"':
			if i > 0 && cmd[i-1] == '$' {
				return cmd
			}
			end := i + 1
			for end < len(cmd) && cmd[end] != c {
				if c == '"' && cmd[end] == '\\' {
					end++
				}
				end++
			}
			if end >= len(cmd) {
				return cmd
			}
			if c == '"' && (strings.Contains(cmd[i:end], "`") || strings.Contains(cmd[i:end], "$(")) {
				return cmd
			}
			if !done && reGrep.MatchString(cmd[start:i]) {
				for k := i + 1; k < end; k++ {
					out[k] = ' '
				}
				done = true
			}
			i = end
		}
	}
	return string(out)
}
