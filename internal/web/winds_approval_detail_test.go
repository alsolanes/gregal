package web

import (
	"context"
	"strings"
	"testing"

	"gregal/internal/agent"
)

func TestWindExternalActionNeedsReviewableDetails(t *testing.T) {
	s := decisionServer(t, decisionModel(t))
	ctx := s.interactiveWindCtx(t.Context())
	for _, tc := range []struct{ name, args, heading, value string }{
		{"connector", `{"action":" act ","tool":"gmail_draft","connection":"personal","arguments":{"to":"anna@example.org","body":"Dijous a les cinc","cc":["bea@example.org"]}}`, "gmail_draft", "Dijous a les cinc"},
		{"gh_pr_create", `{"title":"Test","body":"Check me","base":"main","branch":"codex/test"}`, "GitHub", "codex/test"},
		{"mcp_notes_create", `{"title":"Big ID","number":9007199254740993}`, "mcp_notes_create", "9007199254740993"},
		{"app", `{"action":"start","name":"demo","dir":"demo","command":"git push origin demo && node server.js"}`, "demo", "git push origin demo && node server.js"},
		{"tunnel", `{"action":"start","target":"3000"}`, "tunnel", "3000"},
		{"screenshot", `{"target":"screen"}`, "", "screen"},
		{"browser", `{"action":"batch","steps":[{"action":"open","url":"https://example.org"},{"action":"type","text":"` + strings.Repeat("x", 130) + ` FINAL","enter":true}]}`, "example.org", " FINAL"},
	} {
		count := 0
		p := permissionCards(t, s, func(req windAskReq) bool {
			count++
			if req.CanRemember || !strings.Contains(req.What, tc.heading) || !strings.Contains(req.Detail, tc.value) {
				t.Fatalf("missing action or incomplete details: %+v", req)
			}
			if tc.name == "connector" && (!strings.Contains(req.What, "personal") || !strings.Contains(req.Detail, "anna@example.org") || !strings.Contains(req.Detail, "bea@example.org")) {
				t.Fatal("account or recipient missing")
			}
			return true
		})
		p.scope.mode = agent.ModeAutonomous
		p.scope.policy.Tools = map[string]string{tc.name: "allow"}
		if d, why := p.decide(ctx, tc.name, tc.args); d != "allow" || count != 1 {
			t.Fatalf("%s: %s (%s), %d", tc.name, d, why, count)
		}
		if tc.name == "connector" && p.runner.approvedAccounts.get(tc.args) != s.windConnectorTitle(tc.args) {
			t.Fatal("not bound to reviewed account")
		}
	}
}

func TestWindExternalActionRejectsSensitiveOrIncompleteDetails(t *testing.T) {
	s := decisionServer(t, decisionModel(t))
	for _, args := range []string{
		`{"arguments":[{"api\u005fkey":"abc"}]}`, `{"params":{"Authorization":"some secret"}}`, `{"body":"sk-` + strings.Repeat("x", 24) + `"}`,
		`{"body":"` + strings.Repeat("x", 33<<10) + `"}`,
	} {
		if details, ok := s.externalActionDetail(args); ok || details != "" {
			t.Fatal("asked to approve a hidden credential or incomplete payload")
		}
	}
}

func TestWindExternalActionCannotFollowReboundAccount(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := hubTestServer(t)
	f := newFakeProvider(t)
	useNotesConnector(t, s, f)
	connectAccount(t, s, f, `{"service":"mcp","provider":"notes","returnTo":"xyz.solanes.gregal://connexions"}`, "anna@example.org")
	args := `{"action":"act","tool":"create_note","connection":"anna@example.org"}`
	ctx := context.WithValue(t.Context(), windAccountApprovalKey{}, "a different account")
	if _, err := s.runConnectorTool(ctx, args); err == nil || !strings.Contains(err.Error(), "changed after approval") {
		t.Fatalf("unbound approval: %v", err)
	}
}

func TestWindPersonalControlRequiresHandoff(t *testing.T) {
	s := decisionServer(t, decisionModel(t))
	s.actMode = agent.ModeAutonomous
	ctx := autonomousWindCtx(s.interactiveWindCtx(t.Context()))
	p := permissionCards(t, s, func(req windAskReq) bool {
		t.Fatal("offered a general approval for an action requiring handoff")
		return false
	})
	p.scope.mode = agent.ModeAutonomous
	for _, args := range []string{`{"action":"click","target":"Change password"}`,
		`{"action":"batch","steps":[{"action":"click","target":"Confirmar transferencia"}]}`} {
		if d, why := p.decide(ctx, "browser", args); d != "deny" || !strings.Contains(why, "handoff") {
			t.Fatalf("personal action should require handoff, got %s (%s)", d, why)
		}
	}
}

func TestWindBlockedBrowserNeverWaitsForPermission(t *testing.T) {
	t.Setenv("GREGAL_BROWSER_CDP", "127.0.0.1:1")
	t.Setenv("GREGAL_ORDINADOR_OWNER", "")
	s := decisionServer(t, decisionModel(t))
	s.id = strings.Repeat("a", 64) + "-mobile"
	p := permissionCards(t, s, func(req windAskReq) bool {
		t.Fatal("account cannot use this browser even after approval")
		return false
	})
	ctx := s.interactiveWindCtx(t.Context())
	for _, args := range []string{
		`{"action":"open","url":"https://example.org/","chrome":true}`,
		`{"action":"batch","steps":[{"action":"open","url":"http://localhost:9000/"}]}`,
	} {
		if d, why := p.decide(ctx, "browser", args); d != "deny" || !strings.Contains(why, "screenshot") {
			t.Fatalf("%s: %s (%s)", args, d, why)
		}
	}
}

func TestWindSensitiveVaultUseAndBrowserActions(t *testing.T) {
	s := decisionServer(t, decisionModel(t))
	s.actMode = agent.ModeAutonomous
	ctx := autonomousWindCtx(s.interactiveWindCtx(t.Context()))
	cards := 0
	p := permissionCards(t, s, func(req windAskReq) bool {
		cards++
		if req.CanRemember || (req.Kind != "credential" && req.Kind != "browser") {
			t.Fatalf("weak approval %+v", req)
		}
		return true
	})
	p.scope.mode = agent.ModeAutonomous
	for i, tc := range []struct{ name, args string }{
		{"bash", `{"command":"echo {{secret:weather}}"}`},
		{"bash", `{"command":"echo \u007b\u007bsecret:weather}}"}`},
		{"browser", `{"action":"click","target":"Send"}`},
		{"browser", `{"action":"dialog","accept":true}`},
		{"browser", `{"action":"open","url":"https://example.org/","chrome":true}`},
		{"browser", `{"action":"batch","steps":[{"action":"click","target":"Paga"}]}`},
		{"browser", `{"action":"key","key":"Enter"}`},
		{"browser", `{"action":"eval","js":"document.title"}`},
		{"browser", `{"action":"upload","path":"document"}`},
	} {
		if d, why := p.decide(ctx, tc.name, tc.args); d != "allow" || cards != i+1 {
			t.Fatalf("%s: %s (%s), %d", tc.args, d, why, cards)
		}
	}
	p.scope.policy.Tools = map[string]string{"browser": "ask"}
	before := cards
	if d, _ := p.decide(ctx, "browser", `{"action":"read"}`); d != "allow" || cards != before+1 {
		t.Fatal("explicit ask ignored")
	}
	p.runner.canAsk = false
	if d, _ := p.decide(ctx, "browser", `{"action":"upload","path":"document"}`); d != "deny" {
		t.Fatal("unattended upload")
	}
	for _, name := range []string{"bash", "bash_background"} {
		if d, _ := p.decide(ctx, name, `{"command":"echo {{secret:weather}}"}`); d != "deny" {
			t.Fatal("unattended credential use")
		}
	}
	if strings.Contains(maskSecrets("a=123", []string{"123"}), "123") {
		t.Fatal("short credential visible")
	}
}

func TestWindPermissionServerToolsRespectConfigAndReadOnly(t *testing.T) {
	s := decisionServer(t, decisionModel(t))
	ctx := s.interactiveWindCtx(t.Context())
	p := permissionCards(t, s, func(req windAskReq) bool { t.Fatalf("unexpected prompt: %s", req.Name); return false })
	p.spot = &windParkSpot{wind: "xaloc", thread: "t1"}
	for _, tc := range []struct{ name, args string }{
		{"secret", `{"id":"test"}`}, {"connector", `{"action":"request"}`}, {"remind", `{}`}, {"watch", `{}`},
		{"browser", `{"action":"handoff"}`}, {"calaix", `{"action":"put"}`}, {"doc", `{}`}, {"image", `{}`}, {"wind", `{}`},
		{"notebook", `{"op":"run"}`}, {"dashboard_save", `{}`}, {"app", `{"action":"start","command":"node server.js"}`},
	} {
		p.scope.policy.Tools = map[string]string{tc.name: "deny"}
		p.scope.mode = agent.ModeCode
		if d, _ := p.decide(ctx, tc.name, tc.args); d != "deny" {
			t.Fatalf("config ignored: %s", tc.name)
		}
		p.scope.policy.Tools = map[string]string{tc.name: "allow"}
		p.scope.mode = agent.ModeInspect
		if d, _ := p.decide(ctx, tc.name, tc.args); d != "deny" {
			t.Fatalf("read-only ignored: %s", tc.name)
		}
	}
}
