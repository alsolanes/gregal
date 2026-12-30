package web

import (
	"context"
	"encoding/json"
	"strings"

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
	interrupted map[string]bool
}

// A fresh call keeps approval details and grants local to one decision.
type windPermissionCall struct {
	*windLoopPermissions
	ctx        context.Context
	name, args string
}

func (p *windLoopPermissions) decide(ctx context.Context, name, args string) (string, string) {
	// Waiting for a decision is interruptible. The tool itself receives
	// the original context only after the batch rechecks the proposal.
	ctx, done := p.runner.steer.interruptible(ctx)
	defer done()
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
	if s.declinedWindAction(ctx, name, argsJSON) {
		return "deny", windDeclined
	}
	if agent.ReadOnlyMode(c.scope.mode) {
		switch name {
		case "secret", "wind":
			return "deny", "read-only mode: cannot request credentials or delegate work"
		case "doc", "image":
			if c.interactive || c.runner.plan {
				return "deny", "read-only mode: cannot create or change documents or images"
			}
		case "connector":
			if agent.ConnectorAction(argsJSON) == "request" {
				return "deny", "read-only mode: cannot connect an account"
			}
		}
	}
	// Comprova els secrets abans d'enviar arguments al revisor i abans
	// dels permisos de projecte, les excepcions del vent i l'accés complet.
	pol := c.scope.policy
	if d, why, ok := pol.ConfiguredTool(name, argsJSON); ok && d == "deny" {
		return d, why
	}
	if agent.IsSkillSave(name, argsJSON) {
		return c.reviewSkillSave()
	}
	if dir := windDocsOf(ctx); dir != "" && windDocTool(name) {
		if d, why := windDocDecide(dir, name, argsJSON); d != "allow" {
			return d, why
		}
		cp := *pol
		cp.ProjectDir = dir
		pol = &cp
	}
	usesVault := usesWindSecret(name, argsJSON)
	if usesVault && name == "bash_background" {
		return "deny", errSecretBackground.Error()
	}
	if class, _ := pol.SecretDeLaCrida(name, tools.GitBashArgs(argsJSON)); class != tools.SecretCap {
		d, why, personal := pol.DecideAmbPersona(c.scope.mode, name, argsJSON)
		if d == "deny" {
			return d, why
		}
		if !personal || !c.interactive || !c.runner.canAsk || agent.ReadOnlyMode(c.scope.mode) {
			return "deny", agent.MotiuNingu
		}
		// El revisor no ha de rebre arguments sensibles. No podem donar
		// per comprovada una possible prohibició sense revisar l'acció.
		if rules, err := readWindRules(s.remindOwner()); err != nil || (windRulesReviewable(name, argsJSON) && len(rules.Never) > 0) {
			return "deny", s.tr("No puc comprovar les regles sense exposar una credencial.", "Cannot check the rules without exposing a credential.")
		}
		return c.ask("credential", "", why)
	}
	// Les regles de la persona (winds_rules.go): «Mai» atura l'acció,
	// «Pregunta'm» la porta a una targeta que cita la regla.
	rv := s.windRulesReview(ctx, name, argsJSON)
	if rv.Kind == "blocked" {
		return "deny", s.tr("No he pogut comprovar les teves regles. No s'ha executat l'acció.", "I could not check your rules. The action was not run.")
	}
	if rv.Kind == "never" {
		return "deny", s.tr("no es fa: la teva regla diu «"+rv.Rule+"»", "not done: your rule says «"+rv.Rule+"»")
	}
	if name == "publish" {
		if missing := c.runner.siteEdit.beforePublish(argsJSON); missing != "" {
			return "deny", "Not published. " + missing
		}
	}
	// Consent to store a credential does not authorize an arbitrary
	// future command or a new destination. Ask about this exact command.
	if usesVault && rv.Kind != "ask" {
		if d, why := pol.Decide(c.scope.mode, name, argsJSON); d == "deny" {
			return d, why
		}
		if !c.interactive || !c.runner.canAsk || agent.ReadOnlyMode(c.scope.mode) {
			return "deny", agent.MotiuNingu
		}
		return c.ask("credential", "", s.tr("L'ordre farà servir una credencial desada. Revisa l'ordre i el destí.", "This command uses a saved credential. Check the command and destination."))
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
		if name == "browser" {
			if review := c.reviewBrowser(true); review.Decision == "deny" {
				return review.Decision, review.Reason
			}
		}
		why := s.tr("Ho pregunto per la teva regla: «"+rv.Rule+"».", "Asking because of your rule: «"+rv.Rule+"».")
		if rv.Rule == "" {
			why = s.tr("No he pogut comprovar si calia preguntar-t'ho.", "I could not check whether your rules require approval.")
		}
		return c.ask("rule", "", why)
	}
	return c.dispatch(rv)
}

func (c windPermissionCall) dispatch(rv windRuleVerdict) (string, string) {
	s, ctx, name, argsJSON := c.runner.server, c.ctx, c.name, c.args
	switch name {
	case "calaix":
		// Only a scheduler-issued identity can grant access to routine state.
		if owner, ok := ctx.Value(routineDrawerKey{}).(string); ok {
			return routineDrawerDecision(owner, argsJSON)
		}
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
		if !windIsMainCtx(ctx) {
			return "deny", "only the main assistant can consult a specialist"
		}
	case "doc":
		if !c.interactive && !c.runner.plan && windDocsOf(ctx) != "" {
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
	if agent.ReadOnlyMode(c.scope.mode) && c.name == "browser" && isBrowserHandoff(c.args) {
		return "deny", "read-only mode: cannot open a sign-in handoff"
	}
	if !runner.canAsk || c.spot == nil {
		return c.workspaceDecision(rv)
	}
	s, emit := runner.server, runner.events.emit
	switch {
	case c.name == "browser" && isBrowserHandoff(c.args) && s.handoffReachable():
		if r := c.reviewBrowser(true); r.Decision == "deny" {
			return r.Decision, r.Reason
		}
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
	if d, why, ok := c.scope.policy.ConfiguredTool(c.name, c.args); ok && d == "ask" {
		return c.ask("other", "", why)
	}
	return "allow", "eina del vent"
}

func (c windPermissionCall) reviewBrowser(single bool) tools.BrowserReview {
	var args map[string]any
	if json.Unmarshal([]byte(c.args), &args) != nil || args == nil {
		return tools.BrowserReview{Decision: "deny", Reason: "invalid browser action"}
	}
	r := tools.ReviewBrowser(c.runner.server.id, args, c.scope.mode == agent.ModeAutonomous)
	if single {
		r = r.ThisAction()
	}
	c.runner.browserReviews.store(c.args, r)
	return r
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
	if decision != "deny" && name == "browser" {
		scopeID := c.runner.server.id
		r := c.reviewBrowser(pol.BrowserAlwaysAsk())
		gate, why, force := r.Decision, r.Reason, r.Force
		if decision == "allow" && !force && gate == "ask" {
			c.runner.browserReviews.store(c.args, r.ThisAction())
		}
		switch {
		case gate == "deny":
			return "deny", why
		case force:
			// A site permission cannot confirm a purchase, deletion or
			// access to the user's signed-in browser.
			return c.ask("browser", "", why)
		case pol.BrowserAlwaysAsk():
			if configured, reason, ok := pol.ConfiguredTool(name, argsJSON); ok && configured == "ask" {
				return c.ask("browser", "", reason)
			}
		case gate == "ask" && decision == "ask":
			reason = why
		case gate == "allow" && decision == "ask" && !pol.BrowserAlwaysAsk() && tools.BrowserPageURL(scopeID) != "":
			decision, reason = "allow", "browser site already allowed for this session"
		}
	}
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
	if c.interactive && name == "browser" && !scope.policy.BrowserAlwaysAsk() && localBrowserAction(tools.BrowserPageURL(s.id), argsJSON) {
		return "allow", "pàgina local del vent"
	}
	// «Pot fer-ho sol»: una petició de permís normal passa sense preguntar.
	// Les portes dures de sota (esborrar fora, instal·lar, publicar per
	// primer cop) continuen preguntant; sense torn interactiu, també.
	if c.interactive && !agent.ReadOnlyMode(scope.mode) && rv.Kind == "alone" && !windRuleHardGate(name, argsJSON, scope.workspace) {
		return "allow", s.tr("la teva regla: «"+rv.Rule+"»", "your rule: «"+rv.Rule+"»")
	}
	// Accés complet (el mateix interruptor que Codi): un vent fa la
	// feina sense preguntar cada pas, també en una carpeta que la
	// persona ha anomenat. Les portes dures continuen preguntant.
	if c.interactive && !agent.ReadOnlyMode(scope.mode) && windFullAccess(s.windAccessFull(), rv.Kind, name, argsJSON, scope.workspace) {
		return "allow", s.tr("accés complet", "full access")
	}

	return "ask", reason
}

// Explicit denials never reach this point. Even an allowed action can
// require confirmation before it affects the host or becomes public.
func (c windPermissionCall) checkRisk(decision, reason string) (string, string) {
	s, scope, name, argsJSON := c.runner.server, c.scope, c.name, c.args
	kind, what := "other", ""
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
				kind, what = r.Kind, r.What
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

	if c.interrupted != nil && c.interrupted[agent.DoomSig(name, argsJSON)] {
		why := s.tr("L’última execució es va interrompre. L’acció es podria haver fet. Comprova-ho abans de repetir-la.", "The previous run was interrupted. This action may have taken effect. Check before repeating it.")
		if decision == "ask" && reason != "" {
			why += " " + reason
		}
		return c.ask("interrupted", what, why)
	}
	if decision != "ask" {
		return decision, reason
	}
	return c.confirm(kind, what, reason)
}

func (c windPermissionCall) confirm(kind, what, reason string) (string, string) {
	s, scope, name, argsJSON := c.runner.server, c.scope, c.name, c.args
	publicFirst := kind == "publish_public"
	// «Sempre en aquest projecte»: ja ho vas permetre per a aquesta
	// carpeta (també des de Codi). Mai per a les portes dures.
	if c.interactive && !windAskNoRemember[kind] &&
		!windRuleHardGate(name, argsJSON, scope.workspace) &&
		s.permisRecordat(scope.workspace, agent.Sig(name, argsJSON)) {
		return "allow", "remembered for this project"
	}
	// El sí és per a l'efecte que mostra la targeta. Ni el domini de la
	// primera URL ni la categoria de l'ordre identifiquen l'efecte.
	decision, msg := c.ask(kind, what, reason)
	if decision == "allow" && publicFirst {
		grantWebPublic(s.remindOwner(), s.webArgName(argsJSON))
	}
	return decision, msg
}

func (c windPermissionCall) ask(kind, what, reason string) (string, string) {
	if !c.runner.canAsk || agent.ReadOnlyMode(c.scope.mode) {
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
	accountAction := name == "connector" && agent.ConnectorAction(argsJSON) == "act"
	if accountAction {
		what = s.windConnectorTitle(argsJSON)
	} else if name == "gh_pr_create" {
		what = s.tr("Crear una sol·licitud de canvis a GitHub", "Create a pull request on GitHub")
	} else if name == "app" {
		var a struct{ Action, Name string }
		if json.Unmarshal([]byte(argsJSON), &a) == nil && strings.TrimSpace(a.Action) == "start" {
			what = strings.TrimSpace(s.tr("Iniciar una aplicació que continuarà en marxa", "Start a persistent app") + " " + a.Name)
		}
	} else if name == "screenshot" {
		what = s.tr("Fer una captura de pantalla", "Take a screenshot")
	} else if tools.EsMCP(name) {
		what = name
	}
	if what == "" {
		what = strings.TrimSpace(name + " " + windAskArgsHint(argsJSON))
	}

	if ok, msg := s.windApproveCall(c.ctx, c.runner.events.emit, name, argsJSON, kind, what, reason); !ok {
		return "deny", msg
	}
	if accountAction {
		c.runner.approvedAccounts.store(argsJSON, what)
	}
	return "allow", "approved by the user"
}

type routineDrawerKey struct{}

func routineDrawerDecision(owner, raw string) (string, string) {
	var a calaixArgs
	if owner == "" || json.Unmarshal([]byte(raw), &a) != nil || a.Wind != owner {
		return "deny", "A routine can only access its own drawer. Use the wind id from the task."
	}
	return "allow", "routine drawer"
}
