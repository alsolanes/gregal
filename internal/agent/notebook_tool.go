package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"gregal/internal/jupyter"
	"gregal/internal/llm"
	"gregal/internal/sandbox"
	"gregal/internal/tools"
)

// L'eina notebook: crea, edita i executa notebooks .ipynb sobre el kernel
// d'un Jupyter Server (internal/jupyter). Executar al kernel és com executar
// a la shell: la política ho tracta així (notebookDecision).

var notebookSpec = llm.ToolSpec{
	Name: "notebook",
	Description: "Create, edit and run a Jupyter notebook (.ipynb) on a live kernel; never edit .ipynb with write/edit/patch. " +
		"Ops: read (cells/ids/trimmed outputs; figures attached), add (source, cell_type code|markdown|raw, after id or \"start\"; creates if missing), replace (id, source), delete (id), run (ids or all:true; restart:true restarts first), restart, server (VS Code URL). add/replace accept run:true; a failing cell stops later cells; timeout seconds per cell (default 120, max 900). " +
		"Use one idea per cell, check every figure, and run all with restart:true before claiming success. Keep the built-in matplotlib house style: do not set rcParams/sns/plt.style or hard-code hex/tab10; use C0, C1… in order and grey #9c9c9c for context; title figures with the finding and label axes/units. " +
		"With pyproject.toml it uses the project env (uv add <pkg>, then op restart); otherwise pandas/numpy/scipy/matplotlib are present and a missing package can be installed for the session with uv pip install --python <kernel python> <pkg> (say it will not last).",
	Parameters: map[string]any{"type": "object", "properties": map[string]any{
		"op":        map[string]any{"type": "string", "enum": []string{"read", "add", "replace", "delete", "run", "restart", "server"}},
		"path":      map[string]any{"type": "string"},
		"id":        map[string]any{"type": "string"},
		"ids":       map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
		"all":       map[string]any{"type": "boolean"},
		"after":     map[string]any{"type": "string"},
		"source":    map[string]any{"type": "string"},
		"cell_type": map[string]any{"type": "string", "enum": []string{"code", "markdown", "raw"}},
		"run":       map[string]any{"type": "boolean"},
		"restart":   map[string]any{"type": "boolean"},
		"timeout":   map[string]any{"type": "integer"},
	}, "required": []string{"op", "path"}},
}

// esNotebook diu si el camí és un .ipynb.
func esNotebook(path string) bool {
	return strings.EqualFold(filepath.Ext(strings.TrimSpace(path)), ".ipynb")
}

// errNotebookAmbText és la negativa de write/edit/patch sobre un .ipynb: el
// JSON editat a mà trenca notebooks (ids, outputs, base64).
func errNotebookAmbText(path string) error {
	return fmt.Errorf("%s is a Jupyter notebook: change it with the notebook tool (add, replace, delete), not as text", path)
}

// notebookOp és l'operació d'una crida i si executa codi al kernel.
func notebookOp(argsJSON string) (op string, runsCode bool) {
	var a struct {
		Op      string `json:"op"`
		Run     bool   `json:"run"`
		Restart bool   `json:"restart"`
	}
	_ = json.Unmarshal([]byte(argsJSON), &a)
	switch a.Op {
	case "read", "server", "delete":
		return a.Op, false
	case "add", "replace":
		return a.Op, a.Run
	}
	return a.Op, true // run, restart i el que no s'entengui
}

// notebookEditOnly diu si la crida només canvia el fitxer, sense executar.
func notebookEditOnly(argsJSON string) bool {
	op, runs := notebookOp(argsJSON)
	return !runs && (op == "add" || op == "replace" || op == "delete")
}

// notebookDecision és la base de la política: llegir passa, editar és com
// edit i executar és com una ordre de shell que no es pot classificar.
func (p *Policy) notebookDecision(argsJSON string) (string, string) {
	op, runs := notebookOp(argsJSON)
	switch {
	case op == "read" || op == "server":
		return "allow", ""
	case !runs:
		return "ask", p.motiuEscriptura("notebook", argsJSON)
	}
	return "ask", "notebook: runs code in the Jupyter kernel, like a shell command"
}

func execNotebook(ctx context.Context, seg *tools.Seguiment, dir, argsJSON string) (string, []string, error) {
	var req jupyter.Request
	if err := json.Unmarshal([]byte(argsJSON), &req); err != nil {
		return "", nil, err
	}
	if _, runs := notebookOp(argsJSON); runs || req.Op == "server" {
		// El kernel no corre dins del sandbox de la shell: si la persona l'ha
		// activat, executar codi al notebook se'l saltaria.
		if st := sandbox.Current(); st.Active || st.Refuses {
			return "", nil, errors.New("notebook: running cells is off while the shell sandbox is on (the Jupyter kernel would run outside it); edit the notebook, or run the analysis as a script with bash")
		}
	}
	project := dir
	if strings.TrimSpace(project) == "" {
		project = procDir()
	}
	h := jupyter.Hooks{
		Project:    project,
		GuardWrite: seg.GuardaEscriptura,
		Write: func(p string, data []byte) error {
			_, err := tools.Write(p, data)
			return err
		},
		Known: seg.Coneix,
	}
	r, err := jupyter.Shared().Run(ctx, req, h)
	return r.Text, notebookImages(r.Images), err
}

// notebookImages converteix les figures en data URLs per al model. Una
// figura que no es pot llegir es salta: el text ja diu que n'hi havia.
func notebookImages(in []jupyter.Image) []string {
	var out []string
	for _, im := range in {
		raw, err := im.Bytes()
		if err != nil {
			continue
		}
		u, err := tools.DataURLForBytes(raw, "figure of cell "+im.Cell)
		if err != nil {
			continue
		}
		out = append(out, u)
	}
	return out
}

// readNotebook és el que torna read d'un .ipynb: el resum, no el JSON.
func readNotebook(seg *tools.Seguiment, path string) (string, []string, error) {
	text, imgs, err := jupyter.DescribeForRead(path)
	if err != nil {
		return "", nil, err
	}
	seg.Coneix(path)
	return text, notebookImages(imgs), nil
}
