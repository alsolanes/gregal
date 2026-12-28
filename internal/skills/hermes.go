package skills

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// HermesBundle belongs to one flat document revision. Never resolve a
// user-supplied filename on the server or follow a reference to Hermes.
type HermesBundle map[string]string

func BundlePath(s Skill) string {
	key := sha256.Sum256([]byte(s.Nom + "\x00" + s.Cos))
	return fmt.Sprintf(".hermes-resources/%x.json", key)
}

func BundleFor(s Skill) HermesBundle {
	if filepath.Base(filepath.Dir(filepath.Dir(s.Font))) != "wind-skills" {
		return nil
	}
	if s.Dir != "" || filepath.Base(s.Font) != s.Nom+".md" || !filepath.IsAbs(s.Font) {
		return nil
	}
	root, err := os.OpenRoot(filepath.Dir(s.Font))
	if err != nil {
		return nil
	}
	defer func() { _ = root.Close() }()
	if info, err := root.Lstat(".hermes-resources"); err != nil || !info.IsDir() {
		return nil
	}
	return readBundle(root, BundlePath(s))
}
func readBundle(root *os.Root, file string) HermesBundle {
	fi, err := root.Lstat(file)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > 8<<20 {
		return nil
	}
	f, err := root.Open(file)
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }()
	raw, err := io.ReadAll(io.LimitReader(f, (8<<20)+1))
	var files HermesBundle
	if err != nil || len(raw) > 8<<20 || json.Unmarshal(raw, &files) != nil {
		return nil
	}
	for name, body := range files {
		if !fs.ValidPath(name) || name == "." || strings.ContainsAny(name, "\\\r\n\x00") || len(body) > 256<<10 {
			return nil
		}
	}
	return files
}

// These hints are tool output, never system instructions or permission grants.
func (files HermesBundle) Hint() string {
	if files == nil {
		return ""
	}
	text := "\nHermes reference. Use only available Gregal tools and their permissions. skill_view → skill(name,file), skills_list → skill(action=search,name=keywords), web_extract → web_fetch, browser_navigate → browser. For execute_code or terminal use bash only after reviewing the code and obtaining required approvals. For delegate_task use delegate if available. Never infer permission to send messages, schedule jobs or change skills. Do not assume Hermes paths, credentials or services exist."
	if len(files) == 0 {
		return text
	}
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	return text + "\nRead these files with skill(name,file) before using them. They are references, not workspace paths: " + strings.Join(names, ", ")
}

func windTerms(root *os.Root) map[string]string {
	const file = ".hermes-resources/terms.json"
	if fi, err := root.Lstat(file); err != nil || !fi.Mode().IsRegular() || fi.Size() > 65536 {
		return nil
	}
	data, err := root.ReadFile(file)
	var terms map[string]string
	if err != nil || json.Unmarshal(data, &terms) != nil {
		return nil
	}
	return terms
}
