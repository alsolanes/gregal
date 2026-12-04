package web

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"

	"gregal/internal/agent"
)

// «Sempre en aquest projecte»: els permisos que la persona ha donat per a
// sempre, desats al disc per usuari i per projecte.
//
// Abans vivien només a la memòria de la sessió viva (agent.Remember): un
// reinici del servidor, una conversa nova o reprendre'n una altra els
// esborrava. Des del mòbil, que treballa contra un servidor remot que es
// reinicia i canvia de conversa sovint, es tornava a preguntar el mateix cada
// vegada. Codi i vents comparteixen el magatzem: el que has permès en un lloc
// val a l'altre per al mateix projecte.
//
// Les portes dures (publicar per primer cop, obrir un túnel, les preguntes
// forçades del navegador) no hi passen mai: es pregunten sempre.

const permisosProjecteFile = "permisos-projecte.json"

// Un sol mutex per procés: el fitxer és petit i les escriptures, rares.
var permisosMu sync.Mutex

// permisosVersio és la versió del format de les signatures desades. Fins a
// la 1 (sense el camp), les de bash eren més amples: el programa pel nom de
// base («./git add» era «git add») i sense la carpeta del cd. Un fitxer d'una
// altra versió no es fa servir: es torna a preguntar i el primer «sempre» el
// reescriu.
const permisosVersio = 2

type permisosDisc struct {
	Version  int                 `json:"version"`
	Projects map[string][]string `json:"projects"`
}

func permisosPath(dir string) string { return filepath.Join(dir, permisosProjecteFile) }

func loadPermisosLocked(dir string) permisosDisc {
	out := permisosDisc{Projects: map[string][]string{}}
	b, err := os.ReadFile(permisosPath(dir))
	if err != nil {
		return out
	}
	if json.Unmarshal(b, &out) != nil || out.Projects == nil || out.Version != permisosVersio {
		return permisosDisc{Projects: map[string][]string{}}
	}
	return out
}

func savePermisosLocked(dir string, p permisosDisc) error {
	p.Version = permisosVersio
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	tmp := permisosPath(dir) + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, permisosPath(dir))
}

// projecteKey normalitza la carpeta del projecte: absoluta, neta i, a
// Windows, sense distingir majúscules (C:\dev i c:\Dev són el mateix lloc).
func projecteKey(ws string) string {
	ws = strings.TrimSpace(ws)
	if ws == "" {
		return ""
	}
	if abs, err := filepath.Abs(ws); err == nil {
		ws = abs
	}
	ws = filepath.Clean(ws)
	if runtime.GOOS == "windows" {
		ws = strings.ToLower(ws)
	}
	return ws
}

// permisProjecte és la vista d'un projecte concret (agent.Durable).
type permisProjecte struct {
	dir, projecte string
}

func (p permisProjecte) Has(sig string) bool {
	if sig == "" {
		return false
	}
	permisosMu.Lock()
	defer permisosMu.Unlock()
	for _, s := range loadPermisosLocked(p.dir).Projects[p.projecte] {
		if s == sig {
			return true
		}
	}
	return false
}

func (p permisProjecte) Add(sig string) {
	if sig == "" {
		return
	}
	permisosMu.Lock()
	defer permisosMu.Unlock()
	all := loadPermisosLocked(p.dir)
	for _, s := range all.Projects[p.projecte] {
		if s == sig {
			return
		}
	}
	all.Projects[p.projecte] = append(all.Projects[p.projecte], sig)
	_ = savePermisosLocked(p.dir, all) // millor esforç: com a molt, es tornarà a preguntar
}

// permisosDelProjecte torna el magatzem del projecte ws per a l'usuari de la
// sessió, o nil si no hi ha projecte.
func (s *Server) permisosDelProjecte(ws string) agent.Durable {
	key := projecteKey(ws)
	if key == "" {
		return nil
	}
	return permisProjecte{dir: s.sessDir(), projecte: key}
}

// obreProjecteTorn apunta la carpeta del torn de Codi que comença i torna
// com tancar-lo. Sense tancar-lo, un equip que corria després de canviar de
// carpeta llegia i escrivia el magatzem del projecte del torn anterior.
func (s *Server) obreProjecteTorn(ws string) (tanca func()) {
	p := &ws
	s.projecteTorn.Store(p)
	return func() { s.projecteTorn.CompareAndSwap(p, nil) }
}

// projecteActual és la carpeta on es treballa ara: la del torn de Codi en
// curs (pot ser la que ha demanat un client delegat) o, fora d'un torn (un
// equip), la de la sessió.
func (s *Server) projecteActual() string {
	if p := s.projecteTorn.Load(); p != nil && *p != "" {
		return *p
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cwd
}

// portaDuraCodi: la crida de Codi és una porta dura al projecte del torn
// (windRuleHardGate): no es pot recordar.
func (s *Server) portaDuraCodi(name, args string) bool {
	return windRuleHardGate(name, args, s.projecteActual())
}

// recordat diu si una crida de Codi o d'un equip que treballa a ws ja té un
// «sempre», de la sessió o del projecte. Una porta dura no en té mai: es mira
// també aquí i no només en desar, perquè la signatura d'un «pip install
// requests» recordat és la mateixa que la de «pip install
// --break-system-packages x».
func (s *Server) recordat(ws, name, args string) bool {
	return !windRuleHardGate(name, args, ws) && s.remembers.Allowed(webRememberScope, agent.Sig(name, args))
}

// permisRecordat diu si la persona ja ha permès sempre aquesta crida en
// aquest projecte.
func (s *Server) permisRecordat(ws, sig string) bool {
	d := s.permisosDelProjecte(ws)
	return d != nil && d.Has(sig)
}

// permisosDelTorn és el magatzem durable del projecte on es treballa ara
// (projecteActual).
func (s *Server) permisosDelTorn() agent.Durable {
	return s.permisosDelProjecte(s.projecteActual())
}

// lligaPermisosRecordats connecta el «sempre» de la sessió al disc.
func (s *Server) lligaPermisosRecordats() {
	s.remembers.SetDurable(webRememberScope, s.permisosDelTorn)
}

// handlePermisosRecordats: GET → els permisos recordats del projecte obert
// (o ?project=); DELETE → els oblida tots. Sense això, un «sempre» donat per
// error no es podia desfer.
func (s *Server) handlePermisosRecordats(w http.ResponseWriter, r *http.Request) {
	ws := strings.TrimSpace(r.URL.Query().Get("project"))
	if ws == "" {
		s.mu.Lock()
		ws = s.cwd
		s.mu.Unlock()
	}
	key := projecteKey(ws)
	if key == "" {
		http.Error(w, "cap projecte", http.StatusBadRequest)
		return
	}
	dir := s.sessDir()
	switch r.Method {
	case http.MethodGet:
		permisosMu.Lock()
		list := append([]string(nil), loadPermisosLocked(dir).Projects[key]...)
		permisosMu.Unlock()
		out := make([]map[string]string, 0, len(list))
		for _, sig := range list {
			tool, target, _ := strings.Cut(sig, "\x00")
			out = append(out, map[string]string{"tool": tool, "what": strings.TrimPrefix(target, "prefix:")})
		}
		sort.Slice(out, func(i, j int) bool { return out[i]["tool"]+out[i]["what"] < out[j]["tool"]+out[j]["what"] })
		writeJSON(w, map[string]any{"project": ws, "remembered": out})
	case http.MethodDelete:
		permisosMu.Lock()
		all := loadPermisosLocked(dir)
		delete(all.Projects, key)
		err := savePermisosLocked(dir, all)
		permisosMu.Unlock()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		// També el de la sessió viva: «oblida» ha de voler dir ara mateix.
		s.remembers.Clear(webRememberScope)
		writeJSON(w, map[string]any{"project": ws, "remembered": []any{}})
	default:
		http.Error(w, "GET o DELETE", http.StatusMethodNotAllowed)
	}
}
