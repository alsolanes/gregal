package drassana

import (
	"fmt"
	"strings"
)

// Els encàrrecs del worker són curts, numerats i tancats: el model pot ser
// un de local i petit. Tot el que és git, PRs i backlog ho fa el conductor;
// al model només se li demana el canvi i la prova.

const workerRules = `RULES
1. Hints are where the planner THINKS the change goes. They can be wrong. First open them and confirm they are the right place; if they are not, search with grep/glob for the real place. Do not spend more than a few steps looking: if you cannot find where the change goes, stop and answer BLOCKED.
2. For a bug: reproduce it first with a test (or a command) that fails, then fix the code until it passes. Then make the smallest change that meets every criterion. Add or update a test for each criterion when the project has tests for that code.
3. Do not commit, push, create branches, open pull requests or touch the backlog: Gregal does all of that after you.
4. Do not touch files outside this piece (no unrelated refactors, no formatting of other files, no dependency changes unless a criterion asks for it).
5. Run the piece's check command (and the relevant tests) before you finish, and fix what you broke.
6. If the task is impossible, contradictory or needs a human decision, answer with ONE line: "BLOCKED: <the question or the reason>". Do not guess.
7. Finish with a short summary: files changed and how you checked them.`

func pieceBrief(p *PieceState) string {
	pc := p.Piece
	var b strings.Builder
	fmt.Fprintf(&b, "PIECE %s: %s\n\nWHY:\n%s\n\nACCEPTANCE CRITERIA (all must be true when you finish):\n", pc.Key, pc.Title, strings.TrimSpace(pc.Why))
	for i, c := range pc.Criteria {
		fmt.Fprintf(&b, "%d. %s\n", i+1, c)
	}
	if len(pc.Hints) > 0 {
		fmt.Fprintf(&b, "\nHINTS (verify them first, they may be wrong): %s\n", strings.Join(pc.Hints, ", "))
	}
	if pc.OutOfScope != "" {
		fmt.Fprintf(&b, "\nOUT OF SCOPE (do not do it):\n%s\n", pc.OutOfScope)
	}
	return b.String()
}

func checkLine(p *PieceState, o Options) string {
	var cmds []string
	if c := strings.TrimSpace(p.Piece.Check); c != "" {
		cmds = append(cmds, c)
	}
	cmds = append(cmds, o.Checks...)
	if len(cmds) == 0 {
		return "CHECKS: none configured; run the tests of the code you change."
	}
	return "CHECKS Gregal will run after you (they must pass): " + strings.Join(cmds, " ; ")
}

func implementTask(p *PieceState, o Options) string {
	var b strings.Builder
	b.WriteString("You implement one small piece of a larger plan, in this working directory (a git worktree on its own branch).\n\n")
	b.WriteString(pieceBrief(p))
	b.WriteString("\n" + checkLine(p, o) + "\n")
	if p.Note != "" {
		fmt.Fprintf(&b, "\nNOTE FROM THE PERSON (it answers why this piece was blocked; follow it):\n%s\n", p.Note)
	}
	if p.Fix != "" {
		fmt.Fprintf(&b, "\nPREVIOUS ATTEMPT: %s. The directory may already contain partial changes from it: build on them or fix them.\n", p.Fix)
	}
	b.WriteString("\n" + workerRules)
	return b.String()
}

func fixTask(p *PieceState, o Options) string {
	var b strings.Builder
	b.WriteString("You already changed this working directory for the piece below. Something fails now: fix it.\n\n")
	b.WriteString(pieceBrief(p))
	b.WriteString("\nWHAT FAILS:\n" + strings.TrimSpace(p.Fix) + "\n")
	b.WriteString("\nFix the cause in the code. Change a test only if the test itself contradicts the criteria. Keep the fix small.\n")
	b.WriteString(checkLine(p, o) + "\n")
	if p.Note != "" {
		fmt.Fprintf(&b, "\nNOTE FROM THE PERSON:\n%s\n", p.Note)
	}
	b.WriteString("\n" + workerRules)
	return b.String()
}

// scoutPrompt és l'encàrrec de l'explorador: trobar problemes concrets i
// escriure'ls en el format del pla, perquè el validador els pugui llegir.
func scoutPrompt(st *State, n int, checks []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, `You review this repository (a read-only checkout of branch %s) to find at most %d concrete problems worth fixing.

Look for: bugs (wrong results, crashes, unhandled errors, races), behaviour without tests that a test could pin down, and clear robustness or security problems. Do NOT propose new features, refactors, renames, style or documentation changes.
`, st.Base, n)
	if len(checks) > 0 {
		fmt.Fprintf(&b, "You may run these checks to look for failures: %s\n", strings.Join(checks, " ; "))
	}
	b.WriteString(`
For each problem, confirm it by reading the code (and running a read-only command if useful). Only report what you confirmed. Each piece must be small (one file or two, size S or M) and its criteria must be checkable by a test or a command.

Already known (do not propose them again):
`)
	k := 0
	for i := len(st.Pieces) - 1; i >= 0 && k < 40; i-- {
		fmt.Fprintf(&b, "- %s\n", st.Pieces[i].Piece.Title)
		k++
	}
	if k == 0 {
		b.WriteString("- (nothing yet)\n")
	}
	b.WriteString(`
Answer ONLY with the pieces in this exact format, nothing before or after (or the single word NONE if you found nothing solid):

## S1 — <short title of the problem>
why: <what is wrong, where (file:line) and how you confirmed it>
type: bug
size: S
hints: <file>, <file>
check: <a command that shows the fix works, e.g. go test ./internal/x -run TestY>
criteria:
- <a verifiable criterion, e.g. a named test that fails today passes>
- <another one>
`)
	return b.String()
}

const issueMarker = "<!-- drassana -->"

func issueBody(p *PieceState) string {
	var b strings.Builder
	b.WriteString(issueMarker + "\n")
	b.WriteString("_Work item managed by Drassana, Gregal's autonomous mode. The block below is what the worker reads; keep its format if you edit it._\n\n")
	b.WriteString(p.Piece.Markdown())
	return b.String()
}

func prTitle(p *PieceState) string {
	if p.Kind == KindRelease {
		return fmt.Sprintf("chore(release): v%s — %s", p.Piece.Release.Version, p.Piece.Release.Title)
	}
	return p.Piece.Title
}

func commitMessage(p *PieceState) string {
	msg := prTitle(p)
	if p.Kind != KindRelease {
		msg += "\n\nDrassana piece " + p.Piece.Key
		if p.Issue > 0 {
			msg += fmt.Sprintf(" (refs #%d)", p.Issue)
		}
	}
	return msg
}

func prBody(p *PieceState, o Options) string {
	var b strings.Builder
	if p.Kind == KindRelease {
		fmt.Fprintf(&b, "Release v%s — %s, requested by the plan. Made by Drassana.\n", p.Piece.Release.Version, p.Piece.Release.Title)
		return b.String()
	}
	if p.Issue > 0 {
		fmt.Fprintf(&b, "Refs #%d\n\n", p.Issue)
	}
	fmt.Fprintf(&b, "## Why\n%s\n\n## Criteria\n", strings.TrimSpace(p.Piece.Why))
	for _, c := range p.Piece.Criteria {
		fmt.Fprintf(&b, "- %s\n", c)
	}
	b.WriteString("\n## Checks run before this PR\n")
	for _, c := range p.LastChecks {
		fmt.Fprintf(&b, "- `%s`: pass\n", c.Command)
	}
	if len(p.Tolerated) > 0 {
		fmt.Fprintf(&b, "- tolerated known failures (`drassana.tolerate`): %s\n", strings.Join(p.Tolerated, ", "))
	}
	if len(p.LastChecks) == 0 && len(p.Tolerated) == 0 {
		b.WriteString("- none configured\n")
	}
	b.WriteString("\nMade by Drassana (Gregal's autonomous mode): implemented by the worker model, reviewed by the reviewer role against the criteria. It is merged only when every check is green at the head commit.\n")
	return b.String()
}
