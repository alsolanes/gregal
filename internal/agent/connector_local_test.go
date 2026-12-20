package agent

import (
	"context"
	"strings"
	"testing"
)

func TestExternalActionsRequireThePerson(t *testing.T) {
	for name, args := range map[string]string{
		"connector":    `{"action":" ACT ","connection":"a","tool":"calendar_create"}`,
		"gh_pr_create": `{"title":"review"}`,
	} {
		p := &Policy{Tools: map[string]string{name: "allow"}}
		for _, mode := range []string{ModeCode, ModeDebug, ModeAutonomous} {
			if d, why, person := p.DecideAmbPersona(mode, name, args); d != "ask" || !person || why == "" {
				t.Errorf("%s/%s: %s (%s), personal=%v", mode, name, d, why, person)
			}
		}
		if d, _ := p.Decide(ModeInspect, name, args); d != "deny" {
			t.Errorf("inspect/%s: %s", name, d)
		}
		p.Tools[name] = "deny"
		if d, _ := p.Decide(ModeAutonomous, name, args); d != "deny" {
			t.Errorf("explicit denial of %s: %s", name, d)
		}
	}
	if d, _ := DefaultPolicy().Decide(ModeAutonomous, "connector", `{"action":"read"}`); d != "allow" {
		t.Fatal("reading a connected account should not ask")
	}
}

// Sense servidor web, l'eina connector és la del procés (els comptes de
// Google locals); sense res instal·lat, diu que cal el servidor. El que
// torna porta la marca de contingut extern, com el connector del servidor.
func TestConnectorRunsInProcessWhenInstalled(t *testing.T) {
	if _, _, err := ExecCtx(context.Background(), "", t.TempDir(), "connector", `{"action":"list"}`); err == nil || !strings.Contains(err.Error(), "web server") {
		t.Fatalf("sense connector local: %v", err)
	}
	var got string
	SetLocalConnector(func(_ context.Context, args string) (string, error) { got = args; return "No connected accounts.", nil })
	t.Cleanup(func() { SetLocalConnector(nil) })
	out, _, err := ExecCtx(context.Background(), "", t.TempDir(), "connector", `{"action":"list"}`)
	if err != nil || out != MarcaExtern("connector", "No connected accounts.") || !strings.Contains(got, "list") {
		t.Fatalf("connector local: %q %v (%s)", out, err, got)
	}
	// L'aprovació de cada acció no canvia: act es demana.
	if d, _ := DefaultPolicy().For("connector", `{"action":"act","connection":"con-1","tool":"calendar_create"}`); d != "ask" {
		t.Fatalf("act: %s", d)
	}
}
