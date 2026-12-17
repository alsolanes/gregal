package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/tools"
)

// webRememberScope és l'àmbit dels "sempre en aquesta sessió" del servidor
// (un sol worker: la sessió activa).
const webRememberScope = "web"

// approvalReq és una aprovació pendent: canal de resposta + signatura per
// poder-la recordar ("sempre en aquesta sessió").
type approvalReq struct {
	ch  chan bool
	sig string
	// noRemember: una pregunta forçada (navegador) o d'un torn autònom no es
	// pot recordar, ni que un client enviï remember (el «sempre» és al disc).
	noRemember bool
}

// execTool és execToolCtx sense torn al darrere (proves i crides soltes).
func (s *Server) execTool(c llm.ToolCall) (string, []string) {
	s.mu.Lock()
	ws := s.cwd
	s.mu.Unlock()
	return s.execToolCtx(context.Background(), c, ws)
}

// execToolCtx executa una eina amb el context del torn: aturar el torn
// atura també l'eina a mitges (un go test de dos minuts), no només la
// crida següent al model.
func (s *Server) execToolCtx(ctx context.Context, c llm.ToolCall, workspace string) (string, []string) {
	if err := ctx.Err(); err != nil {
		return "ERROR: " + err.Error(), nil
	}
	// La checklist és de la SESSIÓ, no del procés. El magatzem de tools és
	// un de sol i amb dues pestanyes es trepitjaven: la que començava un
	// torn esborrava la llista de la que estava treballant, i un todoread
	// podia tornar la checklist de l'altra conversa.
	switch c.Function.Name {
	case "todowrite":
		var tw struct {
			Items []tools.TodoItem `json:"items"`
		}
		if err := json.Unmarshal([]byte(c.Function.Arguments), &tw); err != nil {
			return "ERROR: " + err.Error(), nil
		}
		nets := tools.NetejaTodos(tw.Items)
		s.mu.Lock()
		s.todo = nets
		s.mu.Unlock()
		return tools.RenderTodos(nets), nil
	case "dashboard_save":
		out, err := s.dashboardSave(c.Function.Arguments)
		if err != nil {
			return "ERROR: " + err.Error(), nil
		}
		return out, nil
	case "app", "publish", "wind", "tunnel", "calendar", "mail", "notes", "connector":
		out, err := s.runServerTool(ctx, workspace, c.Function.Name, c.Function.Arguments)
		if err != nil {
			return "ERROR: " + err.Error(), nil
		}
		return out, nil
	case "todoread":
		s.mu.Lock()
		llista := append([]tools.TodoItem(nil), s.todo...)
		s.mu.Unlock()
		return tools.RenderTodos(llista), nil
	}
	// Amb l'id de la sessió: així els processos de segon pla surten al
	// Terminal d'aquesta pestanya i es maten quan es tanca.
	out, imgs, err := agent.ExecCtx(agent.WithSkillsDirs(ctx, s.userSkillsDirs()...), s.id, workspace, c.Function.Name, c.Function.Arguments)
	if err != nil {
		// El que la comanda havia escrit abans del timeout també hi va.
		return agent.ErrorAmbSortida(err, out), nil
	}
	return out, imgs
}

// smallTalk és la via ràpida de cortesia amb la llengua de la sessió i
// sabent si ja hi ha conversa (un «ok» a mitja conversa és una resposta).
func (s *Server) smallTalk(text string) (string, bool) {
	s.mu.Lock()
	lang, enConversa := s.cfg.Lang(), agent.TeConversa(s.convo)
	s.mu.Unlock()
	return agent.SmallTalkFor(text, lang, enConversa, !s.cfg.SalutacioLocal())
}

// esperaResposta és el temporitzador d'una aprovació o pregunta: el canal
// no dispara mai si no hi ha límit (config agent.approval_timeout_s).
func (s *Server) esperaResposta() (<-chan time.Time, func(), int) {
	d := s.cfg.ApprovalTimeout()
	if d <= 0 {
		return nil, func() {}, 0
	}
	t := time.NewTimer(d)
	return t.C, func() { t.Stop() }, int(d / time.Second)
}

// argsPerAprovar treu dels arguments que veu la persona a la targeta
// d'aprovació els camps interns del model: «bet» és l'aposta de confiança
// de bash (agent/bets.go), que es llegeix dels arguments originals i surt a
// part com a event «bet»; a la targeta era soroll («bet: 95»). La signatura
// i l'execució fan servir els arguments sencers.
func argsPerAprovar(args string) string {
	var m map[string]json.RawMessage
	if json.Unmarshal([]byte(args), &m) != nil {
		return args
	}
	if _, ok := m["bet"]; !ok {
		return args
	}
	delete(m, "bet")
	b, err := json.Marshal(m)
	if err != nil {
		return args
	}
	return string(b)
}

// waitApproval demana permís a la UI. Torna (permès, timeout): si l'usuari
// no respon a temps es denega PERÒ s'emet approve_timeout perquè la UI ho
// mostri ("no has respost", no "ho has denegat"). Aturar el torn també la
// talla: abans el torn cancel·lat quedava penjat fins al límit.
func (s *Server) waitApproval(ctx context.Context, emit func(string, any), id, name, args, sig string, autoApproveAllowed bool, extra ...map[string]any) (bool, bool) {
	// Porta dura (instal·lar, baixar, esborrar fora del projecte, serveis del
	// sistema): pregunta cada cop, com als vents. Ni «sempre en aquest
	// projecte» (ara queda al disc) ni l'aprovació automàtica del client.
	if autoApproveAllowed && s.portaDuraCodi(name, args) {
		autoApproveAllowed = false
	}
	s.mu.Lock()
	s.apSeq++
	key := fmt.Sprintf("%d", s.apSeq)
	ch := make(chan bool, 1)
	s.approvals[key] = approvalReq{ch: ch, sig: sig, noRemember: !autoApproveAllowed}
	s.mu.Unlock()
	limit, para, segons := s.esperaResposta()
	defer para()
	// timeout_s és el nombre de segons (0 = sense límit); auto_approve_allowed
	// és booleà perquè el client només aprovi automàticament quan el
	// servidor ho autoritza.
	conversa := s.conversaDesada()
	req := map[string]any{"key": key, "call_id": id, "name": name, "args": argsPerAprovar(args), "timeout_s": segons, "auto_approve_allowed": autoApproveAllowed, "conversation": conversa}
	// reason/forced: per què es pregunta (navegador: «actuar a botiga.cat»,
	// «acció irreversible») i si és una pregunta que no es pot recordar.
	for _, e := range extra {
		for k, v := range e {
			req[k] = v
		}
	}
	defer turnLogFrom(ctx).waiting()()
	emit("approve_request", req)
	// El torn es quedarà esperant: si l'app és fora, ho ha de saber. Amb l'app
	// oberta no notifica (ella mateixa ho veu a la pantalla).
	avís := s.recordTornNecessita(tornLloc{Conversa: conversa}, name)
	oblida := func() {
		s.mu.Lock()
		delete(s.approvals, key)
		s.mu.Unlock()
		// Contestat o caducat: l'avís d'espera ja no té sentit.
		s.forgetTorn(avís)
	}
	select {
	case ok := <-ch:
		oblida()
		// Els altres clients (el mòbil, una altra pestanya) tanquen el diàleg:
		// sense això, qui es reconnectava hi tornava a veure una pregunta ja
		// contestada i, en respondre-la, rebia «caducada».
		emit("approve_resolved", map[string]any{"key": key, "call_id": id, "approved": ok})
		return ok, false
	case <-ctx.Done():
		oblida()
		return false, false
	case <-limit:
		oblida()
		emit("approve_timeout", map[string]string{"call_id": id, "name": name})
		return false, true
	}
}

func (s *Server) handleApprove(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Key      string `json:"key"`
		Approve  bool   `json:"approve"`
		Remember bool   `json:"remember"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "petició il·legible", 400)
		return
	}
	s.mu.Lock()
	ar, ok := s.approvals[req.Key]
	if ok {
		delete(s.approvals, req.Key)
	}
	s.mu.Unlock()
	if !ok {
		http.Error(w, "aprovació caducada o inexistent", 404)
		return
	}
	if req.Remember && req.Approve && !ar.noRemember && ar.sig != "" {
		s.remembers.Allow(webRememberScope, ar.sig)
	}
	ar.ch <- req.Approve
	writeJSON(w, map[string]bool{"ok": true})
}

// questionReq és una pregunta seleccionable pendent (eina question).
type questionReq struct {
	ch chan string
}

// waitQuestion emet la pregunta a la UI i espera la tria (el mateix límit
// que les aprovacions). Torna (resposta, timeout): resposta és el label
// triat o "text:<lliure>".
func (s *Server) waitQuestion(ctx context.Context, emit func(string, any), id, query string, opts []tools.QuestionOption) (string, bool) {
	s.mu.Lock()
	s.apSeq++
	key := fmt.Sprintf("q%d", s.apSeq)
	ch := make(chan string, 1)
	s.questions[key] = questionReq{ch: ch}
	s.mu.Unlock()
	labels := make([]map[string]string, 0, len(opts))
	for _, o := range opts {
		labels = append(labels, map[string]string{"label": o.Label, "description": o.Description})
	}
	limit, para, segons := s.esperaResposta()
	defer para()
	defer turnLogFrom(ctx).waiting()()
	conversa := s.conversaDesada()
	emit("question_request", map[string]any{"key": key, "call_id": id, "query": query, "options": labels, "timeout_s": segons, "conversation": conversa})
	// Igual que amb el permís: una pregunta sense contestar atura el torn.
	avís := s.recordTornNecessita(tornLloc{Conversa: conversa}, query)
	oblida := func() {
		s.mu.Lock()
		delete(s.questions, key)
		s.mu.Unlock()
		s.forgetTorn(avís)
	}
	select {
	case ans := <-ch:
		oblida()
		emit("question_resolved", map[string]any{"key": key, "call_id": id})
		return ans, false
	case <-ctx.Done():
		oblida()
		return "", false
	case <-limit:
		oblida()
		emit("question_timeout", map[string]string{"call_id": id})
		return "", true
	}
}

func (s *Server) handleQuestion(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Key    string `json:"key"`
		Answer string `json:"answer"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Key) == "" {
		http.Error(w, "petició il·legible", 400)
		return
	}
	s.mu.Lock()
	qr, ok := s.questions[req.Key]
	if ok {
		delete(s.questions, req.Key)
	}
	s.mu.Unlock()
	if !ok {
		http.Error(w, "pregunta caducada o inexistent", 404)
		return
	}
	qr.ch <- req.Answer
	writeJSON(w, map[string]bool{"ok": true})
}

// permissiveNow llegeix el mode permissiu (amb mutex).
func (s *Server) permissiveNow() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.permissive
}

// autoReviewNow llegeix el mode auto-review (amb mutex).
func (s *Server) autoReviewNow() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.autoReview
}

// handlePermissive: GET → {on, review}; POST {on} → activa/desactiva el
// mode permissiu (l'agent tira sense demanar; deny continua bloquejant);
// POST {review: true} → mode auto-review (el revisor decideix; exclusiu amb
// permissiu). Només sessió: es perd en reiniciar el servidor.
func (s *Server) handlePermissive(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		s.mu.Lock()
		on, review := s.permissive, s.autoReview
		s.mu.Unlock()
		writeJSON(w, map[string]bool{"on": on, "review": review})
		return
	}
	var req struct {
		On     bool `json:"on"`
		Review bool `json:"review"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "petició il·legible", 400)
		return
	}
	s.mu.Lock()
	s.autoReview = req.Review
	s.permissive = req.On && !req.Review
	on := s.permissive
	s.mu.Unlock()
	writeJSON(w, map[string]bool{"on": on, "review": req.Review})
}

// --- controls ---

// currentActMode és el mode al qual torna Actua. Amb s.mu.
func (s *Server) currentActMode() string {
	if agent.UIMode(s.mode) == agent.UIModeAct {
		return s.mode
	}
	if s.actMode != "" {
		return s.actMode
	}
	if agent.UIMode(s.cfg.Mode) == agent.UIModeAct && s.cfg.Mode != "" {
		return s.cfg.Mode
	}
	return agent.ModeCode
}

// setModeLocked canvia el mode i el desa al config (sense escriure'l). El
// mode permissiu antic (aprova-ho tot) ara és part de l'Autonomia total:
// s'encén amb autonomous, perquè un torn en curs també deixi de preguntar,
// i s'apaga amb qualsevol altre mode. Amb s.mu.
func (s *Server) setModeLocked(mode string) {
	if agent.UIMode(s.mode) == agent.UIModeAct {
		s.actMode = s.mode
	}
	if agent.UIMode(mode) == agent.UIModeAct {
		s.actMode = mode
	}
	s.mode = mode
	s.cfg.Mode = mode
	s.permissive = mode == agent.ModeAutonomous
}

// handleAccess: GET → {access, mode}; POST {access: ask|edits|full} → el
// permís d'Actua (agent/access.go). ask i edits queden al config
// (permissions.access); full és el mode autònom. Triar-lo des de Pregunta
// o Planifica passa a Actua, que és on compta. Els noms antics del menú
// (manual, accept, auto, review) també valen.
func (s *Server) handleAccess(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		s.mu.Lock()
		out := map[string]string{"access": agent.AccessOf(s.currentActMode(), s.cfg.Permissions.AskEdits()), "mode": s.mode}
		s.mu.Unlock()
		writeJSON(w, out)
		return
	}
	var req struct {
		Access string `json:"access"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "petició il·legible", 400)
		return
	}
	access := agent.AccessFromWord(req.Access)
	if access == "" || strings.TrimSpace(req.Access) == "" {
		http.Error(w, "access invàlid (ask|edits|full)", 400)
		return
	}
	s.mu.Lock()
	unlockCfg := bloquejaConfig(s.cfg)
	// Amb «full» també cal treure un «ask» desat: els vents segueixen AskEdits.
	if access == agent.AccessAsk {
		s.cfg.Permissions.Access = config.AccessAsk
	} else {
		s.cfg.Permissions.Access = ""
	}
	mode := agent.ModeFor(agent.UIModeAct, access)
	if access != agent.AccessFull && s.currentActMode() == agent.ModeDebug {
		mode = agent.ModeDebug // la depuració és Actua: s'hi queda
	}
	s.setModeLocked(mode)
	if s.policy != nil {
		cp := *s.policy
		cp.AskEdits = s.cfg.Permissions.AskEdits()
		s.policy = &cp
	}
	err := s.cfg.Save(s.cfgPath)
	unlockCfg()
	s.mu.Unlock()
	if err != nil {
		http.Error(w, "permís aplicat però no desat: "+err.Error(), 500)
		return
	}
	writeJSON(w, map[string]string{"access": access, "mode": mode})
}

func (s *Server) handleMode(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Mode string `json:"mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "petició il·legible", 400)
		return
	}
	// També accepta els noms que veu la persona (ask, plan, act…). «act»
	// torna a l'últim mode d'Actua, amb el seu permís.
	act := agent.IsActWord(req.Mode)
	if m := agent.ModeFromWord(req.Mode); m != "" {
		req.Mode = m
	}
	if !agent.ValidMode(req.Mode) {
		http.Error(w, "mode invàlid (chat|plan|code|autonomous|inspect|goal|debug)", 400)
		return
	}
	s.mu.Lock()
	unlockCfg := bloquejaConfig(s.cfg)
	if act {
		req.Mode = s.currentActMode()
	}
	s.setModeLocked(req.Mode)
	err := s.cfg.Save(s.cfgPath)
	unlockCfg()
	s.mu.Unlock()
	if err != nil {
		http.Error(w, "mode aplicat però no desat: "+err.Error(), 500)
		return
	}
	writeJSON(w, map[string]string{"mode": req.Mode})
}

// tr tria el text que la UI mostrarà tal qual segons l'idioma configurat
// (lang: ca|en), com fa el bot de Telegram. Sense config, anglès: és el
// valor per defecte de Lang().
func (s *Server) tr(ca, en string) string {
	if s != nil && s.cfg != nil && s.cfg.Lang() == "ca" {
		return ca
	}
	return en
}

// handleLang canvia l'idioma. És d'aplicació, no de sessió: decideix en
// quina llengua respon l'agent, i tenir dues pestanyes responent diferent
// seria més confusió que comoditat.
func (s *Server) handleLang(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Lang string `json:"lang"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "petició il·legible", 400)
		return
	}
	ok := false
	for _, l := range config.LangsSuportats {
		if req.Lang == l {
			ok = true
		}
	}
	if !ok {
		http.Error(w, "idioma invàlid ("+strings.Join(config.LangsSuportats, "|")+")", 400)
		return
	}
	s.mu.Lock()
	unlockCfg := bloquejaConfig(s.cfg)
	old := s.cfg.Language
	s.cfg.Language = req.Lang
	err := s.cfg.Save(s.cfgPath)
	if err != nil {
		s.cfg.Language = old
	}
	unlockCfg()
	s.mu.Unlock()
	if err != nil {
		http.Error(w, "idioma no desat: "+err.Error(), 500)
		return
	}
	writeJSON(w, map[string]any{"ok": true, "lang": req.Lang})
}

func (s *Server) handleVerify(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Mode string `json:"mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "petició il·legible", 400)
		return
	}
	switch req.Mode {
	case "off", "manual", "auto", "both", "strict":
	default:
		http.Error(w, "verify invàlid (off|manual|auto|both|strict)", 400)
		return
	}
	s.mu.Lock()
	unlockCfg := bloquejaConfig(s.cfg)
	old := s.cfg.Verify.Mode
	s.cfg.Verify.Mode = req.Mode
	err := s.cfg.Save(s.cfgPath)
	if err != nil {
		s.cfg.Verify.Mode = old
	}
	unlockCfg()
	s.mu.Unlock()
	if err != nil {
		http.Error(w, "verify no desat: "+err.Error(), 500)
		return
	}
	writeJSON(w, map[string]string{"mode": req.Mode})
}

func (s *Server) handleRole(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Role string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "petició il·legible", 400)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// "auto" torna la tria al router. Sense això, triar un rol una vegada
	// l'apagava per a la resta de la sessió i no hi havia manera de
	// desfer-ho: un camí d'anada sense tornada amagat dins d'un desplegable.
	if req.Role == "auto" {
		s.rolePinned = false
		s.role = s.cfg.InitialRole()
		writeJSON(w, map[string]any{"role": s.role, "pinned": false})
		return
	}
	if _, ok := s.cfg.Roles[req.Role]; !ok {
		http.Error(w, "rol desconegut", 400)
		return
	}
	s.role = req.Role
	s.rolePinned = true
	writeJSON(w, map[string]any{"role": req.Role, "pinned": true})
}
