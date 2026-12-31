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

func emptyTestRun(out string) bool {
	if !strings.Contains(out, "Ran ") {
		return false
	}
	matches := unittestSummary.FindAllStringSubmatch(out, -1)
	for _, m := range matches {
		if m[1] != "0" && m[1] != m[2] {
			return false
		}
	}
	return len(matches) > 0
}
