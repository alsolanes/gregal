package tools

import (
	"regexp"
	"strings"
)

var (
	// El que va davant d'una ordre dins d'un if, un bucle o un grup.
	reBefore = regexp.MustCompile(`^(?:[({!]\s*|(?:if|then|elif|else|while|until|do)\s+)+`)
	// xargs i les seves opcions; les curtes d'aquesta llista porten valor.
	reXargs = regexp.MustCompile(`^(?:\S*/)?xargs(?:\s+(?:-[nIPLdsEa]\s*(?:"[^"]*"|'[^']*'|[^\s"']+)|-\S+))*\s+`)
)

// launched és l'ordre que el tros executa de debò: «then reboot», «(reboot)» i
// «xargs -n1 kill» són reboot i kill.
func launched(seg string) string {
	seg = reBefore.ReplaceAllString(seg, "")
	if n := strings.Count(seg, ")") - strings.Count(seg, "("); n > 0 && strings.HasSuffix(seg, ")") {
		seg = strings.TrimSpace(strings.TrimRight(seg, ")"))
	}
	return strings.TrimSpace(reXargs.ReplaceAllString(seg, ""))
}

// substitutions són les ordres que la shell executa dins d'una altra: $(…),
// `…`, <(…) i >(…). Entre cometes simples és text.
func substitutions(cmd string) []string {
	var out []string
	double := false
	for i := 0; i < len(cmd); i++ {
		end := -1
		switch c := cmd[i]; {
		case c == '\\':
			i++
		case c == '"':
			double = !double
		case c == '\'' && !double:
			if n := strings.IndexByte(cmd[i+1:], '\''); n >= 0 {
				i += n + 1
			}
		case c == '`':
			end = i + 1 + closing(cmd[i+1:], '`')
			out = append(out, cmd[i+1:end])
		case strings.HasPrefix(cmd[i:], "$("), !double && (strings.HasPrefix(cmd[i:], "<(") || strings.HasPrefix(cmd[i:], ">(")):
			i++
			end = i + 1 + closing(cmd[i+1:], ')')
			out = append(out, cmd[i+1:end])
		}
		if end >= 0 {
			i = end
		}
	}
	return out
}

// closing és on es tanca el que s'acaba d'obrir, saltant cometes i parèntesis
// de dins; si no es tanca, el final.
func closing(s string, with byte) int {
	depth := 0
	var quote byte
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '\\' && quote != '\'':
			i++
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == with && depth == 0:
			return i
		case with == ')' && (c == '\'' || c == '"'):
			quote = c
		case c == '(':
			depth++
		case c == ')':
			depth--
		}
	}
	return len(s)
}
