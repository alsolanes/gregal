package web

import (
	"strings"
	"testing"

	"gregal/internal/agent"
)

// Una eina que s'ofereix al model no pot ser desconeguda per als permisos:
// web_images ho era i totes les webs es quedaven sense fotos.
func TestEveryOfferedToolIsKnownToThePolicy(t *testing.T) {
	specs := windSpecs()
	if len(specs) == 0 {
		t.Fatal("no specs")
	}
	for _, s := range specs {
		if s.Name == "secret" {
			continue // the server answers it before the policy is asked
		}
		if _, why := (&agent.Policy{ToolLookup: true}).For(s.Name, "{}"); strings.HasPrefix(why, "eina desconeguda") {
			t.Errorf("%s is offered to the model but refused as unknown", s.Name)
		}
	}
}
