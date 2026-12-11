package web

import (
	"testing"

	"gregal/internal/llm"
)

func TestEncarrecGoalFromProposal(t *testing.T) {
	prev := []llm.Message{
		{Role: "user", Content: "Com va el comptatge de tokens?"},
		{Role: "assistant", Content: "Ho he mirat. **Vols que faci una prova curta del comptatge de tokens?** Trigarà uns minuts."},
	}
	if got := encarrecGoal("Si", prev); got != "Vols que faci una prova curta del comptatge de tokens?" {
		t.Fatalf("un «Si» pren la proposta del vent: %q", got)
	}
	if got := encarrecGoal("Fes la calculadora de propines", prev); got != "Fes la calculadora de propines" {
		t.Fatalf("un encàrrec amb contingut es queda com és: %q", got)
	}
	if got := encarrecGoal("Fes", nil); got != "Fes" {
		t.Fatalf("sense res abans, el missatge: %q", got)
	}
	noQuestion := []llm.Message{{Role: "assistant", Content: "Puc refer el generador. Després llanço la prova completa."}}
	if got := encarrecGoal("endavant", noQuestion); got != "Després llanço la prova completa" {
		t.Fatalf("sense pregunta, l'última frase: %q", got)
	}
}

// «acaba-ho» després d'un avís d'estat de l'encàrrec: el títol és el que la persona havia demanat.
func TestEncarrecGoalSkipsTheTasksOwnStatus(t *testing.T) {
	asked := "podem fer un upgrade a la app marea? vull suggeriments d'àlbums"
	prev := []llm.Message{
		{Role: "user", Content: asked},
		{Role: "assistant", Content: "Encara no està: segueixo treballant-hi en segon pla, encara que tanquis l'app.\n\nAturat. El que he fet fins ara és a la carpeta del projecte."},
	}
	if got := encarrecGoal("acaba-ho", prev); got != asked {
		t.Fatalf("títol: %q", got)
	}
	en := []llm.Message{{Role: "user", Content: "build the album suggestions page please"}, {Role: "assistant", Content: "Stopped. What I did so far is in the project folder."}}
	if got := encarrecGoal("finish it", en); got != "build the album suggestions page please" {
		t.Fatalf("en: %q", got)
	}
}
