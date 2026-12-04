package web

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	callreg "gregal/internal/crida"
	"gregal/internal/equip"
	"gregal/internal/llm"
)

type equipFakeBrain struct{}

func (equipFakeBrain) Ask(_ context.Context, system, _ string) (string, error) {
	switch {
	case strings.Contains(system, "write the contract"):
		return `{"criteria":["hi ha una salutacio"],"lots":[{"role":"docs","task":"saluda","zone":["docs/"]}]}`, nil
	case strings.Contains(system, "integrator"):
		return `{"met":[1],"open":[]}`, nil
	}
	return "OK", nil
}

type equipFakeWorker struct{}

func (equipFakeWorker) Work(_ context.Context, _ equip.Lot, dir, _ string) (equip.WorkResult, error) {
	_ = os.MkdirAll(filepath.Join(dir, "docs"), 0o755)
	err := os.WriteFile(filepath.Join(dir, "docs", "hola.md"), []byte("hola\n"), 0o644)
	return equip.WorkResult{Summary: "Saluda."}, err
}

func TestEquipAPIStartStatus(t *testing.T) {
	s := cridesServer(t)
	for _, args := range [][]string{{"init", "-q"}, {"config", "user.name", "T"}, {"config", "user.email", "t@example.invalid"}} {
		if out, err := exec.Command("git", append([]string{"-C", s.cwd}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	_ = os.WriteFile(filepath.Join(s.cwd, "README.md"), []byte("x\n"), 0o644)
	for _, args := range [][]string{{"add", "-A"}, {"commit", "-q", "-m", "init"}} {
		if out, err := exec.Command("git", append([]string{"-C", s.cwd}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	old := newEquipRunner
	newEquipRunner = func(*Server) *equip.Runner {
		return &equip.Runner{Brain: equipFakeBrain{}, Worker: equipFakeWorker{}}
	}
	t.Cleanup(func() { waitBackground(); newEquipRunner = old })

	if code, _ := callsDo(t, s.handleEquipStart, "POST", "/api/v2/equip/start", `{"goal":""}`); code != 400 {
		t.Fatalf("empty goal: %d", code)
	}
	if code, out := callsDo(t, s.handleEquipStart, "POST", "/api/v2/equip/start", `{"goal":"Una salutació"}`); code != 202 {
		t.Fatalf("start %d %v", code, out)
	}
	waitBackground()
	code, out := callsDo(t, s.handleEquipStatus, "GET", "/api/v2/equip/status", "")
	goals, _ := out["goals"].([]any)
	if code != 200 || len(goals) != 1 {
		t.Fatalf("status %d %v", code, out)
	}
	g := goals[0].(map[string]any)
	if g["status"] != equip.StatusDone {
		t.Fatalf("goal = %v", g)
	}
	id := g["id"].(string)
	if code, out := callsDo(t, s.handleEquipStatus, "GET", "/api/v2/equip/status?id="+id, ""); code != 200 || out["goal"].(map[string]any)["branch"] != "gregal/eq-"+id {
		t.Fatalf("status id %d %v", code, out)
	}
	if code, _ := callsDo(t, s.handleEquipResume, "POST", "/x", `{"id":"`+id+`"}`); code != 409 {
		t.Fatalf("resuming a met goal: %d", code)
	}
}

func TestEquipApproverAsksThroughCalls(t *testing.T) {
	s := cridesServer(t)
	approve := s.equipApprover("aleix")
	var call llm.ToolCall
	call.Function.Name = "bash"
	call.Function.Arguments = `{"command":"go test ./..."}`
	done := make(chan bool, 1)
	go func() { done <- approve(context.Background(), call, "runs the tests") }()
	var open []callreg.Call
	for i := 0; i < 200 && len(open) == 0; i++ {
		time.Sleep(10 * time.Millisecond)
		open, _ = cridaStore().List(callreg.StateOpen, "aleix")
	}
	if len(open) != 1 || !strings.Contains(open[0].Why, "go test") || len(open[0].Options) != 2 {
		t.Fatalf("open = %+v", open)
	}
	if _, err := cridaStore().Answer(open[0].ID, "aleix", "Permet", ""); err != nil {
		t.Fatal(err)
	}
	select {
	case ok := <-done:
		if !ok {
			t.Fatal("an allowed action must pass")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the approver did not see the answer")
	}

	old := equipApproveWait
	equipApproveWait = 50 * time.Millisecond
	t.Cleanup(func() { equipApproveWait = old })
	call.Function.Arguments = `{"command":"rm -rf build"}`
	if approve(context.Background(), call, "") {
		t.Fatal("nobody answered: denied")
	}
	if open, _ := cridaStore().List(callreg.StateOpen, "aleix"); len(open) != 0 {
		t.Fatalf("an expired approval must not stay open: %+v", open)
	}
}

func TestEquipDoneRaisesDefenceQuestionsAtFull(t *testing.T) {
	s := cridesServer(t)
	gitRepo(t, s.cwd)
	s.cfg.Team.Ownership.Level = "full"
	ownershipChatTest = func(context.Context, string, string) (string, error) {
		return `[{"text":"Per què docs/hola.md?","kind":"why","file":"docs/hola.md","expected":"saludar"}]`, nil
	}
	old := newEquipRunner
	newEquipRunner = func(*Server) *equip.Runner {
		return &equip.Runner{Brain: equipFakeBrain{}, Worker: equipFakeWorker{}}
	}
	t.Cleanup(func() { waitBackground(); newEquipRunner = old; ownershipChatTest = nil })
	if code, out := callsDo(t, s.handleEquipStart, "POST", "/api/v2/equip/start", `{"goal":"Una salutació"}`); code != 202 {
		t.Fatalf("start %d %v", code, out)
	}
	waitBackground()
	var found bool
	open, _ := cridaStore().List(callreg.StateOpen, "")
	for _, c := range open {
		found = found || (c.Source == "ownership" && strings.Contains(c.Why, "1 preguntes"))
	}
	if !found {
		t.Fatalf("calls = %+v", open)
	}
	s.ownershipDueReminder(time.Now().Add(48 * time.Hour))
	open, _ = cridaStore().List(callreg.StateOpen, "")
	if len(open) != 2 {
		t.Fatalf("due reminder: %+v", open)
	}
}
