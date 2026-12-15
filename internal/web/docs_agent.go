package web

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/gdocs"
	"gregal/internal/llm"
	"gregal/internal/ooxml"
)

func docModelKey(p config.Provider, r config.Role) string {
	id := sha256.Sum256([]byte("docs\x00" + r.Provider + "\x00" + r.Model + "\x00" + p.BaseURL))
	return hex.EncodeToString(id[:])
}

// Only advertise the operations available in this view. The document id
// and the version guard are owned by the server, never chosen by the model.
func docViewSpec(kind string, readonly bool) llm.ToolSpec {
	text := map[string]any{"type": "string"}
	obj := map[string]any{"type": "object"}
	actions := []string{"read"}
	props := map[string]any{"block": text, "offset": map[string]any{"type": "integer", "minimum": 0}}
	desc := "Read the open file. Optional block ID, or zero-based offset to skip blocks already shown."
	if kind == gdocs.KindSheet {
		props["range"] = text
		desc += " Optional range such as B2:C20."
	}
	if !readonly {
		props["after"] = text
		actions = append(actions, "insert", "delete")
		desc += " Insert appends by default, after is a block id (empty for start). Delete takes block."
		switch kind {
		case gdocs.KindSheet:
			actions = append(actions, "set_cells")
			props["sheet"] = text
			for _, k := range []string{"cells", "formats", "widths"} {
				props[k] = obj
			}
			props["charts"] = map[string]any{"type": "array", "items": obj}
			props["frozen"] = map[string]any{"type": "boolean"}
			desc += ` Insert adds a tab named sheet. set_cells updates a sheet by block id. Send all inputs together: cells {"A1":"Cost","A2":"45","A3":"=SUM(A2:A2)"}, empty string clears. Optional formats {"A1":{"bold":true,"fill":"#126465","color":"#ffffff"},"A2":{"number":"currency"}}. Style keys include italic, underline, border, align (left/center/right), number (integer/decimal/currency/percent/date). Optional widths {"A":140} in pixels, frozen true for header, charts replaces the full list [{"type":"column","title":"Sales","range":"A1:B5"}] including header and category column. Chart types bar, column, line, pie.`
		case gdocs.KindDeck:
			actions = append(actions, "replace")
			props["slide"] = obj
			props["slides"] = map[string]any{"type": "array", "items": obj, "minItems": 1, "maxItems": 50}
			desc += ` Insert one slide or, preferably, an ordered array slides in a single call. Replace takes block and a partial slide object, omitted fields are preserved. Slide fields: layout title/section/content/two_columns/comparison/big_number/image/title_only/blank/closing/hero/quote/steps/cards, title, subtitle, body, bullets (array of strings), left_title, left, right_title, right, number (string), caption, image (existing path), table (rows), chart {type:column/bar/line/pie,title,categories,series:[{name,values}]}, notes, optional background {color,image}, shapes [{type:rect/rounded/ellipse/line/arrow,x,y,w,h,fill,line,text,color}] in slide fractions 0 to 1. Colours #RRGGBB or dark, primary, light, accent, accent2, white or black.`
		default:
			actions = append(actions, "replace")
			props["md"] = text
			desc += ` Insert all new Markdown together in md, headings and blank lines create blocks. Replace takes the existing block and its new md. Keep formatting. Supported: headings, lists, tables, bold, italics, ++underline++, [text]{color=#rrggbb bg=#rrggbb font="Name" size=12}, and {align=center} on the next line.`
		}
	}
	props["action"] = map[string]any{"type": "string", "enum": actions}
	return llm.ToolSpec{Name: "doc", Description: desc, Parameters: map[string]any{"type": "object", "properties": props, "required": []string{"action"}}}
}

type docCall struct {
	Action  string                      `json:"action"`
	ID      string                      `json:"id"` // tolerated but never used
	After   *string                     `json:"after"`
	Block   string                      `json:"block"`
	Range   string                      `json:"range"`
	Offset  int                         `json:"offset"`
	Sheet   string                      `json:"sheet"`
	MD      string                      `json:"md"`
	Slide   json.RawMessage             `json:"slide"`
	Slides  []json.RawMessage           `json:"slides"`
	Cells   map[string]any              `json:"cells"`
	Formats map[string]gdocs.CellFormat `json:"formats"`
	Widths  map[string]int              `json:"widths"`
	Frozen  *bool                       `json:"frozen"`
	Charts  *[]gdocs.SheetChart         `json:"charts"`
}

func parseDocCall(raw string) (docCall, error) {
	var q docCall
	if len(raw) > 1<<20 || !json.Valid([]byte(raw)) {
		return q, errors.New("send one valid JSON object")
	}
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	dec.UseNumber()
	if e := dec.Decode(&q); e != nil {
		return q, e
	}
	q.Action = strings.ToLower(strings.TrimSpace(q.Action))
	return q, nil
}

func (q docCall) sheetPatch() (gdocs.SheetPatch, error) {
	p := gdocs.SheetPatch{Formats: q.Formats, Charts: q.Charts, Widths: q.Widths, Frozen: q.Frozen}
	if q.Cells != nil {
		p.Cells = map[string]string{}
		for key, val := range q.Cells {
			switch v := val.(type) {
			case string:
				p.Cells[key] = v
			case json.Number:
				p.Cells[key] = v.String()
			case bool:
				p.Cells[key] = strconv.FormatBool(v)
			default:
				return p, fmt.Errorf("cell %q requires text, number or boolean", key)
			}
		}
	}
	return p, nil
}

func decodeAssistantSlide(raw json.RawMessage, old *ooxml.SlideSpec) (ooxml.SlideSpec, error) {
	var out ooxml.SlideSpec
	if !bytes.HasPrefix(bytes.TrimSpace(raw), []byte("{")) {
		return out, errors.New("send a slide object")
	}
	// Merge fields at the top level, preserving omitted positioning and theme
	// metadata. A decode into the previous struct would mutate shared slices.
	var fields map[string]json.RawMessage
	if e := json.Unmarshal(raw, &fields); e != nil {
		return out, e
	}
	if old != nil {
		saved, e := json.Marshal(old)
		if e != nil {
			return out, e
		}
		var prior map[string]json.RawMessage
		if e = json.Unmarshal(saved, &prior); e != nil {
			return out, e
		}
		for k, v := range prior {
			if _, explicit := fields[k]; !explicit {
				fields[k] = v
			}
		}
	}
	for _, k := range []string{"number", "caption"} {
		v := fields[k]
		if len(v) > 0 && v[0] != '"' && string(v) != "null" {
			var n json.Number
			if json.Unmarshal(v, &n) == nil {
				fields[k], _ = json.Marshal(n.String())
			}
		}
	}
	data, e := json.Marshal(fields)
	if e != nil {
		return out, e
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if e = dec.Decode(&out); e != nil {
		return out, e
	}
	return out, nil
}

// Expose the changed blocks and server-calculated values, without echoing
// a multi-page document after each click or each tool call.
func docReceipt(d gdocs.Doc, q docCall, read bool) (string, error) {
	copy := d
	copy.Blocks = nil
	if q.Offset < 0 || q.Offset > len(d.Blocks) {
		return "", errors.New("offset outside document")
	}
	var selected []gdocs.Block
	for _, b := range d.Blocks {
		if read && q.Block != "" && b.ID != q.Block {
			continue
		}
		if !read && b.Version != d.Version {
			continue
		}
		if !read && d.Kind == gdocs.KindSheet && len(q.Cells) > 0 && b.ID == q.Block {
			changed := map[string]string{}
			for k, v := range b.Cells {
				_, touched := q.Cells[k]
				if touched || strings.HasPrefix(v, "=") {
					changed[k] = v
				}
			}
			b.Cells = changed
		}
		selected = append(selected, b)
	}
	if read && q.Block != "" && len(selected) == 0 {
		return "", gdocs.ErrBlockNotFound
	}
	if read && q.Block == "" {
		selected = selected[q.Offset:]
	}
	limit := 24
	copy.Blocks = selected[:min(limit, len(selected))]
	detail, e := agent.RenderDocument(copy, q.Range)
	if e != nil {
		return "", e
	}
	if len(selected) > limit {
		detail += fmt.Sprintf("\n%d more blocks, read with offset %d.", len(selected)-limit, q.Offset+limit)
	}
	if read {
		return clip(detail, 12000), nil
	}
	if q.Action == "delete" {
		return "Deleted " + q.Block + ".", nil
	}
	return "Saved. Current changed blocks:\n" + clip(detail, 5000), nil
}

func applyDocCall(st *gdocs.Store, current *gdocs.Doc, q docCall, readOnly bool) (string, error) {
	d := *current
	if readOnly && q.Action != "read" {
		return "", errors.New("read-only mode")
	}
	if d.Kind == gdocs.KindSheet {
		// A local model may address the single visible tab by name.
		for _, b := range d.Blocks {
			if q.Block == b.ID || strings.EqualFold(q.Block, b.Name) || q.Block == "" && q.Sheet != "" && strings.EqualFold(q.Sheet, b.Name) {
				q.Block = b.ID
				break
			}
		}
		if q.Block == "" && len(d.Blocks) == 1 && q.Action == "set_cells" {
			q.Block = d.Blocks[0].ID
		}
	}
	if q.Action == "read" {
		return docReceipt(d, q, true)
	}
	after := ""
	if q.After != nil {
		after = *q.After
	} else if len(d.Blocks) > 0 {
		after = d.Blocks[len(d.Blocks)-1].ID
	}
	store := st.AtVersion(d.ID, d.Version)
	var next gdocs.Doc
	var err error
	switch q.Action {
	case "insert":
		switch d.Kind {
		case gdocs.KindDeck:
			raws := q.Slides
			if len(q.Slide) > 0 {
				if len(raws) > 0 {
					return "", errors.New("use either slide or slides")
				}
				raws = []json.RawMessage{q.Slide}
			}
			if len(raws) < 1 || len(raws) > 50 {
				return "", errors.New("provide 1 to 50 slides")
			}
			items := make([]ooxml.SlideSpec, len(raws))
			for i, raw := range raws {
				items[i], err = decodeAssistantSlide(raw, nil)
				if err != nil {
					return "", fmt.Errorf("slide %d: %w", i+1, err)
				}
			}
			next, err = store.InsertSlides(d.ID, after, items, gdocs.AuthorAgent)
		case gdocs.KindSheet:
			if q.Sheet == "" {
				return "", errors.New("insert adds a tab with a new sheet name, use set_cells to fill an existing sheet")
			}
			next, err = store.InsertSheet(d.ID, after, q.Sheet, gdocs.AuthorAgent)
		default:
			next, err = store.Insert(d.ID, after, q.MD, gdocs.AuthorAgent)
		}
	case "replace":
		switch d.Kind {
		case gdocs.KindDeck:
			i := slices.IndexFunc(d.Blocks, func(b gdocs.Block) bool { return b.ID == q.Block })
			if i < 0 {
				return "", gdocs.ErrBlockNotFound
			}
			item, e := decodeAssistantSlide(q.Slide, d.Blocks[i].Slide)
			if e != nil {
				return "", e
			}
			next, err = store.ReplaceSlide(d.ID, q.Block, item, gdocs.AuthorAgent, d.Version)
		case gdocs.KindDoc:
			next, err = store.Replace(d.ID, q.Block, q.MD, gdocs.AuthorAgent, d.Version)
		default:
			return "", errors.New("use set_cells to edit data")
		}
	case "delete":
		if d.Kind == gdocs.KindSheet && len(d.Blocks) == 1 {
			return "", errors.New("the workbook needs at least one sheet")
		}
		next, err = store.Delete(d.ID, q.Block, gdocs.AuthorAgent, d.Version)
	case "set_cells":
		p, e := q.sheetPatch()
		if e != nil {
			return "", e
		}
		next, err = store.EditSheet(d.ID, q.Block, p, gdocs.AuthorAgent, d.Version)
	default:
		return "", errors.New("use an action from the open document's tool definition")
	}
	if err != nil {
		return "", err
	}
	*current = next
	// No read-only arguments are allowed to turn a successful write into
	// a failed tool result. It would otherwise be retried and applied twice.
	q.Offset = 0
	q.Range = ""
	receipt, e := docReceipt(next, q, false)
	if e != nil {
		return fmt.Sprintf("Saved version %d.", next.Version), nil
	}
	return receipt, nil
}

// Inline editing and the question-only mode have different capabilities.
// Old clients that don't send a preference only get photo lookup when
// the request mentions a photo. Text-only jobs stay off the public web.
func canAskPhotos(d gdocs.Doc, q docAskReq) bool {
	if q.ReadOnly || d.Kind == gdocs.KindSheet {
		return false
	}
	if q.Photos != nil {
		return *q.Photos
	}
	msg := strings.ToLower(q.Message)
	for _, negative := range []string{"sense imat", "sense fot", "no cerqui", "no busqui", "no facis cer", "no inclog", "no image", "no search", "no photo", "without image", "without photo", "don't search", "do not search"} {
		if strings.Contains(msg, negative) {
			return false
		}
	}
	return strings.Contains(msg, "foto") || strings.Contains(msg, "photo") || strings.Contains(msg, "cerca imat") || strings.Contains(msg, "search for images")
}

// Preserve the system prompt and user's latest brief. Remove complete older
// dialogue pairs, then answered tool batches, never halves of a tool exchange.
func fitDocs(window, maxTokens int, in []llm.Message) ([]llm.Message, int, error) {
	if window <= 0 {
		window = 32768
	}
	limit := window*3/4 - 780
	if limit < 768 {
		return nil, 0, errors.New("model context too small for the Docs assistant")
	}
	maxTokens = min(maxTokens, max(512, limit/2))
	if llm.EstimateTokens(in)+maxTokens <= limit {
		return in, maxTokens, nil
	}
	out := slices.Clone(in)
	anchor := 0
	for i := 1; i < len(out); i++ {
		if len(out[i].ToolCalls) > 0 || out[i].Role == "tool" {
			break
		}
		if out[i].Role == "user" {
			anchor = i
		}
	}
	for anchor > 1 && llm.EstimateTokens(out)+maxTokens > limit {
		drop := 1
		if anchor > 2 && out[2].Role == "assistant" {
			drop++
		}
		out = append(out[:1], out[1+drop:]...)
		anchor -= drop
	}
	for anchor > 0 && len(out) > anchor+1 && llm.EstimateTokens(out)+maxTokens > limit {
		i := anchor + 1
		if len(out[i].ToolCalls) == 0 {
			break
		}
		j := i + 1
		for j < len(out) && out[j].Role == "tool" {
			j++
		}
		if j == len(out) {
			break
		}
		out = append(out[:i], out[j:]...)
	}
	if marker, body, ok := strings.Cut(out[0].Content, "\nOPEN FILE "); ok {
		overhead := llm.EstimateTokens(out) - len([]rune(body))/4
		if overhead+len(body)/4+maxTokens > limit {
			out[0].Content = marker + "\nOPEN FILE " + clip(body, max(420, (limit-overhead-maxTokens-40)*3))
		}
	}
	room := limit - llm.EstimateTokens(out)
	if room < 320 {
		return nil, 0, errors.New("document exceeds this model's context, use a shorter request or selection")
	}
	return out, min(maxTokens, room), nil
}

func docActionKey(c llm.ToolCall) [32]byte {
	args := c.Function.Arguments
	var fields any
	dec := json.NewDecoder(strings.NewReader(args))
	dec.UseNumber()
	if dec.Decode(&fields) == nil {
		if b, e := json.Marshal(fields); e == nil {
			args = string(b)
		}
	}
	return sha256.Sum256([]byte(c.Function.Name + "\x00" + args))
}

// Creating a file requires actual content. A palette change, a named but
// empty worksheet or a photo lookup does not fulfil a creation request.
func hasDocContent(d gdocs.Doc) bool {
	for _, b := range d.Blocks {
		if strings.TrimSpace(b.MD) != "" || len(b.Cells) > 0 {
			return true
		}
		if x := b.Slide; x != nil {
			if len(x.Bullets)+len(x.Table)+len(x.Shapes) > 0 || x.Chart != nil || x.Image != "" || x.Background != nil && x.Background.Image != "" {
				return true
			}
			for _, s := range []string{x.Title, x.Subtitle, x.Body, x.Number, x.Left, x.Right, x.LeftTitle, x.RightTitle, x.Caption} {
				if strings.TrimSpace(s) != "" {
					return true
				}
			}
		}
	}
	return false
}
