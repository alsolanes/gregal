package ownership

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Note és un «per què» ancorat a un tros del diff.
type Note struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Why     string `json:"why"`
	Concept string `json:"concept,omitempty"`
}

// MaxNotes és el màxim de notes que torna ExplainDiff.
const MaxNotes = 20

// maxDiffChars és quant diff veu el model (la resta es retalla).
const maxDiffChars = 40000

const explainSystem = `You explain a code change to the developer who owns the project, so they can defend it later.
For each meaningful hunk of the diff (skip whitespace, renames, generated files and trivial edits), write ONE short note:
- file: the path as it appears in the diff
- line: the first changed line number in the new file
- why: one or two sentences on WHY the change is like this (the intent and the trade-off), not WHAT it does line by line
- concept: the idea a developer must understand to own this hunk (2-6 words), or "" if none
Answer ONLY with a JSON array: [{"file":"...","line":12,"why":"...","concept":"..."}]. At most 20 notes, the most important first. Write in the language of the user's instructions if any, otherwise in the language of the code comments.`

// ExplainDiff demana al model una nota curta per tros significatiu del diff.
func ExplainDiff(ctx context.Context, chat Chat, diff string) ([]Note, error) {
	if strings.TrimSpace(diff) == "" {
		return nil, nil
	}
	if chat == nil {
		return nil, errors.New("cap model configurat")
	}
	out, err := chat(ctx, explainSystem, "DIFF:\n"+clipDiff(diff))
	if err != nil {
		return nil, err
	}
	var raw []map[string]any
	if err := DecodeJSON(out, &raw); err != nil {
		return nil, fmt.Errorf("resposta del model il·legible: %w", err)
	}
	files := diffFiles(diff)
	var notes []Note
	for _, m := range raw {
		n := Note{
			File:    strings.TrimSpace(firstStr(m, "file", "path")),
			Line:    toInt(m["line"]),
			Why:     clip(oneLine(firstStr(m, "why", "explanation", "note")), 400),
			Concept: clip(oneLine(firstStr(m, "concept")), 80),
		}
		n.File = strings.TrimPrefix(strings.TrimPrefix(n.File, "a/"), "b/")
		if n.Why == "" {
			continue
		}
		// Una nota d'un fitxer que no és al diff és inventada.
		if len(files) > 0 && n.File != "" && !files[n.File] {
			continue
		}
		if n.Line < 0 {
			n.Line = 0
		}
		notes = append(notes, n)
		if len(notes) == MaxNotes {
			break
		}
	}
	return notes, nil
}

func clipDiff(diff string) string {
	if len(diff) <= maxDiffChars {
		return diff
	}
	cut := diff[:maxDiffChars]
	if i := strings.LastIndex(cut, "\n"); i > 0 {
		cut = cut[:i]
	}
	return cut + "\n[... diff retallat ...]"
}

var diffFileRe = regexp.MustCompile(`(?m)^\+\+\+ b/(.+)$`)

// diffFiles són els fitxers que el diff toca (costat nou).
func diffFiles(diff string) map[string]bool {
	out := map[string]bool{}
	for _, m := range diffFileRe.FindAllStringSubmatch(diff, -1) {
		out[strings.TrimSpace(m[1])] = true
	}
	return out
}

// DecodeJSON treu el JSON d'una resposta de model: amb o sense ```json,
// amb text al voltant, o un objecte que embolcalla la llista.
func DecodeJSON(text string, v any) error {
	t := strings.TrimSpace(text)
	if i := strings.Index(t, "```"); i >= 0 {
		rest := t[i+3:]
		rest = strings.TrimPrefix(rest, "json")
		if j := strings.Index(rest, "```"); j >= 0 {
			t = strings.TrimSpace(rest[:j])
		}
	}
	if json.Unmarshal([]byte(t), v) == nil {
		return nil
	}
	// Una llista: del primer [ a l'últim ].
	if i, j := strings.Index(t, "["), strings.LastIndex(t, "]"); i >= 0 && j > i {
		if json.Unmarshal([]byte(t[i:j+1]), v) == nil {
			return nil
		}
	}
	// Un objecte: del primer { a l'últim }; si la destinació és una llista,
	// el primer camp que n'és una.
	if i, j := strings.Index(t, "{"), strings.LastIndex(t, "}"); i >= 0 && j > i {
		obj := t[i : j+1]
		if json.Unmarshal([]byte(obj), v) == nil {
			return nil
		}
		var m map[string]json.RawMessage
		if json.Unmarshal([]byte(obj), &m) == nil {
			for _, raw := range m {
				if len(raw) > 0 && raw[0] == '[' && json.Unmarshal(raw, v) == nil {
					return nil
				}
			}
		}
	}
	return errors.New("no hi ha JSON")
}

func firstStr(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if s, ok := m[k].(string); ok && strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

func toInt(v any) int {
	switch x := v.(type) {
	case float64:
		return int(x)
	case string:
		n, _ := strconv.Atoi(strings.TrimSpace(x))
		return n
	}
	return 0
}

var refRe = regexp.MustCompile(`^[A-Za-z0-9_./~^@{}-]{1,100}$`)

// ValidRef diu si un ref de git és segur de passar com a argument.
func ValidRef(ref string) bool {
	return refRe.MatchString(ref) && !strings.HasPrefix(ref, "-") && !strings.Contains(ref, "..")
}

// Diff és el diff del projecte: contra base si se'n dona una, o els canvis
// sense commit (contra HEAD; en un repo sense commits, el de l'índex).
func Diff(ctx context.Context, root, base string) (string, error) {
	if _, err := exec.LookPath("git"); err != nil {
		return "", errors.New("git no està instal·lat")
	}
	base = strings.TrimSpace(base)
	if base != "" && !ValidRef(base) {
		return "", fmt.Errorf("ref no vàlid: %q", base)
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	args := []string{"diff", "--no-color", "--no-ext-diff", "-U3"}
	if base != "" {
		args = append(args, base, "--")
	} else if runGit(ctx, root, "rev-parse", "--verify", "-q", "HEAD") == nil {
		args = append(args, "HEAD", "--")
	}
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok && len(ee.Stderr) > 0 {
			return "", fmt.Errorf("git diff: %s", strings.TrimSpace(string(ee.Stderr)))
		}
		return "", fmt.Errorf("git diff: %w", err)
	}
	return string(out), nil
}

func runGit(ctx context.Context, root string, args ...string) error {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = root
	return cmd.Run()
}
