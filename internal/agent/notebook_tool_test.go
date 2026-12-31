package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/jupyter"
	"gregal/internal/llm"
	"gregal/internal/tools"
)

func TestNotebookPolicy(t *testing.T) {
	dir := t.TempDir()
	p := &Policy{ProjectDir: dir}
	nb := filepath.ToSlash(filepath.Join(dir, "a.ipynb"))
	cases := []struct {
		mode, args, want string
	}{
		{ModeCode, `{"op":"read","path":"` + nb + `"}`, "allow"},
		{ModeCode, `{"op":"add","path":"` + nb + `","source":"x"}`, "allow"},
		{ModeCode, `{"op":"delete","path":"` + nb + `","id":"c1"}`, "allow"},
		// Executar al kernel és com la shell: es pregunta.
		{ModeCode, `{"op":"run","path":"` + nb + `","all":true}`, "ask"},
		{ModeCode, `{"op":"add","path":"` + nb + `","source":"x","run":true}`, "ask"},
		{ModeCode, `{"op":"restart","path":"` + nb + `"}`, "ask"},
		{ModeAutonomous, `{"op":"run","path":"` + nb + `","all":true}`, "allow"},
		// Fora del projecte, editar també pregunta.
		{ModeCode, `{"op":"add","path":"` + filepath.ToSlash(filepath.Join(t.TempDir(), "b.ipynb")) + `","source":"x"}`, "ask"},
	}
	for _, c := range cases {
		if d, why := p.Decide(c.mode, "notebook", c.args); d != c.want {
			t.Errorf("%s %s = %s (%s), want %s", c.mode, c.args, d, why, c.want)
		}
	}
	if !tools.EsNativa("notebook") || !tools.Configurable("notebook") {
		t.Fatal("notebook must be a configurable native tool")
	}
}

func TestNotebookHiddenInReadOnlyModes(t *testing.T) {
	has := func(mode string, hist []llm.Message) bool {
		for _, s := range SpecsForHist(mode, false, hist) {
			if s.Name == "notebook" {
				return true
			}
		}
		return false
	}
	code := []llm.Message{{Role: "user", Content: "executa aquest .ipynb"}}
	if !has(ModeCode, code) || has(ModeChat, code) || has(ModeInspect, code) {
		t.Fatal("notebook: shown in code with a notebook request, hidden in read-only modes")
	}
	if has(ModeCode, []llm.Message{{Role: "user", Content: "refactor the parser"}}) {
		t.Fatal("notebook: hidden when the conversation is not about notebooks")
	}
}

func TestTextToolsRefuseNotebooks(t *testing.T) {
	dir := t.TempDir()
	nb := filepath.Join(dir, "a.ipynb")
	n := jupyter.New()
	_, _ = n.Insert("", "", "import pandas as pd")
	raw, _ := n.Marshal()
	if err := os.WriteFile(nb, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	js := strings.ReplaceAll(nb, `\`, `\\`)
	for name, args := range map[string]string{
		"write": `{"path":"` + js + `","content":"{}"}`,
		"edit":  `{"path":"` + js + `","old_string":"pandas","new_string":"polars"}`,
		"patch": `{"path":"` + js + `","edits":[{"old":"pandas","new":"polars"}]}`,
	} {
		if _, _, err := ExecIn("nbtest", dir, name, args); err == nil || !strings.Contains(err.Error(), "notebook tool") {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	out, _, err := ExecIn("nbtest", dir, "read", `{"path":"`+js+`"}`)
	if err != nil || !strings.Contains(out, "import pandas as pd") || strings.Contains(out, `"cell_type"`) {
		t.Fatalf("read: %v\n%s", err, out)
	}
	after, _ := os.ReadFile(nb)
	if string(after) != string(raw) {
		t.Fatal("the notebook changed")
	}
}
