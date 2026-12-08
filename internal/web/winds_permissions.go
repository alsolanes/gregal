package web

import (
	"context"
	"encoding/json"
	"strings"

	"gregal/internal/agent"
	"gregal/internal/llm"
)

// Only intentional HTTP wind/group turns carry this marker. Jobs, plans,
// heartbeat and crew/routine calls to the same loop must not inherit Actua.
// Capture the session scope once so a folder/access change cannot make the
// permission decision refer to a different workspace than tool execution.
type interactiveWindKey struct{}
type windTurnScope struct {
	mode      string
	workspace string
	policy    *agent.Policy
}

func (s *Server) windLoopScope() windTurnScope {
	s.mu.Lock()
	ws, repo := s.ventWorkspaceLocked()
	pol := agent.PolicyFromConfig(s.cfg, ws)
	if s.policy != nil {
		cp := *s.policy
		cp.ProjectDir = ws
		cp.AskEdits = s.cfg.Permissions.AskEdits()
		// Els projectes viuen fora del repo: si el vent treballa a
		// ~/gregal/projectes, el repo segueix essent escrivible (una feina
		// sobre el Gregal mateix no s'ha de trencar per això). Amb «Demana
		// abans de canviar», en canvi, el repo és fora de la seva carpeta i
		// pregunta (windProjectesAccess).
		if repo != "" && repo != ws && (!cp.AskEdits || !windInProjectes(ws)) {
			cp.AlsoDirs = append(append([]string{}, cp.AlsoDirs...), repo)
		}
		pol = &cp
	}
	pol = windProjectesAccess(pol, ws)
	// Els documents i les imatges que fa el vent són seus: send_file els
	// envia sense preguntar (agent/sendfile_policy.go).
	{
		cp := *pol
		cp.SendDirs = append(append([]string{}, cp.SendDirs...), s.windDocsDir(), s.windImagesDir())
		pol = &cp
	}
	// Poders de servidor (server_powers.go): només l'administrador.
	if s.hasServerPowers() {
		cp := *pol
		cp.ServerPowers, cp.ServerHome = true, serviceHome()
		pol = &cp
	}
	s.mu.Unlock()
	return windTurnScope{mode: agent.ModeCode, workspace: ws, policy: pol}
}

// windProjectesAccess: dins de la seva carpeta de projectes, un vent fa la
// feina sense preguntar encara que Codi tingui «Demana abans de canviar»
// (access: ask). Aquest ajust és de Codi: als vents feia preguntar cada
// write, edit, ordre i publicació privada (9 aprovacions per fer una web).
// Només es treu AskEdits, i en una còpia: les portes dures (windRisky,
// primera publicació pública), els «deny» i les regles «Pregunta'm» de la
// persona continuen manant, i la política de Codi no es toca.
func windProjectesAccess(pol *agent.Policy, ws string) *agent.Policy {
	if pol == nil || !pol.AskEdits || !windInProjectes(ws) {
		return pol
	}
	cp := *pol
	cp.AskEdits = false
	return &cp
}

// windInProjectes diu si dir és la carpeta de projectes dels vents o a dins.
func windInProjectes(dir string) bool {
	pd := projectesDir()
	return pd != "" && strings.TrimSpace(dir) != "" && agent.InsideProject(pd, dir)
}

// interactiveWindCtx és el context dels torns interactius dels vents (xat
// 1:1, rotllanes): porta l'abast del torn. steerKey hi afegeix la clau de
// la bústia de missatges escrits mentre el torn treballa (winds_steer.go).
type windSteerKey struct{}

func (s *Server) withWindSteerKey(ctx context.Context, kind, id string) context.Context {
	return context.WithValue(ctx, windSteerKey{}, turnKey{scope: s.sessDir(), kind: kind, id: id})
}

func windSteerKeyOf(ctx context.Context) (turnKey, bool) {
	k, ok := ctx.Value(windSteerKey{}).(turnKey)
	return k, ok
}

// Codi's mode (Pregunta, Planifica…) is a Codi tool and does not reach the
// winds: a wind turn always acts, and the access level and the hard gates
// decide what asks first.
func (s *Server) interactiveWindCtx(ctx context.Context) context.Context {
	return context.WithValue(ctx, interactiveWindKey{}, s.windLoopScope())
}

// withWindWorkspaceScope torna a posar la carpeta d'un torn reprès al seu abast
// (la mateixa política, amb el projecte d'aquell torn).
func withWindWorkspaceScope(ctx context.Context, ws string) context.Context {
	scope, ok := ctx.Value(interactiveWindKey{}).(windTurnScope)
	if !ok || scope.policy == nil || ws == scope.workspace {
		return ctx
	}
	pol := *scope.policy
	pol.ProjectDir = ws
	scope.policy, scope.workspace = &pol, ws
	return context.WithValue(ctx, interactiveWindKey{}, scope)
}

// autonomousWindCtx: «Treballa sol» (el client envia autonomous:true). El torn
// fa servir el mode autònom de l'agent: el que els altres torns preguntarien
// passa sol i, en lloc de fer preguntes, el vent tria i ho diu al final. Les
// portes dures (ordres perilloses, la primera publicació pública, els túnels,
// les regles «Mai» i «Pregunta'm» de la persona) continuen preguntant.
// Només un torn que actua (code) es fa autònom; un de només lectura, no.
func autonomousWindCtx(ctx context.Context) context.Context {
	scope, ok := ctx.Value(interactiveWindKey{}).(windTurnScope)
	if !ok || scope.mode != agent.ModeCode {
		return ctx
	}
	scope.mode = agent.ModeAutonomous
	return context.WithValue(ctx, interactiveWindKey{}, scope)
}

// windAutonomous diu si el torn treballa sol (autonomousWindCtx).
func windAutonomous(ctx context.Context) bool {
	scope, ok := ctx.Value(interactiveWindKey{}).(windTurnScope)
	return ok && scope.mode == agent.ModeAutonomous
}

func (s *Server) readOnlyWindCtx(ctx context.Context) context.Context {
	scope, ok := ctx.Value(interactiveWindKey{}).(windTurnScope)
	if !ok {
		scope = s.windLoopScope()
	}
	scope.mode = agent.ModeInspect
	return context.WithValue(ctx, interactiveWindKey{}, scope)
}

// windStudyCtx és el context d'un estudi («aprèn X»): el vent pot escriure i
// executar només a la seva carpeta de pràctiques, per provar el que aprèn.
func (s *Server) windStudyCtx(ctx context.Context, dir string) context.Context {
	scope := s.windLoopScope()
	pol := *scope.policy
	pol.ProjectDir = dir
	pol.AlsoDirs = nil
	pol.AskEdits = false
	scope.policy, scope.workspace = &pol, dir
	return context.WithValue(ctx, interactiveWindKey{}, scope)
}

// windCore és el joc d'eines d'un torn de vent quan el rol demana el mode
// compacte (`prompt: compact`): parlar, mirar i tocar el projecte, cercar a la
// web, recordar i entregar. Fora queden les famílies que el xat fa servir un
// cop cada cent torns (office, pdf, navegador, GitHub, calendar/mail, MCP), que
// són les que dilueixen la tria d'un model mitjà amb 59 eines al davant.
var windCore = map[string]bool{
	"read": true, "write": true, "edit": true, "patch": true, "glob": true, "grep": true, "symbols": true,
	"bash": true, "bash_background": true, "bash_output": true, "bash_kill": true,
	"web_search": true, "web_fetch": true, "web_images": true, "read_image": true, "screenshot": true,
	"question": true, "decide": true, "todowrite": true, "todoread": true,
	"skill": true, "knowledge_search": true, "knowledge_note": true, "memory": true, "notes": true, "doc": true,
	"preview": true, "send_file": true,
}

// windSpecs són les eines dels torns de vent: totes menys `wind` (un vent no
// n'invoca un altre: ho fan les colles i l'agent principal).
func windSpecs() []llm.ToolSpec { return windSpecsFor(false) }

// windSpecsFor és windSpecs amb el mode compacte del rol: només les eines de
// windCore (més el secret), perquè el model no hagi de triar entre 59.
func windSpecsFor(compact bool) []llm.ToolSpec {
	all := agent.SpecsAll()
	out := make([]llm.ToolSpec, 0, len(all))
	for _, t := range all {
		if t.Name == "wind" {
			continue
		}
		if compact && !windCore[t.Name] {
			continue
		}
		out = append(out, t)
	}
	return append(out, windSecretSpec())
}

// windNotRun és el que rep el model quan una acció necessita una aprovació
// que el xat del vent no pot demanar. Ha de seguir treballant per una altra
// via, no aturar-se ni demanar a la persona que vagi al xat principal.
const windNotRun = "NOT RUN: this needs the user's explicit approval and nobody can approve it in this turn (it runs in the background or was handed over by another agent). Do not retry it and do not stop: find another way inside the project folder (servers: the app tool; stopping something you started: bash_kill or app stop; downloads: web_fetch or a CDN link; files: only inside the project)."

// windSkippedNote és la línia que va al final de la resposta quan alguna
// acció no s'ha fet, en la llengua de la persona. Les comprovacions que el vent
// volia fer amb el navegador sobre la seva pròpia feina no hi surten: no et
// treuen res del resultat i la nota només feia soroll. Buida si no queda res.
func windSkippedNote(en bool, reasons []string) string {
	seen := map[string]bool{}
	var uniq []string
	kept := false
	for _, r := range reasons {
		// El motiu pot portar l'ordre sencera (un heredoc de 50 línies):
		// a la nota, només la primera línia i curta.
		r, _, _ = strings.Cut(strings.TrimSpace(r), "\n")
		if low := strings.ToLower(r); strings.HasPrefix(low, "navegador") || strings.HasPrefix(low, "browser") {
			continue
		}
		kept = true
		if rr := []rune(r); len(rr) > 90 {
			r = string(rr[:90]) + "…"
		}
		if r != "" && !seen[r] {
			seen[r] = true
			uniq = append(uniq, r)
		}
	}
	if !kept && len(reasons) > 0 {
		return ""
	}
	note := "(No ho he fet perquè cal el teu permís"
	if en {
		note = "(Not done: it needs your permission"
	}
	if len(uniq) > 0 {
		if len(uniq) > 3 {
			uniq = uniq[:3]
		}
		note += ": " + strings.Join(uniq, "; ")
	}
	return note + ".)"
}

// windAccessFull: el permís d'Actua és «Autonomia total». Els vents sempre
// actuen, així que compta el permís d'Actua encara que Codi ara sigui a
// Pregunta o Planifica.
func (s *Server) windAccessFull() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return agent.AccessOf(s.currentActMode(), s.cfg.Permissions.AskEdits()) == agent.AccessFull
}

// windFullAccess: amb l'accés complet de Codi (permissiveNow), un vent no
// pregunta per la feina normal. Abans els vents l'ignoraven: escriure a la
// carpeta que la persona havia anomenat preguntava cada vegada, i una tasca
// passada per Gregal (que no pot preguntar) no es feia. Continuen demanant
// el sí: esborrar fora, instal·lar, baixar programes, serveis del sistema,
// publicar o enviar un fitxer (windRuleHardGate), una regla «Pregunta'm» de
// la persona i el navegador, que té el seu propi permís per lloc.
func windFullAccess(full bool, ruleKind, name, argsJSON, workspace string) bool {
	if !full || ruleKind == "ask" || name == "browser" || name == "tunnel" {
		return false
	}
	return !windRuleHardGate(name, argsJSON, workspace)
}

// windReadOnlyShell: un torn de només lectura («revisa…») pot executar les
// ordres que només llegeixen (ls, cat, grep, git status…). Abans hi
// estava prohibida tota la shell, i el vent no podia ni mirar quins fitxers
// hi havia per revisar-los. La llista segura general no serveix: hi ha
// ordres com `go test` que poden escriure.
func windReadOnlyShell(pol *agent.Policy, argsJSON string, tr func(ca, en string) string) (string, string) {
	var a struct {
		Command string `json:"command"`
	}
	_ = json.Unmarshal([]byte(argsJSON), &a)
	if pol != nil && nomesLlegeix(a.Command) {
		if d, _ := pol.Decide(agent.ModeInspect, "bash", argsJSON); d == "allow" {
			return "allow", tr("ordre de lectura", "read-only command")
		}
	}
	return "deny", tr("torn de només lectura: només s'executen ordres que llegeixen (ls, cat, grep, git status…)",
		"read-only turn: only commands that read run here (ls, cat, grep, git status…)")
}

var programesDeLectura = map[string]bool{
	"ls": true, "dir": true, "cat": true, "type": true, "head": true, "tail": true, "grep": true,
	"rg": true, "wc": true, "file": true, "stat": true, "tree": true, "pwd": true, "du": true,
	"df": true, "sort": true, "uniq": true, "cut": true, "find": true, "realpath": true,
}

var gitDeLectura = map[string]bool{
	"status": true, "log": true, "diff": true, "show": true, "branch": true, "ls-files": true,
	"blame": true, "rev-parse": true, "remote": true, "tag": true,
}

// nomesLlegeix: cada etapa de l'ordre és un programa que només llegeix.
func nomesLlegeix(cmd string) bool {
	if strings.TrimSpace(cmd) == "" || strings.ContainsAny(cmd, "<>`$") {
		return false
	}
	etapes := strings.FieldsFunc(cmd, func(r rune) bool { return r == '|' || r == ';' || r == '&' || r == '\n' })
	for _, e := range etapes {
		if !etapaNomesLlegeix(e) {
			return false
		}
	}
	return true
}

// etapaNomesLlegeix: una etapa buida, o un programa que només llegeix.
func etapaNomesLlegeix(e string) bool {
	f := strings.Fields(e)
	if len(f) == 0 {
		return true
	}
	switch prog := strings.ToLower(f[0]); prog {
	case "git":
		return len(f) > 1 && gitDeLectura[f[1]]
	case "find":
		for _, op := range []string{"-exec", "-delete", "-ok", "-fprint"} {
			if strings.Contains(e, op) {
				return false
			}
		}
		return true
	default:
		return programesDeLectura[prog]
	}
}
