package tools

import (
	"slices"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

// InspectCommand is an extra constraint for read-only modes. A permitted
// development command can start a build or change files. Only literal,
// foreground queries pass here. The regular policy still applies.
func InspectCommand(cmd string) bool {
	if len(cmd) > 32<<10 || strings.ContainsRune(cmd, 0) {
		return false
	}
	file, err := syntax.NewParser().Parse(strings.NewReader(cmd), "")
	if err != nil || len(file.Stmts) == 0 {
		return false
	}
	for _, stmt := range file.Stmts {
		if !inspectStmt(stmt, 0) {
			return false
		}
	}
	return true
}

func inspectStmt(s *syntax.Stmt, depth int) bool {
	if depth > 32 || s == nil || s.Background || s.Coprocess || len(s.Redirs) != 0 {
		return false
	}
	switch c := s.Cmd.(type) {
	case *syntax.BinaryCmd:
		return (c.Op == syntax.AndStmt || c.Op == syntax.OrStmt || c.Op == syntax.Pipe) &&
			inspectStmt(c.X, depth+1) && inspectStmt(c.Y, depth+1)
	case *syntax.CallExpr:
		return inspectCall(c)
	}
	return false
}

func inspectCall(c *syntax.CallExpr) bool {
	if len(c.Assigns) != 0 || len(c.Args) == 0 {
		return false
	}
	words := make([]string, len(c.Args))
	for i, w := range c.Args {
		value, ok := inspectWord(w)
		if !ok {
			return false
		}
		words[i] = value
	}
	return inspectQuery(words[0], words[1:])
}

// A quoted pattern is data. Unquoted globs can expand into additional flags,
// and substitutions can execute other programs.
func inspectWord(w *syntax.Word) (string, bool) {
	if len(w.Parts) != 1 {
		return "", false
	}
	switch p := w.Parts[0].(type) {
	case *syntax.Lit:
		return p.Value, !strings.ContainsAny(p.Value, "\\$*?[]{}")
	case *syntax.SglQuoted:
		return p.Value, !p.Dollar
	case *syntax.DblQuoted:
		if p.Dollar || len(p.Parts) != 1 {
			return "", false
		}
		lit, ok := p.Parts[0].(*syntax.Lit)
		if ok && !strings.Contains(lit.Value, "\\") {
			return lit.Value, true
		}
	}
	return "", false
}

func inspectQuery(prog string, args []string) bool {
	switch prog {
	case "ls", "dir", "cat", "type", "head", "tail", "grep", "wc", "stat", "pwd", "du", "df", "echo", "cd",
		"uname", "whoami", "id", "uptime", "free", "nproc", "lsblk", "locale", "lsb_release", "which", "where",
		"sha256sum", "md5sum", "realpath", "cut", "tasklist":
		return true
	case "find", "rg", "file":
		return inspectSearch(prog, args)
	case "date":
		return inspectDate(args)
	case "hostname":
		return len(args) == 0
	case "go":
		return slices.Equal(args, []string{"version"})
	case "systemctl":
		return len(args) > 0 && slices.Contains([]string{"status", "is-active", "is-enabled"}, args[0])
	case "docker":
		return len(args) > 0 && slices.Contains([]string{"ps", "images"}, args[0])
	case "git":
		return inspectGit(args)
	}
	return false
}

func inspectSearch(prog string, args []string) bool {
	for _, a := range args {
		switch prog {
		case "find":
			switch a {
			case "-exec", "-execdir", "-delete", "-ok", "-okdir", "-fprint", "-fprint0", "-fprintf", "-fls":
				return false
			}
		case "rg":
			if strings.HasPrefix(a, "--pre") || strings.HasPrefix(a, "--hostname-bin") {
				return false
			}
		case "file":
			if strings.HasPrefix(a, "--compile") || (strings.HasPrefix(a, "-") && strings.Contains(a, "C")) {
				return false
			}
		}
	}
	return true
}

func inspectDate(args []string) bool {
	for _, a := range args {
		if !strings.HasPrefix(a, "+") && a != "-u" && a != "--utc" && !strings.HasPrefix(a, "-I") {
			return false
		}
	}
	return true
}

func inspectGit(args []string) bool {
	if len(args) == 0 {
		return false
	}
	switch args[0] {
	case "branch", "tag", "remote":
		for _, arg := range args[1:] {
			switch arg {
			case "--list", "--show-current", "-a", "--all", "-r", "--remotes", "-v", "-vv", "--verbose", "--no-color":
			default:
				return false
			}
		}
	case "status", "log", "diff", "show", "ls-files", "blame", "rev-parse":
		for _, arg := range args[1:] {
			if strings.HasPrefix(arg, "--out") || strings.HasPrefix(arg, "--ext-diff") ||
				strings.HasPrefix(arg, "--textconv") || strings.HasPrefix(arg, "--exec") {
				return false
			}
		}
	default:
		return false
	}
	return true
}
