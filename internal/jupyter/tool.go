package jupyter

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

// Request són els arguments de l'eina notebook.
type Request struct {
	Op       string   `json:"op"`
	Path     string   `json:"path"`
	ID       string   `json:"id"`
	IDs      []string `json:"ids"`
	All      bool     `json:"all"`
	After    string   `json:"after"`
	Source   *string  `json:"source"`
	CellType string   `json:"cell_type"`
	Run      bool     `json:"run"`
	Restart  bool     `json:"restart"`
	Timeout  int      `json:"timeout"`
}

// Hooks connecten l'eina amb el journal (/rewind) i la guarda de lectura del
// Gregal sense que aquest paquet depengui d'internal/tools.
type Hooks struct {
	// Project és l'arrel del Jupyter Server que s'engega.
	Project string
	// GuardWrite falla si el fitxer existeix i el model no el té al dia.
	GuardWrite func(path string) error
	// Write escriu el fitxer passant pel journal.
	Write func(path string, data []byte) error
	// Known marca que el model coneix el contingut actual del fitxer.
	Known func(path string)
}

// Reply és el que torna l'eina: text per al model i figures a adjuntar.
type Reply struct {
	Text   string
	Images []Image
}

// Temps per cel·la: per defecte i màxim.
const (
	DefaultTimeout = 120 * time.Second
	MaxTimeout     = 15 * time.Minute
)

var pathLocks sync.Map // camí → *sync.Mutex: dues execucions no s'encavalquen

func lockPath(p string) func() {
	mu, _ := pathLocks.LoadOrStore(strings.ToLower(p), &sync.Mutex{})
	mu.(*sync.Mutex).Lock()
	return mu.(*sync.Mutex).Unlock
}

// Run executa una operació de l'eina notebook.
func (m *Manager) Run(ctx context.Context, req Request, h Hooks) (Reply, error) {
	if strings.TrimSpace(req.Path) == "" {
		return Reply{}, errors.New("notebook: path is required")
	}
	if !strings.EqualFold(pathExt(req.Path), ".ipynb") {
		return Reply{}, fmt.Errorf("notebook: %s is not a .ipynb file", req.Path)
	}
	unlock := lockPath(req.Path)
	defer unlock()
	switch req.Op {
	case "read":
		nb, _, err := load(req.Path, false)
		if err != nil {
			return Reply{}, err
		}
		text, imgs := Summary(nb)
		h.Known(req.Path)
		return Reply{Text: req.Path + ": " + text, Images: imgs}, nil
	case "add", "replace", "delete":
		return m.edit(ctx, req, h)
	case "run":
		return m.runCells(ctx, req, h)
	case "restart":
		return m.restart(ctx, req, h)
	case "server":
		return m.serverInfo(ctx, req, h)
	}
	return Reply{}, fmt.Errorf("notebook: unknown op %q (read, add, replace, delete, run, restart, server)", req.Op)
}

func (m *Manager) runCells(ctx context.Context, req Request, h Hooks) (Reply, error) {
	nb, orig, err := load(req.Path, false)
	if err != nil {
		return Reply{}, err
	}
	if err := h.GuardWrite(req.Path); err != nil {
		return Reply{}, err
	}
	ids := req.IDs
	if req.ID != "" {
		ids = append([]string{req.ID}, ids...)
	}
	if req.All {
		ids = nil
		for _, c := range nb.Cells {
			ids = append(ids, c.ID)
		}
	}
	if len(ids) == 0 {
		return Reply{}, errors.New("notebook run: give ids, or all: true to run every cell in order")
	}
	return m.execute(ctx, req, h, nb, orig, ids, "")
}

func (m *Manager) restart(ctx context.Context, req Request, h Hooks) (Reply, error) {
	nb, _, err := load(req.Path, false)
	if err != nil {
		return Reply{}, err
	}
	conn, err := m.For(ctx, h.Project, req.Path)
	if err != nil {
		return Reply{}, err
	}
	s, err := conn.Client.Session(ctx, conn.Rel, nb.KernelName())
	if err != nil {
		return Reply{}, err
	}
	if err := conn.Client.Restart(ctx, s.Kernel.ID); err != nil {
		return Reply{}, err
	}
	return Reply{Text: "kernel restarted: every variable is gone; run the cells again from the top"}, nil
}

func (m *Manager) serverInfo(ctx context.Context, req Request, h Hooks) (Reply, error) {
	conn, err := m.For(ctx, h.Project, req.Path)
	if err != nil {
		return Reply{}, err
	}
	text := "Jupyter server: " + conn.URL + "\n"
	if conn.Info != "" {
		text += "To share this kernel from VS Code: Select Kernel → Existing Jupyter Server, and paste the URL with its token from " + conn.Info + " (the token is not shown here on purpose). Then pick the kernel of " + conn.Rel + ".\n"
	} else {
		text += "This is the server from jupyter.url; VS Code can connect to it the same way.\n"
	}
	return Reply{Text: text}, nil
}

func (m *Manager) edit(ctx context.Context, req Request, h Hooks) (Reply, error) {
	nb, orig, err := load(req.Path, req.Op == "add")
	if err != nil {
		return Reply{}, err
	}
	if err := h.GuardWrite(req.Path); err != nil {
		return Reply{}, err
	}
	c, what, err := applyEdit(nb, req, orig == nil)
	if err != nil {
		return Reply{}, err
	}
	if req.Run && c != nil && c.Type == CellCode {
		return m.execute(ctx, req, h, nb, orig, []string{c.ID}, what+"; ")
	}
	if err := save(req.Path, nb, h); err != nil {
		return Reply{}, err
	}
	return Reply{Text: what + " in " + req.Path}, nil
}

// applyEdit fa add, replace o delete al notebook en memòria i diu què ha
// fet. created: el fitxer encara no existia.
func applyEdit(nb *Notebook, req Request, created bool) (*Cell, string, error) {
	switch req.Op {
	case "add":
		if req.Source == nil {
			return nil, "", errors.New("notebook add: source is required")
		}
		c, err := nb.Insert(req.After, req.CellType, *req.Source)
		if err != nil {
			return nil, "", err
		}
		if created {
			return c, "created the notebook with [" + c.ID + "]", nil
		}
		return c, "added [" + c.ID + "]", nil
	case "replace":
		if req.ID == "" || req.Source == nil {
			return nil, "", errors.New("notebook replace: id and source are required")
		}
		c, err := nb.Replace(req.ID, req.CellType, *req.Source)
		return c, "replaced [" + req.ID + "]", err
	}
	if req.ID == "" {
		return nil, "", errors.New("notebook delete: id is required")
	}
	return nil, "deleted [" + req.ID + "]", nb.Delete(req.ID)
}

func cellTimeout(seconds int) time.Duration {
	if seconds <= 0 {
		return DefaultTimeout
	}
	if t := time.Duration(seconds) * time.Second; t < MaxTimeout {
		return t
	}
	return MaxTimeout
}

// execute executa les cel·les ids en ordre, desa els outputs al notebook i
// en torna el resum. Una cel·la que falla atura les següents, com «Run All».
func (m *Manager) execute(ctx context.Context, req Request, h Hooks, nb *Notebook, orig []byte, ids []string, prefix string) (Reply, error) {
	for _, id := range ids {
		if _, err := nb.Cell(id); err != nil {
			return Reply{}, err
		}
	}
	// Desa abans les edicions (add/replace amb run): si el kernel no
	// arrenca, el codi nou no es perd.
	if prefix != "" {
		if err := save(req.Path, nb, h); err != nil {
			return Reply{}, err
		}
		orig, _ = os.ReadFile(req.Path)
	}
	k, err := m.kernelFor(ctx, req, h, nb)
	if err != nil {
		return Reply{}, err
	}
	defer func() { _ = k.Close() }()
	if req.Restart {
		prefix += "kernel restarted; "
	}
	run := runCells(ctx, k, nb, ids, cellTimeout(req.Timeout))
	if err := saveMerged(req.Path, nb, orig, run.ran, h); err != nil {
		return Reply{}, err
	}
	return Reply{Text: strings.TrimSpace(prefix + run.text), Images: lastImages(run.imgs)}, ctx.Err()
}

// kernelFor connecta amb el kernel del notebook (i el reinicia si cal).
func (m *Manager) kernelFor(ctx context.Context, req Request, h Hooks, nb *Notebook) (*Kernel, error) {
	conn, err := m.For(ctx, h.Project, req.Path)
	if err != nil {
		return nil, err
	}
	s, err := conn.Client.Session(ctx, conn.Rel, nb.KernelName())
	if err != nil {
		return nil, err
	}
	if req.Restart {
		if err := conn.Client.Restart(ctx, s.Kernel.ID); err != nil {
			return nil, err
		}
	}
	return conn.Client.Connect(ctx, s.Kernel.ID)
}

type cellsRun struct {
	text string
	imgs []Image
	ran  map[string]bool
}

func runCells(ctx context.Context, k *Kernel, nb *Notebook, ids []string, timeout time.Duration) cellsRun {
	var b strings.Builder
	out := cellsRun{ran: map[string]bool{}}
	var stopErr error
	for i, id := range ids {
		c, _ := nb.Cell(id)
		if c.Type != CellCode {
			continue
		}
		if strings.TrimSpace(c.Source) == "" {
			c.Outputs, c.ExecCount = nil, nil
			continue
		}
		r, err := k.Execute(ctx, c.Source, timeout)
		c.Outputs, c.ExecCount = r.Outputs, r.ExecCount
		out.ran[id] = true
		text, im := CellSummary(c, false)
		b.WriteString(text)
		out.imgs = append(out.imgs, im...)
		if err == nil && r.Status == "ok" {
			continue
		}
		stopErr = err
		if r.Status == "timeout" && err == nil {
			fmt.Fprintf(&b, "[timeout] interrupted after %s; pass a larger timeout (seconds, up to %d) or make the cell faster\n", timeout, int(MaxTimeout.Seconds()))
		}
		if i+1 < len(ids) {
			fmt.Fprintf(&b, "\nstopped: %d later cell(s) were not run because [%s] did not finish ok\n", len(ids)-i-1, id)
		}
		break
	}
	if stopErr != nil && ctx.Err() == nil {
		b.WriteString("\n" + stopErr.Error() + "\n")
	}
	if len(out.ran) == 0 && stopErr == nil {
		b.WriteString("no code cells to run\n")
	}
	out.text = b.String()
	return out
}

// load llegeix el notebook. Amb create, un fitxer que no existeix és un
// notebook nou (orig nil).
func load(path string, create bool) (*Notebook, []byte, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) && create {
		return New(), nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	nb, err := Parse(raw)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", path, err)
	}
	return nb, raw, nil
}

func save(path string, nb *Notebook, h Hooks) error {
	raw, err := nb.Marshal()
	if err != nil {
		return err
	}
	if err := h.Write(path, raw); err != nil {
		return err
	}
	h.Known(path)
	return nil
}

// saveMerged desa els outputs. Si mentre s'executava algú ha desat el
// fitxer (VS Code), no se'l trepitja: els outputs nous van a les cel·les
// del fitxer actual que tenen el mateix id i el mateix codi.
func saveMerged(path string, nb *Notebook, orig []byte, ran map[string]bool, h Hooks) error {
	now, err := os.ReadFile(path)
	if err != nil || orig == nil || bytes.Equal(now, orig) {
		return save(path, nb, h)
	}
	fresh, err := Parse(now)
	if err != nil {
		return fmt.Errorf("%s changed while the cells ran and can no longer be read (%v); the outputs were not saved", path, err)
	}
	for id := range ran {
		mine, _ := nb.Cell(id)
		theirs, err := fresh.Cell(id)
		if err != nil || theirs.Source != mine.Source {
			continue
		}
		theirs.Outputs, theirs.ExecCount = mine.Outputs, mine.ExecCount
	}
	return save(path, fresh, h)
}

func pathExt(p string) string {
	i := strings.LastIndexByte(p, '.')
	if i < 0 || strings.ContainsAny(p[i:], `/\`) {
		return ""
	}
	return p[i:]
}

// DescribeForRead és el que l'eina read torna d'un .ipynb: el resum en
// comptes del JSON amb les figures en base64.
func DescribeForRead(path string) (string, []Image, error) {
	nb, _, err := load(path, false)
	if err != nil {
		return "", nil, err
	}
	text, imgs := Summary(nb)
	return path + " (Jupyter notebook; edit and run it with the notebook tool): " + text, imgs, nil
}
