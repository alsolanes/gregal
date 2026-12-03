package agent

import (
	"fmt"
	"strings"
	"sync"

	"gregal/internal/catalog"
	"gregal/internal/config"
	"gregal/internal/llm"
)

// Price és USD per milió de tokens (in = input, out = output).
// CacheRead és el preu dels tokens d'entrada que el proveïdor serveix de la
// seva cache de prompt (DeepSeek, Claude, OpenAI); 0 vol dir que no se sap i
// aquests tokens es cobren a In, com abans.
type Price struct {
	In, Out   float64
	CacheRead float64
}

var (
	costMu sync.RWMutex
	prices = map[string]Price{}
)

// SetPrices desa la taula de preus (clau: nom de model, o "provider/model").
// Mapa buit = sense preus = no es mostra cap cost (mai s'inventa).
func SetPrices(p map[string]Price) {
	costMu.Lock()
	defer costMu.Unlock()
	prices = map[string]Price{}
	for k, v := range p {
		prices[strings.ToLower(strings.TrimSpace(k))] = v
	}
}

// SetupPrices carrega la taula del config (agent.SetupPrices a l'arrencada)
// i activa el catàleg de models (internal/catalog). Els models dels rols que
// el config no té preu el prenen del catàleg, en segon pla perquè la
// primera baixada no aturi l'arrencada; el preu del config mana sempre.
func SetupPrices(cfg *config.Config) {
	p := map[string]Price{}
	for k, v := range cfg.Cost {
		p[k] = Price{In: v.In, Out: v.Out, CacheRead: v.CacheRead}
	}
	SetPrices(p)
	catalog.Configure(CatalegActiu(cfg), "")
	// Tots els fronts criden SetupPrices en arrencar amb el config carregat:
	// és el lloc on també es configura l'eina lsp.
	SetupLSP(cfg)
	if CatalegActiu(cfg) {
		// La còpia dels rols es fa aquí, abans de la goroutine: qui ha
		// cridat pot continuar tocant el config (els tests de Telegram
		// hi afegeixen rols) mentre es baixa el catàleg.
		go preusDelCataleg(rolsAmbPreu(cfg))
	}
}

// rolPreu és el que cal d'un rol per buscar-ne el preu al catàleg.
type rolPreu struct{ provider, base, model string }

func rolsAmbPreu(cfg *config.Config) []rolPreu {
	if cfg == nil {
		return nil
	}
	var out []rolPreu
	for _, r := range cfg.Roles {
		prov, ok := cfg.Providers[r.Provider]
		if !ok || esLocal(prov.BaseURL, r.Provider) {
			continue
		}
		out = append(out, rolPreu{r.Provider, prov.BaseURL, r.Model})
	}
	return out
}

// CatalegActiu diu si el config deixa fer servir el catàleg de models.
func CatalegActiu(cfg *config.Config) bool {
	return cfg != nil && !strings.EqualFold(strings.TrimSpace(cfg.ModelsCatalog), "off")
}

// PreusDelCataleg afegeix els preus del catàleg als models dels rols que no
// en tenen. Només els d'un proveïdor identificat per l'adreça: un model que
// ofereixen diversos proveïdors no té un preu únic.
func PreusDelCataleg(cfg *config.Config) {
	preusDelCataleg(rolsAmbPreu(cfg))
}

func preusDelCataleg(rols []rolPreu) {
	for _, r := range rols {
		m, origen, ok := catalog.Lookup(r.base, r.model)
		if !ok || origen == "" || !m.HasCost {
			continue
		}
		clau := strings.ToLower(r.provider + "/" + r.model)
		costMu.Lock()
		if _, ja := prices[clau]; !ja {
			if _, jaModel := prices[strings.ToLower(r.model)]; !jaModel {
				prices[clau] = Price{In: m.In, Out: m.Out, CacheRead: m.CacheRead}
			}
		}
		costMu.Unlock()
	}
}

// CostUSD calcula el cost d'una sessió. ok=false si el model no té preu
// (locals i desconeguts: no mostrar res abans que un número inventat).
// cached és la part de up que el proveïdor ha servit de la cache (el
// cached_tokens de l'usage, que ja compta dins de prompt_tokens): es cobra al
// preu CacheRead si el model en té, si no a In. 0 si no se sap.
func CostUSD(provider, model string, up, cached, down int) (usd float64, ok bool) {
	costMu.RLock()
	defer costMu.RUnlock()
	pr, ok := prices[strings.ToLower(provider+"/"+model)]
	if !ok {
		pr, ok = prices[strings.ToLower(model)]
	}
	if !ok {
		return 0, false
	}
	cached = min(max(cached, 0), max(up, 0))
	lectura := pr.In
	if pr.CacheRead > 0 {
		lectura = pr.CacheRead
	}
	return float64(up-cached)/1e6*pr.In + float64(cached)/1e6*lectura + float64(down)/1e6*pr.Out, true
}

// FmtCost pinta $0.0042 / $0.023 / $1.20 (mai notació científica).
func FmtCost(usd float64) string {
	switch {
	case usd < 0.01:
		return fmt.Sprintf("$%.4f", usd)
	case usd < 10:
		return fmt.Sprintf("$%.3f", usd)
	default:
		return fmt.Sprintf("$%.2f", usd)
	}
}

// HistCost compta tokens d'un historial i el seu cost si el model té preu.
// És el mateix càlcul que el tancament de run.go (up = no-assistant).
func HistCost(hist []llm.Message, provider, model string) (up, down int, usd float64, ok bool) {
	for _, m := range hist {
		n := llm.EstimateTokens([]llm.Message{{Role: m.Role, Content: m.Content, ToolCalls: m.ToolCalls}})
		if m.Role == "assistant" {
			down += n
		} else {
			up += n
		}
	}
	usd, ok = CostUSD(provider, model, up, 0, down)
	return up, down, usd, ok
}
