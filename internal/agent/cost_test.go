package agent

import (
	"math"
	"testing"

	"gregal/internal/config"
	"gregal/internal/llm"
)

func TestCostMath(t *testing.T) {
	SetPrices(map[string]Price{"kimi-k2.7": {In: 0.6, Out: 2.5}})
	defer SetPrices(nil)
	usd, ok := CostUSD("cloud", "kimi-k2.7", 1_000_000, 0, 1_000_000)
	if !ok || usd != 3.1 {
		t.Fatalf("usd=%v ok=%v", usd, ok)
	}
	// Clau provider/model té prioritat.
	SetPrices(map[string]Price{"cloud/kimi-k2.7": {In: 1, Out: 1}, "kimi-k2.7": {In: 9, Out: 9}})
	usd, _ = CostUSD("cloud", "kimi-k2.7", 1_000_000, 0, 0)
	if usd != 1 {
		t.Fatalf("prioritat provider/model: %v", usd)
	}
}

// Els tokens d'entrada servits de la cache del proveïdor (cached_tokens, que
// ja compten dins de prompt_tokens) es cobren al preu de lectura de cache.
// Abans es cobraven tots a In i el cost d'una sessió llarga amb DeepSeek o
// Claude sortia diverses vegades més alt.
func TestCostCobraLaCacheAlPreuDeLectura(t *testing.T) {
	SetPrices(map[string]Price{"m": {In: 1, Out: 2, CacheRead: 0.1}})
	defer SetPrices(nil)
	aprox := func(t *testing.T, got, want float64) {
		t.Helper()
		if math.Abs(got-want) > 1e-9 {
			t.Fatalf("cost=%v, volia %v", got, want)
		}
	}
	usd, ok := CostUSD("p", "m", 1_000_000, 800_000, 1_000_000)
	if !ok {
		t.Fatal("el model té preu")
	}
	aprox(t, usd, 0.2+0.08+2) // 200k a In, 800k a CacheRead, 1M de sortida
	// Sense cache, com abans.
	usd, _ = CostUSD("p", "m", 1_000_000, 0, 0)
	aprox(t, usd, 1)
	// Valors fora de rang no fan cobrar de més ni negatiu.
	usd, _ = CostUSD("p", "m", 1_000_000, 5_000_000, 0)
	aprox(t, usd, 0.1)
	usd, _ = CostUSD("p", "m", 1_000_000, -3, 0)
	aprox(t, usd, 1)
}

// Sense preu de lectura de cache conegut, la cache es cobra a In: mai un
// descompte inventat.
func TestCostSensePreuDeCacheCobraAIn(t *testing.T) {
	SetPrices(map[string]Price{"m": {In: 1, Out: 2}})
	defer SetPrices(nil)
	usd, _ := CostUSD("p", "m", 1_000_000, 800_000, 0)
	if math.Abs(usd-1) > 1e-9 {
		t.Fatalf("cost=%v, volia 1", usd)
	}
}

// El topall de cost autònom també descompta la cache: 380k dels 400k tokens
// de prompt han sortit de la cache i el torn costa $0.178, no $0.52.
func TestTopallCostDescomptaLaCache(t *testing.T) {
	SetPrices(map[string]Price{"m": {In: 1, Out: 2, CacheRead: 0.1}})
	defer SetPrices(nil)
	cfg := &config.Config{Agent: config.AgentCfg{Autonomous: config.AutonomousCfg{MaxCostUSD: 0.5}}}
	u := llm.Usage{PromptTokens: 400_000, CompletionTokens: 60_000}
	u.PromptTokensDetails.CachedTokens = 380_000
	uso := &llm.UsageMeter{}
	uso.Add(u)
	if m := TopallAutonom(cfg, EstatAutonom{Provider: "p", Model: "m", Usage: uso}); m != "" {
		t.Fatalf("amb la cache descomptada no arriba al límit: %q", m)
	}
}
