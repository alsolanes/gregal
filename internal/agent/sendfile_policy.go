package agent

import (
	"encoding/json"
	"strings"

	"gregal/internal/tools"
)

// send_file fa un enllaç públic (/f/<clau>/<nom>, sense sessió) a un fitxer
// del disc. Sense límits, un vent o un agent desviat per una injecció de
// prompt podia publicar ~/.ssh/id_rsa o config.yaml sense que ningú ho
// veiés. Ara:
//   - dins del projecte de la sessió, de les seves carpetes extra (AlsoDirs,
//     SendDirs) o de les carpetes que el Gregal fa servir per a la feina
//     (projectes dels vents, renderitzats, captures) passa sol;
//   - qualsevol altre camí demana permís (i en autònom, on ningú no el pot
//     donar, es denega);
//   - els fitxers de secrets coneguts (tools.FitxerSecret) es deneguen
//     sempre, també amb una regla o un permís del config.

// sendFilePath és la ruta que send_file vol enviar, amb «~» expandit.
func sendFilePath(argsJSON string) string {
	var a struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal([]byte(argsJSON), &a); err != nil {
		return ""
	}
	return tools.ExpandeixCasa(a.Path)
}

// sendFileSecret és la porta dura: un fitxer de secrets no surt mai.
func sendFileSecret(argsJSON string) (string, bool) {
	if why, ok := tools.FitxerSecret(sendFilePath(argsJSON)); ok {
		return "send_file: secret file, never sent as a public link (" + why + ")", true
	}
	return "", false
}

// sendFileDecision decideix send_file un cop passades les regles del config.
func (p *Policy) sendFileDecision(argsJSON string) (string, string) {
	if why, ok := sendFileSecret(argsJSON); ok {
		return "deny", why
	}
	path := sendFilePath(argsJSON)
	if path == "" {
		return "allow", "" // l'eina mateixa dirà que falta la ruta
	}
	if p.sendFileInside(path) {
		return "allow", ""
	}
	return "ask", "send_file: the file is outside the project folders; sending it makes a public download link"
}

func (p *Policy) sendFileInside(path string) bool {
	if strings.TrimSpace(path) == "" {
		return false
	}
	if p != nil && InsideProject(p.ProjectDir, path) {
		return true
	}
	// Una relativa s'executa contra la carpeta de la sessió: només val el
	// projecte, que és on es resol.
	if !tools.IsRooted(path) {
		return false
	}
	roots := tools.CarpetesEnviables()
	if p != nil {
		roots = append(append(roots, p.AlsoDirs...), p.SendDirs...)
	}
	for _, r := range roots {
		if InsideProject(r, path) {
			return true
		}
	}
	return false
}
