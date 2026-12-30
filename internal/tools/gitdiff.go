package tools

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// G3 — diffs estructurats. GitDiff dona un text pensat per al revisor;
// aquí el diff surt parsejat (fitxers → hunks → línies) perquè la UI el
// pugui pintar i, sobretot, perquè es pugui descartar un hunk concret.

// DiffLine és una línia del diff: kind "ctx", "add" o "del".
type DiffLine struct {
	Kind      string `json:"kind"`
	Text      string `json:"text"`
	Old       int    `json:"old,omitempty"`
	New       int    `json:"new,omitempty"`
	NoNewline bool   `json:"no_newline,omitempty"`
}

// DiffHunk és un bloc @@ amb el seu pegat aïllat (aplicable amb git apply).
type DiffHunk struct {
	Index   int        `json:"index"`
	Header  string     `json:"header"`
	Lines   []DiffLine `json:"lines"`
	Added   int        `json:"added"`
	Removed int        `json:"removed"`
	Patch   string     `json:"patch"`
}

// DiffFile agrupa els hunks d'un fitxer.
type DiffFile struct {
	Path      string     `json:"path"`
	OldPath   string     `json:"old_path,omitempty"`
	Status    string     `json:"status"` // modified | added | deleted | renamed
	Binary    bool       `json:"binary"`
	Untracked bool       `json:"untracked"`
	Added     int        `json:"added"`
	Removed   int        `json:"removed"`
	Hunks     []DiffHunk `json:"hunks"`
	Truncated bool       `json:"truncated,omitempty"`
	Revision  string     `json:"revision,omitempty"`
	Deferred  bool       `json:"deferred,omitempty"`
}

const diffMaxLinesPerHunk = 2000

// GitDiffStructured retorna els canvis del working tree respecte a HEAD,
// incloent-hi els fitxers nous (untracked) com a altes senceres.
// Sense repo git retorna una llista buida i error nil: la UI ho ensenya
// com "sense canvis" en comptes de petar.
// Si dir és una subcarpeta del repo, només els seus canvis i amb camins
// relatius a ella, com la portada, el commit i els fitxers nous.
func GitDiffStructured(dir string) ([]DiffFile, error) {
	files, _, err := GitReview(dir)
	return files, err
}

// GitReview bounds both git's output and the aggregate cost of reading
// untracked files. A clipped patch is never safe to apply in reverse.
func GitReview(dir string) ([]DiffFile, bool, error) {
	return gitReview(dir, nil, false)
}

// GitReviewList can enumerate a large import without opening every new file.
// A deferred entry has no content or revision until explicitly requested.
func GitReviewList(dir string) ([]DiffFile, bool, error) {
	return gitReview(dir, nil, true)
}

// GitReviewPaths only reads untracked files both selected and listed by Git.
// Preserve rename detection by filtering tracked files after parsing the diff.
func GitReviewPaths(dir string, paths []string) ([]DiffFile, error) {
	wanted := make(map[string]bool, len(paths))
	for _, path := range paths {
		wanted[path] = true
	}
	files, _, err := gitReview(dir, wanted, false)
	return files, err
}

func gitReview(dir string, wanted map[string]bool, listing bool) ([]DiffFile, bool, error) {
	if _, err := gitOut(dir, "rev-parse", "--is-inside-work-tree"); err != nil {
		return nil, false, nil
	}
	raw, partial, err := reviewTracked(dir)
	if err != nil {
		return nil, false, err
	}
	files := parseUnifiedDiff(raw)
	if partial && len(files) > 0 {
		last := len(files) - 1
		if files[last].Path == "" {
			files = files[:last]
		} else {
			files[last].Truncated = true
		}
	}
	if wanted != nil {
		keep := files[:0]
		for _, f := range files {
			if wanted[f.Path] {
				keep = append(keep, f)
			}
		}
		files = keep
	}
	names, clipped, err := reviewOutput(dir, "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, false, err
	}
	untracked, more := reviewNewFiles(dir, names, wanted, listing)
	return append(files, untracked...), partial || clipped || more, nil
}

func reviewNewFiles(dir, names string, wanted map[string]bool, listing bool) ([]DiffFile, bool) {
	var files []DiffFile
	var partial bool
	remaining, limit := 2*MaxCaptureBytes, 500
	deferNew := listing && strings.Count(names, "\x00") > 8
	if listing {
		limit = 5000
	}
	for n := 0; names != ""; {
		rel, rest, complete := strings.Cut(names, "\x00")
		if !complete || n >= limit {
			partial = true
			break
		}
		names = rest
		if rel == "" || (wanted != nil && !wanted[rel]) {
			continue
		}
		n++
		if listing && (deferNew || remaining < MaxCaptureBytes) {
			files = append(files, DiffFile{Path: rel, Status: "added", Untracked: true, Deferred: true})
			continue
		}
		if remaining <= 0 {
			partial = true
			break
		}
		files = append(files, untrackedDiff(dir, rel, &remaining))
	}
	return files, partial
}

func reviewTracked(dir string) (string, bool, error) {
	diff := func(ref string) (string, bool, error) {
		return reviewOutput(dir, "diff", ref, "--relative", "--no-color", "--no-ext-diff",
			"--no-textconv", "--src-prefix=a/", "--dst-prefix=b/", "--unified=3", "--")
	}
	raw, partial, err := diff("HEAD")
	if err != nil {
		// Before the first commit compare index + working tree against
		// the empty tree once, even if a staged file was edited again.
		if _, headErr := gitOut(dir, "rev-parse", "--verify", "HEAD"); headErr == nil {
			return "", false, err
		}
		empty, err := gitOut(dir, "hash-object", "-t", "tree", "--stdin")
		if err != nil {
			return "", false, err
		}
		raw, partial, err = diff(strings.TrimSpace(empty))
		if err != nil {
			return "", false, err
		}
	}
	return raw, partial, nil
}

// Do not mix diagnostics (e.g. autocrlf warnings) or the capture-limit
// notice into NUL-separated paths or unified patches.
func reviewOutput(dir string, args ...string) (string, bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), GitTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
	cmd.WaitDelay = time.Second
	out := limitedWriter{max: MaxCaptureBytes}
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return "", false, fmt.Errorf("git %s: %w", args[0], err)
	}
	return out.buf.String(), out.capped, nil
}

// untrackedDiff presenta un fitxer nou com un hunk d'altes.
func untrackedDiff(dir, rel string, remaining *int) DiffFile {
	f := DiffFile{Path: rel, Status: "added", Untracked: true}
	// Lectura limitada a la font (vegeu MaxCaptureBytes): un fitxer nou
	// gegant no entra sencer a la RAM per pintar un diff.
	path := filepath.Join(dir, filepath.FromSlash(rel))
	// The contents of symlink targets (possibly outside the workspace)
	// and special files are not the contents Git would stage.
	if info, err := os.Lstat(path); err != nil || !info.Mode().IsRegular() {
		f.Truncated = true
		return f
	}
	limit := min(MaxCaptureBytes, *remaining)
	raw, err := readLimited(path, limit+1)
	if err != nil {
		f.Truncated = true
		return f
	}
	*remaining -= len(raw)
	if len(raw) > limit {
		f.Truncated = true
		raw = raw[:limit]
	}
	if bytes.IndexByte(raw, 0) >= 0 {
		f.Binary = true
		return f
	}
	if len(raw) == 0 {
		return f
	}
	body := strings.SplitN(strings.TrimSuffix(string(raw), "\n"), "\n", diffMaxLinesPerHunk+1)
	if len(body) > diffMaxLinesPerHunk {
		f.Truncated = true
		body = body[:diffMaxLinesPerHunk]
	}
	h := DiffHunk{Index: 0, Header: fmt.Sprintf("@@ -0,0 +1,%d @@", len(body))}
	for i, l := range body {
		h.Lines = append(h.Lines, DiffLine{Kind: "add", Text: l, New: i + 1})
	}
	h.Added = len(body)
	f.Hunks = []DiffHunk{h}
	f.Added = len(body)
	return f
}

// parseUnifiedDiff converteix la sortida de git diff en fitxers i hunks.
func parseUnifiedDiff(raw string) []DiffFile {
	var out []DiffFile
	var cur *DiffFile
	var hunk *DiffHunk
	var oldLn, newLn int
	flush := func() {
		if cur != nil && hunk != nil {
			hunk.Patch = buildHunkPatch(*cur, *hunk)
			cur.Hunks = append(cur.Hunks, *hunk)
			hunk = nil
		}
	}
	closeFile := func() {
		flush()
		if cur != nil {
			out = append(out, *cur)
			cur = nil
		}
	}
	for line := range strings.SplitSeq(raw, "\n") {
		switch {
		case strings.HasPrefix(line, "diff --git "):
			closeFile()
			a, b := splitDiffGit(line)
			cur = &DiffFile{Path: b, OldPath: a, Status: "modified"}
		case cur == nil:
			continue
		case hunk == nil && (strings.HasPrefix(line, "--- ") || strings.HasPrefix(line, "+++ ")):
			// These records are unambiguous even when both paths contain
			// spaces or git has quoted a non-ASCII filename.
			name := gitPath(strings.TrimSuffix(line[4:], "\t"))
			if strings.HasPrefix(line, "--- ") && strings.HasPrefix(name, "a/") {
				cur.OldPath = name[2:]
			} else if strings.HasPrefix(line, "+++ ") && strings.HasPrefix(name, "b/") {
				cur.Path = name[2:]
			} else if name == "/dev/null" && strings.HasPrefix(line, "+++ ") {
				cur.Path = cur.OldPath
			}
		case strings.HasPrefix(line, "new file mode"):
			cur.Status = "added"
		case strings.HasPrefix(line, "deleted file mode"):
			cur.Status = "deleted"
		case strings.HasPrefix(line, "rename from "):
			cur.OldPath = gitPath(strings.TrimPrefix(line, "rename from "))
		case strings.HasPrefix(line, "rename to "):
			cur.Status = "renamed"
			cur.Path = gitPath(strings.TrimPrefix(line, "rename to "))
		case strings.HasPrefix(line, "Binary files "):
			cur.Binary = true
		case strings.HasPrefix(line, "@@"):
			flush()
			o, n, header := parseHunkHeader(line)
			oldLn, newLn = o, n
			hunk = &DiffHunk{Index: len(cur.Hunks), Header: header}
		case hunk == nil:
			continue
		case strings.HasPrefix(line, "+"):
			if len(hunk.Lines) < diffMaxLinesPerHunk {
				hunk.Lines = append(hunk.Lines, DiffLine{Kind: "add", Text: line[1:], New: newLn})
			} else {
				cur.Truncated = true
			}
			hunk.Added++
			cur.Added++
			newLn++
		case strings.HasPrefix(line, "-"):
			if len(hunk.Lines) < diffMaxLinesPerHunk {
				hunk.Lines = append(hunk.Lines, DiffLine{Kind: "del", Text: line[1:], Old: oldLn})
			} else {
				cur.Truncated = true
			}
			hunk.Removed++
			cur.Removed++
			oldLn++
		case strings.HasPrefix(line, " "):
			if len(hunk.Lines) < diffMaxLinesPerHunk {
				hunk.Lines = append(hunk.Lines, DiffLine{Kind: "ctx", Text: line[1:], Old: oldLn, New: newLn})
			} else {
				cur.Truncated = true
			}
			oldLn++
			newLn++
		case line == `\ No newline at end of file`:
			if n := len(hunk.Lines); n > 0 {
				hunk.Lines[n-1].NoNewline = true
			}
		}
	}
	closeFile()
	return out
}

// buildHunkPatch refà el pegat d'un sol hunk perquè git apply el pugui
// aplicar (o revertir) tot sol.
func buildHunkPatch(f DiffFile, h DiffHunk) string {
	old, new := f.OldPath, f.Path
	if old == "" {
		old = f.Path
	}
	var b strings.Builder
	fmt.Fprintf(&b, "diff --git a/%s b/%s\n", old, new)
	if f.Status == "added" {
		fmt.Fprintf(&b, "--- /dev/null\n+++ b/%s\n", new)
	} else if f.Status == "deleted" {
		fmt.Fprintf(&b, "--- a/%s\n+++ /dev/null\n", old)
	} else {
		fmt.Fprintf(&b, "--- a/%s\n+++ b/%s\n", old, new)
	}
	b.WriteString(h.Header + "\n")
	for _, l := range h.Lines {
		switch l.Kind {
		case "add":
			b.WriteString("+" + l.Text + "\n")
		case "del":
			b.WriteString("-" + l.Text + "\n")
		default:
			b.WriteString(" " + l.Text + "\n")
		}
		if l.NoNewline {
			b.WriteString("\\ No newline at end of file\n")
		}
	}
	return b.String()
}

func gitPath(name string) string {
	if decoded, err := strconv.Unquote(name); err == nil {
		return decoded
	}
	return name
}

func splitDiffGit(line string) (string, string) {
	rest := strings.TrimPrefix(line, "diff --git ")
	// Mode-only changes and binary patches do not have --- / +++ lines.
	// Find the matching pair even when a path contains spaces or " b/".
	for i := 0; i < len(rest); i++ {
		if !strings.HasPrefix(rest[i:], " b/") && !strings.HasPrefix(rest[i:], " \"b/") {
			continue
		}
		a := strings.TrimPrefix(gitPath(rest[:i]), "a/")
		b := strings.TrimPrefix(gitPath(rest[i+1:]), "b/")
		if a == b {
			return a, b
		}
	}
	// Renames have explicit rename from / to records below the header.
	return "", ""
}

// parseHunkHeader llegeix "@@ -a,b +c,d @@ cua".
func parseHunkHeader(line string) (int, int, string) {
	head := line
	if i := strings.Index(line[2:], "@@"); i >= 0 {
		head = line[:i+4]
	}
	oldStart, newStart := 1, 1
	fields := strings.Fields(strings.Trim(head, "@ "))
	for _, f := range fields {
		num := func(s string) int {
			if i := strings.Index(s, ","); i >= 0 {
				s = s[:i]
			}
			n, _ := strconv.Atoi(s)
			if n == 0 {
				n = 1
			}
			return n
		}
		if strings.HasPrefix(f, "-") {
			oldStart = num(f[1:])
		}
		if strings.HasPrefix(f, "+") {
			newStart = num(f[1:])
		}
	}
	return oldStart, newStart, line
}

// GitApplyReverse reverteix un pegat (un hunk solt inclòs) sobre el
// working tree. És el "descarta aquest canvi" de la pestanya Canvis.
func GitApplyReverse(dir, patch string) error {
	if strings.TrimSpace(patch) == "" {
		return fmt.Errorf("pegat buit")
	}
	args := []string{}
	if patchTargetIsLF(dir, patch) {
		// Amb core.autocrlf=true (el que ve de sèrie al Git de Windows) git
		// reescriu tot el fitxer amb CRLF encara que el hunk només en toqui
		// una línia: descartar un canvi et deixava el fitxer sencer modificat.
		// Si ara mateix és LF pur, apaguem el filtre i només canvien les
		// línies del pegat.
		args = append(args, "-c", "core.autocrlf=false", "-c", "core.eol=lf")
	}
	args = append(args, "apply", "-R", "--unidiff-zero", "--whitespace=nowarn")
	if _, prefix, ok := gitRepoOf(dir); ok && prefix != "" {
		// git apply llegeix els camins des de l'arrel del repo, no des de dir.
		args = append(args, "--directory="+prefix)
	}
	args = append(args, "-")
	ctx, cancel := context.WithTimeout(context.Background(), GitTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.WaitDelay = time.Second
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(patch)
	var errb bytes.Buffer
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(errb.String())
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("no s'ha pogut descartar: %s", msg)
	}
	return nil
}

// patchTargetIsLF diu si el fitxer que toca el pegat existeix i avui no té cap
// CRLF. Només llavors val la pena desactivar el filtre de finals de línia:
// si el fitxer ja és CRLF, el pegat (que git diff emet normalitzat a LF) s'hi
// ha d'aplicar amb el filtre posat o no hi encaixaria cap línia de context.
func patchTargetIsLF(dir, patch string) bool {
	rel := ""
	for _, line := range strings.Split(patch, "\n") {
		if strings.HasPrefix(line, "+++ b/") {
			rel = strings.TrimSuffix(strings.TrimPrefix(line, "+++ b/"), "\r")
			break
		}
	}
	if rel == "" || rel == "/dev/null" {
		return false
	}
	raw, err := readLimited(filepath.Join(dir, filepath.FromSlash(rel)), MaxCaptureBytes)
	if err != nil {
		return false
	}
	return !bytes.Contains(raw, []byte("\r\n"))
}

// GitStatusShort retorna `git status --short` (buit si no hi ha repo).
// La UI l'usa per posar la marca d'estat a cada fitxer de l'arbre.
func GitStatusShort(dir string) string {
	out, err := gitOut(dir, "status", "--short")
	if err != nil {
		return ""
	}
	return out
}
