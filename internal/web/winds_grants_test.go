package web

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/agent"
)

// Pass through the actual card and answer path, without executing any tools.
func permissionCards(t *testing.T, s *Server, allow func(windAskReq) bool) *windLoopPermissions {
	t.Helper()
	events := &windLoopEvents{send: func(kind, text string) {
		if kind != "approve_request" {
			return
		}
		var req windAskReq
		if err := json.Unmarshal([]byte(text), &req); err != nil {
			t.Fatal(err)
		}
		body, _ := json.Marshal(map[string]any{"key": req.Key, "revision": req.Revision, "approve": allow(req), "remember": true})
		if rec := answerWindAsk(t, s, string(body)); rec.Code != 200 {
			t.Fatalf("answer: %d %s", rec.Code, rec.Body)
		}
	}}
	return &windLoopPermissions{runner: &windLoopTools{server: s, canAsk: true, events: events},
		scope: s.windLoopScope(), interactive: true, notRun: windNotRun}
}

func TestWindGrantsOnlyTheDisplayedDownload(t *testing.T) {
	s := decisionServer(t, decisionModel(t))
	ctx := s.interactiveWindCtx(t.Context())
	var asks []windAskReq
	p := permissionCards(t, s, func(req windAskReq) bool {
		asks = append(asks, req)
		if req.CanRemember {
			t.Error("download can be remembered")
		}
		return len(asks) == 1
	})
	for i, cmd := range []string{
		"curl -s -o app.apk https://example.com/app.apk",
		"curl -s -o x.zip https://example.com/x.zip",
		"curl -s -o app.apk https://example.com/app.apk && echo more",
		"curl -s -o app.apk https://example.com/app.apk",
	} {
		c := windPermissionCall{p, ctx, "bash", argsJSON(t, map[string]any{"command": cmd})}
		if d, why := c.confirm("download", cmd, "download"); (d == "allow") != (i == 0) || len(asks) != i+1 {
			t.Fatalf("call %d: %s (%s), %d cards", i, d, why, len(asks))
		}
	}
}

func TestWindSensitiveCallsIgnoreFullAccessAndMemory(t *testing.T) {
	s := decisionServer(t, decisionModel(t))
	s.actMode = agent.ModeAutonomous
	ctx := autonomousWindCtx(s.interactiveWindCtx(t.Context()))
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, args string }{
		{"read", argsJSON(t, map[string]any{"path": filepath.Join(home, ".ssh", "id_ed25519")})},
		{"connector", `{"action":"act","tool":"calendar_create","connection":"a"}`},
		{"gh_pr_create", `{"title":"review"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			n := 0
			p := permissionCards(t, s, func(req windAskReq) bool {
				n++
				if req.CanRemember || (tc.name == "read" && req.Kind != "credential") {
					t.Errorf("unsafe permission card: %+v", req)
				}
				return n == 1
			})
			p.scope.mode = agent.ModeAutonomous
			if store := s.permisosDelProjecte(p.scope.workspace); store != nil {
				store.Add(agent.Sig(tc.name, tc.args))
			}
			for i := 1; i <= 2; i++ {
				d, why := p.decide(ctx, tc.name, tc.args)
				if n != i || (d == "allow") != (i == 1) {
					t.Fatalf("attempt %d: %s (%s), %d cards", i, d, why, n)
				}
			}
			p.runner.canAsk = false
			if d, why := p.decide(ctx, tc.name, tc.args); d != "deny" || strings.TrimSpace(why) == "" {
				t.Errorf("background call: %s (%s)", d, why)
			}
		})
	}
}

func TestWindOldSensitiveCardsCannotPersistGrants(t *testing.T) {
	r := windDecisionRec{windAskReq: windAskReq{Type: "approve", CanRemember: true, Name: "write", Kind: "other"},
		RememberSig: "write:file", Project: t.TempDir()}
	if !r.mayRemember() {
		t.Fatal("ordinary project grant disappeared")
	}
	for _, kind := range []string{"rule", "credential", "sudo", "publish_public", "install", "download", "delete", "system"} {
		r.Kind = kind
		if r.mayRemember() {
			t.Errorf("remembered %s", kind)
		}
	}
	r.Kind = "other"
	for _, name := range []string{"connector", "gh_pr_create", "browser", "tunnel", "send_file", "publish"} {
		r.Name = name
		if r.mayRemember() {
			t.Errorf("remembered %s", name)
		}
	}
}
