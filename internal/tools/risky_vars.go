package tools

import (
	"regexp"
	"strings"
)

var (
	reVarSet = regexp.MustCompile(`(?:^|[;\n])\s*([A-Za-z_]\w*)=(?:"([^"$` + "`" + `\\]*)"|'([^']*)'|([^\s"'$` + "`" + `\\;&|<>()*?\[]*)|"?(\$\(` + mktempCall + `\))"?)[ \t]*(?:;|&&|\n)`)
	reMktemp = regexp.MustCompile(`\$\(` + mktempCall + `\)`)
	reTrap   = regexp.MustCompile(`\btrap[ \t]+(?:--[ \t]+)?(?:'([^']*)'|"((?:[^"\\]|\\.)*)")`)
	rePid    = regexp.MustCompile(`(^|[^\\$])\$\$`)
	// Anything that can skip, repeat or isolate what follows it.
	reConditional = regexp.MustCompile(`[(){}"'\\#]|[|&]\s*$|\b(?:if|for|while|until|case|select|exit|return|exec|break|eval|source)\b`)
	reQuoted      = regexp.MustCompile(`"[^"$` + "`" + `\\]*"|'[^']*'`)
	reVarUse      = regexp.MustCompile(`^\$(?:(\w+)|\{(\w+)\})`)
)

// mktempCall is a mktemp that creates something: never -u, nothing computed.
const mktempCall = `mktemp(?: +(?:-d|-t|--directory|--suffix=[\w.-]+|[\w./-]*XXX[\w.-]*))*`

// freshTemp stands for what mktemp has just created, wherever that is: it held
// nothing before the command, so deleting it whole loses nothing.
const freshTemp = "/tmp/mktemp.new"

// knownVars writes out the variables an agent sets on the way in a command,
// so that tmp=/tmp/x; rm -rf "$tmp" is judged as the path it deletes. Only a
// literal value counts, and only if the name is never mentioned again without
// the dollar: read, for or a second assignment could have changed it.
func knownVars(cmd string) string {
	cmd = rePid.ReplaceAllString(cmd, "${1}0") // $$ is the process number
	vars := literalVars(cmd)
	// What trap leaves for later runs in this same shell: judge it as one more
	// line at the end, when every variable is already set.
	for _, m := range reTrap.FindAllStringSubmatch(cmd, -1) {
		cmd += "\n" + strings.ReplaceAll(m[1]+m[2], `\"`, `"`)
	}
	cmd = reTrap.ReplaceAllStringFunc(cmd, func(s string) string { return strings.Repeat(" ", len(s)) })
	if len(vars) == 0 {
		return cmd
	}
	return writeVars(cmd, vars)
}

// shellVar is a value and where in the command it starts to hold.
type shellVar struct {
	value string
	from  int
}

func literalVars(cmd string) map[string]shellVar {
	vars := map[string]shellVar{}
	for at := 0; ; {
		m := reVarSet.FindStringSubmatchIndex(cmd[at:])
		if m == nil {
			return vars
		}
		name, before := cmd[at+m[2]:at+m[3]], reQuoted.ReplaceAllString(reMktemp.ReplaceAllString(cmd[:at+m[2]], ""), "")
		if len(bareUses(cmd, name)) == 1 && !reConditional.MatchString(before) {
			for g := 4; g < len(m); g += 2 {
				if m[g] >= 0 {
					vars[name] = shellVar{reMktemp.ReplaceAllString(cmd[at+m[g]:at+m[g+1]], freshTemp), at + m[g+1]}
				}
			}
		}
		at += m[1] - 1 // the separator also starts the next one
	}
}

// writeVars puts the values in place, except where the shell would not.
func writeVars(cmd string, vars map[string]shellVar) string {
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
			if value, n := valueAt(cmd, i, vars); n > 0 {
				out.WriteString(value)
				i += n - 1
				continue
			}
		}
		out.WriteByte(c)
	}
	return out.String()
}

// valueAt is what the variable at i is worth there and how long its name is;
// 0 if it cannot be known.
func valueAt(cmd string, i int, vars map[string]shellVar) (string, int) {
	m := reVarUse.FindStringSubmatch(cmd[i:])
	if m == nil {
		return "", 0
	}
	v := vars[m[1]+m[2]]
	if v.value == "" || i < v.from || v.value == freshTemp && !wholeWord(cmd, i, i+len(m[0])) {
		return "", 0
	}
	return v.value, len(m[0])
}

// wholeWord: if mktemp fails the variable is empty and "$tmp"/etc is /etc, so
// only the bare "$tmp" is what mktemp created.
func wholeWord(cmd string, from, to int) bool {
	if from > 0 && to < len(cmd) && cmd[from-1] == '"' && cmd[to] == '"' {
		from, to = from-1, to+1
	}
	return (from == 0 || strings.IndexByte(" \t\n;&|", cmd[from-1]) >= 0) &&
		(to == len(cmd) || strings.IndexByte(" \t\r\n;&|)", cmd[to]) >= 0)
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
