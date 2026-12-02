package tools

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// GitBase és el directori tal com era quan va començar un torn. El diff
// que es compara amb ella només ensenya el que ha canviat d'ençà, i no la
// feina sense commit que ja hi havia (d'una altra sessió, o de la persona).
// El valor zero vol dir «des de HEAD».
type GitBase struct {
	// Commit és un commit penjant amb l'arbre de treball de l'inici (git
	// stash create, que no toca ni la pila de stash ni els fitxers). Buit
	// si el directori era net: llavors la base és HEAD.
	Commit string
	// Untracked són els fitxers nous que ja hi eren, amb la mida i la data
	// de llavors: si després canvien, tornen a sortir al diff.
	Untracked map[string]fileStamp
}

type fileStamp struct {
	size int64
	mod  time.Time
}

var commitHash = regexp.MustCompile(`^[0-9a-f]{40,64}$`)

// GitSnapshot pren la base d'un torn. Torna el valor zero si dir no és un
// repo (llavors GitDiffSince es comporta com GitDiff).
func GitSnapshot(dir string) GitBase {
	if _, err := gitOut(dir, "rev-parse", "--is-inside-work-tree"); err != nil {
		return GitBase{}
	}
	var b GitBase
	if out, err := gitStdout(dir, "stash", "create"); err == nil {
		if h := strings.TrimSpace(out); commitHash.MatchString(h) {
			b.Commit = h
		}
	}
	names, _ := gitOut(dir, "ls-files", "--others", "--exclude-standard", "-z")
	for _, rel := range strings.Split(names, "\x00") {
		if rel == "" {
			continue
		}
		if b.Untracked == nil {
			b.Untracked = map[string]fileStamp{}
		}
		if fi, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel))); err == nil {
			b.Untracked[rel] = fileStamp{fi.Size(), fi.ModTime()}
		}
	}
	return b
}

// GitDiffSince és com GitDiff però només amb el que ha canviat des de base:
// els fitxers seguits, comparats amb l'arbre de l'inici, i els fitxers nous
// que no hi eren o que s'han tocat. Torna "" si no hi ha canvis.
func GitDiffSince(dir string, base GitBase) string {
	if base.Commit == "" && base.Untracked == nil {
		return GitDiff(dir)
	}
	from := base.Commit
	if from == "" {
		from = "HEAD"
	}
	stat, err := gitStdout(dir, "diff", from, "--stat")
	if err != nil {
		return GitDiff(dir)
	}
	diff, _ := gitStdout(dir, "diff", from)

	var untracked strings.Builder
	rawNames, _ := gitOut(dir, "ls-files", "--others", "--exclude-standard", "-z")
	for _, rel := range strings.Split(rawNames, "\x00") {
		if rel == "" {
			continue
		}
		if was, ok := base.Untracked[rel]; ok {
			fi, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel)))
			if err != nil || (fi.Size() == was.size && fi.ModTime().Equal(was.mod)) {
				continue
			}
		}
		writeUntracked(&untracked, dir, rel)
	}
	if strings.TrimSpace(stat) == "" && untracked.Len() == 0 {
		return ""
	}
	body := stat + "\n" + diff + untracked.String()
	return truncate("```diff\n"+body+"\n```", 8000)
}

// writeUntracked afegeix un fitxer nou com un hunk d'altes.
func writeUntracked(w *strings.Builder, dir, rel string) {
	raw, err := readLimited(filepath.Join(dir, filepath.FromSlash(rel)), MaxCaptureBytes)
	if err != nil {
		return
	}
	w.WriteString("\n--- /dev/null\n+++ b/")
	w.WriteString(rel)
	if bytes.IndexByte(raw, 0) >= 0 {
		w.WriteString("\n(binary nou)\n")
		return
	}
	w.WriteString("\n@@ fitxer nou @@\n")
	w.WriteString(truncate(string(raw), 2000))
	if len(raw) == 0 || raw[len(raw)-1] != '\n' {
		w.WriteByte('\n')
	}
}

// gitStdout és gitOut sense stderr: els avisos de git (CRLF) no s'han de
// barrejar amb un diff ni amb un hash.
func gitStdout(dir string, args ...string) (string, error) {
	c := exec.Command("git", append([]string{"-C", dir}, args...)...)
	var out limitedWriter
	out.max = MaxCaptureBytes
	c.Stdout = &out
	if err := c.Run(); err != nil {
		return "", err
	}
	return out.String(), nil
}
