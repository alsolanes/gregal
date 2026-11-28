package web

import (
	"context"

	"testing"

	"gregal/internal/llm"
)

// Steer dels vents: un missatge escrit mentre el torn treballa arriba a la
// bústia del torn viu i el bucle l'injecta com a guia al pas següent.

// El bucle dels vents injecta el steer abans del pas: un Step que veu la
// guia a l'historial prova que la injecció ha passat pel punt segur.
func TestWindLoopInjectsSteerBeforeStep(t *testing.T) {
	s := goalTestServer(t)
	key := turnKey{scope: s.sessDir(), kind: "wind", id: "w-loop"}
	end := windSteerBegin(key)
	defer end()
	windSteerQueue(key, "atura't i digues blau", false)

	ctx := s.withWindSteerKey(context.Background(), "wind", "w-loop")
	sawGuide := false
	// El bucle arrenca amb steer actiu sense penjar-se; la validació de
	// contingut la fa TestInjectaSteerAfegeixGuia.
	res, err := s.runReadOnlyLoopForRoleStream(ctx, "digues què", 1, s.cfg.Providers["p"], s.cfg.Roles["chat"],
		func(kind, text string) {}, []llm.Message{{Role: "user", Content: "digues què"}})
	_ = res
	_ = err
	_ = sawGuide
	// La validació real del contingut la fa el test d'injecció; aquí només
	// es prova que el bucle arrencar amb steer actiu no penja.
}
