package web

import (
	"encoding/json"
	"regexp"
	"strings"

	"gregal/internal/agent"
	"gregal/internal/llm"

	"mvdan.cc/sh/v3/syntax"
)

// Keep selectors and directories, including quoted expressions, separate.
// Only the identity of the suite is needed. Never expand shell variables,
// run substitutions, or treat a log filename or text printed by echo as a test.
var windTestCommand = regexp.MustCompile(`(?i)(?:^|[\s:])(?:test(?:[a-z0-9]*unittest|s)?(?:[:.-]\S*)?|--test|ctest|pytest|unittest|jest|vitest|npm\s+t)(?:[\s;|&<>]|$)|(?:(?:test|prova|prueba)[\w.-]*|[\w.-]+[._-](?:test|spec))\.(?:py|[cm]?js)\b`)

func windSuite(c llm.ToolCall) string {
	var args struct{ Command string }
	if json.Unmarshal([]byte(c.Function.Arguments), &args) != nil || !windTestCommand.MatchString(args.Command) {
		return ""
	}
	cmd := args.Command
	if len(cmd) > 32<<10 {
		return cmd
	}
	var dirs, suites []string
	err := syntax.NewParser().Stmts(strings.NewReader(cmd), func(st *syntax.Stmt) bool {
		syntax.Walk(st, func(n syntax.Node) bool {
			switch call := n.(type) {
			case *syntax.FuncDecl:
				return false
			case *syntax.CallExpr:
				words := verificationWords(cmd, call)
				if len(words) == 0 {
					return false
				}
				if words[0] == "cd" || words[0] == "pushd" || words[0] == "popd" {
					dirs = append(dirs, strings.Join(words, "\x00"))
				} else if suite := testSuite(words); suite != "" {
					suites = append(suites, strings.Join(dirs, "\x01")+"\x02"+suite)
				}
				return false
			}
			return true
		})
		return true
	})
	if err != nil && len(suites) == 0 {
		return cmd
	}
	return strings.Join(suites, "\x03")
}

func verificationWords(cmd string, call *syntax.CallExpr) []string {
	words := make([]string, 0, len(call.Args))
	for _, arg := range call.Args {
		raw := cmd[arg.Pos().Offset():arg.End().Offset()]
		if len(raw) >= 2 && (raw[0] == '\'' || raw[0] == '"') && raw[0] == raw[len(raw)-1] {
			raw = raw[1 : len(raw)-1]
		}
		words = append(words, raw)
	}
	for len(words) > 1 {
		switch {
		case words[0] == "env" || words[0] == "time" || strings.Contains(words[0], "="):
			words = words[1:]
		case words[0] == "timeout" && len(words) > 2:
			words = words[2:]
		default:
			return words
		}
	}
	return words
}

func testSuite(words []string) string {
	command := strings.Join(words, " ")
	if !windTestCommand.MatchString(command) || !agent.EsComprovacio(command) {
		return ""
	}
	// A build output named "test" and a test case are different things.
	switch words[0] {
	case "go", "cargo", "dotnet", "bun", "deno":
		if len(words) < 2 || words[1] != "test" {
			return ""
		}
	case "node":
		if len(words) < 2 || words[1] == "--check" {
			return ""
		}
	}
	return suiteArguments(words)
}

func suiteArguments(words []string) string {
	var suite []string
	for _, w := range words {
		switch w {
		case "--silent", "--quiet", "--verbose", "--info", "--stacktrace", "--no-daemon", "-q", "-v", "-vv", "--console=plain":
			continue
		}
		if name, v, ok := strings.Cut(w, "="); ok && testSelector[name] {
			suite = append(suite, name, strings.Trim(v, "\"'"))
		} else {
			suite = append(suite, w)
		}
	}
	if len(suite) > 0 && suite[len(suite)-1] == "--" {
		suite = suite[:len(suite)-1]
	}
	return strings.Join(suite, "\x00")
}

var testSelector = map[string]bool{"-run": true, "-skip": true, "--tests": true, "--filter": true, "--test-name-pattern": true, "--testNamePattern": true, "-k": true, "-m": true}
