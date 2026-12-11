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
