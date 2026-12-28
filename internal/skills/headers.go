package skills

import (
	"bufio"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

// HeadersIn returns the same names, titles, descriptions and sources as DeDir.
// A header contains no procedure text. Any document we decide to use is
// reopened under the original root and checked against the selected header.
func HeadersIn(dir string) []Skill { return documents(dir, true) }

// Headers resolves collisions in the same order as Cataleg, without reading
// whole documents from disk. Embedded guides are immutable and always local.
func Headers(dirs ...string) []Skill {
	cat := catalog(HeadersIn, dirs...)
	for i := range cat {
		cat[i].Cos = ""
	}
	return cat
}

// Keep folder precedence deterministic: flat files, then <name>/SKILL.md,
// then <category>/<name>/SKILL.md. Never walk hidden or linked directories.
// The root itself can be a symlink selected by the account owner.
func documents(dir string, headers bool) []Skill {
	if strings.TrimSpace(dir) == "" {
		return nil
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil
	}
	defer func() { _ = root.Close() }()
	cat := scanDocuments(root.FS(), dir, headers)
	if filepath.Base(filepath.Dir(dir)) == "wind-skills" {
		terms := windTerms(root)
		for i := range cat {
			cat[i].SearchTerms = terms[cat[i].Nom]
		}
	}
	return cat
}
func scanDocuments(files fs.FS, dir string, headers bool) []Skill {
	var out []Skill
	dirs := []string{"."}
	for depth := 0; depth <= 2 && len(dirs) > 0; depth++ {
		var next []string
		for _, sub := range dirs {
			entries, _ := fs.ReadDir(files, sub)
			for _, e := range entries {
				name := e.Name()
				rel := filepath.ToSlash(filepath.Join(sub, name))
				if e.IsDir() && !strings.HasPrefix(name, ".") && depth < 2 {
					next = append(next, rel)
					continue
				}
				if !e.Type().IsRegular() || (depth == 0 && !strings.HasSuffix(name, ".md")) || (depth != 0 && name != "SKILL.md") {
					continue
				}
				font := filepath.Join(dir, filepath.FromSlash(rel))
				if s, ok := readDocument(files, rel, font, depth != 0, headers, 0); ok {
					out = append(out, s)
				}
			}
		}
		dirs = next
	}
	return out
}

func readDocument(files fs.FS, rel, font string, folder, header bool, limit int64) (Skill, bool) {
	var name string
	if folder {
		name = filepath.Base(filepath.Dir(font))
	}
	var s Skill
	var ok bool
	if !header && limit == 0 {
		raw, err := fs.ReadFile(files, rel)
		if err != nil {
			return Skill{}, false
		}
		s, ok = ParseNamed(string(raw), font, name)
	} else {
		file, err := files.Open(rel)
		if err != nil {
			return Skill{}, false
		}
		defer func() { _ = file.Close() }()
		if header {
			s, ok = readHeader(file, font, name)
		} else {
			raw, err := io.ReadAll(io.LimitReader(file, limit+1))
			if err != nil || int64(len(raw)) > limit {
				return Skill{}, false
			}
			s, ok = ParseNamed(string(raw), font, name)
		}
	}
	if folder {
		s.Dir = filepath.Dir(font)
	}
	return s, ok
}

// The common case takes one small read even if the body is megabytes.
// Validate that a body exists without retaining it or splitting its lines.
// Put a ceiling on malformed front matter and handle CRLF and folded fields.
func readHeader(r io.Reader, font, name string) (Skill, bool) {
	reader := bufio.NewReaderSize(io.LimitReader(r, 64<<10), 512)
	var header strings.Builder
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return Skill{}, false
		}
		marker := strings.TrimRight(line, " \t\r\n") == "---"
		if header.Len() == 0 && !marker {
			return Skill{}, false
		}
		if header.Len() > 0 && marker {
			break
		}
		header.WriteString(line)
	}
	for {
		c, _, err := reader.ReadRune()
		if err != nil {
			return Skill{}, false
		}
		if !unicode.IsSpace(c) {
			break
		}
	}
	header.WriteString("---\nx")
	s, ok := ParseNamed(header.String(), font, name)
	s.Cos = ""
	return s, ok
}

// ReadFlat opens a known filename without scanning the rest of the library.
// An alias, a link or a document declaring a different name cannot stand in.
func ReadFlat(root *os.Root, name string, limit int64) (Skill, bool) {
	if name == "" || !filepath.IsLocal(name) || filepath.Base(name) != name || strings.ContainsAny(name, "/\\") {
		return Skill{}, false
	}
	rel := name + ".md"
	info, err := root.Lstat(rel)
	if err != nil || !info.Mode().IsRegular() || limit > 0 && info.Size() > limit {
		return Skill{}, false
	}
	sk, ok := readDocument(root.FS(), rel, filepath.Join(root.Name(), rel), false, false, limit)
	if !ok || sk.Nom != name {
		return Skill{}, false
	}
	return sk, true
}

// OpenHeader opens only this document. A renamed or relabelled document is
// never silently substituted after selection. Zero leaves the size unlimited.
func OpenHeader(dir string, header Skill, limit int64) (Skill, bool) {
	rel, err := filepath.Rel(dir, header.Font)
	if err != nil || !filepath.IsLocal(rel) {
		return Skill{}, false
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return Skill{}, false
	}
	defer func() { _ = root.Close() }()
	fi, err := root.Lstat(rel)
	if err != nil || !fi.Mode().IsRegular() || limit > 0 && fi.Size() > limit {
		return Skill{}, false
	}
	s, ok := readDocument(root.FS(), filepath.ToSlash(rel), header.Font, header.Dir != "", false, limit)
	if !ok || s.Nom != header.Nom || s.Titol != header.Titol || s.Descripcio != header.Descripcio || s.WrittenByAgent() != header.WrittenByAgent() {
		return Skill{}, false
	}
	return s, true
}

// FolderHeader reads the metadata of a discovered SKILL.md, including
// profiles with more than one level of category directories.
func FolderHeader(root *os.Root, rel string) (Skill, bool) {
	if !filepath.IsLocal(rel) || filepath.Base(rel) != "SKILL.md" {
		return Skill{}, false
	}
	info, err := root.Lstat(rel)
	if err != nil || !info.Mode().IsRegular() {
		return Skill{}, false
	}
	return readDocument(root.FS(), filepath.ToSlash(rel), filepath.Join(root.Name(), rel), true, true, 0)
}
