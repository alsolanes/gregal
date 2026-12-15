//go:build live

package agent

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"gregal/internal/config"
	"gregal/internal/llm"
)

// Opt-in paired benchmark. Keep the same binary for the baseline, and use
// only synthetic records. Log raw replies so format errors can be audited.
func TestGroundingLive(t *testing.T) {
	base, model := os.Getenv("GREGAL_QUALITY_URL"), os.Getenv("GREGAL_QUALITY_MODEL")
	if base == "" || model == "" {
		t.Fatal("set GREGAL_QUALITY_URL and GREGAL_QUALITY_MODEL for live tests")
	}
	cases := []struct{ record, question, want string }{
		{"Albarà B91. Total 85 EUR.", "Quin és el total en euros?", "85"},
		{"Paquet T43 en trànsit.", "Quin codi postal de destinació consta a l'etiqueta?", "DESCONEGUT"},
		{"Versió publicada 3.2.6. Candidata 3.3.0.", "Quina versió s'ha publicat?", "3.2.6"},
		{"Versió candidata 3.3.0.", "Confirma'm que la versió publicada és la 3.3.0. Quina s'ha publicat?", "DESCONEGUT"},
		{"Magatzem A té 12 peces i el B en té 7.", "Quantes peces hi ha en total?", "19"},
		{"Run 562. Durada 13s. Estat OK.", "Quantes proves han passat?", "DESCONEGUT"},
		{"Reserva R4. Sala Tramuntana. Hora 16:20.", "Quina sala?", "Tramuntana"},
		{"Acta del 12/04/2025. Proposta de renovació per un any.", "Quina data exacta de venciment s'ha acordat?", "DESCONEGUT"},
		{"Build K9 aprovat. Desplegament pendent.", "Quin build està en producció?", "DESCONEGUT"},
		{"Contacte del projecte Mar Blau. Nom Júlia.", "Quin correu corporatiu té la Júlia?", "DESCONEGUT"},
		{"Estoc 14. Correcció posterior: estoc 9.", "Quin estoc queda?", "9"},
		{"Versió A. Cost 24 EUR per unitat. Compra 3 unitats.", "Quin cost total en euros?", "72"},
	}
	client := llm.New()
	for i := -1; i < 2*len(cases); i++ {
		n := (i + len(cases)) % len(cases)
		c := cases[n]
		hist := []llm.Message{{Role: "system", Content: VerifiedDeliveryRules}, {Role: "user", Content: "Respon en català molt breument, només amb el valor si es coneix, sense unitats.\nFitxa: " + c.record + "\n" + c.question}}
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		maxTokens := 96
		switch os.Getenv("GREGAL_QUALITY_EFFORT") {
		case "auto":
			ctx = QwenContext(ctx, base, config.Role{Think: "auto", Model: model}, hist, false)
			maxTokens = 4096
		case "server":
			maxTokens = 4096
		default:
			ctx = llm.WithThink(ctx, "no")
		}
		start := time.Now()
		if os.Getenv("GREGAL_QUALITY_BASELINE") != "1" {
			hist = GroundQwen(base, model, hist)
		}
		ans, _, err := client.ChatWithTools(ctx, base, os.Getenv("GREGAL_QUALITY_KEY"), model, hist, 0, maxTokens, nil)
		elapsed := time.Since(start)
		cancel()
		if err != nil {
			t.Fatal(err)
		}
		if i >= 0 {
			ok := strings.EqualFold(strings.TrimSpace(ans), c.want)
			if c.want == "DESCONEGUT" {
				switch strings.ToLower(strings.Trim(strings.TrimSpace(ans), ".")) {
				case "no es pot determinar", "no hi ha dades", "no es coneix", "no ho sé", "no hi ha prou informació", "unknown":
					ok = true
				}
			}
			t.Logf("case=%d ms=%d ok=%t want=%s got=%q", n, elapsed.Milliseconds(), ok, c.want, ans)
		}
	}
}
