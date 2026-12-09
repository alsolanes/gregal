package agent

import (
	"context"
	"strings"
	"testing"
)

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
