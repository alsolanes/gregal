package web

import (
	"maps"
	"sync"

	"gregal/internal/config"
)

// Totes les sessions d'un Hub comparteixen el mateix *config.Config
// (Hub.clone), però cada una té el seu s.mu: dues sessions que escrivien a
// s.cfg.Roles o s.cfg.MCP alhora podien fer petar el procés amb un
// «concurrent map writes» de Go, i un torn que llegia el mapa mentre una
// altra sessió hi escrivia, amb «concurrent map read and map write».
//
// Dues regles ho eviten:
//
//   - Qui canvia la config (i la desa) ho fa amb bloquejaConfig, un sol
//     mutex per config, compartit per totes les sessions. Ordre: s.mu, si
//     cal, abans que aquest; dins seu no es pren mai cap s.mu.
//   - Els mapes de la config (Roles, Providers, MCP, Plugins) no
//     s'escriuen mai al seu lloc: es copien, es canvia la còpia i se substitueix
//     el camp (ambClau, senseClau). Cal capturar el camp sota el mutex.
//     La còpia capturada es pot recórrer sense retenir el mutex.
var cfgLocks sync.Map // *config.Config → *sync.Mutex

// bloquejaConfig pren el mutex d'edició de c i torna la funció que
// l'allibera.
func bloquejaConfig(c *config.Config) (unlock func()) {
	v, _ := cfgLocks.LoadOrStore(c, &sync.Mutex{})
	mu := v.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

// ambClau torna una còpia de m amb k = v; m no es toca.
func ambClau[K comparable, V any](m map[K]V, k K, v V) map[K]V {
	out := maps.Clone(m)
	if out == nil {
		out = map[K]V{}
	}
	out[k] = v
	return out
}

// senseClau torna una còpia de m sense k; m no es toca.
func senseClau[K comparable, V any](m map[K]V, k K) map[K]V {
	out := maps.Clone(m)
	delete(out, k)
	return out
}

// Capture both map headers under the shared lock. Updates replace maps
// rather than modifying them, so readers can release it before doing I/O.
func modelMaps(c *config.Config) (map[string]config.Role, map[string]config.Provider) {
	defer bloquejaConfig(c)()
	return c.Roles, c.Providers
}
