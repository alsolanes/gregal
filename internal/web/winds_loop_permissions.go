package web

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"gregal/internal/agent"
	"gregal/internal/tools"
)

// Decisions run serially before the batch starts. A parked turn must have
// no partially executed tools when it is resumed.
type windLoopPermissions struct {
	runner      *windLoopTools
	scope       windTurnScope
	interactive bool
	spot        *windParkSpot
	notRun      string
	skipped     []string
}

// A fresh call keeps approval details and grants local to one decision.
type windPermissionCall struct {
	*windLoopPermissions
	ctx        context.Context
	name, args string
}

func (p *windLoopPermissions) decide(ctx context.Context, name, args string) (string, string) {
	c := windPermissionCall{p, ctx, name, args}
	return c.review()
}

func (c windPermissionCall) review() (string, string) {
	s, ctx, name, argsJSON := c.runner.server, c.ctx, c.name, c.args
	toolLoader := c.runner.loader
	// load_tool només mostra una definició: no demana res a ningú.
	if name == loadToolName && toolLoader != nil {
		return "allow", "load_tool"
	}
	// Eina diferida cridada sense carregar: es torna la definició.
	if toolLoader != nil {
		if msg, ok := toolLoader.Needs(name); ok {
			return "deny", msg
		}
	}
	// Ja aparcat: la resta del lot no es pregunta ni s'executa.
	if c.spot.parkedRec() != nil {
		return "deny", "NOT RUN YET: waiting for the user's decision."
	}
	// Les regles de la persona (winds_rules.go): «Mai» atura l'acció,
	// «Pregunta'm» la porta a una targeta que cita la regla.
	rv := s.windRulesReview(ctx, name, argsJSON)
	if rv.Kind == "never" {
		return "deny", s.tr("no es fa: la teva regla diu «"+rv.Rule+"»", "not done: your rule says «"+rv.Rule+"»")
	}
	if name == "publish" {
		if missing := c.runner.siteEdit.beforePublish(argsJSON); missing != "" {
			return "deny", "Not published. " + missing
		}
	}
	// Sudo: sempre amb l'aprovació de la persona i la contrasenya al
	// formulari segur; mai pel camí normal (el classificador el denega).
	if d, why, ok := s.windSudoDecide(ctx, c.runner.events.emit, c.runner.sudo, c.scope, c.runner.canAsk, name, argsJSON); ok {
		return d, why
	}

	if rv.Kind == "ask" {
		if d, why := c.scope.policy.Decide(c.scope.mode, name, argsJSON); d == "deny" {
			return d, why
		}
		why := s.tr("Ho pregunto per la teva regla: «"+rv.Rule+"».", "Asking because of your rule: «"+rv.Rule+"».")
		return c.ask("rule", "", why)
	}
	return c.dispatch(rv)
}

func (c windPermissionCall) dispatch(rv windRuleVerdict) (string, string) {
	s, ctx, name, argsJSON := c.runner.server, c.ctx, c.name, c.args
	switch name {
	case "question", "secret":
		return c.promptUser(rv)
	case "browser", "connector":
		return c.waitForUser(rv)
	case "bash", "bash_background":
		if agent.ReadOnlyMode(c.scope.mode) {
			return windReadOnlyShell(c.scope.policy, argsJSON, s.tr)
		}
	case "remind", "remind_list", "remind_edit", "routine_teach", "routine", "watch":
		return c.reminder()
	case "wind":
		if windIsMainCtx(ctx) {
			return "allow", "Gregal consulta un especialista"
		}
	case "calaix", "image":
		return "allow", "eina del vent"
	case "doc":
		if windDocsOf(ctx) != "" {
			return "allow", "document viu del vent"
		}
	}
	return c.workspaceDecision(rv)
}

// Questions and secrets must be resolved before the batch executes.
func (c windPermissionCall) promptUser(rv windRuleVerdict) (string, string) {
	runner := c.runner
	if c.name == "secret" {
		if !runner.canAsk {
			return "deny", "NOT RUN: secrets can only be asked for in a live conversation with the person."
		}
		result, parked := runner.server.windSecretCall(c.ctx, runner.events.emit, c.args)
		if !parked {
			runner.answers.store(c.args, result)
		}
		return "allow", "secret"
	}
	if windAutonomous(c.ctx) {
		return "deny", "autonomous mode: do not ask the user; make a reasonable choice, keep going and list your assumptions in the final answer"
	}
	if !runner.canAsk {
		return c.workspaceDecision(rv)
	}
	if q, opts, err := tools.ParseQuestion(c.args); err == nil {
		answer, parked := runner.server.windQuestionCall(c.ctx, runner.events.emit, q, opts, c.args)
		if !parked {
			runner.answers.store(c.args, answer)
		}
	}
	return "allow", "question"
}

// Only resumable turns can wait for a login or a connection. Ordinary
// browser and connector actions still follow the workspace policy.
func (c windPermissionCall) waitForUser(rv windRuleVerdict) (string, string) {
	runner := c.runner
	if !runner.canAsk || c.spot == nil {
		return c.workspaceDecision(rv)
	}
	s, emit := runner.server, runner.events.emit
	switch {
	case c.name == "browser" && isBrowserHandoff(c.args) && s.handoffReachable():
		result, parked := s.windHandoffCall(c.ctx, emit, c.args)
		if !parked {
			runner.handoffs.store(c.args, result)
		}
		return "allow", "handoff"
	case c.name == "connector" && isConnectorRequest(c.args):
		result, parked := s.windConnexioWait(c.ctx, emit, c.args)
		if !parked {
			runner.connWaits.store(c.args, result)
		}
		return "allow", "connection"
	default:
		return c.workspaceDecision(rv)
	}
}

func (c windPermissionCall) reminder() (string, string) {
	s := c.runner.server
	if agent.ReadOnlyMode(c.scope.mode) && c.name != "remind_list" {
		if c.name == "remind" {
			return "deny", s.tr("mode de només lectura: no es poden programar avisos", "read-only mode: cannot schedule reminders")
		}
		return "deny", s.tr("mode de només lectura: no es poden editar els avisos", "read-only mode: cannot edit reminders")
	}
	if d, reason := c.scope.policy.Decide(c.scope.mode, c.name, c.args); d == "deny" {
		return d, reason
	}
	return "allow", "eina del vent"
}

func (c windPermissionCall) workspaceDecision(rv windRuleVerdict) (string, string) {
	ctx, name, argsJSON := c.ctx, c.name, c.args
	scope, interactive := c.scope, c.interactive
	pol := scope.policy
	// Keep the existing documents scope, but interactive turns must
	// also respect the selected mode/access and explicit policy rules.
	if d := windDocsOf(ctx); d != "" && windDocTool(name) {
		if decision, reason := windDocDecide(d, name, argsJSON); decision != "allow" || !interactive {
			return decision, reason
		}
		cp := *pol
		cp.ProjectDir = d
		pol = &cp
	}

	decision, reason := c.projectDecision(pol)
	if decision == "ask" {
		decision, reason = c.accessDecision(rv, reason)
	}
	if decision != "allow" && decision != "ask" {
		return decision, reason
	}
	return c.checkRisk(decision, reason)
}

func (c windPermissionCall) projectDecision(pol *agent.Policy) (string, string) {
	scope, name, argsJSON, interactive := c.scope, c.name, c.args, c.interactive
	// La mateixa regla d'Actua que Codi (agent.Policy.Decide): amb
	// «edicions» la feina dins del projecte passa sola; amb «Demana
	// abans de canviar», pregunta. Tot «deny» continua denegat.
	decision, reason := pol.Decide(scope.mode, name, argsJSON)
	// La carpeta de projectes dels vents (~/gregal/projectes) també és
	// seu: un joc o una web que hi construeixen es decideix com si fos
	// el projecte obert. Només rutes absolutes (una relativa es resol
	// contra el projecte obert).
	if decision == "ask" && interactive {
		if pp := windProjectesPolicy(pol, name, argsJSON); pp != pol {
			pol = pp
			decision, reason = pol.Decide(scope.mode, name, argsJSON)
		}
	}
	// La carpeta de proves del vent (windScratchDir) també és seva: una
	// còpia per comparar o un script de repro s'hi fa sense preguntar.
	// Abans «cd …/gregal-scratch && python -» deixava el torn en una
	// targeta, ja amb la feina feta.
	if decision == "ask" && interactive && !agent.ReadOnlyMode(scope.mode) {
		if sp := windScratchPolicy(pol, name, argsJSON); sp != pol {
			if d, r := sp.Decide(scope.mode, name, argsJSON); d == "allow" {
				return d, r
			}
		}
	}

	return decision, reason
}

func (c windPermissionCall) accessDecision(rv windRuleVerdict, reason string) (string, string) {
	s, scope, name, argsJSON := c.runner.server, c.scope, c.name, c.args
	// Provar la seva pròpia web: clicar o escriure en una pàgina local
	// (127.0.0.1, la previsualització o l'app que ha fet) no demana
	// permís. Abans cada clic de prova esperava i acabava caducant.
	if c.interactive && name == "browser" && localBrowserAction(tools.BrowserPageURL(s.id), argsJSON) {
		return "allow", "pàgina local del vent"
	}
	// «Pot fer-ho sol»: una petició de permís normal passa sense preguntar.
	// Les portes dures de sota (esborrar fora, instal·lar, publicar per
	// primer cop) continuen preguntant; sense torn interactiu, també.
	if rv.Kind == "alone" && !windRuleHardGate(name, argsJSON, scope.workspace) {
		return "allow", s.tr("la teva regla: «"+rv.Rule+"»", "your rule: «"+rv.Rule+"»")
	}
	// Accés complet (el mateix interruptor que Codi): un vent fa la
	// feina sense preguntar cada pas, també en una carpeta que la
	// persona ha anomenat. Les portes dures continuen preguntant.
	if windFullAccess(s.windAccessFull(), rv.Kind, name, argsJSON, scope.workspace) {
		return "allow", s.tr("accés complet", "full access")
	}

	return "ask", reason
}

// Explicit denials never reach this point. Even an allowed action can
// require confirmation before it affects the host or becomes public.
func (c windPermissionCall) checkRisk(decision, reason string) (string, string) {
	s, scope, name, argsJSON := c.runner.server, c.scope, c.name, c.args
	kind, what, command := "other", "", ""
	// També quan la política ja deia «pregunta»: sense el classificador, la
	// targeta deia «Et demana permís» i ensenyava l'ordre tallada a 100
	// caràcters, sovint just abans del `rm` que la feia perillosa.
	switch name {
	case "bash", "bash_background":
		if !c.interactive {
			break
		}
		var a struct {
			Command string `json:"command"`
		}
		if json.Unmarshal([]byte(argsJSON), &a) == nil {
			if r, risky := windRisky(a.Command, scope.workspace, projectesDir(), serviceHome()); risky {
				if decision == "allow" {
					decision, reason = "ask", agent.MotiuRisc(r)
				}
				kind, what, command = r.Kind, r.What, a.Command
			}
		}
	// Fer pública per primer cop una web amb nom és una decisió de la
	// persona (B11), també en mode autònom; les actualitzacions, no.
	case "publish":
		if need, where := s.webNeedsPublicDecision(argsJSON); need {
			decision, reason, kind = "ask", publishPublicReason, "publish_public"
			what = strings.TrimSpace("publish public " + where)
		}
	// Obrir un túnel posa un servei a internet: és decisió de la
	// persona, també amb poders de servidor (abans passava sol). Tancar-lo
	// o consultar-lo, no.
	case "tunnel":
		switch tunnelAction(argsJSON) {
		case "start":
			decision, reason, kind = "ask", "tunnel: puts a service on the internet", "public"
			what = strings.TrimSpace("tunnel " + windAskArgsHint(argsJSON))
		case "stop", "list", "status", "logs":
			decision, reason = "allow", "tunnel: closing or checking"
		}
	}

	if decision != "ask" {
		return decision, reason
	}
	return c.confirm(kind, what, command, reason)
}

func (c windPermissionCall) confirm(kind, what, command, reason string) (string, string) {
	s, scope, name, argsJSON := c.runner.server, c.scope, c.name, c.args
	publicFirst := kind == "publish_public"
	// «Sempre en aquest projecte»: ja ho vas permetre per a aquesta
	// carpeta (també des de Codi). Mai per a les portes dures.
	if c.interactive && !publicFirst && name != "tunnel" &&
		!windRuleHardGate(name, argsJSON, scope.workspace) &&
		s.permisRecordat(scope.workspace, agent.Sig(name, argsJSON)) {
		return "allow", "remembered for this project"
	}
	// Una baixada del mateix servidor que la persona ja ha aprovat fa
	// poc passa sense tornar a preguntar (windGrantTTL).
	grantKey := windGrantKey(s.remindOwner(), kind, command)
	if windGranted(grantKey, time.Now()) {
		return "allow", "approved by the user a moment ago"
	}
	// Dins d'un encàrrec, instal·lar o baixar es demana una vegada:
	// la persona ho ha aprovat per a tota la tasca (winds_encarrec.go).
	taskEnc := windEncarrecOf(c.ctx)
	if taskEnc.granted(kind, command) {
		return "allow", "approved by the user for this task"
	}

	decision, msg := c.ask(kind, what, reason)
	if decision == "allow" {
		if publicFirst {
			grantWebPublic(s.remindOwner(), s.webArgName(argsJSON))
		}
		taskEnc.grant(kind)
		windGrant(grantKey, time.Now())
	}
	return decision, msg
}

func (c windPermissionCall) ask(kind, what, reason string) (string, string) {
	if !c.runner.canAsk {
		c.skipped = append(c.skipped, reason)
		return "deny", c.notRun + " (" + reason + ")"
	}
	s, name, argsJSON := c.runner.server, c.name, c.args
	// Navegador: la targeta diu en paraules què farà i on («Clic a
	// «Accepta les galetes» (botó) a exemple.com»), no la ref
	// interna de l'element (e142), que no diu res a la persona.
	if what == "" && name == "browser" {
		what = agent.BrowserAskReason(s.id, argsJSON, "", s.tr("ca", "en") == "en")
		if kind != "rule" && strings.HasPrefix(reason, agent.BrowserAskPrefix) {
			reason = s.tr("Actua sobre una pàgina web en nom teu.", "Acts on a web page on your behalf.")
		}
	}
	if what == "" {
		what = strings.TrimSpace(name + " " + windAskArgsHint(argsJSON))
	}

	if ok, msg := s.windApproveCall(c.ctx, c.runner.events.emit, name, argsJSON, kind, what, reason); !ok {
		return "deny", msg
	}
	return "allow", "approved by the user"
}
