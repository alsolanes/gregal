package web

// Cap de gabinet: una conversa on parles amb un cap de gabinet (Gregal) que
// entén l'encàrrec, decideix quins treballadors per rol calen (recerca,
// redacció, desenvolupament, anàlisi, revisió… triats per a cada feina, no
// una llista fixa), dona a cadascú la seva part, els fa treballar en
// paral·lel i et torna una sola resposta. Cada treballador surt al fil amb
// nom, cara, color i estat propis; li pots parlar directament amb @nom o
// @ofici. Com el mode multiagent de Grok (un capità que reparteix i ajunta,
// agents visibles treballant alhora), però amb rols triats per a cada feina.
//
// El fil és una rotllana normal amb Gregal de membre (la barra lateral, el
// cancel·lar i l'Android ja la coneixen); el que la fa «gabinet» és l'estat
// d'aquí, desat a <sessió>/gabinet/<rotllana>.json.
//
//	GET  /api/winds/gabinet                     → {gabinets:[rotllanaID]}
//	GET  /api/winds/gabinet?rotllana=<id>       → {gabinet, history, busy}

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"gregal/internal/llm"
)

// gabinetWorker és un treballador del fil: un ofici amb cara pròpia. Si un
// vent teu ja en sap (Wind), treballa amb la seva memòria i coneixements.
type gabinetWorker struct {
	ID    string   `json:"id"` // "gab-<n>", estable dins del fil
	Role  string   `json:"role"`
	Name  string   `json:"name"`
	Color string   `json:"color"`
	Style string   `json:"style"`
	Kit   string   `json:"kit,omitempty"`
	Wind  string   `json:"wind,omitempty"`
	Acts  bool     `json:"acts,omitempty"` // pot crear i canviar fitxers; si no, llegeix i busca
	Task  string   `json:"task,omitempty"` // l'encàrrec de la volta
	After []string `json:"after,omitempty"`
	State string   `json:"state"`          // idle | waiting | working | done | failed
	Step  string   `json:"step,omitempty"` // l'eina que fa servir ara
	Note  string   `json:"note,omitempty"`
	Model string   `json:"model,omitempty"` // el model amb què treballa (gabinetWorkerRole)
	// Asks: el permís o la pregunta que espera ara de la persona (l'acció,
	// curta); AsksIn, el vent a qui contestar-la. Sense això la targeta deia
	// «treballant» mentre el torn estava aturat esperant un sí.
	Asks   string `json:"asks,omitempty"`
	AsksIn string `json:"asks_in,omitempty"`
}

type gabinetState struct {
	Lang     string          `json:"lang"`
	Workers  []gabinetWorker `json:"workers"`
	Run      string          `json:"run"` // idle | planning | working | merging | waiting | done | failed | cancelled | interrupted
	Round    int             `json:"round"`
	Question string          `json:"question,omitempty"`
	Updated  int64           `json:"updated"`
}

func (st *gabinetState) worker(id string) *gabinetWorker {
	for i := range st.Workers {
		if st.Workers[i].ID == id {
			return &st.Workers[i]
		}
	}
	return nil
}

func gabinetRunning(run string) bool {
	return run == "planning" || run == "working" || run == "merging"
}

// gabinetStates: fitxer de l'estat → estat viu. El disc és la veritat
// en arrencar; la memòria, mentre treballen.
var (
	gabinetStates sync.Map
	gabinetMu     sync.Mutex
)

func gabinetDir(s *Server) string { return filepath.Join(s.sessDir(), "gabinet") }

func gabinetPath(s *Server, rotID string) string {
	return filepath.Join(gabinetDir(s), filepath.Base(rotID)+".json")
}

// gabinetLoad torna una còpia de l'estat del fil, o false si no és gabinet.
func gabinetLoad(s *Server, rotID string) (gabinetState, bool) {
	return gabinetLoadAt(gabinetPath(s, rotID))
}

// gabinetUpdate canvia l'estat del cap d'una rotllana (gabinetUpdateAt).
func gabinetUpdate(s *Server, rotID string, persist bool, fn func(st *gabinetState)) (gabinetState, error) {
	return gabinetUpdateAt(gabinetPath(s, rotID), persist, fn)
}

// gabinetLoadAt torna una còpia de l'estat desat a path (el fitxer és també
// la clau en memòria). Un fil que constava treballant però no té cap feina
// viva (el servidor es va reiniciar) surt com a interromput.
func gabinetLoadAt(path string) (gabinetState, bool) {
	gabinetMu.Lock()
	defer gabinetMu.Unlock()
	if v, ok := gabinetStates.Load(path); ok {
		return cloneGabinet(v.(*gabinetState)), true
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return gabinetState{}, false
	}
	var st gabinetState
	if json.Unmarshal(raw, &st) != nil {
		return gabinetState{}, false
	}
	if gabinetRunning(st.Run) {
		st.Run = "interrupted"
		for i := range st.Workers {
			if st.Workers[i].State == "working" || st.Workers[i].State == "waiting" {
				st.Workers[i].State, st.Workers[i].Step = "idle", ""
			}
		}
	}
	gabinetStates.Store(path, &st)
	return cloneGabinet(&st), true
}

// gabinetUpdateAt canvia l'estat sota el bloqueig i el desa. Els canvis de
// pas (eina) són freqüents: només es desen al disc els canvis d'estat.
func gabinetUpdateAt(path string, persist bool, fn func(st *gabinetState)) (gabinetState, error) {
	if _, ok := gabinetLoadAt(path); !ok {
		gabinetMu.Lock()
		gabinetStates.LoadOrStore(path, &gabinetState{Run: "idle"})
		gabinetMu.Unlock()
	}
	gabinetMu.Lock()
	defer gabinetMu.Unlock()
	v, _ := gabinetStates.Load(path)
	st := v.(*gabinetState)
	fn(st)
	st.Updated = time.Now().Unix()
	out := cloneGabinet(st)
	if !persist {
		return out, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return out, err
	}
	b, _ := json.MarshalIndent(out, "", "  ")
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return out, err
	}
	return out, os.Rename(tmp, path)
}

// gabinetForget treu el cap d'un fil: l'estat surt de la memòria i del disc.
func gabinetForget(path string) error {
	gabinetMu.Lock()
	defer gabinetMu.Unlock()
	gabinetStates.Delete(path)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func cloneGabinet(st *gabinetState) gabinetState {
	out := *st
	out.Workers = make([]gabinetWorker, len(st.Workers))
	for i, w := range st.Workers {
		w.After = append([]string(nil), w.After...)
		out.Workers[i] = w
	}
	return out
}

func (s *Server) gabinetIDs() []string {
	entries, _ := os.ReadDir(gabinetDir(s))
	ids := []string{}
	for _, e := range entries {
		if name := e.Name(); strings.HasSuffix(name, ".json") {
			ids = append(ids, strings.TrimSuffix(name, ".json"))
		}
	}
	return ids
}

func (s *Server) handleGabinet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.handleGabinetStart(w, r)
		return
	}
	id := strings.TrimSpace(r.URL.Query().Get("rotllana"))
	if id == "" {
		writeJSON(w, map[string]any{"gabinets": s.gabinetIDs()})
		return
	}
	rot, ok := s.rotllanaByID(id)
	st, isGab := gabinetLoad(s, id)
	if !ok || !isGab {
		http.Error(w, "unknown gabinet", http.StatusNotFound)
		return
	}
	hist := rotllanaHistory(s, rot.ID)
	hist.mu.RLock()
	messages := append([]llm.Message(nil), hist.messages...)
	hist.mu.RUnlock()
	writeJSON(w, map[string]any{"gabinet": st, "history": s.rotllanaHistoryJSON(messages), "busy": s.windTurnBusy("rotllana", rot.ID)})
}

// gabinetMention troba a qui va adreçat un missatge que comença amb @nom o
// @ofici (sense distingir majúscules ni accents: «@remoli» és Remolí).
func gabinetMention(st gabinetState, msg string) (*gabinetWorker, string) {
	msg = strings.TrimSpace(msg)
	if !strings.HasPrefix(msg, "@") {
		return nil, msg
	}
	body := []rune(msg[1:])
	folded := []rune(foldText(string(body)))
	for i := range st.Workers {
		w := &st.Workers[i]
		for _, label := range []string{w.Name, w.Role} {
			l := []rune(foldText(label))
			if len(l) == 0 || len(folded) < len(l) || len(folded) != len(body) || string(folded[:len(l)]) != string(l) {
				continue
			}
			if rest := string(body[len(l):]); rest == "" || strings.ContainsAny(rest[:1], " ,:\n") {
				return w, strings.TrimLeft(rest, " ,:\n")
			}
		}
	}
	return nil, msg
}
