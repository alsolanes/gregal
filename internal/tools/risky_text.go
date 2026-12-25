package tools

import (
	"regexp"
	"slices"
	"strings"
)

var (
	reGrep         = regexp.MustCompile(`^\s*[ezf]?grep\s`)
	reShellComment = regexp.MustCompile(`(?m)(^|[\s;])#`)
)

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
	if !strings.Contains(cmd, "grep") || reShellComment.MatchString(cmd) {
		return cmd
	}
	out := []byte(cmd)
	start, done := 0, false // principi del tros; ja n'ha buidat el patró
	for i := 0; i < len(cmd); i++ {
		switch cmd[i] {
		case '\\':
			i++
		case '|', ';', '&', '\n', '(', ')', '`':
			start, done = i+1, false
		case '>', '<':
			done = true // el que ve és un fitxer
		case '\'', '"':
			end := plainQuoteEnd(cmd, i)
			if end < 0 {
				return cmd
			}
			if !done && reGrep.MatchString(cmd[start:i]) {
				copy(out[i+1:end], strings.Repeat(" ", end-i-1))
				done = true
			}
			i = end
		}
	}
	return string(out)
}

// plainQuoteEnd és on es tanca la cometa que s'obre a i; -1 si no es tanca, si
// és $'…' o si a dins hi ha una ordre que la shell executaria.
func plainQuoteEnd(cmd string, i int) int {
	if i > 0 && cmd[i-1] == '$' {
		return -1
	}
	for end := i + 1; end < len(cmd); end++ {
		switch {
		case cmd[end] == cmd[i]:
			return end
		case cmd[i] == '"' && cmd[end] == '\\':
			end++
		case cmd[i] == '"' && (cmd[end] == '`' || strings.HasPrefix(cmd[end:], "$(")):
			return -1
		}
	}
	return -1
}
