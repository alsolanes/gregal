package crida

import (
	"bufio"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Person és algú a qui es pot cridar amb @nom o @login de GitHub.
type Person struct {
	Name   string
	GitHub string
}

// mentionRe: una @ que no va enganxada a una lletra (no és un correu).
var mentionRe = regexp.MustCompile(`(?:^|[^A-Za-z0-9_.@-])@([A-Za-z0-9][A-Za-z0-9_-]{0,38})`)

// Mentioned torna les persones mencionades al text, sense repetir-les.
func Mentioned(text string, people []Person) []Person {
	var out []Person
	seen := map[string]bool{}
	for _, m := range mentionRe.FindAllStringSubmatch(text, -1) {
		handle := strings.ToLower(m[1])
		for _, p := range people {
			if seen[p.Name] {
				continue
			}
			if strings.EqualFold(p.Name, handle) || (p.GitHub != "" && strings.EqualFold(p.GitHub, handle)) {
				seen[p.Name] = true
				out = append(out, p)
			}
		}
	}
	return out
}

// CodeHit és una menció dins d'un comentari de codi.
type CodeHit struct {
	File   string // relatiu a l'arrel, amb «/»
	Line   int
	Person Person
	Text   string // la línia, retallada
}

var commentMarks = []string{"//", "#", "/*", "<!--", "--", ";", "*"}

// skipDirs no es recorren mai.
var skipDirs = map[string]bool{".git": true, "node_modules": true, "vendor": true, ".gregal": true, "dist": true, "build": true, ".kotlin": true, ".gradle": true}

// ScanCode busca mencions dins de comentaris («// TODO(@aleix): …») als
// fitxers de text del projecte. Com a molt maxHits resultats.
func ScanCode(root string, people []Person, maxHits int) ([]CodeHit, error) {
	if len(people) == 0 {
		return nil, nil
	}
	if maxHits <= 0 {
		maxHits = 200
	}
	var hits []CodeHit
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if path != root && (skipDirs[d.Name()] || strings.HasPrefix(d.Name(), ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if len(hits) >= maxHits {
			return filepath.SkipAll
		}
		info, err := d.Info()
		if err != nil || info.Size() > 1<<20 || !d.Type().IsRegular() {
			return nil
		}
		return scanFile(root, path, people, &hits, maxHits)
	})
	return hits, err
}

// scanFile afegeix a hits les mencions en comentaris d'un fitxer; torna
// filepath.SkipAll quan s'arriba a maxHits.
func scanFile(root, path string, people []Person, hits *[]CodeHit, maxHits int) error {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }()
	rel, _ := filepath.Rel(root, path)
	rel = filepath.ToSlash(rel)
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1<<20)
	n := 0
	for sc.Scan() {
		n++
		line := sc.Text()
		if strings.IndexByte(line, 0) >= 0 {
			return nil // binari
		}
		comment := commentStart(line)
		if comment < 0 {
			continue
		}
		for _, p := range Mentioned(line[comment:], people) {
			*hits = append(*hits, CodeHit{File: rel, Line: n, Person: p, Text: strings.TrimSpace(clip(line, 200))})
			if len(*hits) >= maxHits {
				return filepath.SkipAll
			}
		}
	}
	return nil
}

// commentStart torna on comença el comentari que precedeix la primera @ de
// la línia, o -1 si no n'hi ha.
func commentStart(line string) int {
	at := strings.IndexByte(line, '@')
	if at < 0 {
		return -1
	}
	comment := -1
	for _, mark := range commentMarks {
		if i := strings.Index(line, mark); i >= 0 && i < at && (comment < 0 || i < comment) {
			comment = i
		}
	}
	return comment
}

func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}
