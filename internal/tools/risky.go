package tools

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Ordres que un vent no ha de fer sense el sí de la persona, encara que el
// classificador les deixi passar (ClassifyServer): instal·lar programari,
// baixar paquets o binaris, esborrar fora del projecte i tocar serveis del
// sistema. Els torns dels vents no tenen cap finestra d'aprovació pròpia:
// aquest detector és el que decideix quan s'ha de preguntar (Risky), i el
// servidor bloqueja l'ordre fins que la persona respon.
//
// És una heurística sobre el text de l'ordre, no una caixa de sorra: una ordre
// disfressada (base64, un script que en crea un altre) se'n pot escapar. Per
// això la consigna del vent també li demana que pregunti. Es pretén no molestar
// en la feina normal del projecte (crear fitxers, npm install local, compilar,
// provar, esborrar el seu propi build).

// Risk descriu una ordre arriscada.
type Risk struct {
	Kind string // install | download | delete | system | public | push
	What string // l'ordre o la part que ho és, curta
}

var (
	reSegSplit     = regexp.MustCompile(`\r?\n|;|&&|\|\||\||&`)
	reHeredocStart = regexp.MustCompile(`<<-?\s*['"]?(\w+)['"]?`)
	reEnvAssign    = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=\S*$`)
	reShellC       = regexp.MustCompile(`(?s)^(?:sh|bash|zsh|dash|cmd|cmd\.exe|powershell|pwsh)(?:\.exe)?\s+(?:-c|-lc|/c|-command)\s+(.+)$`)
	reDlExt        = regexp.MustCompile(`(?i)\.(zip|tar|tgz|gz|xz|bz2|7z|rar|jar|apk|aab|deb|rpm|msi|exe|sh|run|bin|appimage|iso|dmg|pkg|whl)(\?|$|["'])`)
	reDlOutFlag    = regexp.MustCompile(`(?:^|\s)(-o|-O|--output|--remote-name|--remote-name-all|-P|--directory-prefix)(?:\s|=|$)`)
)

// Risky mira l'ordre i diu si cal demanar permís; (Risk{}, false) si és feina
// normal. projectDir és la carpeta del projecte (per saber si un esborrat és
// dins); home, la casa de l'usuari del servei.
func Risky(cmd, projectDir, home string) (Risk, bool) {
	var first Risk
	found := false
	riskyWalk(cmd, projectDir, home, func(r Risk) bool {
		first, found = r, true
		return false
	})
	return first, found
}

// RiskyAll torna tots els trossos arriscats de l'ordre, no només el primer.
// Qui ja ha aprovat un tipus d'acció (instal·lar, en un encàrrec) no pot
// deixar passar la resta d'una ordre composta: «npm i -g x && systemctl
// restart y» és una instal·lació i també un canvi al sistema.
func RiskyAll(cmd, projectDir, home string) []Risk {
	var out []Risk
	riskyWalk(cmd, projectDir, home, func(r Risk) bool {
		out = append(out, r)
		return true
	})
	return out
}

// riskyWalk passa per fn cada tros arriscat de l'ordre, en ordre, fins que fn
// torna false.
func riskyWalk(cmd, projectDir, home string, fn func(Risk) bool) {
	cmd = stripHeredocs(cmd)
	// workDir segueix els «cd» de l'ordre: «cd C:/altre && rm -f x.txt»
	// esborra C:/altre/x.txt, no x.txt del projecte. Abans els camins relatius
	// sempre es resolien contra el projecte i aquest esborrat passava per «dins».
	workDir := ""
	for _, seg := range reSegSplit.Split(cmd, -1) {
		seg = strings.TrimSpace(seg)
		if d, ok := cdTarget(seg); ok {
			workDir = resolveWorkDir(d, workDir, projectDir, home)
			continue
		}
		if !riskyEach(seg, projectDir, workDir, home, 0, fn) {
			return
		}
	}
}

// riskyEach és riskySegment amb tots els trossos d'un «sh -c "…"», no només
// el primer. Torna false si fn ha demanat parar.
func riskyEach(seg, projectDir, workDir, home string, depth int, fn func(Risk) bool) bool {
	if m := reShellC.FindStringSubmatch(seg); m != nil && depth < 3 {
		inner := strings.Trim(strings.TrimSpace(m[1]), `"'`)
		for _, s := range reSegSplit.Split(inner, -1) {
			if !riskyEach(strings.TrimSpace(s), projectDir, workDir, home, depth+1, fn) {
				return false
			}
		}
		return true
	}
	if r, ok := riskySegment(seg, projectDir, workDir, home, depth); ok {
		return fn(r)
	}
	return true
}

// gitSubcommand és la subordre de git, saltant les opcions globals
// (-C <dir>, -c <clau=valor>, --git-dir=…).
func gitSubcommand(args []string) string {
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-C" || a == "-c" || a == "--git-dir" || a == "--work-tree" || a == "--namespace":
			i++
		case strings.HasPrefix(a, "-"):
		default:
			return strings.ToLower(a)
		}
	}
	return ""
}

// cdTarget torna la carpeta d'un «cd x» (o pushd, Set-Location, chdir).
func cdTarget(seg string) (string, bool) {
	w := fields(seg)
	if len(w) != 2 {
		return "", false
	}
	switch strings.ToLower(w[0]) {
	case "cd", "pushd", "chdir", "set-location", "sl":
		if w[1] == "-" || strings.HasPrefix(w[1], "-") {
			return "", false
		}
		return w[1], true
	}
	return "", false
}

// publicTunnelHost: serveis que donen una adreça pública a un port local.
func publicTunnelHost(seg string) bool {
	l := strings.ToLower(seg)
	for _, h := range []string{"localhost.run", "serveo.net", "pinggy.io", "lhr.life", "tunnelmole", "pagekite"} {
		if strings.Contains(l, h) {
			return true
		}
	}
	return false
}

// resolveWorkDir és la carpeta de feina després d'un cd: absoluta, ~ o
// relativa a l'anterior (o al projecte si encara no se n'ha canviat).
func resolveWorkDir(d, workDir, projectDir, home string) string {
	d = GitBashDrive(strings.Trim(strings.TrimSpace(d), `"'`))
	switch {
	case d == "~" || strings.HasPrefix(d, "~/"):
		if home == "" {
			return ""
		}
		return filepath.Join(home, strings.TrimPrefix(strings.TrimPrefix(d, "~"), "/"))
	case strings.Contains(d, "$") || strings.Contains(d, "`"):
		// No sabem on va: que tot el que vingui després compti com a fora.
		return string(filepath.Separator) + "??"
	case IsRooted(d):
		return filepath.Clean(d)
	}
	base := workDir
	if base == "" {
		base = projectDir
	}
	if base == "" {
		return ""
	}
	return filepath.Join(base, d)
}

// enWorkDir resol un camí relatiu contra la carpeta del «cd» anterior.
func enWorkDir(a, workDir string) string {
	if workDir == "" || a == "" || IsRooted(a) ||
		strings.HasPrefix(a, "~") || strings.Contains(a, "$") || strings.Contains(a, "`") {
		return a
	}
	return filepath.Join(workDir, a)
}

// stripHeredocs treu el cos dels «<<EOF … EOF»: és text que s'escriu a un fitxer,
// no ordres (un fitxer que conté «rm -rf /» no és un esborrat).
func stripHeredocs(cmd string) string {
	lines := strings.Split(cmd, "\n")
	var out []string
	for i := 0; i < len(lines); i++ {
		out = append(out, lines[i])
		if m := reHeredocStart.FindStringSubmatch(lines[i]); m != nil {
			end := m[1]
			j := i + 1
			for j < len(lines) && strings.TrimSpace(lines[j]) != end {
				j++
			}
			i = j // salta el cos i el terminador
		}
	}
	return strings.Join(out, "\n")
}

// fields parteix en paraules com la shell: un camí entre cometes amb espais
// ("C:/Users/Anna Puig/proj/tmp") és una sola paraula. Abans es partia per
// l'espai, «C:/Users/Anna» semblava fora del projecte i esborrar-hi un
// fitxer temporal demanava permís (i no es podia recordar).
func fields(seg string) []string {
	var out []string
	var cur strings.Builder
	var cometa rune
	enCurs := false
	for _, c := range seg {
		switch {
		case cometa != 0:
			if c == cometa {
				cometa = 0
			} else {
				cur.WriteRune(c)
			}
		case c == '"' || c == '\'' || c == '`':
			cometa, enCurs = c, true
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			if enCurs && cur.Len() > 0 {
				out = append(out, cur.String())
			}
			cur.Reset()
			enCurs = false
		default:
			cur.WriteRune(c)
			enCurs = true
		}
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

func riskySegment(seg, projectDir, workDir, home string, depth int) (Risk, bool) {
	if seg == "" {
		return Risk{}, false
	}
	// sh -c "…": s'hi mira a dins.
	if m := reShellC.FindStringSubmatch(seg); m != nil && depth < 3 {
		inner := strings.Trim(strings.TrimSpace(m[1]), `"'`)
		for _, s := range reSegSplit.Split(inner, -1) {
			if r, ok := riskySegment(strings.TrimSpace(s), projectDir, workDir, home, depth+1); ok {
				return r, true
			}
		}
		return Risk{}, false
	}
	w := fields(seg)
	// Prefixos que no canvien el que es fa: variables, sudo, time, nohup, env…
	for len(w) > 0 && (reEnvAssign.MatchString(w[0]) || w[0] == "sudo" || w[0] == "time" || w[0] == "nohup" || w[0] == "env" || w[0] == "command" || w[0] == "exec") {
		w = w[1:]
	}
	if len(w) == 0 {
		return Risk{}, false
	}
	prog := strings.ToLower(filepath.Base(strings.ReplaceAll(w[0], `\`, "/")))
	prog = strings.TrimSuffix(prog, ".exe")
	args := w[1:]
	has := func(vals ...string) bool {
		for _, a := range args {
			for _, v := range vals {
				if a == v {
					return true
				}
			}
		}
		return false
	}
	first := ""
	if len(args) > 0 {
		first = strings.ToLower(args[0])
	}
	short := func() string {
		s := strings.Join(w, " ")
		if r := []rune(s); len(r) > 100 {
			s = string(r[:100]) + "…"
		}
		return s
	}

	switch prog {
	case "sdkmanager", "avdmanager":
		if has("--list", "--version", "--help") && !has("--licenses") {
			return Risk{}, false
		}
		return Risk{"install", short()}, true
	case "apt", "apt-get", "aptitude", "dnf", "yum", "pacman", "apk", "zypper", "brew", "snap", "flatpak", "choco", "winget", "scoop", "port", "nix-env":
		switch first {
		case "install", "add", "-s", "reinstall", "upgrade", "dist-upgrade", "full-upgrade", "remove", "purge", "autoremove", "uninstall", "-syu", "-su":
			return Risk{"install", short()}, true
		}
	case "npm", "yarn", "pnpm", "bun":
		if (first == "install" || first == "i" || first == "add" || first == "global") && (has("-g", "--global") || first == "global") {
			return Risk{"install", short()}, true
		}
	case "pip", "pip3", "pipx", "uv":
		if first == "install" && has("--user", "--break-system-packages", "--system") || prog == "pipx" && (first == "install" || first == "uninstall") {
			return Risk{"install", short()}, true
		}
	case "cargo", "go", "gem", "dotnet":
		if first == "install" || (prog == "dotnet" && first == "tool" && has("install")) {
			return Risk{"install", short()}, true
		}
	case "curl", "wget", "invoke-webrequest", "iwr", "bitsadmin":
		if localhostURL(args) || discardsOutput(prog, args) {
			return Risk{}, false
		}
		if prog == "wget" && !has("-O") && !has("-qO-") && !strings.Contains(seg, "-O-") {
			// wget guarda sempre un fitxer: només s'hi pregunta si sembla un paquet o un binari.
			if reDlExt.MatchString(seg) {
				return Risk{"download", short()}, true
			}
			return Risk{}, false
		}
		if (reDlOutFlag.MatchString(" "+seg) || strings.Contains(seg, "-o ") || strings.Contains(seg, "-O ") || shortSaveFlag(args)) && reDlExt.MatchString(seg) {
			return Risk{"download", short()}, true
		}
	case "dpkg", "rpm", "msiexec":
		// Instal·lar un paquet baixat.
		for _, a := range args {
			switch strings.ToLower(a) {
			case "-i", "--install", "-u", "--upgrade", "-ivh", "-uvh", "/i", "/package":
				return Risk{"install", short()}, true
			}
		}
	case "git":
		// Pujar al remot surt de l'ordinador i ho veu qui té accés al
		// repositori: sempre ho decideix la persona, també en autònom.
		if gitSubcommand(args) == "push" {
			return Risk{"push", short()}, true
		}
	case "rm", "rmdir", "del", "erase", "rd", "remove-item", "shred", "unlink":
		// Qualsevol objectiu fora del projecte (o el projecte sencer) demana permís;
		// netejar el propi build (rm -rf dist node_modules) és feina normal.
		for _, a := range args {
			if strings.HasPrefix(a, "-") || (strings.HasPrefix(a, "/") && len(a) <= 3) || a == "" {
				continue
			}
			// «rm -rf build /dev/null 2>/dev/null»: el model hi posa /dev/null
			// com si fos una redirecció. No esborra res (ni es pot) i abans feia
			// parar el torn en una targeta per «esborrar fora del projecte».
			if nullOutput(strings.ToLower(a)) || reRedirect.MatchString(a) {
				continue
			}
			if target := enWorkDir(a, workDir); !insideDir(target, projectDir, home) && !insideTemp(target, projectDir, home) {
				if target != a {
					// Després d'un cd, el camí sencer: la targeta ha de poder dir on és.
					return Risk{"delete", prog + ` "` + filepath.ToSlash(target) + `"`}, true
				}
				return Risk{"delete", short()}, true
			}
		}
	case "find":
		if has("-delete") || has("-exec") && strings.Contains(seg, " rm ") {
			for _, a := range args {
				if !strings.HasPrefix(a, "-") && !insideDirRoot(enWorkDir(a, workDir), projectDir, home, true) && !insideTemp(enWorkDir(a, workDir), projectDir, home) {
					return Risk{"delete", short()}, true
				}
				break
			}
		}
	case "systemctl", "service", "launchctl", "sc":
		switch first {
		case "start", "stop", "restart", "enable", "disable", "reload", "mask", "unmask", "daemon-reload", "kill":
			return Risk{"system", short()}, true
		}
	case "crontab":
		if !has("-l") {
			return Risk{"system", short()}, true
		}
	case "docker", "podman":
		switch first {
		case "run", "rm", "rmi", "stop", "kill", "pull", "build", "compose", "system", "volume", "network", "prune":
			return Risk{"system", short()}, true
		}
	case "iptables", "ufw", "firewall-cmd", "nft", "useradd", "usermod", "userdel", "passwd", "mount", "umount", "visudo", "modprobe", "sysctl":
		return Risk{"system", short()}, true
	// Posar un servei a internet és decisió de la persona, també fet amb la
	// shell: a la prova amb Qwen, sense cloudflared, un vent va obrir un túnel
	// públic amb «ssh -R 80:localhost:… nokey@localhost.run» sense preguntar.
	case "ssh", "autossh":
		if has("-R") || strings.Contains(seg, " -R") || publicTunnelHost(seg) {
			return Risk{"public", short()}, true
		}
	case "ngrok", "bore", "lt", "localtunnel", "pinggy", "zrok", "frpc":
		return Risk{"public", short()}, true
	case "cloudflared":
		if first == "tunnel" || has("--url") {
			return Risk{"public", short()}, true
		}
	case "tailscale":
		if first == "funnel" {
			return Risk{"public", short()}, true
		}
	case "npx", "bunx", "pnpx":
		for _, a := range args {
			if strings.HasPrefix(a, "-") {
				continue
			}
			switch strings.ToLower(strings.SplitN(a, "@", 2)[0]) {
			case "localtunnel", "lt", "ngrok", "cloudflared", "untun":
				return Risk{"public", short()}, true
			}
			break
		}
	case "chmod", "chown", "chgrp":
		if has("-R", "-r", "--recursive") {
			for _, a := range args {
				if !strings.HasPrefix(a, "-") && strings.ContainsAny(a, "/.~") && !insideDir(a, projectDir, home) {
					return Risk{"system", short()}, true
				}
			}
		}
	}
	return Risk{}, false
}

// discardsOutput: una comprovació que no guarda res (curl -o /dev/null -w
// '%{http_code}', wget --spider) no és una baixada encara que la URL acabi en
// .apk o .zip. Abans cada «la web respon?» contra un túnel demanava permís
// de «download», i el vent el tornava a demanar a la comprovació següent.
// reRedirect: una redirecció que fields() deixa com a paraula («2>/dev/null», «>out.txt»).
var reRedirect = regexp.MustCompile(`^[0-9&]?>>?`)

func discardsOutput(prog string, args []string) bool {
	if prog == "wget" {
		return slices.Contains(args, "--spider")
	}
	if prog != "curl" {
		return false
	}
	outs := 0
	for i, a := range args {
		if curlRemoteName(a) {
			return false
		}
		v, ok := curlOutputValue(args, i)
		if !ok {
			continue
		}
		if !nullOutput(v) {
			return false
		}
		outs++
	}
	return outs > 0
}

// curlRemoteName: -O, --remote-name, --output-dir o -sSLO guarden un fitxer
// amb el nom de la URL.
func curlRemoteName(a string) bool {
	if a == "--remote-name" || a == "--remote-name-all" || strings.HasPrefix(a, "--output-dir") {
		return true
	}
	return len(a) > 1 && a[0] == '-' && (len(a) == 2 || a[1] != '-') && strings.ContainsRune(a[1:], 'O')
}

// curlOutputValue: si args[i] és -o/--output (també -sSo), on escriu.
func curlOutputValue(args []string, i int) (string, bool) {
	a := args[i]
	if v, ok := strings.CutPrefix(a, "--output="); ok {
		return v, true
	}
	if a != "--output" && (len(a) < 2 || a[0] != '-' || a[1] == '-' || !strings.HasSuffix(a, "o")) {
		return "", false
	}
	if i+1 >= len(args) {
		return "", true
	}
	return args[i+1], true
}

func nullOutput(v string) bool {
	switch strings.ToLower(v) {
	case "/dev/null", "nul", "$null", "-":
		return true
	}
	return false
}

// shortSaveFlag: opcions curtes juntes que guarden un fitxer (curl -sSLO,
// curl -sSLo x.zip). Abans només es veien soles.
func shortSaveFlag(args []string) bool {
	for _, a := range args {
		if len(a) > 2 && a[0] == '-' && a[1] != '-' && (strings.ContainsRune(a, 'O') || strings.HasSuffix(a, "o")) {
			return true
		}
	}
	return false
}

func localhostURL(args []string) bool {
	for _, a := range args {
		l := strings.ToLower(a)
		if strings.Contains(l, "://127.0.0.1") || strings.Contains(l, "://localhost") || strings.Contains(l, "://[::1]") ||
			strings.HasPrefix(l, "127.0.0.1") || strings.HasPrefix(l, "localhost") {
			return true
		}
	}
	return false
}

// insideDir diu si el camí p cau dins la carpeta del projecte. Camins amb
// variables de shell, ~ o relatius amb .. que en surten, no.
func insideDir(p, projectDir, home string) bool { return insideDirRoot(p, projectDir, home, false) }

// insideTemp: un camí dins de la carpeta temporal (/tmp/prova, $TMPDIR/x, %TEMP%\x). Hi van
// les proves que l'agent fa i en treu; abans cada «rm -rf /tmp/prova» parava el torn per demanar
// permís. La carpeta temporal sencera o un glob al primer nivell (rm -rf /tmp/*) sí que pregunten:
// esborrarien coses d'altres programes.
func insideTemp(p string, roots ...string) bool {
	p = strings.TrimSpace(strings.Trim(p, `"'`))
	for _, v := range []string{"$TMPDIR", "${TMPDIR}", "$TEMP", "${TEMP}", "$TMP", "${TMP}", "%TEMP%", "%TMP%", "$env:TEMP", "$env:TMP"} {
		if len(p) > len(v) && strings.EqualFold(p[:len(v)], v) && (p[len(v)] == '/' || p[len(v)] == '\\') {
			return tempChild(p[len(v)+1:])
		}
	}
	return TempScratch(GitBashDrive(p), roots...)
}

// TempScratch excludes the entire temporary tree hosting a workspace or home.
// Its siblings can be other projects, not disposable scratch files.
func TempScratch(p string, roots ...string) bool {
	p = filepath.ToSlash(strings.TrimSpace(p))
	for _, base := range []string{"/tmp/", "/var/tmp/"} {
		if !strings.HasPrefix(p, base) {
			continue
		}
		rest := strings.TrimLeft(p[len(base):], "/")
		if !tempChild(rest) {
			return false
		}
		first, _, _ := strings.Cut(rest, "/")
		tree := base + first
		for _, root := range roots {
			clean := filepath.ToSlash(filepath.Clean(root))
			// An isolated copy may have a separate temp root from the original.
			if clean == tree || strings.HasPrefix(clean, tree+"/") ||
				(strings.HasPrefix(clean, base) && strings.Contains(rest, "/")) {
				return false
			}
		}
		return true
	}
	return false
}

// tempChild: el que hi ha sota la carpeta temporal és una cosa concreta, no tota la carpeta.
func tempChild(rest string) bool {
	rest = filepath.ToSlash(rest)
	first, _, _ := strings.Cut(strings.TrimLeft(rest, "/"), "/")
	if first == "" || first == "." || first == ".." || strings.ContainsAny(first, "*?[") {
		return false
	}
	for _, part := range strings.Split(rest, "/") {
		if part == ".." {
			return false
		}
	}
	return true
}

// insideDirRoot: amb allowRoot, la carpeta del projecte mateixa també compta com a dins
// (un punt de cerca de find, no un esborrat).
func insideDirRoot(p, projectDir, home string, allowRoot bool) bool {
	if projectDir == "" {
		return false
	}
	p = GitBashDrive(strings.TrimSpace(p))
	if strings.ContainsAny(p, "*?") && !strings.Contains(p, "/") && !strings.Contains(p, `\`) {
		// Un glob sense ruta (rm -rf *) actua al directori de feina: és el projecte.
		return true
	}
	switch {
	case p == "~" || strings.HasPrefix(p, "~/"):
		if home == "" {
			return false
		}
		p = filepath.Join(home, strings.TrimPrefix(strings.TrimPrefix(p, "~"), "/"))
	case strings.HasPrefix(p, "$HOME") || strings.HasPrefix(p, "${HOME}"):
		if home == "" {
			return false
		}
		p = filepath.Join(home, strings.TrimLeft(strings.TrimPrefix(strings.TrimPrefix(p, "${HOME}"), "$HOME"), "/"))
	case strings.Contains(p, "$") || strings.Contains(p, "`"):
		return false
	}
	if !IsRooted(p) {
		p = filepath.Join(projectDir, p)
	}
	root := filepath.Clean(projectDir)
	p = filepath.Clean(p)
	if p == root {
		// Esborrar la carpeta del projecte sencera no és «netejar un build».
		return allowRoot
	}
	rel, err := filepath.Rel(root, p)
	if err != nil {
		return false
	}
	rel = filepath.ToSlash(rel)
	return rel != ".." && !strings.HasPrefix(rel, "../")
}
