package agent

import (
	"testing"
)

func TestCostMath(t *testing.T) {
	SetPrices(map[string]Price{"kimi-k2.7": {In: 0.6, Out: 2.5}})
	defer SetPrices(nil)
	usd, ok := CostUSD("cloud", "kimi-k2.7", 1_000_000, 1_000_000)
	if !ok || usd != 3.1 {
		t.Fatalf("usd=%v ok=%v", usd, ok)
	}
	// Clau provider/model té prioritat.
	SetPrices(map[string]Price{"cloud/kimi-k2.7": {In: 1, Out: 1}, "kimi-k2.7": {In: 9, Out: 9}})
	usd, _ = CostUSD("cloud", "kimi-k2.7", 1_000_000, 0)
	if usd != 1 {
		t.Fatalf("prioritat provider/model: %v", usd)
	}
}
