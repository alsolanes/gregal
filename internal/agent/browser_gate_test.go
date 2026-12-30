package agent

import (
	"strings"
	"testing"

	"gregal/internal/llm"
	"gregal/internal/tools"
)

func browserCall(id, args string) llm.ToolCall {
	c := llm.ToolCall{ID: id}
	c.Function.Name, c.Function.Arguments = "browser", args
	return c
}

func TestExecutionSessionFollowsTheReviewedTurn(t *testing.T) {
	for _, tool := range []string{"browser", "bash", "bash_background", "bash_output", "bash_kill", "delegate"} {
		turn := tornProva(ModeCode, 10)
		turn.o.Sessio = "tg:fixture-a"
		p := turn.pas(Pas{Ordre: OrdreExecuta})
		ctx := p.ToolContext(t.Context(), cridaProva("1", tool, "{}"))
		if got := executionSession(ctx, "", tool); got != turn.o.Sessio {
			t.Fatalf("%s would run in %q", tool, got)
		}
		if got := executionSession(ctx, "explicit", tool); got != "explicit" {
			t.Fatalf("overrode explicit session for %s", tool)
		}
	}
}

func TestTornBrowserReviewIsBoundToOneProposal(t *testing.T) {
	turn := tornProva(ModeCode, 10)
	turn.o.Sessio = "fixture"
	first := browserCall("shared", `{"action":"open","url":"https://one.example.org","chrome":true}`)
	second := browserCall("shared", `{"action":"open","url":"https://two.example.org","chrome":true}`)
	turn.browserGate(first, &CallPlan{})
	turn.browserGate(second, &CallPlan{})
	p := turn.pas(Pas{Ordre: OrdreExecuta})
	if len(p.browserReviews) != 2 || p.browserReviews[browserCallKey(first)].Reason == p.browserReviews[browserCallKey(second)].Reason {
		t.Fatal("two browser proposals shared an approval")
	}
	// No network call can be made with the wrong destination.
	ctx := p.ToolContext(t.Context(), first)
	_, _, err := tools.AgentBrowserAction(ctx, "fixture", "open", map[string]any{"action": "open", "url": "https://two.example.org", "chrome": true})
	if err == nil || !strings.Contains(err.Error(), "changed since review") {
		t.Fatalf("changed browser action accepted: %v", err)
	}
}

func TestBrowserApprovalCannotGrantAnotherOwnersProfile(t *testing.T) {
	t.Setenv("GREGAL_BROWSER_CDP", "127.0.0.1:1")
	tr := tornProva(ModeCode, 10)
	tr.o.Sessio = tools.OwnerKeyFor("owner") + "-mobile"
	call := browserCall("b", `{"action":"open","url":"https://example.org","chrome":true}`)
	for _, owner := range []string{"", "somebody-else", "owner"} {
		t.Setenv("GREGAL_ORDINADOR_OWNER", owner)
		pl := CallPlan{Ask: true}
		tr.browserGate(call, &pl)
		if owner == "owner" {
			if !pl.Ask || !pl.ForceAsk || pl.Fixed != "" {
				t.Fatalf("lost the owner's approval: %+v", pl)
			}
		} else if pl.Ask || pl.ForceAsk || !strings.Contains(pl.Fixed, "screenshot") {
			t.Fatalf("unanswerable prompt: %+v", pl)
		}
	}
}

func TestTornBrowserGate(t *testing.T) {
	defer tools.ForgetBrowserSites("gate-test")
	tr := &Torn{o: OpcionsTorn{Sessio: "gate-test", Mode: ModeCode, Pol: DefaultPolicy()}}

	// Acceptar un diàleg és irreversible: pregunta forçada (ni aprovació
	// automàtica ni revisor).
	pl := CallPlan{}
	tr.browserGate(browserCall("c1", `{"action":"dialog","accept":true}`), &pl)
	if !pl.Ask || !pl.ForceAsk || !tr.forcats["c1"] {
		t.Fatalf("dialog accept: %+v %v", pl, tr.forcats)
	}

	// Actuar en un lloc nou del perfil propi: pregunta normal.
	pl = CallPlan{}
	tr.browserGate(browserCall("c2", `{"action":"batch","steps":[{"action":"open","url":"https://botiga.cat/"},{"action":"click","target":"e2"}]}`), &pl)
	if !pl.Ask || pl.ForceAsk {
		t.Fatalf("lloc nou: %+v", pl)
	}

	// Llegir: la política ja ho deixa i el gate no hi posa res.
	pl = CallPlan{}
	tr.browserGate(browserCall("c3", `{"action":"open","url":"https://botiga.cat/"}`), &pl)
	if pl.Ask {
		t.Fatalf("llegir: %+v", pl)
	}

	// El Chrome de l'usuari: llegir passa la política dels modes de lectura
	// (el permís de lloc el posa el gate).
	if d, _ := DefaultPolicy().Decide(ModePlan, "browser", `{"action":"read","chrome":true}`); d != "allow" {
		t.Fatalf("pla + chrome read: %s", d)
	}
	if d, _ := DefaultPolicy().Decide(ModePlan, "browser", `{"action":"batch","steps":[{"action":"click","target":"e1"}]}`); d != "deny" {
		t.Fatalf("pla + lot que actua: %s", d)
	}
}

// El motiu de la política per a una acció del navegador diu en paraules què
// farà: mai la ref interna crua (la persona no sap què és «e142»).
func TestBrowserAskReasonSenseRefCrua(t *testing.T) {
	for _, args := range []string{
		`{"action":"click","target":"e142"}`,
		`{"action":"type","target":"e142","text":"auriculars"}`,
		`{"action":"select","target":"e142","option":"Andorra"}`,
	} {
		d, reason := DefaultPolicy().Decide(ModeCode, "browser", args)
		if d != "ask" || !strings.HasPrefix(reason, BrowserAskPrefix) || strings.Contains(reason, "e142") || !strings.Contains(reason, "element desconegut") {
			t.Fatalf("%s: %s %q", args, d, reason)
		}
		// El motiu del permís de lloc es manté darrere de la descripció;
		// el de la política se substitueix.
		got := BrowserAskReason("ask-reason-test", args, "Navegador: actuar a exemple.com", false)
		if !strings.HasSuffix(got, " — Navegador: actuar a exemple.com") || strings.Contains(got, "e142") {
			t.Fatalf("amb motiu de lloc: %q", got)
		}
		if got := BrowserAskReason("ask-reason-test", args, reason, true); strings.HasPrefix(got, BrowserAskPrefix) || !strings.Contains(got, "unknown element") {
			t.Fatalf("motiu de la política: %q", got)
		}
	}
	if got := BrowserAskReason("ask-reason-test", `{"action":"click","target":"e1"}`, "", false); got != "Clic a un element desconegut de la pàgina" {
		t.Fatalf("buit: %q", got)
	}
}
