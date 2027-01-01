package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"gregal/internal/agent"
	"gregal/internal/companion"
	"gregal/internal/config"
	"gregal/internal/jobs"
	"gregal/internal/runs"
)

// jobSystem obliga format butlletí markdown en execucions desateses. La
// llengua la fixa la directiva d'idioma que tanca la consigna (executeJob).
const jobSystem = "You are the writer of a bulletin. You work in inspect mode: read-only (web search, reading pages and the project). Do not modify anything or run destructive actions. Produce the answer as well-structured markdown: headline, date, summary, key points with links to the sources and, if relevant, a comparison table. Reply with the bulletin only, no preamble."

// windRoutineSystem és la consigna d'una rutina d'un vent: el resultat entra
// al seu xat i sona com a novetat, així que no és un butlletí (windOwnVoice
// en dona la forma).
const windRoutineSystem = "User files and documents are read-only. You may update your own drawer with calaix. Save requested data as soon as it is verified, before further research. Only report a save after a successful tool result. Give the result with links to sources. For change-only alerts, reply exactly (res) when nothing qualifies. For a requested periodic report, lead with the current status even when unchanged. " +
	"Write a natural chat message, normally two or three short sentences unless more detail was requested. Prioritize what changed and why it matters. Skip repeated context, tool logs and unrelated benchmarks. " +
	"Distinguish running, installed, source checkout and published versions. A source tag or VERSION file does not establish what is running. If the running version cannot be verified, say so briefly before comparing versions. Never substitute a checkout version for it."

// ExternalJobScheduler diu si els jobs programats els dispara algú de fora
// (GREGAL_JOBS_SCHEDULER=external): l'app Android programa una alarma del
// sistema i crida /api/jobs/run amb scheduled, perquè el backend només viu
// mentre l'app és viva. Amb dos programadors el mateix job es disputaria.
func ExternalJobScheduler() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("GREGAL_JOBS_SCHEDULER")), "external")
}

// jobLoop revisa cada 30 s si toca executar algun job.
func (s *Server) jobLoop(ctx context.Context) {
	if ExternalJobScheduler() {
		return
	}
	t := time.NewTicker(30 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			func() {
				defer recoverGo("jobLoop")
				s.runDueJobs()
			}()
		}
	}
}

func (s *Server) runDueJobs() {
	if s.jobs == nil {
		return
	}
	s.mu.Lock()
	// Els jobs programats també passen per runs.Queue: si un torn interactiu
	// ocupa el worker, s'encuen amb prioritat de fons i no escriuen en
	// paral·lel al mateix workspace.
	if s.jobRunning {
		s.mu.Unlock()
		return
	}
	s.mu.Unlock()
	list, err := s.jobs.List()
	if err != nil {
		return
	}
	now := time.Now()
	for _, j := range list {
		if jobs.Due(j, now) {
			if j.WindOwner != "" {
				if s.users == nil {
					continue
				}
				user := s.users.Usuari(j.WindOwner)
				if user == nil {
					continue
				}
				_, _ = s.Hub().SessionFor(user, "wind-routines").runJob(j.ID, false)
				return
			}
			// Un per tick: evita solapaments i pics al model local.
			_, _ = s.runJob(j.ID, false)
			return
		}
	}
}

// runJob encua un job a la cua compartida i espera que acabi per conservar el
// contracte intern síncron del scheduler.
// manual=true permet disparar-lo encara que estigui deshabilitat, però mai
// si l'agent interactiu està ocupat (el comportament de l'API manual).
// Un pànic (eina, JSON, provider) no tomba mai el servidor: queda com a
// execució d'error i el scheduler continua al següent tick.
func (s *Server) runJob(id string, manual bool) (run jobs.Run, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("pànic recuperat: %v", r)
			run.Status = "error"
			run.Error = err.Error()
			run.FinishedAt = time.Now()
			if run.JobID != "" && s.jobs != nil {
				_ = s.jobs.AddRun(run)
				_ = s.jobs.MarkRun(run.JobID, run.FinishedAt, "error")
			}
		}
	}()
	if s.jobs == nil {
		return jobs.Run{}, fmt.Errorf("jobs desactivats")
	}
	list, err := s.jobs.List()
	if err != nil {
		return jobs.Run{}, err
	}
	var job *jobs.Job
	for i, j := range list {
		if j.ID == id {
			job = &list[i]
			break
		}
	}
	if job == nil {
		return jobs.Run{}, fmt.Errorf("job inexistent")
	}
	if !s.canSeeWindRoutine(*job) {
		return jobs.Run{}, fmt.Errorf("job inexistent")
	}
	run.Wind, run.WindOwner = job.Wind, job.WindOwner
	if !job.Enabled && !manual {
		return jobs.Run{}, fmt.Errorf("job deshabilitat")
	}
	s.mu.Lock()
	if manual && s.agentBusy {
		s.mu.Unlock()
		return jobs.Run{}, fmt.Errorf("agent ocupat: torna-ho a provar")
	}
	if s.jobRunning {
		s.mu.Unlock()
		return jobs.Run{}, fmt.Errorf("ja hi ha un job en marxa")
	}
	s.jobRunning = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.jobRunning = false
		s.mu.Unlock()
	}()

	result := make(chan jobResult, 1)
	exec := func(ctx context.Context, queued runs.Run) error {
		jobRun, runErr := s.executeJob(ctx, *job, queued)
		result <- jobResult{run: jobRun, err: runErr}
		return runErr
	}
	queued, _, submitErr := s.Hub().Queue().Submit(exec, runs.Run{
		Session:   s.id,
		Workspace: runs.WorkspaceKey(s.cwd),
		Priority:  runs.PriorityBackground,
	})
	if submitErr != nil {
		return jobs.Run{}, submitErr
	}
	s.appendRunEvent(queued, "run_queued", "job encuat")
	s.watchRun(queued)
	<-s.Hub().Queue().Done(queued.ID)

	select {
	case got := <-result:
		run, err = got.run, got.err
	default:
		// Queue només pot arribar aquí si el torn s'ha cancel·lat o si ha
		// recuperat un pànic abans d'entrar al callback.
		finished, _ := s.Hub().Queue().Get(queued.ID)
		run = jobs.Run{
			Wind: job.Wind, WindOwner: job.WindOwner,
			JobID: job.ID, JobName: job.Name, StartedAt: queued.StartedAt,
			FinishedAt: finished.FinishedAt,
			Status:     "error",
			Error:      "execució de job interrompuda abans de començar",
		}
		if finished.Err != "" {
			run.Error = friendlyRunError(finished.Err)
		}
		if run.FinishedAt.IsZero() {
			run.FinishedAt = time.Now()
		}
		_ = s.jobs.AddRun(run)
		_ = s.jobs.MarkRun(job.ID, run.FinishedAt, run.Status)
		err = fmt.Errorf("%s", run.Error)
	}
	return run, err
}

type jobResult struct {
	run jobs.Run
	err error
}

// executeJob és l'executor de runs.Queue. El context ve de la cua, així que
// una cancel·lació del torn allibera també la inferència i no deixa el job
// escrivint fora del token del workspace.
func (s *Server) executeJob(ctx context.Context, job jobs.Job, queued runs.Run) (jobs.Run, error) {
	s.appendRunEvent(queued, "run_started", "job iniciat")
	start := time.Now()
	jobCtx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()
	// Els recordatoris (kind remind) els dispara executeWindRemind: el text
	// entra al xat del vent i s'apaguen (una sola execució).
	if job.Kind == "remind" {
		return s.executeWindRemind(jobCtx, job)
	}
	// Una responsabilitat (B6): comprovació incremental de les fonts; el
	// model només entra si hi ha informació nova.
	if strings.HasPrefix(job.ID, respJobPrefix) {
		return s.executeResponsibility(jobCtx, job, queued)
	}
	// «A prop teu» (winds_local.go): novetats de la zona, amb font, a «Avui».
	if isLocalJob(job.ID) {
		return s.executeLocalInfo(jobCtx, job, queued)
	}
	// El que segueixes a «Avui» (winds_avui_follows.go): només desa la resposta.
	if isFollowJob(job.ID) {
		return s.executeFollow(jobCtx, job)
	}
	// Els fils oberts a «Avui» (winds_avui_loops.go): targetes, cap missatge.
	if job.ID == shelfJobID(s.localOwner()) && job.WindOwner == s.localOwner() {
		return s.executeShelf(jobCtx, job)
	}
	if job.ID == curiosityJobID(s.localOwner()) && job.WindOwner == s.localOwner() {
		return s.executeCuriosity(jobCtx, job)
	}
	if isLoopsJob(job.ID) {
		return s.executeLoops(jobCtx, job)
	}
	// La preparació de les reunions (winds_avui_prep.go): targetes «Prep».
	if isPrepJob(job.ID) {
		return s.executePrep(jobCtx, job)
	}
	// Els jobs de vent (id wind-<vent>) tenen consigna pròpia: el vent vigila
	// el seu tema amb cerques web i només parla si troba algo que valgui la
	// pena. El missatge entra al seu xat (company-<vent>).
	if id, isWind := windJobID(job.ID); isWind {
		if s.winds != nil {
			if w, ok := s.winds.ByID(id); ok {
				return s.executeWindHeartbeat(ctx, job, queued, w)
			}
		}
		// Mai com una feina qualsevol: sense el vent, ni xat ni avís.
		end := time.Now()
		run := jobs.Run{Wind: job.Wind, WindOwner: job.WindOwner, JobID: job.ID, JobName: job.Name,
			StartedAt: start, FinishedAt: end, Status: "error", Error: "the heartbeat's wind is not in this account"}
		_ = s.jobs.AddRun(run)
		_ = s.jobs.MarkRun(job.ID, end, "error")
		return run, fmt.Errorf("%s", run.Error)
	}
	// Loop no té system prompt: la consigna va davant la tasca, amb la
	// memòria del projecte si n'hi ha.
	brief := jobSystem
	if job.Wind != "" {
		brief = windRoutineSystem + " " + windNewsRule + windClockTag(start)
	}
	brief += "\n\nTask:\n" + job.Prompt
	if info := agent.ContextProjecte(s.cwd); info != "" {
		brief += "\n\n" + info
	}
	if job.Wind == "" {
		brief += "\n\n" + config.LanguageDirective(s.cfg.Lang())
	}
	var res exploracio
	var runErr error
	if job.Wind != "" {
		wind, ok := s.winds.ByID(job.Wind)
		if !ok {
			runErr = fmt.Errorf("the routine's wind is archived or unavailable")
		} else if isBriefingJob(job.ID) {
			// El resum del matí és un missatge del vent a la persona (la seva
			// veu, memòria i connexions), no un butlletí amb titulars.
			brief = s.briefingBrief(wind, job.Prompt)
			jobCtx = agentSkills(jobCtx, s, wind.ID)
		} else {
			brief += "\nWind: " + wind.Name + " (id " + wind.ID + "). " + wind.Persona + windTradeBrief(wind) + s.windCalaixBrief(wind) + s.windMemorySystem(wind.ID) + companion.WindBrainSystem(s.currentBrain(wind.ID)) + s.windSkillsSystem(wind.ID)
			// El que l'usuari ha ensenyat a aquesta rutina («fes-ho així»).
			brief += rutinaHowtoBrief(job) + windOwnVoice(s.cfg.Lang())
			jobCtx = agentSkills(jobCtx, s, wind.ID)
		}
	}
	if runErr == nil {
		steps := s.cfg.Agent.MaxSteps
		if job.Wind != "" {
			jobCtx = context.WithValue(jobCtx, routineDrawerKey{}, job.Wind)
			steps = agent.PassosPla(steps)
		}
		res, runErr = s.runReadOnlyLoop(jobCtx, brief, steps)
	}
	out := res.text
	if job.Wind != "" && !isBriefingJob(job.ID) {
		out = s.windRoutineText(job, out)
		if out != "" && strings.Contains(strings.ToLower(job.Prompt), "(res)") && s.repeatedWindAlert(job, out) {
			out = ""
		}
	}
	if res.parcial && (job.Wind == "" || out != "") {
		// Un job desatès no pot continuar sol: el butlletí diu que és parcial.
		if job.Wind != "" {
			out = s.tr("Informe parcial", "Partial report") + "\n\n" + out
		} else {
			out = "[partial: " + res.motiu + "]\n\n" + out
		}
	}
	end := time.Now()
	run := jobs.Run{
		Wind: job.Wind, WindOwner: job.WindOwner,
		JobID: job.ID, JobName: job.Name, StartedAt: start, FinishedAt: end,
	}
	if runErr != nil {
		run.Status = "error"
		run.Error = friendlyRunError(runErr.Error())
	} else {
		run.Status = "ok"
		run.Output = strings.TrimSpace(out)
	}
	_ = s.jobs.AddRun(run)
	_ = s.jobs.MarkRun(job.ID, end, run.Status)
	// La feina d'un vent li pertany al seu xat: si ha produït text, hi
	// entra com si hagués parlat ell i queda apuntada com a novetat per
	//què el mòbil pugui avisar encara que l'app sigui tancada.
	// Una vigilància que no ha trobat res respon «(res)»: silenci, cap missatge.
	if jobOutputSilent(out) {
		out = ""
		run.Output = ""
	}
	if job.Wind != "" && run.Status == "ok" && strings.TrimSpace(out) != "" {
		if w, ok := s.winds.ByID(job.Wind); ok {
			text := strings.TrimSpace(out)
			// El resum del matí porta al final les targetes de la safata «Avui»:
			// van a la safata, i al xat només hi entra el missatge.
			if isBriefingJob(job.ID) {
				items, clean := parseAvuiBlock(text)
				s.avuiFromBrief(w, job.ID, items, clean)
				text = clean
			}
			postWindMessageJob(s, w, "job", job.ID, text)
		}
	}
	return run, runErr
}

// --- API de jobs ---

func (s *Server) handleJobs(w http.ResponseWriter, r *http.Request) {
	if s.jobs == nil {
		http.Error(w, "jobs desactivats", 500)
		return
	}
	list, err := s.jobs.List()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	now := time.Now()
	type jobOut struct {
		jobs.Job
		NextDue string `json:"next_due,omitempty"`
		// NextDueAt és la mateixa franja en RFC 3339, per a qui programa
		// fora del procés (l'app Android desperta el backend amb una alarma).
		NextDueAt string `json:"next_due_at,omitempty"`
	}
	out := make([]jobOut, 0, len(list))
	for _, j := range list {
		if !s.canSeeWindRoutine(j) {
			continue
		}
		o := jobOut{Job: j}
		if nd := jobs.NextDue(j, now); !nd.IsZero() {
			o.NextDue = nd.Format("02-01 15:04")
			o.NextDueAt = nd.Format(time.RFC3339)
		}
		out = append(out, o)
	}
	writeJSON(w, map[string]any{"jobs": out})
}

func (s *Server) handleJobSave(w http.ResponseWriter, r *http.Request) {
	if s.jobs == nil {
		http.Error(w, "jobs desactivats", 500)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "només POST", 405)
		return
	}
	var body map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "petició il·legible", 400)
		return
	}
	_, hasNotify := body["notify"]
	var j jobs.Job
	if raw, err := json.Marshal(body); err != nil || json.Unmarshal(raw, &j) != nil {
		http.Error(w, "petició il·legible", 400)
		return
	}
	if strings.TrimSpace(j.Name) == "" || strings.TrimSpace(j.Prompt) == "" {
		http.Error(w, "nom i prompt obligatoris", 400)
		return
	}
	id, own := s.heartJobID(j)
	if !own {
		http.Error(w, "unknown routine", 404)
		return
	}
	j.ID = id
	if j.ID != "" {
		oldJobs, err := s.jobs.List()
		if err != nil {
			http.Error(w, "could not read routines", 500)
			return
		}
		for _, old := range oldJobs {
			if old.ID == j.ID {
				if !s.canSeeWindRoutine(old) {
					http.Error(w, "unknown routine", 404)
					return
				}
				if _, supplied := body["wind"]; !supplied {
					j.Wind = old.Wind
				}
				// Els dies d'una rutina (eina routine) es conserven si el client
				// (una app antiga, el formulari) no els envia.
				if _, supplied := body["days"]; !supplied {
					j.Days = old.Days
				}
			}
		}
	}
	if j.Wind == "" {
		if wid, ok := windJobID(j.ID); ok {
			j.Wind = wid
		}
	}
	j.WindOwner = ""
	if j.Wind != "" && s.user != nil && !s.user.Tothom {
		j.WindOwner = s.user.Name
	}
	if j.Wind != "" {
		if s.winds == nil {
			http.Error(w, "unknown wind", 400)
			return
		}
		if _, ok := s.winds.ByID(j.Wind); !ok {
			http.Error(w, "unknown wind", 400)
			return
		}
	}
	if j.ID == "" && !hasNotify {
		// Per defecte els jobs nous avisen per Telegram (es pot desmarcar).
		j.Notify = true
	}
	saved, err := s.jobs.Save(j)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, map[string]any{"job": saved})
}

func (s *Server) handleJobDelete(w http.ResponseWriter, r *http.Request) {
	if s.jobs == nil {
		http.Error(w, "jobs desactivats", 500)
		return
	}
	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ID == "" {
		http.Error(w, "id obligatori", 400)
		return
	}
	if !s.windRoutineVisibleID(req.ID) {
		http.Error(w, "unknown routine", 404)
		return
	}
	if err := s.jobs.Delete(req.ID); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

// handleJobRun dispara en segon pla i retorna acceptat: l'app fa polling a runs.
// Amb scheduled=true és la franja programada que dispara un programador
// extern: com al jobLoop, s'encua darrere d'un torn interactiu en lloc de
// tornar 409, i un job pausat no corre.
func (s *Server) handleJobRun(w http.ResponseWriter, r *http.Request) {
	if s.jobs == nil {
		http.Error(w, "jobs desactivats", 500)
		return
	}
	var req struct {
		ID        string `json:"id"`
		Scheduled bool   `json:"scheduled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ID == "" {
		http.Error(w, "id obligatori", 400)
		return
	}
	if !s.windRoutineVisibleID(req.ID) {
		http.Error(w, "unknown routine", 404)
		return
	}
	// Un run manual d'una rutina esborrada no faria res: el goroutine
	// no trobaria el job i moriria en silenci. Millor dir-ho ara.
	if !s.jobs.Has(req.ID) {
		http.Error(w, "rutina esborrada", 404)
		return
	}
	if req.Scheduled {
		// Comprovat ara i no dins la goroutine: si no, qui crida esperaria
		// una execució que mai arribarà.
		list, err := s.jobs.List()
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		enabled := false
		for _, j := range list {
			if j.ID == req.ID {
				enabled = j.Enabled
			}
		}
		if !enabled {
			http.Error(w, "job inexistent o pausat", 409)
			return
		}
	}
	s.mu.Lock()
	busy := s.jobRunning || (s.agentBusy && !req.Scheduled)
	s.mu.Unlock()
	if busy {
		http.Error(w, "agent ocupat: torna-ho a provar", 409)
		return
	}
	go func() {
		defer func() { _ = recover() }()
		_, _ = s.runJob(req.ID, !req.Scheduled)
	}()
	writeJSON(w, map[string]bool{"accepted": true})
}

func (s *Server) handleJobRuns(w http.ResponseWriter, r *http.Request) {
	if s.jobs == nil {
		http.Error(w, "jobs desactivats", 500)
		return
	}
	id := r.URL.Query().Get("job")
	if id == "" {
		id = r.URL.Query().Get("id")
	}
	runs, err := s.jobs.Runs(id, 30)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	visible := runs[:0]
	for _, run := range runs {
		if (run.Wind != "" && s.canSeeWindRoutine(jobs.Job{Wind: run.Wind, WindOwner: run.WindOwner})) || (run.Wind == "" && s.windRoutineVisibleID(run.JobID)) {
			visible = append(visible, run)
		}
	}
	writeJSON(w, map[string]any{"runs": visible})
}

func (s *Server) canSeeWindRoutine(job jobs.Job) bool {
	if job.Wind == "" {
		// El cor antic sense amo (wind-<vent>): amb comptes no és de ningú.
		return !strings.HasPrefix(job.ID, windJobPrefix) || respOwner(s) == ""
	}
	owner := ""
	if s.user != nil && !s.user.Tothom {
		owner = s.user.Name
	}
	return job.WindOwner == owner
}

// canSeeWindJob és canSeeWindRoutine per als jobs que ja se sap que són d'un
// vent (el cor wind-<id>, un recordatori). El cor antic no porta Wind: amb
// comptes no se'n sap l'amo, i dos comptes poden tenir un vent amb el
// mateix id; no es mostra a ningú (el compte que desa el cor en té un de nou).
func (s *Server) canSeeWindJob(job jobs.Job) bool {
	if job.Wind == "" {
		return s.user == nil || s.user.Tothom
	}
	return s.canSeeWindRoutine(job)
}
func (s *Server) windRoutineVisibleID(id string) bool {
	list, err := s.jobs.List()
	if err != nil {
		return false
	}
	for _, job := range list {
		if job.ID == id {
			return s.canSeeWindRoutine(job)
		}
	}
	// Old run records may outlive a deleted, ordinary job.
	return true
}

func (s *Server) windRoutineText(job jobs.Job, out string) string {
	if jobOutputSilent(out) || (strings.Contains(strings.ToLower(job.Prompt), "(res)") && windNoNews.MatchString(out)) {
		return ""
	}
	out = conciseNotice(out)
	if out == "" {
		return ""
	}
	text := windUpdateText(out)
	if text == "" && !strings.Contains(strings.ToLower(job.Prompt), "(res)") {
		return strings.TrimSpace(job.Name + " · " + s.tr("Sense novetats.", "No updates."))
	}
	return text
}

// jobOutputSilent diu si una feina programada no té res a dir: «(res)» sol o
// com a última línia. Els models sovint hi posen una frase abans («He mirat
// les novetats i no hi ha res de nou. (res)»), i aquest text, amb el «(res)»
// literal, acabava al mig de qualsevol conversa del vent.
func jobOutputSilent(out string) bool {
	if _, silent := cleanSilence(out); silent {
		return true
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	last := strings.TrimSpace(lines[len(lines)-1])
	if windIsSilence(last) {
		return true
	}
	return strings.HasSuffix(strings.TrimRight(last, ".!` "), "(res)")
}
