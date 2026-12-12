package tools

import "testing"

// Esborrar les proves que l'agent ha deixat a la carpeta temporal no demana permís;
// la carpeta temporal sencera, un glob al primer nivell o sortir-ne amb «..» sí.
func TestDeleteInTempDoesNotAsk(t *testing.T) {
	for _, cmd := range []string{
		"rm -rf /tmp/prova-gregal",
		"rm -f /tmp/x/y.txt /tmp/z.log",
		`rm -rf "$TMPDIR/build-123"`,
		"find /tmp/prova -delete",
	} {
		if r, risky := Risky(cmd, "/home/u/proj", "/home/u"); risky {
			t.Errorf("%q asks: %+v", cmd, r)
		}
	}
	for _, cmd := range []string{
		"rm -rf /tmp",
		"rm -rf /tmp/",
		"rm -rf /tmp/*",
		"rm -rf /tmp/../etc",
		"rm -rf /var/log/x",
	} {
		if _, risky := Risky(cmd, "/home/u/proj", "/home/u"); !risky {
			t.Errorf("%q does not ask", cmd)
		}
	}
}

func TestTempWorkspaceDoesNotOwnSiblingProjects(t *testing.T) {
	for _, target := range []string{"/tmp/team", "/tmp/team/other", "/tmp/team/app", "/tmp/other/../team"} {
		if _, risky := Risky("rm -rf "+target, "/tmp/team/app", "/tmp/team"); !risky {
			t.Errorf("expected approval for %s", target)
		}
	}
}
