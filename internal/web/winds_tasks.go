package web

import (
	"encoding/json"
	"fmt"
	"gregal/internal/team"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// Public work events are durable; model reasoning and tool arguments are not stored here.
type windTaskRecord struct {
	ID        string    `json:"id"`
	Task      string    `json:"task"`
	Workspace string    `json:"workspace"`
	Thread    string    `json:"thread,omitempty"`
	Created   time.Time `json:"created"`
	Status    string    `json:"status"`
	// Agents names each flow seat (builder → Tramuntana) so history reads like the live view.
	Agents map[string]string `json:"agents,omitempty"`
	Events []team.Event      `json:"events"`
}

func (s *Server) recordWindTask(task, workspace, thread string, flow *team.FlowSpec) (func(team.Event), error) {
	record := windTaskRecord{ID: windRecordID(), Task: task, Workspace: workspace, Thread: thread, Created: time.Now().UTC(), Status: "started"}
	if flow != nil {
		for _, node := range flow.Nodes {
			if node.ID != "" && node.Label != "" {
				if record.Agents == nil {
					record.Agents = map[string]string{}
				}
				record.Agents[node.ID] = node.Label
			}
		}
	}
	path := filepath.Join(s.windStateDir(), "wind-tasks", record.ID+".json")
	if err := writeWindJSON(path, record); err != nil {
		return nil, err
	}
	liveWindTasks.Store(record.ID, true)
	var mu sync.Mutex
	return func(e team.Event) {
		mu.Lock()
		defer mu.Unlock()
		if e.Type == "done" || e.Type == "failed" || e.Type == "cancelled" {
			record.Status = e.Type
			liveWindTasks.Delete(record.ID)
		}
		if len(e.Output) > 80000 {
			e.Output = e.Output[:80000]
		}
		record.Events = append(record.Events, e)
		if len(record.Events) > 160 {
			record.Events = record.Events[len(record.Events)-160:]
		}
		_ = writeWindJSON(path, record)
	}, nil
}

// liveWindTasks són les feines que corren en aquest procés. Una feina que
// el disc diu «started» però que no hi és, va quedar a mitges quan el
// servidor es va reiniciar.
var liveWindTasks sync.Map

// windTaskSummary és una feina per a la llista del mòbil: sense el registre
// sencer d'esdeveniments (pot fer centenars de kB), però amb el que cal per
// saber com va i obrir-ne el resultat.
type windTaskSummary struct {
	ID        string    `json:"id"`
	Task      string    `json:"task"`
	Workspace string    `json:"workspace"`
	Thread    string    `json:"thread,omitempty"`
	Session   string    `json:"session,omitempty"`
	Created   time.Time `json:"created"`
	Updated   time.Time `json:"updated"`
	Status    string    `json:"status"` // running | done | failed | cancelled | interrupted
	// Older clients rely on Status for deletion and activity badges. Keep
	// it stable, but expose the precise state and committed chat destination.
	State     string            `json:"state,omitempty"`
	MessageID string            `json:"messageId,omitempty"`
	Agents    map[string]string `json:"agents,omitempty"`
	Files     []string          `json:"files"`
	Result    string            `json:"result,omitempty"`
	Error     string            `json:"error,omitempty"`
}

func summarizeWindTask(rec windTaskRecord, updated time.Time) windTaskSummary {
	out := windTaskSummary{ID: rec.ID, Task: rec.Task, Workspace: rec.Workspace, Thread: rec.Thread,
		Created: rec.Created, Updated: updated, Status: rec.Status, Agents: rec.Agents, Files: []string{}}
	if out.Status == "started" {
		out.Status = "running"
		if _, live := liveWindTasks.Load(rec.ID); !live {
			out.Status = "interrupted"
		}
	}
	seen := map[string]bool{}
	for _, e := range rec.Events {
		if p := strings.TrimSpace(e.Path); p != "" && !seen[p] {
			// Els fitxers de prova que el constructor fa servir per
			// comprovar la seva feina (_harness.html) no són el resultat.
			if !strings.HasPrefix(filepath.Base(p), "_") {
				out.Files = append(out.Files, filepath.ToSlash(p))
			}
			seen[p] = true
		}
		switch e.Type {
		case "done":
			if t := strings.TrimSpace(e.Output); t != "" {
				out.Result = oneLineKeepBreaks(t, 600)
			}
		case "failed", "cancelled":
			if t := strings.TrimSpace(e.Message); t != "" {
				out.Error = oneLineKeepBreaks(t, 300)
			}
		}
	}
	return out
}

// encarrecSummaries posa els encàrrecs dels vents a la llista de feines del
// tauler, amb la mateixa forma que les feines de les colles: el mòbil ja sap
// pintar-les. Estat: running (treballant o esperant una decisió), done,
// failed o cancelled; el fil és «wind:<id>» perquè el toc obri el xat del vent
// i no una rotllana.
func (s *Server) encarrecSummaries() []windTaskSummary {
	out := []windTaskSummary{}
	for _, rec := range s.listEncarrecs() {
		if rec.Owner != s.remindOwner() {
			continue
		}
		var status string
		switch rec.State {
		// Encallat (encBlocked) ja no treballa: abans sortia «En marxa» per
		// sempre, comptava al distintiu i no es podia treure del tauler.
		case encLive, encRunning, encWaiting:
			status = "running"
		case encDone:
			status = "done"
		case encStopped:
			status = "cancelled"
		default:
			status = "failed"
		}
		name := rec.Wind
		if s.winds != nil {
			if w, ok := s.winds.ByID(rec.Wind); ok && strings.TrimSpace(w.Name) != "" {
				name = w.Name
			}
		}
		task := oneLine(rec.Goal, 200)
		errText := ""
		if rec.State == encBlocked || rec.State == encFailed {
			errText = oneLine(rec.Reason, 300)
		}
		messageID := ""
		if encarrecTerminal(rec.State) && isWindSessionOf(rec.Wind, rec.Thread) {
			messageID = rec.MessageID
		}
		out = append(out, windTaskSummary{
			ID:        "enc-" + rec.ID,
			Task:      task,
			Workspace: rec.Workspace,
			Thread:    "wind:" + rec.Wind,
			Session:   rec.Thread,
			Created:   rec.Created,
			Updated:   rec.Updated,
			Status:    status,
			State:     rec.State,
			MessageID: messageID,
			Agents:    map[string]string{rec.Wind: name},
			Files:     []string{},
			Error:     errText,
		})
	}
	return out
}

func (s *Server) handleWindTasks(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodDelete {
		code, msg := s.deleteWindTask(strings.TrimSpace(r.URL.Query().Get("id")))
		if code != http.StatusOK {
			http.Error(w, msg, code)
			return
		}
		writeJSON(w, map[string]any{"ok": true})
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET, DELETE")
		http.Error(w, "GET required", 405)
		return
	}
	records, err := s.windTaskRecords()
	if err != nil {
		http.Error(w, "could not read work history", 500)
		return
	}
	// Una feina que el servidor va deixar a mitges (reinici, error) es queda
	// «started» al disc: el client la pintava «En marxa» per sempre.
	for i := range records {
		if records[i].Status == "started" {
			if _, live := liveWindTasks.Load(records[i].ID); !live {
				records[i].Status = "interrupted"
			}
		}
	}
	if r.URL.Query().Get("summary") == "1" {
		out := s.windTaskSummaries(records)
		out = append(s.crewTasksInDiscussion(out), out...)
		// Els encàrrecs duradors (hores de feina en segon pla) són al mateix
		// tauler: des del mòbil no n'hi havia cap manera de veure'ls.
		out = append(s.encarrecSummaries(), out...)
		writeJSON(w, map[string]any{"tasks": out})
		return
	}
	if r.URL.Query().Get("encarrecs") == "1" {
		// El tauler Feina del web: els encàrrecs en segon pla al costat de les feines. Abans només
		// sortien a la tira del xat del vent, i un d'acabat fa més d'un dia no es trobava enlloc.
		out := make([]any, 0, len(records))
		for _, e := range s.encarrecSummaries() {
			out = append(out, e)
		}
		for _, rec := range records {
			out = append(out, rec)
		}
		writeJSON(w, map[string]any{"tasks": out})
		return
	}
	writeJSON(w, map[string]any{"tasks": records})
}

// removeEncarrec torna a mirar l'estat i esborra el fitxer d'un sol cop: si
// un altre aparell l'acaba de reprendre, ja no s'esborra.
func (s *Server) removeEncarrec(id string) (int, string) {
	encarrecFileMu.Lock()
	defer encarrecFileMu.Unlock()
	if rec := s.readEncarrecLocked(id); rec != nil && !encarrecTerminal(rec.State) {
		return http.StatusConflict, "the task is still running: stop it first"
	}
	if err := os.Remove(s.encarrecPath(id)); err != nil && !os.IsNotExist(err) {
		return http.StatusInternalServerError, "could not delete the task"
	}
	return http.StatusOK, ""
}

var windTaskIDRe = regexp.MustCompile(`^[0-9a-f]{24}$`)

// deleteWindTask treu una feina del tauler: un encàrrec («enc-…») o una feina
// d'un vent o d'un equip (l'id del registre). Només si ja no treballa: el que
// corre s'atura primer. Torna el codi HTTP i, si no és 200, el motiu.
func (s *Server) deleteWindTask(id string) (int, string) {
	switch {
	case strings.HasPrefix(id, "crew-"):
		return http.StatusConflict, "the crew is still discussing this task"
	case strings.HasPrefix(id, "enc-"):
		encID := strings.TrimPrefix(id, "enc-")
		rec := s.loadEncarrec(encID)
		if rec == nil {
			// Els clients antics poden enviar l'id de l'encàrrec tal qual.
			encID, rec = id, s.loadEncarrec(id)
		}
		if rec == nil || rec.Owner != s.remindOwner() {
			return http.StatusNotFound, "unknown task"
		}
		if e := s.runningEncarrecFor(rec.Wind); e != nil && e.id() == encID {
			return http.StatusConflict, "the task is still running: stop it first"
		}
		if code, why := s.removeEncarrec(encID); code != http.StatusOK {
			return code, why
		}
		encarrecLives.Delete(encID)
		s.expireEncarrecDecisions(encID)
		return http.StatusOK, ""
	}
	if !windTaskIDRe.MatchString(id) {
		return http.StatusNotFound, "unknown task"
	}
	if _, live := liveWindTasks.Load(id); live {
		return http.StatusConflict, "the task is still running: stop it first"
	}
	path := filepath.Join(s.windStateDir(), "wind-tasks", id+".json")
	if err := os.Remove(path); err != nil {
		if os.IsNotExist(err) {
			return http.StatusNotFound, "unknown task"
		}
		return http.StatusInternalServerError, "could not delete the task"
	}
	return http.StatusOK, ""
}

// windTaskRecords són les feines d'aquest usuari, de la més nova a la més
// vella (100 com a molt).
func (s *Server) windTaskRecords() ([]windTaskRecord, error) {
	entries, err := os.ReadDir(filepath.Join(s.windStateDir(), "wind-tasks"))
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	records := []windTaskRecord{}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(s.windStateDir(), "wind-tasks", entry.Name()))
		if err != nil {
			continue
		}
		var record windTaskRecord
		if json.Unmarshal(data, &record) != nil {
			continue
		}
		if s.user.Allow(record.Workspace) != nil {
			continue
		}
		records = append(records, record)
	}
	sort.Slice(records, func(i, j int) bool { return records[i].Created.After(records[j].Created) })
	if len(records) > 100 {
		records = records[:100]
	}
	return records, nil
}

func (s *Server) windTaskSummaries(records []windTaskRecord) []windTaskSummary {
	out := make([]windTaskSummary, 0, len(records))
	for _, rec := range records {
		updated := rec.Created
		if info, err := os.Stat(filepath.Join(s.windStateDir(), "wind-tasks", rec.ID+".json")); err == nil {
			updated = info.ModTime().UTC()
		}
		out = append(out, summarizeWindTask(rec, updated))
	}
	return out
}

// crewTasksInDiscussion són les feines d'equip que encara són a la
// discussió de disseny: la feina no es desa fins que algú comença a
// construir, i abans el mòbil no veia res durant aquells minuts. Només les
// de les rotllanes d'aquest usuari.
func (s *Server) crewTasksInDiscussion(known []windTaskSummary) []windTaskSummary {
	prefix := filepath.Clean(s.sessDir()) + "\x00"
	enMarxa := map[string]bool{}
	for _, t := range known {
		if t.Thread != "" && t.Status == "running" {
			enMarxa[t.Thread] = true
		}
	}
	var out []windTaskSummary
	crewJobs.Range(func(k, v any) bool {
		key, _ := k.(string)
		if !strings.HasPrefix(key, prefix) {
			return true
		}
		id := strings.TrimPrefix(key, prefix)
		job, _ := v.(*crewJob)
		if id == "" || job == nil || enMarxa[id] {
			return true
		}
		if step := job.get(); step != "discussing" && step != "waiting" {
			return true
		}
		rot, ok := s.rotllanaByID(id)
		if !ok {
			return true
		}
		names := map[string]string{}
		for i, wnd := range s.rotMembersOf(rot) {
			names[fmt.Sprintf("%02d", i)] = wnd.Name
		}
		out = append(out, windTaskSummary{ID: "crew-" + id, Task: rot.Name, Workspace: rot.Workspace, Thread: id,
			Created: time.Now().UTC(), Updated: time.Now().UTC(), Status: "running", Agents: names, Files: []string{}})
		return true
	})
	return out
}
