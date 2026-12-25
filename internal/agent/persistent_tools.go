package agent

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"gregal/internal/llm"
	"gregal/internal/tools"
)

// Each worker gets its own authorization ledger. Approval is single use,
// tied to the exact arguments, and never inherited by the next round.
// A shell runs as the current OS user, so every shell command needs a human.
type persistentTools struct {
	session                  string
	opts                     PersistentOptions
	scope                    string
	cancel                   context.CancelFunc
	mu                       sync.Mutex
	granted                  map[string]int
	denied                   bool
	proofs                   []persistentProof
	readVersions             map[string]tools.ReadVersion
	check, checkState        string
	verifyOnly, fresh        bool
	checks, unverified       []string
	edited                   []string
	round, limit, executions int
	exhausted, failedSave    bool
	record                   func(unverified, checks []string) error
}

func persistentToolset(scope string) []string {
	if scope != "code" && scope != "inspect" {
		return nil
	}
	names := []string{"read", "grep", "glob", "symbols"}
	if scope == "code" {
		names = append(names, "write", "edit", "patch", "bash")
	}
	return names
}

func (t *persistentTools) allowedTools() []string {
	return (PersistentSpec{Scope: t.scope, Check: t.check, VerifyOnly: t.verifyOnly}).toolset()
}

func (t *persistentTools) validCall(name, args string) bool {
	if !slices.Contains(t.allowedTools(), name) || len(args) > 256<<10 {
		return false
	}
	var m map[string]json.RawMessage
	if json.Unmarshal([]byte(args), &m) != nil || m == nil {
		return false
	}
	for k := range m {
		if strings.ToLower(k) != k {
			return false
		}
	}
	return true
}

func (t *persistentTools) target(name, args string) (string, bool) {
	if !t.validCall(name, args) {
		return "", false
	}
	if name == "bash" {
		return "", true
	}
	var a struct{ Path, Dir, Pattern, Include string }
	if json.Unmarshal([]byte(resolArgs(t.opts.Dir, args)), &a) != nil {
		return "", false
	}
	p := a.Path
	switch name {
	case "grep", "glob", "symbols":
		p = a.Dir
		if p == "" {
			p = t.opts.Dir
		}
		masks := []string{a.Include}
		if name == "glob" {
			masks = append(masks, a.Pattern)
		}
		for _, mask := range masks {
			if filepath.IsAbs(mask) || strings.Contains("/"+strings.ReplaceAll(mask, `\`, "/")+"/", "/../") {
				return "", false
			}
		}
	}
	if strings.TrimSpace(p) != p || !InsideProject(t.opts.Dir, p) {
		return "", false
	}
	rel, err := filepath.Rel(t.opts.Dir, p)
	return filepath.ToSlash(rel), err == nil
}

func (t *persistentTools) approve(ctx context.Context, c llm.ToolCall, why string) bool {
	if t.shellReason(c) != "" {
		return false
	}
	t.mu.Lock()
	full := t.limit > 0 && t.executions >= t.limit
	if full {
		t.exhausted = true
	}
	t.mu.Unlock()
	if full {
		t.cancel()
		return false
	}
	name, args := c.Function.Name, c.Function.Arguments
	_, ok := t.target(name, args)
	if ok && t.opts.Approve != nil && t.opts.Approve(ctx, c, why) && ctx.Err() == nil {
		t.mu.Lock()
		defer t.mu.Unlock()
		if t.granted == nil {
			t.granted = make(map[string]int)
		}
		t.granted[name+"\x00"+args]++
		return true
	}
	t.mu.Lock()
	t.denied = true
	t.mu.Unlock()
	t.cancel()
	return false
}

func setPending(s []string, value string, pending bool) []string {
	i := slices.Index(s, value)
	if pending && i < 0 {
		return append(s, value)
	}
	if !pending && i >= 0 {
		return slices.Delete(s, i, i+1)
	}
	return s
}

func (t *persistentTools) exec(ctx context.Context, name, args string) (string, []string, error) {
	rel, allowed := t.target(name, args)
	if !allowed {
		return "", nil, errors.New("outside the persistent task scope")
	}
	if err := ctx.Err(); err != nil {
		return "", nil, err
	}
	var call llm.ToolCall
	call.Function.Name, call.Function.Arguments = name, args
	if why := t.shellReason(call); why != "" {
		return "", nil, errors.New(why)
	}
	check := name == "bash" && esComprovacioCrida(call)
	edit := name == "write" || name == "edit" || name == "patch"
	sequence, err := t.beginTool(call, rel, edit, check)
	if err != nil {
		return "", nil, err
	}
	if err := ctx.Err(); err != nil {
		return "", nil, err
	}
	ok := false
	if t.opts.Activity != nil {
		end := t.toolActivity(sequence, name, rel)
		defer func() { end(ok) }()
	}
	text, images, err := execCtxEina(ctx, t.session, t.opts.Dir, name, args)
	ok = t.observe(ctx, call, rel, text, err, edit, check)
	return text, images, err
}

// Check the one-time approval, reserve the step and persist write intent
// under one lock. Concurrent reads must share the same execution cap.
func (t *persistentTools) beginTool(call llm.ToolCall, rel string, edit, check bool) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if edit || call.Function.Name == "bash" {
		key := call.Function.Name + "\x00" + call.Function.Arguments
		if t.denied || t.granted[key] <= 0 {
			return 0, errors.New("missing one-time approval")
		}
		t.granted[key]--
	}
	if t.limit > 0 && t.executions >= t.limit {
		t.exhausted = true
		t.cancel()
		return 0, errors.New("persistent execution limit")
	}
	t.executions++
	if edit || check {
		// Record intent BEFORE any side effect. A crash in the next call
		// must leave a readback or recheck outstanding on explicit resume.
		paths, checks := slices.Clone(t.unverified), slices.Clone(t.checks)
		if edit {
			paths = setPending(paths, rel, true)
		} else {
			checks = setPending(checks, digestOf(checkCommand(call)), true)
		}
		if t.record != nil && t.record(slices.Clone(paths), slices.Clone(checks)) != nil {
			t.failedSave = true
			t.cancel()
			return 0, errors.New("persistent checkpoint unavailable")
		}
		t.unverified, t.checks = paths, checks
	}
	return t.executions, nil
}

func (t *persistentTools) observe(ctx context.Context, call llm.ToolCall, rel, text string, err error, edit, check bool) bool {
	name := call.Function.Name
	t.mu.Lock()
	defer t.mu.Unlock()
	ok := err == nil && ctx.Err() == nil && !notExecuted(text) && !strings.HasPrefix(text, "ERROR:")
	label := name + " " + rel
	sourceName := label
	if edit {
		// A write acknowledgement is not evidence that an edit is correct.
		// Require an explicit read of the written file, even after a resume.
		// Keep the pending flag even on an interrupted or failed write.
		// Some executors can partially change a file before reporting error.
		delete(t.readVersions, rel)
		t.edited = setPending(t.edited, rel, true)
		t.dropStale()
		if t.checkState == "passed" {
			t.checkState = "stale"
		}
		return ok
	}
	if name == "bash" {
		ok = ok && !unfinishedCommand(text)
		if !check {
			// A general shell command may have changed any file.
			if len(t.readVersions) == 0 || changedObservation(t.opts.Dir, t.readVersions) != "" {
				t.dropStale()
			}
			if t.checkState == "passed" {
				t.checkState = "stale"
			}
			// Its output is context for the reviewer (a measured page, a
			// script's result), without a source: it proves nothing alone.
			if ctx.Err() == nil && strings.TrimSpace(text) != "" {
				t.appendProof(name, rel, "ran "+limitedExcerpt(checkCommand(call), 300), "", limitedExcerpt(text, 2000))
			}
			return ok
		}
		label = "command " + limitedExcerpt(checkCommand(call), 300)
		ok = ok && !SemblaFracas(text)
		sourceName = t.observeCheck(call, ok)
		if ok && strings.TrimSpace(text) == "" {
			text = "Process exited successfully (exit code 0)."
		}
		t.proofs = slices.DeleteFunc(t.proofs, func(p persistentProof) bool { return p.label == "FAILED "+label })
		if !ok && ctx.Err() == nil {
			// Without a source nothing can be proven by quoting it.
			if err != nil {
				text += "\n" + err.Error()
			}
			t.appendProof(name, rel, "FAILED "+label, "", text)
		}
	}
	if ok && strings.TrimSpace(text) != "" && !strings.HasPrefix(text, "unchanged: you already read") {
		t.appendProof(name, rel, label, sourceName, text)
	}
	return ok
}

// dropStale forgets what a change made obsolete: every search and command
// output, and the files that are no longer what was read.
func (t *persistentTools) dropStale() {
	// What is no longer shown to the reviewer cannot hold back its verdict: a
	// screenshot the worker looked at and then deleted, say.
	for path := changedObservation(t.opts.Dir, t.readVersions); path != "" && path != "."; path = changedObservation(t.opts.Dir, t.readVersions) {
		delete(t.readVersions, path)
	}
	t.proofs = slices.DeleteFunc(t.proofs, func(p persistentProof) bool {
		version, ok := t.readVersions[p.source]
		return !ok || p.label != "read "+p.source || changedObservation(t.opts.Dir, map[string]tools.ReadVersion{p.source: version}) != ""
	})
}

func (t *persistentTools) observeCheck(call llm.ToolCall, ok bool) string {
	t.checks = setPending(t.checks, digestOf(checkCommand(call)), !ok)
	// Only a project check must pass itself before finishing. An improvised
	// one may never pass (a mistake in the script, a tool this computer lacks):
	// the reviewer sees that it failed and judges the work.
	t.checks = slices.DeleteFunc(t.checks, func(d string) bool {
		return !slices.ContainsFunc(PersistentChecks(), func(c string) bool { return digestOf(c) == d })
	})
	if !t.requiresCheck() {
		return "bash"
	}
	if ok {
		t.checkState = "passed"
	} else {
		t.checkState = "failed"
	}
	return t.check
}

func (t *persistentTools) appendProof(name, rel, label, sourceName, text string) {
	source := text
	firstLine := 0
	if name == "read" {
		// exec prefixes a successful read with the resolved path. The
		// relative label above is sufficient for the separate reviewer.
		if row, rest, found := strings.Cut(text, "\n"); found && strings.HasPrefix(row, "llegit ") {
			source = rest
		}
		if strings.HasPrefix(source, "unchanged: you already read") {
			return
		}
		session := t.session
		if session == "" {
			session = procSession
		}
		stamp, _ := tools.SeguimentDe(session).LastRead(filepath.Join(t.opts.Dir, filepath.FromSlash(rel)))
		if t.readVersions == nil {
			t.readVersions = map[string]tools.ReadVersion{}
		}
		if old, ok := t.readVersions[rel]; ok && old != stamp {
			// Discard any earlier excerpts for the same file.
			t.proofs = slices.DeleteFunc(t.proofs, func(p persistentProof) bool { return p.label == label })
			if t.checkState == "passed" {
				t.checkState = "stale"
			}
		}
		t.readVersions[rel] = stamp
		source, firstLine = readProof(source)
		sourceName = rel
		t.unverified = setPending(t.unverified, rel, false)
	}
	t.fresh = t.fresh || sourceName != ""
	t.proofs = append(t.proofs, newPersistentProof(label, sourceName, source, firstLine))
	if len(t.proofs) > 32 {
		t.proofs = t.proofs[len(t.proofs)-32:]
	}
}

// wholeEdits hands the reviewer each edited file entire. The worker often
// reads back only the part it touched, and a fragment proves nothing about
// the rest of the page.
func (t *persistentTools) wholeEdits() {
	t.mu.Lock()
	defer t.mu.Unlock()
	root, err := os.OpenRoot(t.opts.Dir)
	if err != nil {
		return
	}
	defer func() { _ = root.Close() }()
	for _, path := range t.edited {
		raw, err := root.ReadFile(filepath.FromSlash(path))
		version, read := t.readVersions[path]
		if err != nil || !read || len(raw) > 256<<10 || !version.Current(root, filepath.FromSlash(path)) {
			continue
		}
		t.proofs = slices.DeleteFunc(t.proofs, func(p persistentProof) bool { return p.label == "read "+path })
		t.proofs = append(t.proofs, newPersistentProof("read "+path, path, string(raw), 1))
	}
}

func (t *persistentTools) evidence(out *PersistentResult) (string, string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	out.Unverified = slices.Clone(t.unverified)
	out.FailedChecks = slices.Clone(t.checks)
	// Keep progress fingerprints stable when parallel reads finish out of order.
	lines := make([]string, len(t.proofs))
	for i, p := range t.proofs {
		lines[i] = p.text()
	}
	slices.Sort(lines)
	proof := limitedExcerpt(strings.Join(slices.Compact(lines), "\n\n"), 48000)
	switch {
	case len(t.checks) > 0:
		return proof, "checks"
	case len(t.unverified) > 0:
		return proof, "readback"
	case t.requiresCheck() && t.checkState != "passed":
		return proof, "required_check"
	case !t.fresh || !slices.ContainsFunc(t.proofs, func(p persistentProof) bool { return p.source != "" }):
		return "", "evidence"
	default:
		return proof, ""
	}
}
