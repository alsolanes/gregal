package web

import (
	"strings"
	"testing"

	"gregal/internal/agent"
)

func TestWindLoopReadOnlyPermissions(t *testing.T) {
	s := goalTestServer(t)
	scope := s.windLoopScope()
	scope.mode = agent.ModeInspect
	p := windLoopPermissions{runner: &windLoopTools{server: s, events: &windLoopEvents{}}, scope: scope, notRun: planNotRun}
	for _, name := range []string{"remind", "remind_edit", "routine_teach", "routine", "watch", "secret"} {
		if d, reason := p.decide(t.Context(), name, "{}"); d != "deny" || reason == "" {
			t.Errorf("%s: %q %q", name, d, reason)
		}
	}
	if d, reason := p.decide(t.Context(), "remind_list", "{}"); d != "allow" {
		t.Errorf("list: %q %q", d, reason)
	}
	if len(p.skipped) != 0 {
		t.Fatal("hard denials treated as pending approvals")
	}
}

func TestWindLoopTunnelNeedsApprovalWithoutAudience(t *testing.T) {
	s := goalTestServer(t)
	p := windLoopPermissions{runner: &windLoopTools{server: s}, scope: s.windLoopScope(), notRun: windNotRun}
	c := windPermissionCall{&p, t.Context(), "tunnel", `{"action":"start"}`}
	for _, initial := range []string{"ask", "allow"} {
		if d, reason := c.checkRisk(initial, ""); d != "deny" || !strings.HasPrefix(reason, windNotRun) {
			t.Fatalf("open from %s: %q %q", initial, d, reason)
		}
	}
	c.args = `{"action":"stop"}`
	if d, reason := c.checkRisk("ask", ""); d != "allow" {
		t.Fatalf("close: %q %q", d, reason)
	}
	if len(p.skipped) != 2 {
		t.Fatalf("skipped: %v", p.skipped)
	}
}
