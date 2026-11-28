package web

import (
	"testing"
	"time"
)

func TestSpeedOfSplitsPromptAndGeneration(t *testing.T) {
	// 32k de prompt en 22,5 s (prefill del qwen local) i 380 tokens en 10 s.
	pp, tg := speedOf(32000, 0, 380, 22500*time.Millisecond, 10*time.Second)
	if pp != 1422.2 || tg != 38 {
		t.Fatalf("pp=%v tg=%v, want 1422.2 and 38", pp, tg)
	}
	// La part que ve de la cache no compta com a processada.
	if pp, _ := speedOf(41000, 39000, 10, 2*time.Second, time.Second); pp != 1000 {
		t.Fatalf("cached tokens counted: pp=%v", pp)
	}
	// Quasi tot a la cache: el temps és latència, no processament.
	if pp, _ := speedOf(10782, 10624, 46, 1968*time.Millisecond, 356*time.Millisecond); pp != 0 {
		t.Fatalf("latency reported as pp=%v", pp)
	}
	// Massa curt per mesurar: zero, no un número absurd.
	if pp, tg := speedOf(100, 0, 1, 10*time.Millisecond, 10*time.Millisecond); pp != 0 || tg != 0 {
		t.Fatalf("pp=%v tg=%v, want 0", pp, tg)
	}
}
