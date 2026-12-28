// Command gregal-skill-pack migrates a reviewed local Hermes skill tree into
// one existing wind. It never runs imported code or edits local procedures.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"gregal/internal/skillimport"
	"gregal/internal/skills"
)

var safeName = regexp.MustCompile("^[a-z0-9][a-z0-9_-]{0,159}$")
var allowed = map[string]bool{"references": true, "templates": true, "scripts": true, "tests": true, "workflows": true, "assets": true, "LICENSE": true, "README.md": true, "DESCRIPTION.md": true, "PORT_NOTES.md": true}

func main() {
	from := flag.String("from", "", "reviewed Hermes profile directory")
	to := flag.String("to", "", "existing wind-skills/<wind> directory")
	apply := flag.Bool("apply", false, "install new documents and missing resources")
	flag.Parse()
	if err := run(*from, *to, *apply); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

type entry struct {
	doc             skills.Skill
	text, resources []byte
}

func run(src, dst string, apply bool) error {
	if !filepath.IsAbs(src) || !filepath.IsAbs(dst) || filepath.Base(filepath.Dir(dst)) != "wind-skills" {
		return errors.New("absolute profile and wind-skills/<wind> required")
	}
	target, err := os.OpenRoot(dst)
	if err != nil {
		return err
	}
	defer target.Close()
	all, err := skillimport.Discover(src)
	if err != nil {
		return err
	}
	var plan []entry
	seen := map[string]bool{}
	files, existing, conflicts, total := 0, 0, 0, 0
	for _, item := range all {
		if item.State == "archived" {
			continue
		}
		name := item.Name
		if !safeName.MatchString(name) || seen[name] {
			return fmt.Errorf("invalid or duplicate skill %q", name)
		}
		seen[name] = true
		body, refs, err := collect(item)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		doc, ok := skills.ParseNamed(body, "", name)
		if !ok || doc.Nom != name || strings.ContainsAny(doc.Descripcio, "\r\n") || len(doc.Descripcio) > 4096 {
			return fmt.Errorf("invalid skill %s", name)
		}
		text := []byte("---\nname: " + name + "\ndescription: " + doc.Descripcio + "\n---\n" + doc.Cos + "\n")
		if len(text) > 256<<10 {
			return fmt.Errorf("oversized skill %s", name)
		}
		doc.Font = filepath.Join(dst, name+".md")
		if old, ok := skills.Per(name, dst); ok && filepath.IsAbs(old.Font) {
			if old.Font != doc.Font || old.Cos != doc.Cos || old.Descripcio != doc.Descripcio {
				conflicts++
				continue
			}
			existing++
			text = nil
		} else if _, err := target.Lstat(name + ".md"); !os.IsNotExist(err) {
			return fmt.Errorf("occupied destination %s", name)
		}
		data, err := json.Marshal(refs)
		if err != nil {
			return err
		}
		total += len(data) + len(text)
		if len(data) > 8<<20 || total > 64<<20 {
			return errors.New("resource budget exceeded")
		}
		if saved, err := target.ReadFile(skills.BundlePath(doc)); err == nil {
			if !bytes.Equal(saved, data) {
				conflicts++
				continue
			}
			data = nil
		} else if !os.IsNotExist(err) {
			return err
		}
		plan = append(plan, entry{doc, text, data})
		files += len(refs)
	}
	fmt.Printf("active=%d accepted=%d existing=%d conflicts=%d resources=%d apply=%t\n", len(seen), len(plan), existing, conflicts, files, apply)
	if !apply {
		return nil
	}
	if err := target.MkdirAll(".hermes-resources", 0700); err != nil {
		return err
	}
	if info, err := target.Lstat(".hermes-resources"); err != nil || !info.IsDir() {
		return errors.New("unsafe resource directory")
	}
	return install(target, plan)
}

func install(root *os.Root, plan []entry) (err error) {
	var added []string
	defer func() {
		if err != nil {
			for _, name := range added {
				_ = root.Remove(name)
			}
		}
	}()
	for _, e := range plan {
		for _, part := range []struct {
			name string
			data []byte
		}{{skills.BundlePath(e.doc), e.resources}, {e.doc.Nom + ".md", e.text}} {
			if part.data == nil {
				continue
			}
			f, err := root.OpenFile(part.name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if err != nil {
				return err
			}
			added = append(added, part.name)
			_, writeErr := f.Write(part.data)
			if err := errors.Join(writeErr, f.Close()); err != nil {
				return err
			}
		}
	}
	for _, e := range plan {
		current, ok := skills.Per(e.doc.Nom, root.Name())
		if !ok || current.Cos != e.doc.Cos || current.Font != e.doc.Font || skills.BundleFor(current) == nil {
			return fmt.Errorf("validation failed for %s", e.doc.Nom)
		}
	}
	return nil
}

func collect(item skillimport.Found) (string, skills.HermesBundle, error) {
	root, err := os.OpenRoot(item.Dir)
	if err != nil {
		return "", nil, err
	}
	defer root.Close()
	refs := skills.HermesBundle{}
	body := ""
	size := 0
	err = fs.WalkDir(root.FS(), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == "." {
			return nil
		}
		first, _, _ := strings.Cut(path, "/")
		if strings.HasPrefix(d.Name(), ".") || (!allowed[first] && path != "SKILL.md") {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() || strings.ContainsAny(path, "\\\n\r") || len(path) > 512 {
			return fmt.Errorf("invalid reference %q", path)
		}
		f, err := root.Open(filepath.FromSlash(path))
		if err != nil {
			return err
		}
		defer f.Close()
		raw, err := io.ReadAll(io.LimitReader(f, (256<<10)+1))
		if err != nil {
			return err
		}
		if len(raw) > 256<<10 {
			return fmt.Errorf("oversized reference %s", path)
		}
		if strings.HasSuffix(path, ".pdf") {
			cmd := exec.Command("pdftotext", "-", "-")
			cmd.Stdin = bytes.NewReader(raw)
			raw, err = cmd.Output()
			if err != nil {
				return fmt.Errorf("extract PDF: %w", err)
			}
			raw = append([]byte("[PDF text only]\n"), raw...)
		}
		size += len(raw)
		if size > 8<<20 || len(raw) > 256<<10 || !utf8.Valid(raw) || bytes.IndexByte(raw, 0) >= 0 {
			return fmt.Errorf("invalid text or size %s", path)
		}
		if path == "SKILL.md" {
			body = string(raw)
		} else {
			refs[path] = string(raw)
		}
		return nil
	})
	return body, refs, err
}
