package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"gregal/internal/team"
)

// Preparació i comprovació d'una volta de la colla. Abans el revisor jutjava
// el resum en prosa dels constructors, els constructors no sabien què havia
// quedat obert i una carpeta assignada com a fitxer tombava la volta.

// crewPrepareRound deixa la volta en una forma que els seients accepten: treu
// les carpetes (un seient aïllat escriu fitxers concrets) i, si uns membres
// tenen fitxers i d'altres no, tothom treballa a la carpeta compartida. Abans
// qui no en tenia treballava en una còpia de només lectura i la seva feina es
// perdia sense avís.
func crewPrepareRound(workspace string, assign []crewAssignment) []crewAssignment {
	out := make([]crewAssignment, len(assign))
	withFiles, without := 0, 0
	for i, a := range assign {
		var fs []string
		for _, f := range a.Files {
			if workspace != "" {
				if info, err := os.Lstat(filepath.Join(workspace, filepath.FromSlash(f))); err == nil && info.IsDir() {
					continue
				}
			}
			fs = append(fs, f)
		}
		a.Files = fs
		if len(fs) > 0 {
			withFiles++
		} else {
			without++
		}
		out[i] = a
	}
	if withFiles > 0 && without > 0 {
		for i := range out {
			if len(out[i].Files) > 0 {
				out[i].Part += "\nWork mainly on: " + strings.Join(out[i].Files, ", ")
			}
			out[i].Files = nil
		}
	}
	return out
}

// crewRoundBefore és com eren els fitxers assignats abans de la volta: el
// revisor els compara amb el que hi ha ara.
func crewRoundBefore(workspace string, assign []crewAssignment) string {
	const perFile, total = 2500, 9000
	if workspace == "" {
		return ""
	}
	var b strings.Builder
	for _, a := range assign {
		for _, f := range a.Files {
			if b.Len() >= total {
				b.WriteString("\n(more files not shown)")
				return b.String()
			}
			raw, err := os.ReadFile(filepath.Join(workspace, filepath.FromSlash(f)))
			switch {
			case errors.Is(err, os.ErrNotExist):
				fmt.Fprintf(&b, "\n--- %s: did not exist before this round (new file)\n", f)
			case err != nil:
				continue
			default:
				fmt.Fprintf(&b, "\n--- %s before this round:\n%s\n", f, oneLineKeepBreaks(string(raw), perFile))
			}
		}
	}
	return b.String()
}

// crewReviewerBefore diu al revisor què havia de fer cada part i com era el
// projecte abans: ha de jutjar el canvi, no els resums.
func crewReviewerBefore(flow *team.FlowSpec, assign []crewAssignment, before string) {
	var parts strings.Builder
	builder := 0
	for _, n := range flow.Nodes {
		if n.Role != "builder" {
			continue
		}
		part := ""
		if builder < len(assign) {
			part = oneLine(assign[builder].Part, 400)
		}
		builder++
		fmt.Fprintf(&parts, "\n- %s: %s", n.Label, part)
		if len(n.Files) > 0 {
			parts.WriteString(" [files: " + strings.Join(n.Files, ", ") + "]")
		}
	}
	for i := range flow.Nodes {
		if flow.Nodes[i].Role != "reviewer" {
			continue
		}
		add := "\n\nWHAT THIS ROUND HAD TO DO:" + parts.String() +
			"\nOpen every file this round touched and judge the actual change against these parts, not the builders' summaries."
		if strings.TrimSpace(before) != "" {
			add += " Compare each file with its version before the round:\n" + before
		}
		flow.Nodes[i].Instruction += add
	}
}

// crewOpenFeedback és el que la darrera revisió va deixar obert.
func crewOpenFeedback(answer string) string {
	i := strings.Index(strings.ToLower(answer), "outstanding review feedback:")
	if i < 0 {
		return ""
	}
	return oneLineKeepBreaks(strings.TrimSpace(answer[i+len("outstanding review feedback:"):]), 3000)
}

var crewLinkRe = regexp.MustCompile(`(?i)(?:href|src)\s*=\s*["']([^"'#?]+)`)

// crewAutoCheck comprova de debò el que es pot comprovar sense executar res
// del projecte: que els enllaços locals d'una pàgina existeixen i que el JSON
// és vàlid. Torna els problemes en una frase cadascun.
func crewAutoCheck(workspace string, files []string) []string {
	if workspace == "" {
		return nil
	}
	var problems []string
	for _, f := range files {
		if len(problems) >= 8 {
			break
		}
		full := filepath.Join(workspace, filepath.FromSlash(f))
		raw, err := os.ReadFile(full)
		if err != nil {
			continue
		}
		switch strings.ToLower(path.Ext(f)) {
		case ".json":
			if !json.Valid(raw) {
				problems = append(problems, fmt.Sprintf("Automatic check: %s is not valid JSON.", f))
			}
		case ".html", ".htm":
			problems = append(problems, crewBrokenLinks(workspace, f, raw)...)
		}
	}
	return problems
}

// crewBrokenLinks són els enllaços relatius d'una pàgina que apunten a
// fitxers inexistents dins del workspace, en una frase cadascun.
func crewBrokenLinks(workspace, f string, raw []byte) []string {
	var problems []string
	seen := map[string]bool{}
	for _, m := range crewLinkRe.FindAllStringSubmatch(string(raw), -1) {
		link := strings.TrimSpace(m[1])
		low := strings.ToLower(link)
		if link == "" || seen[link] || strings.Contains(low, ":") || strings.HasPrefix(link, "/") {
			continue
		}
		seen[link] = true
		target := path.Clean(path.Join(path.Dir(f), link))
		if target == ".." || strings.HasPrefix(target, "../") {
			continue
		}
		if _, err := os.Stat(filepath.Join(workspace, filepath.FromSlash(target))); errors.Is(err, os.ErrNotExist) {
			problems = append(problems, fmt.Sprintf("Automatic check: %s links %s, which does not exist.", f, link))
		}
	}
	return problems
}
