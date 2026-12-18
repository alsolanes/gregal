package jupyter

import (
	"encoding/json"
	"strings"
)

// wireMsg és un missatge del protocol de Jupyter tal com viatja pel
// websocket en JSON.
type wireMsg struct {
	Header       msgHeader       `json:"header"`
	ParentHeader msgHeader       `json:"parent_header"`
	Metadata     json.RawMessage `json:"metadata"`
	Content      json.RawMessage `json:"content"`
	Channel      string          `json:"channel"`
	Buffers      []any           `json:"buffers,omitempty"`
}

type msgHeader struct {
	MsgID    string `json:"msg_id,omitempty"`
	MsgType  string `json:"msg_type,omitempty"`
	Session  string `json:"session,omitempty"`
	Username string `json:"username,omitempty"`
	Date     string `json:"date,omitempty"`
	Version  string `json:"version,omitempty"`
}

// Result és el que ha sortit d'executar una cel·la.
type Result struct {
	Outputs   []json.RawMessage
	ExecCount *int
	// Status: ok, error, aborted o timeout.
	Status string
}

// maxStoredStream limita el text d'un stream que es desa al notebook: un
// bucle que imprimeix sense parar no ha d'omplir la memòria ni el fitxer.
const maxStoredStream = 2 << 20

// collector munta els outputs nbformat a partir dels missatges iopub.
type collector struct {
	outputs    []map[string]any
	display    map[string]int // display_id → índex
	clearNext  bool
	replied    bool
	idle       bool
	execCount  *int
	status     string
	streamSize int
	truncated  bool
}

func newCollector() *collector { return &collector{display: map[string]int{}} }

func (c *collector) add(m wireMsg) {
	var content map[string]any
	_ = json.Unmarshal(m.Content, &content)
	switch m.Header.MsgType {
	case "status":
		if content["execution_state"] == "idle" {
			c.idle = true
		}
	case "execute_reply":
		c.replied = true
		if s, ok := content["status"].(string); ok {
			c.status = s
		}
		c.setCount(content, true)
	case "execute_input":
		c.setCount(content, false)
	case "clear_output":
		if w, _ := content["wait"].(bool); w {
			c.clearNext = true
		} else {
			c.clear()
		}
	case "stream":
		c.maybeClear()
		c.addStream(content)
	case "display_data", "execute_result", "update_display_data":
		c.maybeClear()
		c.addDisplay(m.Header.MsgType, content)
	case "error":
		c.maybeClear()
		c.outputs = append(c.outputs, map[string]any{
			"output_type": "error",
			"ename":       content["ename"], "evalue": content["evalue"],
			"traceback": orList(content["traceback"]),
		})
	}
}

func (c *collector) setCount(content map[string]any, final bool) {
	if n, ok := content["execution_count"].(float64); ok && (final || c.execCount == nil) {
		v := int(n)
		c.execCount = &v
	}
}

// addStream afegeix text a stdout/stderr, enganxat al bloc anterior del
// mateix stream, com el desa Jupyter.
func (c *collector) addStream(content map[string]any) {
	name, _ := content["name"].(string)
	text, _ := content["text"].(string)
	if c.truncated {
		return
	}
	if c.streamSize+len(text) > maxStoredStream {
		text = text[:maxStoredStream-c.streamSize] + "\n… (output truncated by Gregal)\n"
		c.truncated = true
	}
	c.streamSize += len(text)
	if n := len(c.outputs); n > 0 && c.outputs[n-1]["output_type"] == "stream" && c.outputs[n-1]["name"] == name {
		c.outputs[n-1]["text"] = c.outputs[n-1]["text"].(string) + text
		return
	}
	c.outputs = append(c.outputs, map[string]any{"output_type": "stream", "name": name, "text": text})
}

// addDisplay afegeix una figura o un resultat; update_display_data
// substitueix el que es va mostrar amb el mateix display_id.
func (c *collector) addDisplay(typ string, content map[string]any) {
	out := map[string]any{
		"output_type": typ,
		"data":        orEmpty(content["data"]),
		"metadata":    orEmpty(content["metadata"]),
	}
	if typ == "execute_result" {
		out["execution_count"] = content["execution_count"]
	}
	displayID := ""
	if tr, ok := content["transient"].(map[string]any); ok {
		displayID, _ = tr["display_id"].(string)
	}
	if typ != "update_display_data" {
		if displayID != "" {
			c.display[displayID] = len(c.outputs)
		}
		c.outputs = append(c.outputs, out)
		return
	}
	i, ok := c.display[displayID]
	if !ok || displayID == "" {
		return
	}
	out["output_type"] = c.outputs[i]["output_type"]
	if ec, ok := c.outputs[i]["execution_count"]; ok {
		out["execution_count"] = ec
	}
	c.outputs[i] = out
}

func (c *collector) maybeClear() {
	if c.clearNext {
		c.clear()
	}
}

func (c *collector) clear() {
	c.outputs, c.display, c.clearNext, c.streamSize, c.truncated = nil, map[string]int{}, false, 0, false
}

func (c *collector) result(interrupted bool) Result {
	r := Result{ExecCount: c.execCount, Status: c.status}
	if interrupted {
		r.Status = "timeout"
	} else if r.Status == "" {
		r.Status = "ok"
	}
	for _, o := range c.outputs {
		if t, ok := o["text"].(string); ok {
			// nbformat desa el text multilínia com a llista de línies.
			o["text"] = splitLines(t)
		}
		if d, ok := o["data"].(map[string]any); ok {
			for k, v := range d {
				if s, ok := v.(string); ok && (strings.HasPrefix(k, "text/") || k == "image/svg+xml") {
					d[k] = splitLines(s)
				}
			}
		}
		r.Outputs = append(r.Outputs, mustJSON(o))
	}
	return r
}

func orEmpty(v any) any {
	if v == nil {
		return map[string]any{}
	}
	return v
}

func orList(v any) any {
	if v == nil {
		return []any{}
	}
	return v
}
