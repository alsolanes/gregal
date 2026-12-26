package tools

import (
	"regexp"
	"strings"
)

var (
	reVarSet = regexp.MustCompile(`(?:^|[;\n])\s*([A-Za-z_]\w*)=(?:"([^"$` + "`" + `\\]*)"|'([^']*)'|([^\s"'$` + "`" + `\\;&|<>()*?\[]*))[ \t]*(?:;|&&|\n)`)
	// Anything that can skip, repeat or isolate what follows it.
	reConditional = regexp.MustCompile(`[(){}"'\\#]|[|&]\s*$|\b(?:if|for|while|until|case|select|exit|return|exec|break|eval|source)\b`)
	reQuoted      = regexp.MustCompile(`"[^"$` + "`" + `\\]*"|'[^']*'`)
	reVarUse      = regexp.MustCompile(`^\$(?:(\w+)|\{(\w+)\})`)
)

// knownVars writes out the variables an agent sets on the way in a command,
// so that tmp=/tmp/x; rm -rf "$tmp" is judged as the path it deletes. Only a
// literal value counts, and only if the name is never mentioned again without
// the dollar: read, for or a second assignment could have changed it.
func knownVars(cmd string) string {
	vars := literalVars(cmd)
	if len(vars) == 0 {
		return cmd
	}
	return writeVars(cmd, vars)
}

func literalVars(cmd string) map[string]string {
	vars := map[string]string{}
	for at := 0; ; {
		m := reVarSet.FindStringSubmatchIndex(cmd[at:])
		if m == nil {
			return vars
		}
		name, before := cmd[at+m[2]:at+m[3]], reQuoted.ReplaceAllString(cmd[:at+m[2]], "")
		if len(bareUses(cmd, name)) == 1 && !reConditional.MatchString(before) {
			for g := 4; g < len(m); g += 2 {
				if m[g] >= 0 {
					vars[name] = cmd[at+m[g] : at+m[g+1]]
				}
			}
		}
		at += m[1] - 1 // the separator also starts the next one
	}
}

// writeVars puts the values in place, except where the shell would not.
func writeVars(cmd string, vars map[string]string) string {
	var out strings.Builder
	var quote byte
	for i := 0; i < len(cmd); i++ {
		c := cmd[i]
		switch {
		case c == '\\' && quote != '\'' && i+1 < len(cmd):
			out.WriteByte(c)
			i++
			c = cmd[i]
		case quote == 0 && (c == '"' || c == '\''):
			quote = c
		case c == quote:
			quote = 0
		case c == '$' && quote != '\'':
			if m := reVarUse.FindStringSubmatch(cmd[i:]); m != nil {
				if v, ok := vars[m[1]+m[2]]; ok && v != "" {
					out.WriteString(v)
					i += len(m[0]) - 1
					continue
				}
			}
		}
		out.WriteByte(c)
	}
	return out.String()
}

// bareUses finds name as a whole word that is not a plain $name or ${name}.
func bareUses(cmd, name string) []int {
	var at []int
	for _, m := range regexp.MustCompile(`\b`+name+`\b`).FindAllStringIndex(cmd, -1) {
		// The word inside a path (/tmp/my-x) is not the variable either.
		plain := m[0] > 0 && strings.ContainsRune("$/-.", rune(cmd[m[0]-1])) ||
			strings.HasSuffix(cmd[:m[0]], "${") && strings.HasPrefix(cmd[m[1]:], "}")
		if !plain {
			at = append(at, m[0])
		}
	}
	return at
}

// isShellVar: sh variables tell $TMP from $tmp; %TMP% and $env:TMP do not.
func isShellVar(v string) bool { return v[0] == '$' && !strings.Contains(v, ":") }
