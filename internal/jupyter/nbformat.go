// Package jupyter fa servir notebooks .ipynb i kernels de Jupyter: llegeix i
// escriu el format nbformat v4 sense perdre res que no toca, parla amb un
// Jupyter Server per REST i websocket (sense ZMQ) i resumeix els outputs per
// al model.
//
// El kernel és el del Jupyter Server, no un de propi: VS Code o JupyterLab es
// poden connectar al mateix servidor i, per a un mateix fitxer, comparteixen
// el kernel (POST /api/sessions amb el camí del notebook).
//
// Aquest paquet no importa internal/tools: l'eina «read» l'ha de poder fer
// servir per resumir un .ipynb, i el journal i la guarda de lectura els
// connecta qui crida (internal/agent).
package jupyter

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Notebook és un .ipynb en memòria. Tot el que no són les cel·les es
// conserva tal com era (metadades, versions, claus desconegudes).
type Notebook struct {
	top   map[string]json.RawMessage
	Cells []*Cell
}

// Cell és una cel·la. Els camps que el Gregal no toca (metadata,
// attachments, claus d'extensions) es conserven a fields.
type Cell struct {
	fields    map[string]json.RawMessage
	ID        string
	Type      string // code, markdown o raw
	Source    string
	Outputs   []json.RawMessage
	ExecCount *int
}

// Tipus de cel·la vàlids.
const (
	CellCode     = "code"
	CellMarkdown = "markdown"
	CellRaw      = "raw"
)

// ErrFormat és un fitxer que no és un notebook nbformat 4.
var ErrFormat = errors.New("not a Jupyter notebook (nbformat 4)")

// New és un notebook buit de Python amb el kernel python3.
func New() *Notebook {
	meta := map[string]any{
		"kernelspec": map[string]any{
			"display_name": "Python 3 (ipykernel)",
			"language":     "python",
			"name":         "python3",
		},
		"language_info": map[string]any{"name": "python"},
	}
	raw, _ := json.Marshal(meta)
	return &Notebook{top: map[string]json.RawMessage{
		"metadata":       raw,
		"nbformat":       json.RawMessage("4"),
		"nbformat_minor": json.RawMessage("5"),
	}}
}

// Parse llegeix un .ipynb. Les cel·les sense id en reben un de determinista
// (c1, c2… per posició, sense repetir cap id existent): el model les pot
// anomenar i, si el fitxer s'escriu, queden desades amb aquest mateix id.
func Parse(raw []byte) (*Notebook, error) {
	var top map[string]json.RawMessage
	if err := json.Unmarshal(raw, &top); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrFormat, err)
	}
	var major int
	if err := json.Unmarshal(top["nbformat"], &major); err != nil || major != 4 {
		return nil, ErrFormat
	}
	var cells []map[string]json.RawMessage
	if c, ok := top["cells"]; ok {
		if err := json.Unmarshal(c, &cells); err != nil {
			return nil, fmt.Errorf("%w: cells: %v", ErrFormat, err)
		}
	}
	delete(top, "cells")
	nb := &Notebook{top: top}
	for i, f := range cells {
		c := &Cell{fields: f}
		_ = json.Unmarshal(f["id"], &c.ID)
		_ = json.Unmarshal(f["cell_type"], &c.Type)
		if c.Type == "" {
			return nil, fmt.Errorf("%w: cell %d has no cell_type", ErrFormat, i+1)
		}
		src, err := multiline(f["source"])
		if err != nil {
			return nil, fmt.Errorf("%w: cell %d source: %v", ErrFormat, i+1, err)
		}
		c.Source = src
		if o, ok := f["outputs"]; ok {
			_ = json.Unmarshal(o, &c.Outputs)
		}
		if e, ok := f["execution_count"]; ok {
			var n *int
			if json.Unmarshal(e, &n) == nil {
				c.ExecCount = n
			}
		}
		for _, k := range []string{"id", "cell_type", "source", "outputs", "execution_count"} {
			delete(f, k)
		}
		nb.Cells = append(nb.Cells, c)
	}
	nb.ensureIDs()
	return nb, nil
}

func (nb *Notebook) ensureIDs() {
	used := map[string]bool{}
	for _, c := range nb.Cells {
		if c.ID != "" {
			used[c.ID] = true
		}
	}
	n := 0
	for i, c := range nb.Cells {
		if c.ID != "" {
			continue
		}
		id := fmt.Sprintf("c%d", i+1)
		for used[id] {
			n++
			id = fmt.Sprintf("c%d-%d", i+1, n)
		}
		used[id] = true
		c.ID = id
	}
}

// multiline llegeix un camp de text multilínia de nbformat: una cadena o una
// llista de línies.
func multiline(raw json.RawMessage) (string, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return "", nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s, nil
	}
	var parts []string
	if err := json.Unmarshal(raw, &parts); err != nil {
		return "", err
	}
	return strings.Join(parts, ""), nil
}

// splitLines és el format que escriu Jupyter: una entrada per línia amb el
// seu salt, l'última sense si no n'hi ha.
func splitLines(s string) []string {
	out := []string{}
	for s != "" {
		i := strings.IndexByte(s, '\n')
		if i < 0 {
			out = append(out, s)
			break
		}
		out = append(out, s[:i+1])
		s = s[i+1:]
	}
	return out
}

// Marshal escriu el notebook com ho fa Jupyter: claus ordenades, sagnat d'un
// espai, sense escapar HTML ni no-ASCII i amb un salt de línia final. Un
// fitxer desat per Jupyter i llegit aquí torna igual si no s'ha tocat res.
func (nb *Notebook) Marshal() ([]byte, error) {
	top := make(map[string]json.RawMessage, len(nb.top)+1)
	for k, v := range nb.top {
		top[k] = v
	}
	var minor int
	_ = json.Unmarshal(top["nbformat_minor"], &minor)
	if minor < 5 && len(nb.Cells) > 0 {
		// Els ids de cel·la són de nbformat 4.5.
		top["nbformat_minor"] = json.RawMessage("5")
	}
	cells := make([]map[string]json.RawMessage, 0, len(nb.Cells))
	for _, c := range nb.Cells {
		m := make(map[string]json.RawMessage, len(c.fields)+5)
		for k, v := range c.fields {
			m[k] = v
		}
		if _, ok := m["metadata"]; !ok {
			m["metadata"] = json.RawMessage("{}")
		}
		m["id"] = mustJSON(c.ID)
		m["cell_type"] = mustJSON(c.Type)
		m["source"] = mustJSON(splitLines(c.Source))
		if c.Type == CellCode {
			outs := c.Outputs
			if outs == nil {
				outs = []json.RawMessage{}
			}
			m["outputs"] = mustJSON(outs)
			m["execution_count"] = mustJSON(c.ExecCount)
		}
		cells = append(cells, m)
	}
	top["cells"] = mustJSON(cells)
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	if err := enc.Encode(top); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func mustJSON(v any) json.RawMessage {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		panic(err) // només hi arriben tipus que sempre es poden codificar
	}
	return bytes.TrimRight(buf.Bytes(), "\n")
}

// Index és la posició de la cel·la amb aquest id, o -1.
func (nb *Notebook) Index(id string) int {
	for i, c := range nb.Cells {
		if c.ID == id {
			return i
		}
	}
	return -1
}

// Cell és la cel·la amb aquest id.
func (nb *Notebook) Cell(id string) (*Cell, error) {
	if i := nb.Index(id); i >= 0 {
		return nb.Cells[i], nil
	}
	return nil, fmt.Errorf("cell %q not found; read the notebook again to see the cell ids", id)
}

// Insert afegeix una cel·la. after és l'id de la cel·la anterior; "" vol dir
// al final i "start" al principi. Retorna la cel·la nova.
func (nb *Notebook) Insert(after, cellType, source string) (*Cell, error) {
	if cellType == "" {
		cellType = CellCode
	}
	if !validType(cellType) {
		return nil, fmt.Errorf("cell_type %q: use code, markdown or raw", cellType)
	}
	c := &Cell{fields: map[string]json.RawMessage{}, ID: nb.newID(), Type: cellType, Source: source}
	pos := len(nb.Cells)
	switch after {
	case "":
	case "start":
		pos = 0
	default:
		i := nb.Index(after)
		if i < 0 {
			return nil, fmt.Errorf("after: cell %q not found; read the notebook again to see the cell ids", after)
		}
		pos = i + 1
	}
	nb.Cells = append(nb.Cells, nil)
	copy(nb.Cells[pos+1:], nb.Cells[pos:])
	nb.Cells[pos] = c
	return c, nil
}

// Replace canvia el text (i opcionalment el tipus) d'una cel·la. Els outputs
// d'una cel·la de codi es buiden: ja no corresponen al codi nou.
func (nb *Notebook) Replace(id, cellType, source string) (*Cell, error) {
	c, err := nb.Cell(id)
	if err != nil {
		return nil, err
	}
	if cellType != "" && cellType != c.Type {
		if !validType(cellType) {
			return nil, fmt.Errorf("cell_type %q: use code, markdown or raw", cellType)
		}
		c.Type = cellType
	}
	c.Source = source
	c.Outputs = nil
	c.ExecCount = nil
	return c, nil
}

// Delete treu una cel·la.
func (nb *Notebook) Delete(id string) error {
	i := nb.Index(id)
	if i < 0 {
		_, err := nb.Cell(id)
		return err
	}
	nb.Cells = append(nb.Cells[:i], nb.Cells[i+1:]...)
	return nil
}

// KernelName és el kernel del notebook (metadata.kernelspec.name), o python3.
func (nb *Notebook) KernelName() string {
	var meta struct {
		Kernelspec struct {
			Name string `json:"name"`
		} `json:"kernelspec"`
	}
	_ = json.Unmarshal(nb.top["metadata"], &meta)
	if meta.Kernelspec.Name != "" {
		return meta.Kernelspec.Name
	}
	return "python3"
}

func (nb *Notebook) newID() string {
	for {
		var b [4]byte
		_, _ = rand.Read(b[:])
		id := hex.EncodeToString(b[:])
		if nb.Index(id) < 0 {
			return id
		}
	}
}

func validType(t string) bool { return t == CellCode || t == CellMarkdown || t == CellRaw }
