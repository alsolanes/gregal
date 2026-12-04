package agent

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gregal/internal/config"
)

func localCfg() *config.Config {
	cfg := testCfg("http://127.0.0.1:8080/v1")
	cfg.Agent.SubagentSingle = ""
	return cfg
}

func TestDelegateLimitsDefaults(t *testing.T) {
	remote := testCfg("https://api.example.com/v1")
	remote.Agent.SubagentSingle = ""
	l := DelegateLimitsFor(remote)
	if l.Timeout != 8*time.Minute || l.Warn != 0 || l.DeclineSingle {
		t.Fatalf("remote=%+v", l)
	}
	l = DelegateLimitsFor(localCfg())
	if l.Timeout != 4*time.Minute || l.Warn != 90*time.Second || !l.DeclineSingle {
		t.Fatalf("local=%+v", l)
	}
	if l := DelegateLimitsFor(nil); l.Timeout != 8*time.Minute || l.DeclineSingle {
		t.Fatalf("nil=%+v", l)
	}
}

func TestDelegateLimitsOverrides(t *testing.T) {
	cfg := localCfg()
	cfg.Agent.SubagentTimeoutS, cfg.Agent.SubagentWarnS, cfg.Agent.SubagentSingle = 30, -1, "allow"
	l := DelegateLimitsFor(cfg)
	if l.Timeout != 30*time.Second || l.Warn != 0 || l.DeclineSingle {
		t.Fatalf("override=%+v", l)
	}
	cfg.Agent.SubagentTimeoutS, cfg.Agent.SubagentWarnS, cfg.Agent.SubagentSingle = -1, 5, "decline"
	l = DelegateLimitsFor(cfg)
	if l.Timeout != 0 || l.Warn != 5*time.Second || !l.DeclineSingle {
		t.Fatalf("override2=%+v", l)
	}
	remote := testCfg("https://api.example.com/v1")
	remote.Agent.SubagentSingle = "decline"
	if !DelegateLimitsFor(remote).DeclineSingle {
		t.Fatal("decline must also apply to remote servers")
	}
}

func TestSubagentTimeoutPerType(t *testing.T) {
	l := DelegateLimits{Timeout: time.Minute}
	if got := l.timeoutFor(nil); got != time.Minute {
		t.Fatal(got)
	}
	if got := l.timeoutFor(&SubagentDef{TimeoutS: 20}); got != 20*time.Second {
		t.Fatal(got)
	}
}

func withLimits(l DelegateLimits) context.Context {
	return context.WithValue(context.Background(), delegateLimitsKey{}, l)
}

func TestDelegateDeclinesLoneGenericTaskOnLocal(t *testing.T) {
	var calls atomic.Int32
	SetDelegateRunner(func(context.Context, string) (string, error) { calls.Add(1); return "ok", nil })
	t.Cleanup(func() { SetDelegateRunner(nil); setConfigSubagents(nil) })
	ctx := withLimits(DelegateLimitsFor(localCfg()))

	out, err := delegateExec(ctx, `{"tasks":[{"prompt":"look up foo"}]}`)
	if err != nil || out != declinedSingleMessage || calls.Load() != 0 {
		t.Fatalf("lone task must be declined: out=%q err=%v calls=%d", out, err, calls.Load())
	}
	// Two independent tasks and a named type run.
	if _, err := delegateExec(ctx, `{"tasks":[{"prompt":"a"},{"prompt":"b"}]}`); err != nil || calls.Load() != 2 {
		t.Fatalf("two tasks: err=%v calls=%d", err, calls.Load())
	}
	cfg := localCfg()
	cfg.Agent.Subagents = map[string]config.SubagentCfg{"explore": {Description: "reads"}}
	setConfigSubagents(cfg)
	out, err = delegateExec(ctx, `{"tasks":[{"prompt":"c","agent":"explore"}]}`)
	if err != nil || strings.Contains(out, "NOT RUN") || calls.Load() != 3 {
		t.Fatalf("named type: out=%q err=%v calls=%d", out, err, calls.Load())
	}
}

func TestDelegateTimeoutAndSlowWarning(t *testing.T) {
	var deadline atomic.Bool
	SetDelegateRunner(func(ctx context.Context, prompt string) (string, error) {
		if _, ok := ctx.Deadline(); ok {
			deadline.Store(true)
		}
		time.Sleep(60 * time.Millisecond)
		return "partial result", nil
	})
	t.Cleanup(func() { SetDelegateRunner(nil) })
	out, err := delegateExec(withLimits(DelegateLimits{Timeout: time.Minute, Warn: 20 * time.Millisecond}), `{"tasks":[{"prompt":"x"}]}`)
	if err != nil {
		t.Fatal(err)
	}
	if !deadline.Load() {
		t.Fatal("the child must run with a deadline")
	}
	if !strings.Contains(out, "[SLOW: this subagent took") || !strings.Contains(out, "partial result") {
		t.Fatalf("parent must be warned: %q", out)
	}
	// Without a warn threshold the result is untouched.
	out, _ = delegateExec(withLimits(DelegateLimits{}), `{"tasks":[{"prompt":"x"}]}`)
	if strings.Contains(out, "SLOW") {
		t.Fatalf("no warning expected: %q", out)
	}
}

func TestDelegateTimeoutStopsChild(t *testing.T) {
	SetDelegateRunner(func(ctx context.Context, prompt string) (string, error) {
		<-ctx.Done()
		return "", ctx.Err()
	})
	t.Cleanup(func() { SetDelegateRunner(nil) })
	t0 := time.Now()
	out, err := delegateExec(withLimits(DelegateLimits{Timeout: 50 * time.Millisecond}), `{"tasks":[{"prompt":"x"}]}`)
	if err != nil || !strings.Contains(out, "ERROR") || time.Since(t0) > 5*time.Second {
		t.Fatalf("out=%q err=%v", out, err)
	}
}

func TestSubagentsFromConfig(t *testing.T) {
	cfg := localCfg()
	cfg.Roles["fast"] = config.Role{Provider: "t", Model: "small-local"}
	cfg.Agent.Subagents = map[string]config.SubagentCfg{
		"explore":   {Description: "Reads code", Tools: []string{"read", "grep", "delegate"}, MaxSteps: 8, TimeoutS: 60, Role: "fast"},
		"implement": {Description: "Writes code", Mode: "code", MaxSteps: 99, Model: "t/other-model", Prompt: "Be careful."},
		"Bad Name":  {Description: "ignored"},
	}
	defs := SubagentsFromConfig(cfg)
	if len(defs) != 2 || defs[0].Name != "explore" || defs[1].Name != "implement" {
		t.Fatalf("defs=%+v", defs)
	}
	e, i := defs[0], defs[1]
	if e.Source != "config" || strings.Join(e.Tools, ",") != "read,grep" || e.TimeoutS != 60 || e.MaxSteps != 8 || e.Mode != ModeInspect {
		t.Fatalf("explore=%+v", e)
	}
	if i.Mode != ModeCode || i.MaxSteps != maxSubagentSteps || i.Prompt != "Be careful." {
		t.Fatalf("implement=%+v", i)
	}
	checkSubagentModels(t, cfg, e, i)
}

// Each type picks its own model; any configured provider works.
func checkSubagentModels(t *testing.T, cfg *config.Config, e, i SubagentDef) {
	t.Helper()
	base := cfg.Roles["code"]
	r, err := SubagentRole(cfg, base, &e)
	if err != nil || r.Model != "small-local" {
		t.Fatalf("role=%+v err=%v", r, err)
	}
	r, err = SubagentRole(cfg, base, &i)
	if err != nil || r.Model != "other-model" || r.Provider != "t" {
		t.Fatalf("model=%+v err=%v", r, err)
	}
}

func TestConfigSubagentsLoadedAndOverriddenByFiles(t *testing.T) {
	cfg := localCfg()
	cfg.Agent.Subagents = map[string]config.SubagentCfg{
		"explore": {Description: "from config"},
		"review":  {Description: "reviews"},
	}
	setConfigSubagents(cfg)
	t.Cleanup(func() { setConfigSubagents(nil) })
	ws := t.TempDir()
	writeSubagent(t, ws, "explore", "---\nname: explore\ndescription: from file\n---\nbody")
	byName := map[string]SubagentDef{}
	for _, d := range LoadSubagents(ws) {
		byName[d.Name] = d
	}
	if byName["explore"].Description != "from file" || byName["explore"].Source != "project" {
		t.Fatalf("a file must win over the config: %+v", byName["explore"])
	}
	if byName["review"].Source != "config" {
		t.Fatalf("review=%+v", byName["review"])
	}
	if !strings.Contains(IndexSubagents(ws), "review") {
		t.Fatal("config types must reach the parent's SUBAGENTS index")
	}
}
