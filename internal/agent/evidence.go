package agent

import (
	"crypto/sha256"
	"fmt"
	"regexp"
	"strings"

	"mvdan.cc/sh/v3/syntax"

	"gregal/internal/llm"
)

// Count observations across batches, even when the model changes the query.
// Retain only fingerprints. A new chunk has to earn its own extension.
type evidenceWindow struct {
	seen                        map[[32]byte]bool
	batches, fresh, stale, done int
	advanced                    bool
}

func (w *evidenceWindow) resetChunk() { *w = evidenceWindow{seen: w.seen} }
func (w *evidenceWindow) canExtend(extensions int) bool {
	if w.batches == 0 || w.advanced {
		return true
	}
	return w.fresh > 0 && w.stale < 3 && extensions == 0
}
func (w *evidenceWindow) observe(batch []Execucio) bool {
	if w.seen == nil {
		w.seen = make(map[[32]byte]bool)
	}
	w.batches++
	newResult := false
	for _, r := range batch {
		out := strings.TrimSpace(r.Sortida)
		item := ToolOutcome{Call: r.Call, check: r.Call.Function.Name == "bash" && esComprovacioCrida(r.Call)}
		item.record(llm.Message{Content: out, Images: r.Imatges})
		if !item.HasResult() {
			continue
		}
		// Some clients omit diffs. A successful edit or check can have the
		// same receipt for different inputs, unlike a repeated search hit.
		milestone := r.Diff != "" || item.IsCheck() || SuccessfulEdits([]llm.Message{ToolMsg(r.Call, out)}) > 0
		hash := sha256.New()
		if milestone {
			hash.Write([]byte(r.Call.Function.Arguments))
		}
		for _, part := range append([]string{out, r.Diff}, r.Imatges...) {
			_, _ = fmt.Fprintf(hash, "%d:", len(part))
			hash.Write([]byte(part))
		}
		var key [32]byte
		copy(key[:], hash.Sum(nil))
		if w.seen[key] {
			continue
		}
		newResult = true
		if milestone {
			w.advanced = true
		}
		w.seen[key] = true
	}
	if newResult {
		w.fresh++
		w.stale = 0
	} else {
		w.stale++
	}
	return w.stale == 3 || w.batches%6 == 0
}
func (w evidenceWindow) status(ca bool) string {
	format := "New results in %d of %d tool steps."
	if ca {
		format = "He obtingut resultats nous en %d de %d passos amb eines."
	}
	return fmt.Sprintf(format, w.fresh, w.batches)
}

// A Gradle dynamic version (even "1.+") needs a version listing, which
// is often absent in offline environments. Guide on the first diagnostic.
// Never interpolate shell output or choose a dependency for the user.
func offlineBuildHint(r Execucio) string {
	if r.Call.Function.Name != "bash" && r.Call.Function.Name != "bash_output" {
		return ""
	}
	if !strings.HasPrefix(r.Sortida, "ERROR:") {
		return ""
	}
	if strings.Contains(r.Sortida, "checking AAR metadata") && (strings.Contains(r.Sortida, "compileSdk") || strings.Contains(r.Sortida, "Android Gradle plugin")) {
		return "\n[Android dependency compatibility: check which modules Gradle actually selected, including versions set by the BOM and transitive dependencies. Compare the AAR metadata constraints with the project's available SDK and plugin. Resolve the common cause in the version catalog or dependencies. Preserve project requirements and offline limits. Never suppress metadata checks.]"
	}
	if !strings.Contains(r.Sortida, "available for offline mode") || !strings.Contains(r.Sortida, "No cached version") {
		return ""
	}
	return "\n[Offline build: first check the project's version catalog, lockfiles, or the exact module versions in the permitted local Gradle cache. Check the actual artifact, not just a version directory. For Android compare required minCompileSdk and plugin versions in the AAR metadata with the installed toolchain. A wildcard or a guessed version may require an unavailable listing. Use only a compatible, available version. Preserve offline mode, existing dependency constraints and permissions. If the required artifact is missing, report that dependency.]"
}

// A direct command missing from PATH never ran the check. Keep the failed
// result and the retry ceiling. Do not send the worker back to the same
// unavailable binary after it has verified the change by another route.
func missingCheckRunner(c llm.ToolCall, out string) bool {
	if c.Function.Name != "bash" || !strings.HasPrefix(out, "ERROR:") {
		return false
	}
	first, detail, ok := strings.Cut(strings.TrimSpace(out), "\n")
	if !ok || !strings.HasSuffix(strings.TrimSpace(first), "exit status 127") || strings.Contains(detail, "\n") {
		return false
	}
	runner := firstCheck(checkCommand(c))
	if runner == "" {
		return false
	}
	detail = strings.TrimSpace(detail)
	return strings.HasSuffix(detail, ": "+runner+": not found") || strings.HasSuffix(detail, ": "+runner+": command not found")
}

const missingCheckGuidance = "[A check could not run because its executable was unavailable in this shell. First consider the alternative evidence already collected. If still needed look for an existing project runner or an equivalent permitted test, such as exercising the actual page in a browser. Do not rerun an unchanged missing command, install extra dependencies without permission or count it as a pass. Report the missing check separately from what you verified.]"

// Recognize a literal PATH setup and the leading check of an && pair.
// This is diagnostic only: it never authorizes or executes shell code.
// Reject ambiguous failures such as a second invocation of the same
// executable, substitutions in the first command or a failed pipeline.
var checkPathSetup = regexp.MustCompile(`^export[ \t]+PATH="(?:/[\w./-]+:)+\$PATH";[ \t]*`)

func firstCheck(cmd string) string {
	cmd = checkPathSetup.ReplaceAllString(cmd, "")
	before, after, pair := strings.Cut(cmd, "&&")
	words := strings.Fields(before)
	if len(words) == 0 || strings.ContainsAny(words[0], "/\\") || strings.ContainsAny(before, "|;\x60&$\n\r") || !EsComprovacio(before) {
		return ""
	}
	if pair && !distinctCheckFollower(cmd, words[0], after) {
		return ""
	}
	return words[0]
}

func distinctCheckFollower(cmd, runner, after string) bool {
	if len(cmd) > 32<<10 || strings.Contains(after, runner) {
		return false
	}
	file, err := syntax.NewParser().Parse(strings.NewReader(cmd), "")
	if err != nil || len(file.Stmts) != 1 {
		return false
	}
	stmt := file.Stmts[0]
	pair, ok := stmt.Cmd.(*syntax.BinaryCmd)
	if !ok || pair.Op != syntax.AndStmt || stmt.Background || stmt.Negated || len(pair.X.Redirs) != 0 {
		return false
	}
	left, leftOK := pair.X.Cmd.(*syntax.CallExpr)
	right, rightOK := pair.Y.Cmd.(*syntax.CallExpr)
	return leftOK && rightOK && len(left.Args) > 0 && left.Args[0].Lit() == runner && len(right.Args) > 0 && right.Args[0].Lit() != ""
}

// unittest returns success for an empty or entirely skipped suite. It
// neither demonstrates a fix nor erases an earlier real failure.
var unittestSummary = regexp.MustCompile(`(?m)^[ \t]*Ran ([0-9]+) tests? in [0-9.]+s[ \t]*\r?\n\s*OK(?: \(skipped=([0-9]+)\))?[ \t]*\r?$`)

// A Go package can compile successfully without running any tests.
// Accept an ordinary package result elsewhere in the same invocation.
var goPackageSummary = regexp.MustCompile(`(?m)^[ \t]*(?:\?[ \t]+\S+[ \t]+(\[no test files\])|ok[ \t]+\S+[ \t]+(?:[0-9.]+s|\(cached\))(?:[ \t]+coverage:[^\r\n\[]*)?[ \t]*(\[no tests to run\])?)[ \t]*\r*$`)

// Do not attribute one package's empty result to a compound command.
func directGoTest(c llm.ToolCall) bool {
	cmd := checkCommand(c)
	if len(cmd) > 32<<10 || strings.ContainsAny(cmd, "$\x60") {
		return false
	}
	file, err := syntax.NewParser().Parse(strings.NewReader(cmd), "")
	if err != nil || len(file.Stmts) != 1 {
		return false
	}
	stmt := file.Stmts[0]
	call, ok := stmt.Cmd.(*syntax.CallExpr)
	return ok && !stmt.Background && !stmt.Negated && len(stmt.Redirs) == 0 &&
		len(call.Args) >= 2 && call.Args[0].Lit() == "go" && call.Args[1].Lit() == "test"
}

// Only credit an invocation whose failure would fail the whole command.
// In particular, a pipeline, recovery branch or quoted command is not proof.
func requiresTestSuccess(cmd string) bool {
	if len(cmd) > 32<<10 {
		return false
	}
	file, err := syntax.NewParser().Parse(strings.NewReader(cmd), "")
	if err != nil || len(file.Stmts) != 1 {
		return false
	}
	hasTest, direct := requiredTest(file.Stmts[0])
	return direct && hasTest
}

func requiredTest(stmt *syntax.Stmt) (hasTest, direct bool) {
	if stmt.Background || stmt.Negated || len(stmt.Redirs) != 0 {
		return false, false
	}
	switch c := stmt.Cmd.(type) {
	case *syntax.BinaryCmd:
		if c.Op != syntax.AndStmt {
			return false, false
		}
		left, okLeft := requiredTest(c.X)
		right, okRight := requiredTest(c.Y)
		return left || right, okLeft && okRight
	case *syntax.CallExpr:
		return testArguments(c.Args)
	}
	return false, false
}

func testArguments(args []*syntax.Word) (bool, bool) {
	var words []string
	for _, arg := range args {
		word := arg.Lit()
		// Introspection, collection and build-only modes do not run tests.
		option, _, _ := strings.Cut(word, "=")
		switch option {
		case "--help", "-h", "--version", "--no-run", "--collect-only", "--co", "-list", "--list", "--list-tests", "--dry-run":
			return false, false
		case "-c":
			if f := unwrapCheck(words); len(f) >= 2 && f[0] == "go" && f[1] == "test" {
				return false, false
			}
		}
		if word == "" || strings.ContainsAny(word, " \t\r\n|;&") {
			return false, false
		}
		words = append(words, strings.ToLower(word))
	}
	return checkWords(words) == testSuite, len(words) > 0
}

// A successful pytest exit can mean that every selected case was skipped.
var skippedSuite = regexp.MustCompile(`(?m)^[= \t]*(?:no tests ran|[0-9]+ (?:skipped|deselected|xfailed)(?:, [0-9]+ (?:skipped|deselected|xfailed))*) in [0-9.]+s[= \t\r]*$`)

// A compound command may have produced other useful checks. Retain the
// empty package signal separately for blanket claims about all tests.
func emptySuiteSummary(out string) bool {
	if strings.Contains(out, " in ") && skippedSuite.MatchString(out) {
		return true
	}
	return onlyEmptyPackages(out)
}

func onlyEmptyPackages(out string) bool {
	if !strings.Contains(out, "[no test files]") && !strings.Contains(out, "[no tests to run]") {
		return false
	}
	found := false
	for _, m := range goPackageSummary.FindAllStringSubmatch(out, -1) {
		if m[1] == "" && m[2] == "" {
			return false
		}
		found = true
	}
	return found
}

func emptyTestRun(c llm.ToolCall, out string) bool {
	empty := false
	if strings.Contains(out, "Ran ") {
		for _, m := range unittestSummary.FindAllStringSubmatch(out, -1) {
			if m[1] != "0" && m[1] != m[2] {
				return false
			}
			empty = true
		}
	}
	return empty || onlyEmptyPackages(out) && directGoTest(c)
}
