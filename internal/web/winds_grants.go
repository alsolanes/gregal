package web

import (
	"net/url"
	"strings"
	"sync"
	"time"
)

// Permisos donats que valen una estona. Quan la persona aprova una baixada
// d'un servidor, la següent del mateix servidor no torna a preguntar durant
// windGrantTTL: abans el vent demanava el mateix permís a cada curl seguit
// (torn 745: aprovat a les 16:41, demanat de nou a les 16:42). Només per a
// les baixades: instal·lar, esborrar fora o tocar el sistema pregunten
// sempre, cadascun.
const windGrantTTL = 30 * time.Minute

var windGrants = struct {
	sync.Mutex
	until map[string]time.Time
}{until: map[string]time.Time{}}

// windGrantKey: la clau d'un permís que es pot recordar, o "" si no n'hi ha.
func windGrantKey(owner, kind, command string) string {
	if kind != "download" {
		return ""
	}
	host := commandHost(command)
	if host == "" {
		return ""
	}
	return owner + "\x00" + kind + "\x00" + host
}

// commandHost: el servidor de la primera URL de l'ordre.
func commandHost(command string) string {
	for _, w := range strings.Fields(command) {
		w = strings.Trim(w, `"'`+"`")
		i := strings.Index(w, "://")
		if i < 0 {
			continue
		}
		u, err := url.Parse(w[strings.LastIndexAny(w[:i], `=(`)+1:])
		if err != nil || u.Host == "" {
			continue
		}
		return strings.ToLower(u.Host)
	}
	return ""
}

func windGranted(key string, now time.Time) bool {
	if key == "" {
		return false
	}
	windGrants.Lock()
	defer windGrants.Unlock()
	t, ok := windGrants.until[key]
	if ok && now.After(t) {
		delete(windGrants.until, key)
		return false
	}
	return ok
}

func windGrant(key string, now time.Time) {
	if key == "" {
		return
	}
	windGrants.Lock()
	defer windGrants.Unlock()
	for k, t := range windGrants.until {
		if now.After(t) {
			delete(windGrants.until, k)
		}
	}
	windGrants.until[key] = now.Add(windGrantTTL)
}
