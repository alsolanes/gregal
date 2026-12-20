package agent

import (
	"strings"

	"gregal/internal/tools"
)

// Motius de les preguntes en paraules. Abans la persona (i el model) rebien
// «escriptura: confirma» o «needs your approval: delete», sense dir què es
// volia fer ni per què calia preguntar-ho.

// MotiuRisc diu què demana permís una ordre arriscada i per què.
func MotiuRisc(r tools.Risk) string {
	que := strings.TrimSpace(r.What)
	switch r.Kind {
	case "install":
		return "needs your approval: install — installs software on the computer (" + que + ")"
	case "download":
		return "needs your approval: download — downloads a program or package from the internet (" + que + ")"
	case "delete":
		return "needs your approval: delete — deletes files outside the project folder (" + que + ")"
	case "discard":
		return "needs your approval: discard — local work may be lost (" + que + ")"
	case "external":
		return "needs your approval: external action — changes a remote resource (" + que + ")"
	case "system":
		return "needs your approval: system — changes a service or a system setting (" + que + ")"
	case "public":
		return "needs your approval: public — puts a service on the internet (" + que + ")"
	}
	return "needs your approval: " + r.Kind + " (" + que + ")"
}

// motiuEscriptura: per què un write o un edit pregunta.
func (p *Policy) motiuEscriptura(name, argsJSON string) string {
	path := toolPath(name, argsJSON)
	switch {
	case p == nil || p.ProjectDir == "":
		return "write: there is no project folder for this conversation, so every change asks (" + path + ")"
	case p.AskEdits && InsideProject(p.ProjectDir, path):
		return "write: «Ask before changing» is on, so every change asks (" + path + ")"
	}
	return "write outside the project folder " + p.ProjectDir + ": " + path
}
