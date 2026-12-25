package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"gregal/internal/llm"
	"gregal/internal/tools"
	"gregal/internal/verify"
)

// The UI may pin one known command or hide the shell entirely. This is a
// restriction, never a grant. Even a test can execute arbitrary project code.
func PersistentChecks() []string {
	return []string{
		"go test ./...", "go test -count=1 ./...", "go vet ./...", "node --test", "npm test", "pnpm test", "yarn test",
		"python -m pytest", "python -m unittest", "cargo test", "dotnet test",
	}
}

func (s PersistentSpec) validCheck() bool {
	if s.VerifyOnly {
		return s.Scope == "code" && slices.Contains(PersistentChecks(), s.Check)
	}
	return s.Check == "" || s.Scope == "code" && (s.Check == "none" || slices.Contains(PersistentChecks(), s.Check))
}

func (s PersistentSpec) toolset() []string {
	names := persistentToolset(s.Scope)
	if s.VerifyOnly {
		if !s.validCheck() {
			return nil
		}
		return []string{"read", "grep", "glob", "symbols", "bash"}
	}
	if s.Check == "none" {
		names = slices.DeleteFunc(names, func(n string) bool { return n == "bash" })
	}
	return names
}

func (s PersistentSpec) workInstructions() string {
	if s.VerifyOnly {
		return persistentWork + "\nVerification only. Read the relevant files. Run the required check once. Cite concrete evidence from this round and describe any fixes needed without making changes. Exact command: " + s.Check
	}
	msg := persistentWork + projectWork
	switch s.Check {
	case "none":
		return msg + "\nThe shell is disabled. Verify the work by reading the changed files. Never claim to run a command."
	case "":
		return msg
	default:
		return msg + "\nFirst read the files. Make changes only when the user requested edits. Run the required check ONCE, at the end, after your final edit. If it passes, reuse the result until you change something or the user requests another run. A successful result in this round is required. No prefix, cd, pipe or redirection. The only permitted shell command is: " + s.Check
	}
}

// Report out-of-scope requests to the worker before a human is interrupted.
// Recheck in exec so replayed, altered or batched arguments cannot bypass it.
func (t *persistentTools) shellReason(call llm.ToolCall) string {
	if t.verifyOnly && !slices.Contains(t.allowedTools(), call.Function.Name) {
		return "Verification only. You can read files and request the prescribed check. Do not edit."
	}
	if call.Function.Name != "bash" || t.check == "" {
		return ""
	}
	if t.check == "none" {
		return "Shell disabled for this task."
	}
	// Require precisely the advertised object, including one lowercase key.
	// Reject duplicate keys that parsers and confirmation views can disagree on.
	dec := json.NewDecoder(strings.NewReader(call.Function.Arguments))
	start, _ := dec.Token()
	key, _ := dec.Token()
	var command string
	if !json.Valid([]byte(call.Function.Arguments)) || start != json.Delim('{') || key != "command" ||
		dec.Decode(&command) != nil || command != t.check || dec.More() {
		return "Only this exact command is in scope, with no prefix or suffix: " + t.check
	}
	return ""
}

func (t *persistentTools) requiresCheck() bool { return t.check != "" && t.check != "none" }

type persistentProof struct {
	label, body, source string
	firstLine           int
	tail                string
	tailLine            int
}

// Keep truncated file sections separate. The omission marker is never a
// valid source, and a match in the tail retains its real line number.
func newPersistentProof(label, source, body string, firstLine int) persistentProof {
	p := persistentProof{label: label, source: source, body: body, firstLine: firstLine}
	const half = 8000
	if len(body) > 2*half {
		if r := []rune(body); len(r) > 2*half {
			p.body = string(r[:half])
			p.tail = string(r[len(r)-half:])
			if firstLine > 0 {
				p.tailLine = firstLine + strings.Count(body[:len(body)-len(p.tail)], "\n")
			}
		}
	}
	return p
}

// read decorates every line with its number for the worker. A reviewer
// quoting a multi-line block will naturally copy the original file instead.
// Remove exactly one sequential prefix and keep the first line for attribution.
func readProof(body string) (string, int) {
	lines := strings.Split(body, "\n")
	first := 0
	for i, line := range lines {
		if i == len(lines)-1 && (line == "" || strings.HasPrefix(line, "…(truncated: showing lines ")) {
			break
		}
		num, text, ok := strings.Cut(line, "|")
		n, err := strconv.Atoi(num)
		if i == 0 {
			first = n
		}
		if !ok || err != nil || n < 1 || n != first+i {
			return body, 0
		}
		lines[i] = text
	}
	return strings.Join(lines, "\n"), first
}

func (p persistentProof) matchSource(quote string) string {
	body := strings.Join(strings.Fields(p.body), " ")
	if quote == "" {
		return ""
	}
	if !strings.Contains(body, quote) {
		if p.tail != "" {
			return (persistentProof{body: p.tail, source: p.source, firstLine: p.tailLine}).matchSource(quote)
		}
		return ""
	}
	if p.firstLine == 0 {
		return p.source
	}
	// Locate the first matching chunk in the original, unflattened source.
	pos := strings.Index(body, quote)
	seen := 0
	for i, line := range strings.Split(p.body, "\n") {
		plain := strings.Join(strings.Fields(line), " ")
		if plain == "" {
			continue
		}
		seen += len(plain)
		if seen > pos {
			return p.source + ":" + strconv.Itoa(p.firstLine+i)
		}
		seen++
	}
	return p.source
}

func (p persistentProof) text() string {
	body := p.body
	if p.tail != "" {
		body += "\n[…]\n" + p.tail
	}
	return "[" + p.label + "]\n" + body
}

// Attach source names from the executor, never from reviewer-provided paths.
// A header, the command itself, or a quote spanning unrelated tool calls is
// insufficient. Only excerpts present in a single observed body qualify.
func proofSources(v verify.PersistentReview, proofs []persistentProof) ([]string, error) {
	names := make([]string, len(v.Criteria))
	for i, c := range v.Criteria {
		if c.Status != verify.PersistentMet {
			continue
		}
		quote := strings.Join(strings.Fields(c.Quote), " ")
		for _, p := range proofs {
			if source := p.matchSource(quote); source != "" {
				names[i] = source
				break
			}
		}
		if names[i] == "" {
			return nil, fmt.Errorf("criterion %d must quote a continuous phrase from one tool result, excluding its bracketed header and the command itself", i+1)
		}
	}
	return names, nil
}

// Teach small models the actual interface, including the sole allowed
// value. Restricting only the executor wastes an entire generation on
// setup commands and can induce repeated attempts to change directories.
func pinnedCheckSpecs(specs []llm.ToolSpec, command string) []llm.ToolSpec {
	out := slices.Clone(specs)
	if command == "none" {
		out = slices.DeleteFunc(out, func(v llm.ToolSpec) bool { return v.Name == "bash" })
	}
	for i, sp := range out {
		switch sp.Name {
		case "read":
			out[i].Description = "Read numbered lines of a project file, offset starts at 1. Read independent files together."
		case "write":
			out[i].Description = "Create a file or append to it. Prefer edit for existing files."
		case "edit":
			out[i].Description = "Replace one exact, unique old_string. Use replace_all only for all matches."
		case "grep":
			out[i].Description = "Find text or a regular expression in the project. Optional include is a file glob."
		}
		if sp.Name != "bash" || command == "" {
			continue
		}
		out[i] = llm.ToolSpec{
			Name:        "bash",
			Description: "Run the final check once after inspecting the files and completing any requested changes. Use read, glob, grep or symbols for inspection.",
			Parameters: map[string]any{
				"type": "object", "additionalProperties": false,
				"properties": map[string]any{
					"command": map[string]any{"type": "string", "enum": []string{command}},
				},
				"required": []string{"command"},
			},
		}
	}
	return out
}

// Before accepting MET, re-check the files the model actually read in this
// round. A reviewer can take minutes while another user is editing them.
func changedObservation(dir string, versions map[string]tools.ReadVersion) string {
	if len(versions) == 0 {
		return ""
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "."
	}
	defer func() { _ = root.Close() }()
	for path, version := range versions {
		if !version.Current(root, filepath.FromSlash(path)) {
			return path
		}
	}
	return ""
}
