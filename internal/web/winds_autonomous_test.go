package web

import (
	"context"
	"testing"

	"gregal/internal/agent"
)

// «Treballa sol»: només un torn que actua passa a autònom, i aleshores el que
// Codi preguntaria («Demana abans de canviar») passa sol; el que és prohibit
// continua prohibit.
func TestAutonomousWindCtxOnlyLiftsActingTurns(t *testing.T) {
	dir := t.TempDir()
	pol := askEditsPolicy(dir)
	acting := context.WithValue(context.Background(), interactiveWindKey{}, windTurnScope{mode: agent.ModeCode, workspace: dir, policy: pol})

	if windAutonomous(acting) {
		t.Fatal("un torn normal no és autònom")
	}
	auto := autonomousWindCtx(acting)
	if !windAutonomous(auto) {
		t.Fatal("amb autonomous:true el torn ha de ser autònom")
	}
	scope := auto.Value(interactiveWindKey{}).(windTurnScope)
	write := argsJSON(t, map[string]any{"path": dir + "/index.html", "content": "hola"})
	if d, _ := pol.Decide(agent.ModeCode, "write", write); d != "ask" {
		t.Fatalf("amb «Demana abans de canviar» un torn normal pregunta: %q", d)
	}
	if d, why := scope.policy.Decide(scope.mode, "write", write); d != "allow" {
		t.Fatalf("treballant sol, escriure al projecte passa sol: %q (%s)", d, why)
	}
	if d, _ := scope.policy.Decide(scope.mode, "bash", argsJSON(t, map[string]any{"command": "sudo rm -rf /"})); d == "allow" {
		t.Fatal("una ordre prohibida continua prohibida")
	}

	// Un torn de només lectura o sense abast no es fa autònom.
	readOnly := context.WithValue(context.Background(), interactiveWindKey{}, windTurnScope{mode: agent.ModeInspect, policy: pol})
	if windAutonomous(autonomousWindCtx(readOnly)) {
		t.Fatal("un torn de només lectura no es fa autònom")
	}
	if windAutonomous(autonomousWindCtx(context.Background())) {
		t.Fatal("sense abast interactiu no hi ha res a fer autònom")
	}
}
