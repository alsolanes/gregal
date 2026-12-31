package agent

import (
	"encoding/json"
	"os"
	"strings"

	"gregal/internal/config"
	"gregal/internal/tools"
)

// PolicyFor retorna allow|ask|deny amb la política per defecte.
func PolicyFor(name, argsJSON string) (string, string) {
	return DefaultPolicy().For(name, argsJSON)
}

// Policy és una política de permisos (del config o per defecte).
type Policy struct {
	confirmChanges bool // Persistent runs can never inherit permission to write unattended.
	// ToolLookup permits reading tool definitions in a turn with a local catalogue.
	ToolLookup bool
	Tools      map[string]string
	BashAllow  []string
	BashDeny   []string
	// Rules són les regles amb glob per eina (permrules.go).
	Rules config.PermRules
	// ProjectDir habilita el pas automàtic d'escriptures (write/edit) en
	// mode code o autònom quan la ruta queda dins. Buit = ask.
	ProjectDir string
	// AlsoDirs són carpetes escrivibles a més del ProjectDir (per exemple el
	// repo del Gregal mentre el vent treballa a la carpeta de projectes: una
	// feina sobre el Gregal no s'ha de trencar per la ubicació per defecte).
	AlsoDirs []string
	// AskEdits és el permís «Demana abans de canviar» (access.go): en
	// code i debug les escriptures dins del projecte també pregunten.
	AskEdits bool
	// ServerPowers: l'administrador ha donat poders de servidor (els seus
	// vents fan de sysadmin, com un agent amb terminal al servidor). Bash
	// passa amb tools.ClassifyServer i les escriptures valen a tot arreu
	// llevat dels camins crítics. Només en code, debug i autònom.
	ServerPowers bool
	// ServerHome és la casa del servei: dins de /var/lib (crític) a Linux,
	// però s'hi ha de poder escriure.
	ServerHome string
	// SendDirs són carpetes més d'on send_file envia sense preguntar (els
	// documents i les imatges dels vents de la persona): sendfile_policy.go.
	SendDirs []string
}

// DefaultPolicy retorna la política base (read allow, bash classify, write/edit ask).
func DefaultPolicy() *Policy { return &Policy{} }

// Les eines conegudes viuen a tools.Noms(): un sol registre per a
// l'agent, la validació del config i el menú de permisos del TUI.

// isMCP diu si és una eina d'un servidor MCP (prefix mcp_).
func isMCP(name string) bool { return tools.EsMCP(name) }

// bashPermissionOverride shares explicit shell grants across the synchronous
// and background aliases. Switching tools must not loosen a shell decision.
func bashPermissionOverride(p *Policy) string {
	if p == nil {
		return ""
	}
	decision := ""
	for _, name := range []string{"bash", "bash_background"} {
		switch p.Tools[name] {
		case "deny":
			return "deny"
		case "ask":
			decision = "ask"
		case "allow":
			if decision == "" {
				decision = "allow"
			}
		}
	}
	return decision
}

// motiuEinaDesconeguda és el motiu de la negativa quan el model crida una
// eina que no existeix (el que veu la persona); el que rep el model és
// GuiaEinaDesconeguda.
const motiuEinaDesconeguda = "eina desconeguda: "

// GuiaEinaDesconeguda és el resultat d'una crida a una eina que no existeix:
// diu que el nom és el problema i quines són les de sempre, perquè el model
// torni a provar amb una de bona en lloc de quedar-se sense sortida.
func GuiaEinaDesconeguda(name string) string {
	return "UNKNOWN TOOL: there is no tool named \"" + name + "\" here, so nothing ran. Use only the tools you were given in this request, with their exact names: read (a file), glob (list or find files), grep (search in files), edit and write (change files), bash (run a command). Make the call again with the right tool."
}

// GuiaArgumentsTrencats és el resultat d'una crida amb arguments que no són
// JSON vàlid.
func GuiaArgumentsTrencats(name string) string {
	return "INVALID ARGUMENTS: the arguments of your call to " + name + " are not valid JSON (cut off or badly escaped), so nothing ran. Make the call again with one complete JSON object. If the content is long (a whole file), send it in smaller parts: the first part with write, then the rest with write and append: true."
}

// ConfiguredTool reports explicit non-shell decisions, also for the
// server-only tools which handle a live user interaction themselves.
func (p *Policy) ConfiguredTool(name, argsJSON string) (string, string, bool) {
	// An app's launch command runs in a persistent shell. Even an explicit
	// grant for app cannot relax a denial for that same shell command.
	if name == "app" && actionOf(argsJSON) == "start" {
		if d, why := p.shellDecision("bash_background", argsJSON, false); d == "deny" {
			return d, why, true
		}
	}
	if p != nil && name != "bash" && name != "bash_background" {
		if d, why, ok := p.ruleDecision(name, argsJSON); ok {
			return d, why, true
		}
		switch d := p.Tools[name]; d {
		case "allow", "ask", "deny":
			return d, "permissions del config", true
		}
	}
	return "", "", false
}

// For aplica overrides del config i després la base.
func (p *Policy) For(name, argsJSON string) (string, string) {
	// remind la registra el servidor (els vents): no és nativa ni MCP, però
	// tampoc desconeguda. Abans, un torn amb la política de la sessió la
	// denegava i el vent responia «no t'he pogut programar l'avís».
	lookup := name == "load_tool" && p != nil && p.ToolLookup
	if !lookup && !tools.EsNativa(name) && !isMCP(name) && name != "remind" && name != "remind_list" && name != "remind_edit" && name != "routine_teach" && name != "routine" && name != "watch" && name != "calaix" && name != "image" {
		return "deny", motiuEinaDesconeguda + name
	}
	// Un fitxer de secrets no es publica mai, tampoc amb una regla del config.
	if name == "send_file" {
		if why, ok := sendFileSecret(argsJSON); ok {
			return "deny", why
		}
	}
	if d, why, ok := p.ConfiguredTool(name, argsJSON); ok {
		return d, why
	}
	if lookup {
		return "allow", ""
	}
	if isMCP(name) {
		if IsReadOnlyMCP(name) {
			return "allow", "" // servidor MCP marcat readonly
		}
		return "ask", "eina MCP: confirma"
	}
	switch name {
	case "read", "grep", "glob", "symbols", "web_search", "web_images", "web_fetch", "delegate", "read_image", "gh_issue", "gh_pr", "office_read", "office_render", "pdf_read", "todoread", "todowrite", "question", "decide", "skill", "preview", "knowledge_search", "dashboard_save", "backlog", "doc", "memory":
		return "allow", ""
	case "send_file":
		// Fa un enllaç públic: sol només des de les carpetes de la feina.
		return p.sendFileDecision(argsJSON)
	case "notebook":
		return p.notebookDecision(argsJSON)
	case "screenshot":
		// Tota la pantalla hi posa el que hi hagi obert (correu, xats):
		// es pregunta. Una finestra o l'emulador, no.
		// Una pàgina (un .html del projecte o un localhost) es fotografia en
		// un Chrome propi sense res més obert: és com llegir-la. Abans
		// preguntava com la pantalla sencera, i un treballador de l'equip o
		// un encàrrec es quedava esperant un permís que ningú no veia.
		if scopedScreenshot(argsJSON) {
			return "allow", ""
		}
		return "ask", "screenshot: captures the whole screen, whatever is open"
	case "lsp":
		if lspEsRename(argsJSON) {
			return "ask", "escriptura: confirma (rename a diversos fitxers)"
		}
		return "allow", ""
	case "knowledge_note":
		// Escriu a una base de coneixement que dura més que el torn.
		return "ask", "knowledge: confirm saving a note"
	case "wind":
		// El torn del vent decideix les seves pròpies eines.
		return "allow", ""
	case "remind", "remind_list":
		// Només programa un missatge al xat de l'usuari (màxim 30 dies).
		return "allow", ""
	case "calaix":
		// El calaix del vent: les seves pròpies dades, cap fitxer de la persona.
		return "allow", ""
	case "image":
		// Fa una imatge nova al servidor: no toca res de la persona.
		return "allow", ""
	case "app":
		if appActionReadOnly(argsJSON) {
			return "allow", ""
		}
		return "ask", "app: confirm running a server"
	case "publish":
		return "ask", "publish: confirm a public link"
	case "calendar", "mail":
		// Només lectura del calendari i del correu de la persona.
		return "allow", ""
	case "connector":
		// Els comptes connectats de la persona: llistar i llegir passen;
		// actuar fora (act) es demana cada vegada, a més del permís que la
		// persona ha donat a la connexió (el comprova el servidor).
		if ConnectorAction(argsJSON) == "act" {
			return "ask", "connector: confirm an action on the user's connected account"
		}
		return "allow", ""
	case "notes":
		// El quadern de la persona: llegir i escriure notes que ella veu i
		// pot desfer. Els modes de només lectura en limiten l'escriptura.
		return "allow", ""
	case "tunnel":
		if tunnelActionReadOnly(argsJSON) {
			return "allow", ""
		}
		return "ask", "tunnel: confirm exposing a local service to the internet"
	case "bash_output", "bash_kill":
		// Llegir o aturar un procés que ja s'ha aprovat no torna a preguntar.
		return "allow", ""
	case "browser":
		// Obrir, llegir i capturar és com web_fetch; clicar, escriure i
		// executar JavaScript actua sobre la pàgina i demana permís.
		var a struct {
			Action string `json:"action"`
		}
		_ = json.Unmarshal([]byte(argsJSON), &a)
		var full map[string]any
		_ = json.Unmarshal([]byte(argsJSON), &full)
		if full == nil {
			full = map[string]any{"action": a.Action}
		}
		// Amb el Chrome de l'usuari, fins i tot llegir passa pel permís de
		// lloc (el decideix el torn amb tools.BrowserGate).
		if tools.BrowserCallSegura(full) && !browserWantsChrome(full) {
			return "allow", ""
		}
		// La targeta diu en paraules què farà i on (el nom visible de
		// l'element, no la ref interna). Aquí no se sap la sessió: es
		// resol contra el navegador global (TUI); el web la torna a fer
		// amb el de la sessió (BrowserAskReason).
		return "ask", BrowserAskPrefix + tools.BrowserCallText("", full, false)
	case "bash", "bash_background":
		return p.shellDecision(name, argsJSON, false)
	case "git_commit", "gh_pr_create":
		// Commits i PRs queden a la història i al remot: sempre es pregunta
		// (llevat d'un permissions.tools explícit, que ja s'ha mirat a dalt).
		return "ask", "git: confirma (" + name + ")"
	default: // write, edit
		return "ask", p.motiuEscriptura(name, argsJSON)
	}
}

// A managed app and an ordinary terminal share shell denials and command
// rules. The surrounding mode determines whether routine work needs a prompt.
func (p *Policy) shellDecision(name, argsJSON string, autonomous bool) (string, string) {
	var a struct {
		Command string `json:"command"`
	}
	override := bashPermissionOverride(p)
	if err := json.Unmarshal([]byte(argsJSON), &a); err != nil {
		if override != "" {
			return override, "permissions del config"
		}
		return "ask", "arguments il·legibles"
	}
	var allow, deny []string
	if p != nil {
		allow, deny = p.BashAllow, p.BashDeny
	}
	decision, reason := tools.ClassifyWith(a.Command, allow, deny)
	if p != nil && p.ServerPowers && !autonomous {
		decision, reason = tools.ClassifyServer(a.Command, p.ServerHome, deny)
	}
	if decision == "deny" {
		return decision, reason
	}
	if d, why, ok := p.ruleDecision(name, argsJSON); ok {
		return d, why
	}
	if override != "" {
		return override, "permissions del config"
	}
	if autonomous {
		project := ""
		if p != nil {
			project = p.ProjectDir
		}
		if perillosa.MatchString(tools.WithoutSearchText(a.Command)) {
			return "ask", "autonomous: potentially destructive command"
		}
		if escriuFora(a.Command, project) {
			return "ask", "autonomous: command writes outside the project folder"
		}
		return "allow", ""
	}
	return decision, reason
}

// Decide aplica el mode i després la política.
// mode "chat" = només lectura (estil Codex read-only): write/edit denegats,
// bash només si és a la llista segura. mode "goal" (objectiu) també és només
// lectura: primer es concreta l'objectiu, després s'executa en mode code.
// mode "code" = política normal.
//
// En mode autònom la feina ordinària passa sola. Les prohibicions es
// mantenen i les accions sensibles exigeixen confirmació personal, com ara
// descartar canvis, actuar sobre un compte, instal·lar programari al
// sistema, tocar serveis, pujar canvis a un remot o obrir un PR.
//
// Els secrets van abans que tot això (secrets.go): els magatzems de claus del
// Gregal es deneguen en tots els modes, i una credencial de la persona només
// passa amb el seu sí, també en autònom.
func (p *Policy) Decide(mode, name, argsJSON string) (string, string) {
	d, reason, _ := p.DecideAmbPersona(mode, name, argsJSON)
	return d, reason
}

// BrowserAlwaysAsk keeps an explicit per-action policy above session
// permissions for an already visited site.
func (p *Policy) BrowserAlwaysAsk() bool {
	return p != nil && (p.Tools["browser"] == "ask" || len(p.rulesFor("browser")) > 0)
}

// DecideAmbPersona és Decide i, a més, diu si l'«ask» que en surt només el
// pot respondre la persona (credencial o acció externa): qui executa no l'ha
// d'aprovar sol ni recordar-lo.
func (p *Policy) DecideAmbPersona(mode, name, argsJSON string) (d, reason string, persona bool) {
	// A local project illustration creates a new file. It cannot grant an
	// exception to either the image or the write policy, even for an
	// invented call from a model which was never offered the tool.
	if name == "local_art" {
		if mode != ModeCode && mode != ModeAutonomous {
			return "deny", "local artwork is only available for coding tasks", false
		}
		write, why, forced := p.DecideAmbPersona(mode, "write", argsJSON)
		if write == "deny" {
			return write, why, forced
		}
		for _, tool := range []string{"image", "local_art"} {
			d, reason, _ := p.ConfiguredTool(tool, argsJSON)
			if d == "deny" {
				return d, reason, false
			}
			if d == "ask" {
				write, why, forced = d, reason, true
			}
		}
		return write, why, forced
	}
	// El camí que es jutja és el que l'eina farà servir (resolArgs):
	// /c/dev/x de Git Bash és C:/dev/x a Windows.
	argsJSON = tools.GitBashArgs(argsJSON)
	classe, motiu := p.secretGate(name, argsJSON)
	if classe == tools.SecretPropi {
		return "deny", motiu, false
	}
	d, reason = p.decide(mode, name, argsJSON)
	if classe == tools.SecretPersonal && d != "deny" {
		// Consulta no pregunta mai: allà una credencial és un no.
		if mode == ModeInspect {
			return "deny", MotiuNingu, false
		}
		return "ask", motiu, true
	}
	// El permís de connexió permet utilitzar el compte. Cada operació
	// que hi actua i cada PR necessiten una decisió sobre l'efecte concret.
	if d != "deny" {
		switch {
		case IsSkillSave(name, argsJSON):
			if ReadOnlyMode(mode) {
				return "deny", "read-only mode: cannot save skills", false
			}
			return "ask", "skill: confirm saving a reusable procedure", true
		case name == "send_file" && mode == ModeChat:
			return "ask", "send_file: confirm creating a public download link", true
		case name == "screenshot" && !scopedScreenshot(argsJSON):
			if mode == ModeInspect {
				return "deny", "inspect mode: cannot capture the whole screen", false
			}
			return "ask", "screenshot: captures the whole screen, whatever is open", true
		case name == "tunnel" && strings.EqualFold(actionOf(argsJSON), "start"):
			return "ask", "tunnel: puts a service on the internet", true
		case name == "connector" && ConnectorAction(argsJSON) == "act":
			return "ask", "connector: confirm an action on the user's connected account", true
		case name == "gh_pr_create":
			return "ask", "needs your approval: pull request", true
		case isMCP(name) && !IsReadOnlyMCP(name):
			// A general tool name does not bind a recipient, amount or
			// target. Only tools registered as read-only run unattended.
			return "ask", "needs your approval: external MCP action", true
		}
	}
	if p != nil && p.confirmChanges && d != "deny" {
		switch name {
		case "write", "edit", "patch", "bash", "bash_background":
			return "ask", "Persistent", true
		case "app":
			if !appActionReadOnly(argsJSON) {
				return "ask", "Persistent", true
			}
		}
	}
	if d != "deny" && !ReadOnlyMode(mode) {
		if why, gate := p.hardGate(name, argsJSON); gate {
			// A rule allow in the config is the user's explicit standing consent
			// and pre-authorizes ordinary risky workflow actions (push, release
			// uploads...). Secrets stay gated earlier and deleting the whole
			// project is never pre-authorized.
			if !p.explicitAllowRule(name, argsJSON) || p.deletesWholeProject(name, argsJSON) {
				return "ask", why, true
			}
		}
	}
	if mode == ModeAutonomous && d == "ask" {
		// Enviar un fitxer de fora fa un enllaç públic: si ningú no pot dir
		// que sí, no es fa. La negativa no diu com esquivar-la: «copia'l al
		// projecte» és un cp que l'autònom fa sol, i la còpia sortiria.
		if name == "send_file" {
			return "deny", "autonomous: " + reason + " (sending a file from outside the work folders needs the user's approval, and nobody can give it in this mode)", false
		}
		return "allow", reason, false
	}
	return d, reason, false
}

func scopedScreenshot(argsJSON string) bool {
	var a struct{ Target string }
	if json.Unmarshal([]byte(argsJSON), &a) != nil {
		return false
	}
	return a.Target == "window" || a.Target == "android" || a.Target == "page"
}

// hardGate diu si una crida és d'aquelles que necessiten el sí de la
// persona: les de tools.Risky i buidar el projecte sencer. Una regla allow
// explícita del config pot pre-autoritzar les de risc; els secrets i buidar
// el projecte sencer continuen demanant sempre.
func (p *Policy) hardGate(name, argsJSON string) (string, bool) {
	switch name {
	case "bash", "bash_background", "app":
		var a struct {
			Dir     string `json:"dir"`
			Command string `json:"command"`
		}
		if json.Unmarshal([]byte(argsJSON), &a) != nil {
			return "", false
		}
		project := ""
		if p != nil {
			project = p.ProjectDir
		}
		workDir := ""
		if name == "app" {
			if actionOf(argsJSON) != "start" {
				return "", false
			}
			workDir = sotaLaSessio(project, a.Dir)
		}
		home, _ := os.UserHomeDir()
		if r, risky := tools.RiskyIn(a.Command, project, workDir, home); risky {
			return MotiuRisc(r), true
		}
		if esborraElProjecte.MatchString(treuDades(a.Command)) {
			return "needs your approval: delete the whole project", true
		}
	}
	return "", false
}

// explicitAllowRule reports whether a matching permissions.rules pattern
// explicitly allows this call. It is standing consent for risky workflow
// actions such as pushing to a configured remote or uploading release assets.
// Broad tools.<tool>: allow grants do not pre-authorize hard gates, and it
// never relaxes hard classifier denials, credential gates or whole-project
// deletes.
func (p *Policy) explicitAllowRule(name, argsJSON string) bool {
	if p == nil {
		return false
	}
	d, _, ok := p.ruleDecision(name, argsJSON)
	return ok && d == "allow"
}

// deletesWholeProject reports whether the call is a recursive delete of the
// project root (., *, ./*, ..). This is never pre-authorized by a broad rule.
func (p *Policy) deletesWholeProject(name, argsJSON string) bool {
	switch name {
	case "bash", "bash_background", "app":
	default:
		return false
	}
	var a struct {
		Command string `json:"command"`
	}
	if json.Unmarshal([]byte(argsJSON), &a) != nil {
		return false
	}
	return esborraElProjecte.MatchString(treuDades(a.Command))
}

func (p *Policy) decide(mode, name, argsJSON string) (string, string) {
	// La porta dura de send_file va abans del camí autònom, que mira el
	// config pel seu compte.
	if name == "send_file" {
		if why, ok := sendFileSecret(argsJSON); ok {
			return "deny", why
		}
	}
	// Els poders de servidor són per fer feina: en els modes de només
	// lectura (xat, pla, objectiu, consulta) no amplien res.
	if p != nil && p.ServerPowers && mode != ModeCode && mode != ModeDebug && mode != ModeAutonomous {
		cp := *p
		cp.ServerPowers = false
		p = &cp
	}
	if ReadOnlyMode(mode) {
		if d, reason, ok := p.ConfiguredTool(name, argsJSON); ok && d == "deny" {
			return d, reason
		}
		switch name {
		case "notebook":
			if op, _ := notebookOp(argsJSON); op != "read" {
				return "deny", "read-only mode: cannot change or run notebooks"
			}
		case "dashboard_save", "image":
			return "deny", "read-only mode: cannot create dashboards or images"
		case "send_file":
			// A public download URL changes who can read the file. A plan
			// or an unattended inspection must never publish an attachment.
			if mode != ModeChat {
				return "deny", "read-only exploration: cannot create a public download link"
			}
		case "remind", "remind_edit", "routine_teach", "routine", "watch":
			return "deny", "read-only mode: cannot schedule or edit reminders"
		case "calaix":
			var a struct {
				Action string `json:"action"`
			}
			if json.Unmarshal([]byte(argsJSON), &a) != nil || (a.Action != "" && a.Action != "get" && a.Action != "list") {
				return "deny", "read-only mode: cannot change the drawer"
			}
		case "office_edit", "office_create", "pdf_edit", "pdf_create", "doc", "bash_kill":
			return "deny", "read-only mode: cannot modify documents or stop processes"
		case "git_commit", "gh_pr_create":
			return "deny", "read-only mode: cannot commit or open pull requests"
		case "knowledge_note":
			return "deny", "read-only mode: cannot save knowledge notes (search is allowed)"
		case "memory":
			// Les notes del projecte són la memòria del mateix agent: també
			// en mode de xat o pla pot resoldre una contradicció que ha
			// preguntat. Només el mode consulta (sense escriure res) les
			// deixa en lectura.
			if mode == ModeInspect && MemoryToolWrites(argsJSON) {
				return "deny", "inspect mode: project notes are read-only"
			}
		case "backlog":
			if BacklogWrites(argsJSON) {
				return "deny", "read-only mode: the backlog can be read, and items created or logged, but not edited, moved or checked"
			}
		case "connector":
			if action := ConnectorAction(argsJSON); action == "act" || action == "request" {
				return "deny", "read-only mode: cannot act on connected accounts (list and read are allowed)"
			}
		case "lsp":
			if lspEsRename(argsJSON) {
				return "deny", "read-only mode: cannot rename (definition, references, hover and diagnostics are allowed)"
			}
		}
	}
	if ReadOnlyMode(mode) && (name == "bash" || (name == "browser" && !browserSafeRead(argsJSON))) {
		// Read-only modes cannot inherit broader shell or browser grants.
		// Preserve the specific reason for an existing hard denial.
		if d, reason := DefaultPolicy().For(name, argsJSON); d != "allow" {
			return "deny", "read-only mode: " + reason
		}
		if name == "bash" {
			var a struct {
				Command string `json:"command"`
			}
			if json.Unmarshal([]byte(argsJSON), &a) != nil || !tools.InspectCommand(a.Command) {
				return "deny", "read-only mode: only literal inspection commands are allowed"
			}
		}
	}
	// Consulta és l'alternativa sense popups: permet totes les eines natives
	// de lectura i només shell classificat com a lectura. Qualsevol altra cosa
	// es denega explícitament (mai es converteix en una aprovació).
	if mode == ModeInspect {
		switch name {
		case "app", "publish", "wind", "tunnel":
			if (name == "app" && appActionReadOnly(argsJSON)) || (name == "tunnel" && tunnelActionReadOnly(argsJSON)) {
				return "allow", ""
			}
			return "deny", "inspect mode: does not start, publish or delegate work"
		case "notes":
			if NotesActionReadOnly(argsJSON) {
				return "allow", ""
			}
			return "deny", "inspect mode: notes are read-only"
		case "write", "edit", "patch":
			return "deny", "inspect mode: does not modify files"
		case "bash_background", "office_open":
			return "deny", "inspect mode: does not start processes or programs"
		case "browser":
			if d, _ := p.For(name, argsJSON); d == "allow" || (d == "ask" && browserSafeRead(argsJSON)) {
				return "allow", ""
			}
			return "deny", "inspect mode: the browser only looks (open, read, screenshot)"
		case "bash":
			d, reason := p.For(name, argsJSON)
			if d == "allow" {
				return "allow", ""
			}
			return "deny", "inspect mode: the command is not a safe read (" + reason + ")"
		default:
			if isMCP(name) && !IsReadOnlyMCP(name) {
				return "deny", "inspect mode: MCP disabled"
			}
		}
	}
	if mode == ModeChat || mode == ModeGoal || mode == ModePlan {
		què := "chat mode"
		switch mode {
		case ModeGoal:
			què = "goal mode"
		case ModePlan:
			què = "plan mode"
		}
		switch name {
		case "app", "publish", "wind", "tunnel":
			if (name == "app" && appActionReadOnly(argsJSON)) || (name == "tunnel" && tunnelActionReadOnly(argsJSON)) {
				return "allow", ""
			}
			return "deny", què + ": read-only (switch to Act to start, publish or delegate work)"
		case "notes":
			if NotesActionReadOnly(argsJSON) {
				return "allow", ""
			}
			return "deny", què + ": notes are read-only (switch to Act to write them)"
		case "write", "edit", "patch":
			return "deny", què + ": read-only (switch to /mode code to edit)"
		case "bash_background", "office_open":
			return "deny", què + ": read-only (does not start processes or programs)"
		case "browser":
			if d, _ := p.For(name, argsJSON); d == "allow" || (d == "ask" && browserSafeRead(argsJSON)) {
				return "allow", ""
			}
			return "deny", què + ": the browser only looks (open, read, screenshot)"
		case "bash":
			if d, reason := p.For(name, argsJSON); d != "allow" {
				return "deny", què + ": read-only (" + reason + ")"
			}
			return "allow", ""
		default:
			if isMCP(name) && !IsReadOnlyMCP(name) {
				return "deny", què + ": read-only (MCP disabled)"
			}
		}
	}
	// Autònom: treballa sol i només pregunta pel que és perillós
	// (autonomous_policy.go).
	if mode == ModeAutonomous {
		if d, reason, ok := p.decideAutonomous(name, argsJSON); ok {
			return d, reason
		}
	}
	// En code i autònom, escriure dins del projecte passa sol. Un override
	// explícit del config sempre preval; tota altra acció «ask» continua
	// requerint aprovació, també en mode autònom.
	if (mode == ModeCode || mode == ModeAutonomous || mode == ModeDebug) && (name == "write" || name == "edit" || name == "patch" || name == "pdf_edit" || name == "pdf_create" || (name == "notebook" && notebookEditOnly(argsJSON))) {
		if p != nil {
			if d, why, ok := p.ruleDecision(name, argsJSON); ok {
				return d, why
			}
			// Un «allow» o «deny» del config mana. Un «ask» no: era la línia
			// que la plantilla escrivia a tots els configs (write/edit: ask) i
			// feia que el mode «edits» preguntés cada canvi dins del projecte.
			// Qui vol que li preguntin té «Demana abans de canviar» (AskEdits).
			if d, ok := p.Tools[name]; ok {
				switch d {
				case "allow", "deny":
					return d, "permissions del config"
				}
			}
			// «Demana abans de canviar»: l'autònom no en fa cas (no
			// pregunta mai).
			if (!p.AskEdits || mode == ModeAutonomous) && p.writablePath(name, argsJSON) {
				return "allow", ""
			}
		}
	}
	d, reason := p.For(name, argsJSON)
	if (mode == ModeCode || mode == ModeDebug) && p != nil {
		return p.actRule(name, argsJSON, d, reason)
	}
	return d, reason
}

// actRule és la regla d'Actua comuna a Codi i als Vents (docs/modes.md). Amb
// «edicions» (el per defecte) la feina dins del projecte passa sola: escriure,
// editar, executar i provar, un commit local (WindAutoAllow). Amb «Demana abans
// de canviar» (AskEdits) tot això pregunta. En tots dos, les portes dures de
// shell (instal·lar, baixar, esborrar fora, serveis del sistema) pregunten
// sempre, encara que el classificador ho deixi passar. Tot «deny» mana.
func (p *Policy) actRule(name, argsJSON, d, reason string) (string, string) {
	if d == "ask" && !p.AskEdits && p.ProjectDir != "" && p.WindAutoAllow(name, argsJSON) {
		d, reason = "allow", "feina dins del projecte"
	}
	if d == "allow" && (name == "bash" || name == "bash_background") && !p.explicitAllowRule(name, argsJSON) {
		var a struct {
			Command string `json:"command"`
		}
		if json.Unmarshal([]byte(argsJSON), &a) == nil {
			home, _ := os.UserHomeDir()
			if r, risky := tools.Risky(a.Command, p.ProjectDir, home); risky {
				return "ask", MotiuRisc(r)
			}
		}
	}
	return d, reason
}
