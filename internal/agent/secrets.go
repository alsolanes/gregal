package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gregal/internal/tools"
)

// Els secrets i l'agent. tools/secrets.go sap QUÈ és un secret; aquí es
// decideix què se'n fa a cada crida, abans que cap mode hi digui res:
//
//   - Magatzems de claus del Gregal (tools.SecretPropi): es deneguen sempre,
//     en tots els modes i amb qualsevol permís del config. A més de la
//     política, l'execució els torna a mirar (BlocaSecretPropi): una crida
//     que hi arribés per un altre camí tampoc els obre.
//   - Credencials de la persona (tools.SecretPersonal): cal el seu sí
//     explícit, a cada crida. No hi valen ni el mode autònom, ni «recorda-ho»,
//     ni l'aprovació automàtica, ni el revisor, ni un hook «allow». On no hi
//     ha ningú per dir que sí (consulta, plans, colles, subagents, fluxos),
//     es denega.
//   - Un .env de fora del projecte es tracta com una credencial de la persona:
//     els del projecte són feina de cada dia; els d'un altre lloc, no.

// clausDeCami i clausDeCamins són els arguments on les eines duen fitxers.
var (
	clausDeCami   = map[string]bool{"path": true, "out": true, "template": true, "dir": true, "cwd": true, "src": true, "dst": true}
	clausDeCamins = map[string]bool{"paths": true, "files": true}
)

// SecretDeLaCrida diu si una crida toca un secret: la classe i el tros que
// l'ha delatat. Les rutes relatives es resolen contra el projecte.
func (p *Policy) SecretDeLaCrida(name, argsJSON string) (tools.Secret, string) {
	m := argsDeSecret(argsJSON)
	if m == nil {
		return tools.SecretCap, ""
	}
	dir := ""
	var env func(string) bool
	if p != nil {
		dir = p.ProjectDir
	}
	// Amb poders de servidor el vent fa de sysadmin: els .env d'altres
	// serveis són la seva feina.
	if p == nil || !p.ServerPowers {
		env = p.envDeFora
	}
	return secretDelsArgs(name, m, dir, env)
}

// NomesLaPersona diu si la crida toca una credencial de la persona: la
// pregunta que en surt només la pot respondre ella, i res que aprovi sol
// (autònom, permissiu, recordat, revisor, ordre del xat d'un vent) hi val.
func (p *Policy) NomesLaPersona(name, argsJSON string) bool {
	s, _ := p.SecretDeLaCrida(name, argsJSON)
	return s == tools.SecretPersonal
}

// secretGate és el que la política diu d'un secret, abans que cap mode:
// SecretCap vol dir que la crida no en toca cap.
func (p *Policy) secretGate(name, argsJSON string) (classe tools.Secret, motiu string) {
	s, on := p.SecretDeLaCrida(name, argsJSON)
	if s == tools.SecretCap {
		return s, ""
	}
	return s, tools.MotiuSecret(s, on)
}

// MotiuNingu és el que es diu al model quan una credencial de la persona
// surt on no hi ha ningú per aprovar-la.
const MotiuNingu = "credential files need the user's explicit approval and nobody can give it here: do without it, or tell the user which file you need and why"

// BlocaSecretPropi és l'última porta, a l'execució: una crida que toca un
// magatzem de claus del Gregal no corre, hagi dit el que hagi dit la
// política (un executor que no la consulta, una ruta relativa que el
// workspace resol d'una altra manera). dir és el workspace de la sessió.
func BlocaSecretPropi(dir, name, argsJSON string) error {
	m := argsDeSecret(argsJSON)
	if m == nil {
		return nil
	}
	if s, on := secretDelsArgs(name, m, dir, nil); s == tools.SecretPropi {
		return fmt.Errorf("blocked: %s", tools.MotiuSecret(s, on))
	}
	return nil
}

func argsDeSecret(argsJSON string) map[string]any {
	if strings.TrimSpace(argsJSON) == "" {
		return nil
	}
	var m map[string]any
	if json.Unmarshal([]byte(argsJSON), &m) != nil {
		return nil
	}
	return m
}

// envDeFora diu si path és un .env amb valors de debò que no és ni al
// projecte ni a cap de les carpetes extra.
func (p *Policy) envDeFora(path string) bool {
	if !tools.EsFitxerEnv(path) {
		return false
	}
	projecte := ""
	var extra []string
	if p != nil {
		projecte, extra = p.ProjectDir, p.AlsoDirs
	}
	if strings.TrimSpace(projecte) == "" {
		projecte, _ = os.Getwd()
	}
	if InsideProject(projecte, path) {
		return false
	}
	for _, d := range extra {
		if InsideProject(d, path) {
			return false
		}
	}
	return true
}

// secretDelsArgs mira els arguments d'una crida. env diu si un .env és de
// fora del projecte (nil = els .env no es miren).
func secretDelsArgs(name string, m map[string]any, dir string, env func(string) bool) (tools.Secret, string) {
	v := &visitaSecrets{dir: dir, env: env}
	// Match the case-insensitive struct decoding used by the executors.
	text := func(key string) string {
		for k, value := range m {
			if strings.EqualFold(k, key) {
				s, _ := value.(string)
				return s
			}
		}
		return ""
	}
	switch name {
	case "bash", "bash_background":
		v.ordre(text("command"), dir)
	case "app":
		// Una app és una ordre que queda corrent en una carpeta.
		on := text("dir")
		v.carpeta(on, false)
		v.ordre(text("command"), sotaLaSessio(dir, on))
	case "publish":
		// Publicar ensenya a fora tot el que hi ha a la carpeta.
		v.carpeta(text("dir"), true)
	default:
		v.mapa(m, isMCP(name), 0)
	}
	return v.pitjor, v.on
}

// sotaLaSessio resol una carpeta relativa contra la de la sessió.
func sotaLaSessio(dir, on string) string {
	on = strings.TrimSpace(on)
	switch {
	case on == "":
		return dir
	case tools.IsRooted(on) || strings.TrimSpace(dir) == "":
		return on
	}
	return filepath.Join(dir, on)
}

type visitaSecrets struct {
	dir    string
	env    func(string) bool
	pitjor tools.Secret
	on     string
}

func (v *visitaSecrets) apunta(s tools.Secret, on string) {
	if s > v.pitjor {
		v.pitjor, v.on = s, on
	}
}

func (v *visitaSecrets) fitxer(p string) {
	p = treuFileURL(strings.TrimSpace(p))
	if p == "" {
		return
	}
	s := tools.ClasseSecret(p, v.dir)
	if s == tools.SecretCap && v.env != nil && v.env(p) {
		s = tools.SecretPersonal
	}
	v.apunta(s, p)
}

func (v *visitaSecrets) carpeta(p string, pares bool) {
	if p = strings.TrimSpace(p); p == "" {
		p = "."
	}
	v.apunta(tools.ClasseSecretCarpeta(p, v.dir, pares), p)
}

func (v *visitaSecrets) ordre(cmd, on string) {
	if strings.TrimSpace(cmd) == "" {
		return
	}
	s, tros, envs := tools.SecretsDeLOrdre(cmd, on)
	v.apunta(s, tros)
	if v.env == nil || v.pitjor >= tools.SecretPersonal {
		return
	}
	for _, e := range envs {
		if v.env(e) {
			v.apunta(tools.SecretPersonal, e)
			return
		}
	}
}

// mapa recorre els arguments: les claus que duen fitxers i, a les eines MCP
// (cada servidor els anomena com vol), tot text que sembli un camí.
func (v *visitaSecrets) mapa(m map[string]any, totText bool, fons int) {
	for k, val := range m {
		k = strings.ToLower(k)
		v.valor(val, clausDeCami[k], clausDeCamins[k], totText, fons)
	}
}

func (v *visitaSecrets) valor(val any, cami, camins, totText bool, fons int) {
	if fons > 5 {
		return
	}
	switch x := val.(type) {
	case string:
		if cami || camins || (totText && semblaCami(x)) {
			v.fitxer(x)
		}
	case []any:
		for _, e := range x {
			if s, ok := e.(string); ok {
				if camins || (totText && semblaCami(s)) {
					v.fitxer(s)
				}
				continue
			}
			v.valor(e, false, false, totText, fons+1)
		}
	case map[string]any:
		v.mapa(x, totText, fons+1)
	}
}

// semblaCami diu si un text solt d'una eina MCP pot ser un camí del disc: una
// sola línia amb alguna barra, i si porta espais, que comenci com un camí.
func semblaCami(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" || len(s) > 600 || strings.ContainsAny(s, "\n\r") {
		return false
	}
	low := strings.ToLower(s)
	if strings.Contains(s, "://") && !strings.HasPrefix(low, "file://") {
		return false
	}
	if !strings.ContainsAny(s, `/\`) && !strings.HasPrefix(s, "~") {
		return false
	}
	if strings.ContainsAny(s, " \t") {
		return strings.ContainsAny(s[:1], `/\~`) || (len(s) > 2 && s[1] == ':') || strings.HasPrefix(low, "file://")
	}
	return true
}

// treuFileURL deixa «file:///C:/x» i «file:///home/x» com a camins.
func treuFileURL(p string) string {
	if len(p) < 7 || !strings.EqualFold(p[:7], "file://") {
		return p
	}
	p = p[7:]
	if len(p) >= 3 && p[0] == '/' && p[2] == ':' {
		p = p[1:]
	}
	return p
}
