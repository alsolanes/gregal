package agent

import (
	"regexp"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

// Identify potential checks for the repair loop. Only requiresTestSuccess
// can establish that a successful shell exit required a successful test.
// Parse compound commands so examples in arguments, comments and input
// documents cannot impersonate the commands reading them.
func commandKind(cmd string) verificationKind {
	if !strings.ContainsAny(cmd, "|&;(){}<>$#\n\x60\"'\\") {
		return checkWords(strings.Fields(strings.ToLower(cmd)))
	}
	if len(cmd) > 32<<10 {
		return unparsedCheck(cmd)
	}
	file, err := syntax.NewParser().Parse(strings.NewReader(cmd), "")
	if err != nil {
		return unparsedCheck(cmd)
	}
	kind := noCheck
	funcs := map[string]*syntax.Stmt{}
	visited := map[*syntax.Stmt]bool{}
	var walk func(syntax.Node) bool
	walk = func(n syntax.Node) bool {
		if kind == testSuite {
			return false
		}
		if fn, ok := n.(*syntax.FuncDecl); ok {
			funcs[fn.Name.Value] = fn.Body
			return false
		}
		stmt, ok := n.(*syntax.Stmt)
		if !ok {
			return true
		}
		call, ok := stmt.Cmd.(*syntax.CallExpr)
		if !ok || len(call.Args) == 0 {
			return true
		}
		// A definition in a subshell may be out of scope. Inspect both
		// the possible function body and the command at the call site.
		if body := funcs[call.Args[0].Lit()]; body != nil && !visited[body] {
			visited[body] = true
			syntax.Walk(body, walk)
		}
		args := make([]string, len(call.Args))
		for i, w := range call.Args {
			args[i] = strings.ToLower(cmd[w.Pos().Offset():w.End().Offset()])
		}
		kind = max(kind, checkWords(args))
		if kind == noCheck && inlineValidation(cmd, stmt, args) {
			kind = validation
		}
		return true
	}
	syntax.Walk(file, walk)
	return kind
}

var inlinePython = regexp.MustCompile(`(?im)(?:^|&&|;)\s*(?:python3?|py)\s+(?:-c\s+["']|(?:-\s*)?<<)`)

// Preserve the previous conservative scan for oversized or non-Bash input.
// In particular, do not forget a failed check after a directory change.
func unparsedCheck(cmd string) verificationKind {
	kind := noCheck
	if loc := inlinePython.FindStringIndex(cmd); loc != nil && validationStep.MatchString(strings.ToLower(cmd[loc[1]:])) {
		kind = validation
	}
	for _, part := range strings.FieldsFunc(strings.ToLower(cmd), func(r rune) bool { return r == '|' || r == ';' || r == '&' || r == '\n' }) {
		kind = max(kind, checkWords(strings.Fields(part)))
		if kind == testSuite {
			break
		}
	}
	return kind
}

func inlineValidation(cmd string, stmt *syntax.Stmt, args []string) bool {
	if args[0] != "python" && args[0] != "python3" && args[0] != "py" {
		return false
	}
	if len(args) >= 3 && args[1] == "-c" && (strings.HasPrefix(args[2], "'") || strings.HasPrefix(args[2], "\"")) {
		return validationStep.MatchString(args[2][1:])
	}
	if len(args) > 2 || len(args) == 2 && args[1] != "-" {
		return false
	}
	for _, redir := range stmt.Redirs {
		if redir.Hdoc != nil && (redir.N == nil || redir.N.Value == "0") {
			body := redir.Hdoc
			return validationStep.MatchString(strings.ToLower(cmd[body.Pos().Offset():body.End().Offset()]))
		}
	}
	return false
}
