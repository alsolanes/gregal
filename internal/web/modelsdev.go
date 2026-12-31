package web

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"gregal/internal/profile"
)

// El catàleg models.dev (el que fa servir OpenCode) dona, per cada model, el
// nom llegible («DeepSeek V4.1 Flash») i què sap fer amb el raonament (quins
// nivells d'esforç admet). L'endpoint /models dels proveïdors només torna
// l'id. Es baixa en segon pla, es guarda una versió reduïda al disc i, sense
// xarxa, tot continua funcionant amb els noms que la UI deriva de l'id.

const modelsDevURL = "https://models.dev/api.json"
const modelsDevTTL = 24 * time.Hour

type modelInfo struct {
	Name      string   `json:"name"`
	Reasoning bool     `json:"reasoning"`
	Efforts   []string `json:"efforts,omitempty"`
}

var modelsDev struct {
	mu      sync.Mutex
	idx     map[string]modelInfo
	fetched time.Time
	loading bool
}

// parseModelsDev redueix el JSON enorme (6 MB) a id → nom i raonament. Si un
// id surt a diversos proveïdors es queda amb el primer en ordre lexicogràfic
// de proveïdor i id, perquè l'ordre de les propietats JSON és arbitrari.
func parseModelsDev(raw []byte) (map[string]modelInfo, error) {
	var all map[string]struct {
		Models map[string]struct {
			ID               string `json:"id"`
			Name             string `json:"name"`
			Reasoning        bool   `json:"reasoning"`
			ReasoningOptions []struct {
				Type   string   `json:"type"`
				Values []string `json:"values"`
			} `json:"reasoning_options"`
		} `json:"models"`
	}
	if err := json.Unmarshal(raw, &all); err != nil {
		return nil, err
	}
	idx := map[string]modelInfo{}
	providers := make([]string, 0, len(all))
	for provider := range all {
		providers = append(providers, provider)
	}
	sort.Strings(providers)
	for _, provider := range providers {
		p := all[provider]
		modelIDs := make([]string, 0, len(p.Models))
		for key := range p.Models {
			modelIDs = append(modelIDs, key)
		}
		sort.Strings(modelIDs)
		for _, key := range modelIDs {
			m := p.Models[key]
			id := strings.ToLower(strings.TrimSpace(m.ID))
			if id == "" {
				id = strings.ToLower(key)
			}
			if strings.TrimSpace(m.Name) == "" {
				continue
			}
			info := modelInfo{Name: strings.TrimSpace(m.Name), Reasoning: m.Reasoning}
			for _, o := range m.ReasoningOptions {
				if o.Type == "effort" {
					info.Efforts = append(info.Efforts, o.Values...)
				}
			}
			// Un revenedor (302ai, aihubmix…) surt abans per ordre alfabètic
			// però sovint no declara els nivells de raonament: guanya el
			// primer que en declara, i si cap no en declara, el primer.
			if prev, dup := idx[id]; dup && (len(prev.Efforts) > 0 || len(info.Efforts) == 0) {
				continue
			}
			idx[id] = info
		}
	}
	return idx, nil
}

func modelsDevCachePath() string {
	if d := strings.TrimSpace(os.Getenv("GREGAL_DATA_DIR")); d != "" {
		return filepath.Join(d, "models-dev.json")
	}
	dir, err := os.UserCacheDir()
	if err != nil || dir == "" {
		return ""
	}
	return filepath.Join(dir, profile.DirName(), "models-dev.json")
}

// modelInfoFor busca un model pel seu id (amb o sense prefix de proveïdor).
// Mai bloqueja: si encara no hi ha catàleg, en demana un en segon pla.
func modelInfoFor(id string) (modelInfo, bool) {
	modelsDevEnsure()
	id = strings.ToLower(strings.TrimSpace(id))
	if id == "" {
		return modelInfo{}, false
	}
	modelsDev.mu.Lock()
	defer modelsDev.mu.Unlock()
	if m, ok := modelsDev.idx[id]; ok {
		return m, true
	}
	if i := strings.LastIndex(id, "/"); i >= 0 {
		m, ok := modelsDev.idx[id[i+1:]]
		return m, ok
	}
	return modelInfo{}, false
}

func modelsDevEnsure() {
	modelsDev.mu.Lock()
	need := !modelsDev.loading && (modelsDev.idx == nil || time.Since(modelsDev.fetched) > modelsDevTTL)
	if need {
		modelsDev.loading = true
	}
	modelsDev.mu.Unlock()
	if !need || os.Getenv("GREGAL_NO_MODELS_DEV") != "" {
		if need {
			modelsDev.mu.Lock()
			modelsDev.loading = false
			modelsDev.mu.Unlock()
		}
		return
	}
	goBackground(func() {
		defer func() { modelsDev.mu.Lock(); modelsDev.loading = false; modelsDev.mu.Unlock() }()
		// Disc primer: una versió recent no es torna a baixar.
		path := modelsDevCachePath()
		if st, err := os.Stat(path); err == nil && time.Since(st.ModTime()) < modelsDevTTL {
			if raw, err := os.ReadFile(path); err == nil {
				var idx map[string]modelInfo
				if json.Unmarshal(raw, &idx) == nil && len(idx) > 0 {
					modelsDev.mu.Lock()
					modelsDev.idx, modelsDev.fetched = idx, st.ModTime()
					modelsDev.mu.Unlock()
					return
				}
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, modelsDevURL, nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil || resp.StatusCode != 200 {
			if resp != nil {
				resp.Body.Close()
			}
			return
		}
		defer resp.Body.Close()
		var buf []byte
		buf, err = io.ReadAll(io.LimitReader(resp.Body, 32<<20))
		if err != nil {
			return
		}
		idx, err := parseModelsDev(buf)
		if err != nil || len(idx) == 0 {
			return
		}
		modelsDev.mu.Lock()
		modelsDev.idx, modelsDev.fetched = idx, time.Now()
		modelsDev.mu.Unlock()
		if path != "" {
			if small, err := json.Marshal(idx); err == nil {
				_ = os.MkdirAll(filepath.Dir(path), 0o700)
				_ = os.WriteFile(path, small, 0o600)
			}
		}
	})
}

// thinkOptionsFor dona els nivells de raonament que té sentit oferir per a un
// model: res si el catàleg diu que no raona; si no, els nostres (per defecte,
// auto, no) més els esforços que el model declara (o els habituals).
func thinkOptionsFor(id string) []string {
	info, ok := modelInfoFor(id)
	if ok && !info.Reasoning {
		return nil
	}
	out := []string{"default", "auto", "no"}
	efforts := []string{"low", "medium", "high", "max"}
	if ok && len(info.Efforts) > 0 {
		efforts = nil
		for _, e := range info.Efforts {
			e = strings.ToLower(e)
			if (e == "low" || e == "medium" || e == "high" || e == "max") && !slices.Contains(efforts, e) {
				efforts = append(efforts, strings.ToLower(e))
			}
		}
	}
	return append(out, efforts...)
}

// modelDisplayName és el nom del catàleg, o buit (la UI llavors el treu de l'id).
func modelDisplayName(id string) string {
	if n := providerModelName(id); n != "" {
		return n
	}
	if m, ok := modelInfoFor(id); ok {
		return m.Name
	}
	return ""
}

// modelNames dona id → nom per als models que el catàleg coneix.
func modelNames(models map[string][]string) map[string]string {
	out := map[string]string{}
	for _, ids := range models {
		for _, id := range ids {
			if n := modelDisplayName(id); n != "" {
				out[id] = n
			}
		}
	}
	return out
}

// providerModelNames conserva el camp name que alguns proveïdors tornen a
// /models («Hy4.1 Flash»), que és més fiable que derivar-lo de l'id o del
// catàleg models.dev.
var providerModelNames = struct {
	sync.RWMutex
	m map[string]string
}{m: map[string]string{}}

func rememberProviderModelNames(infos map[string]string) {
	providerModelNames.Lock()
	if providerModelNames.m == nil {
		providerModelNames.m = map[string]string{}
	}
	for id, name := range infos {
		id = strings.ToLower(strings.TrimSpace(id))
		name = strings.TrimSpace(name)
		if id != "" && name != "" {
			providerModelNames.m[id] = name
		}
	}
	providerModelNames.Unlock()
}

func providerModelName(id string) string {
	id = strings.ToLower(strings.TrimSpace(id))
	if id == "" {
		return ""
	}
	providerModelNames.RLock()
	defer providerModelNames.RUnlock()
	if n := providerModelNames.m[id]; n != "" {
		return n
	}
	if i := strings.LastIndex(id, "/"); i >= 0 {
		return providerModelNames.m[id[i+1:]]
	}
	return ""
}
