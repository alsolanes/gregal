package agent

import (
	"strings"
	"testing"

	"gregal/internal/llm"
)

// El motiu d'interrupció arriba cru del client («provider https://…: dial
// tcp: lookup …»). A la conversa de l'usuari hi ha d'arribar una frase
// humana, sense URL ni la paraula «provider https».
func TestMotiuDNSNoFiltraURL(t *testing.T) {
	cru := `provider https://opencode.ai/zen/go/v1: Post "https://opencode.ai/zen/go/v1/chat/completions": dial tcp: lookup opencode.ai: no such host (host not found: check the provider base_url); provider https://opencode.ai/zen/go/v1: Post "https://opencode.ai/zen/go/v1/chat/completions": dial tcp: lookup opencode.ai: no such host (host not found: check the provider base_url)`
	for _, lang := range []string{"ca", "en"} {
		out := ResumDeFeina([]llm.Message{{Role: "user", Content: "hola"}}, cru, lang)
		if strings.Contains(strings.ToLower(out), "https://") {
			t.Errorf("lang %s: la URL del proveïdor ha filtrat al resum: %s", lang, out)
		}
		if strings.Contains(out, "dial tcp") || strings.Contains(out, "provider https") {
			t.Errorf("lang %s: error cru visible: %s", lang, out)
		}
		if !strings.Contains(out, "proveïdor") && !strings.Contains(out, "provider") {
			t.Errorf("lang %s: el resum no diu res del proveïdor: %s", lang, out)
		}
	}
}

// Els errors que la gent es troba de debò tenen una frase pròpia, en els dos
// idiomes, i cap no deixa passar la URL del proveïdor ni el text de Go.
func TestMotiuAmableCobreixElsErrorsCorrents(t *testing.T) {
	const prov = "provider https://api.example.com/v1: "
	casos := map[string]string{
		prov + `HTTP 402: {"error":"Insufficient Balance"}`:                                                           "saldo",
		prov + `HTTP 429: {"error":{"code":"insufficient_quota"}}`:                                                    "saldo",
		prov + `HTTP 403: {"error":"forbidden"}`:                                                                      "no permet",
		prov + `HTTP 404: {"error":"model not found"}`:                                                                "no existeix",
		"el stream del model s'ha interromput abans del senyal":                                                       "s'ha tallat",
		prov + `Post "https://api.example.com/v1/chat/completions": read tcp 10.0.0.2:5123: connection reset by peer`: "s'ha tallat",
	}
	for cru, vol := range casos {
		ca, en := motiuAmable(cru, "ca"), motiuAmable(cru, "en")
		if !strings.Contains(ca, vol) {
			t.Errorf("%q: en català diu %q, hi esperava %q", cru, ca, vol)
		}
		if en == "" || en == ca {
			t.Errorf("%q: sense versió anglesa pròpia (%q)", cru, en)
		}
		for _, out := range []string{ca, en} {
			if strings.Contains(out, "http") || strings.Contains(out, "example.com") || strings.Contains(out, "tcp") {
				t.Errorf("%q: l'error cru ha filtrat: %q", cru, out)
			}
		}
	}
}

// El pressupost de passos exhaurit és el cas normal d'una resposta parcial:
// no és un error i no ha de sortir com a «no s'ha pogut completar».
func TestMotiuPassosNoEsUnError(t *testing.T) {
	for _, lang := range []string{"ca", "en"} {
		if got := motiuAmable(MotiuPassos, lang); got != "" {
			t.Errorf("lang %s: el pressupost de passos s'explica com un error: %q", lang, got)
		}
	}
}
