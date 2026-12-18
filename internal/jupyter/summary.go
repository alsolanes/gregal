package jupyter

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// Límits del que veu el model d'un notebook. Les taules llargues, els logs
// d'entrenament i les barres de progrés no hi han d'entrar sencers.
const (
	maxSourceChars = 6000
	maxStreamChars = 3000
	maxDataChars   = 2000
	maxErrorChars  = 2500
	// MaxImages és quantes figures s'adjunten com a molt en una resposta.
	MaxImages = 6
)

// Image és una figura d'un output, en base64 com la desa Jupyter.
type Image struct {
	Mime   string
	Base64 string
	Cell   string
}

// Bytes descodifica la imatge.
func (im Image) Bytes() ([]byte, error) {
	clean := strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == ' ' {
			return -1
		}
		return r
	}, im.Base64)
	return base64.StdEncoding.DecodeString(clean)
}

var ansiRe = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)

// StripANSI treu els colors de terminal dels tracebacks d'IPython.
func StripANSI(s string) string { return ansiRe.ReplaceAllString(s, "") }

// Summary resumeix el notebook sencer: cada cel·la amb el seu id, el codi i
// els outputs retallats. Les figures es tornen a part (com a molt MaxImages,
// les últimes, que són les que acaben de sortir).
func Summary(nb *Notebook) (string, []Image) {
	var b strings.Builder
	fmt.Fprintf(&b, "%d cells (kernel %s)\n", len(nb.Cells), nb.KernelName())
	var imgs []Image
	for _, c := range nb.Cells {
		text, im := CellSummary(c, true)
		b.WriteString(text)
		imgs = append(imgs, im...)
	}
	return b.String(), lastImages(imgs)
}

func lastImages(imgs []Image) []Image {
	if len(imgs) > MaxImages {
		return imgs[len(imgs)-MaxImages:]
	}
	return imgs
}

// CellSummary resumeix una cel·la: capçalera, codi (si withSource) i outputs.
func CellSummary(c *Cell, withSource bool) (string, []Image) {
	var b strings.Builder
	head := "\n[" + c.ID + "] " + c.Type
	if c.Type == CellCode {
		if c.ExecCount != nil {
			head += fmt.Sprintf(" #%d", *c.ExecCount)
		} else {
			head += " (not run)"
		}
	}
	b.WriteString(head + "\n")
	if withSource {
		src := c.Source
		if len(src) > maxSourceChars {
			src = src[:maxSourceChars] + fmt.Sprintf("\n… (%d more chars of source)", len(c.Source)-maxSourceChars)
		}
		if strings.TrimSpace(src) != "" {
			b.WriteString(src)
			if !strings.HasSuffix(src, "\n") {
				b.WriteByte('\n')
			}
		}
	}
	text, imgs := OutputsSummary(c.ID, c.Outputs)
	if text != "" {
		b.WriteString("--- output\n" + text)
	}
	return b.String(), imgs
}

// OutputsSummary resumeix els outputs nbformat d'una cel·la.
func OutputsSummary(cellID string, outputs []json.RawMessage) (string, []Image) {
	var b strings.Builder
	var imgs []Image
	for _, raw := range outputs {
		var o struct {
			Type      string                     `json:"output_type"`
			Name      string                     `json:"name"`
			Text      json.RawMessage            `json:"text"`
			Data      map[string]json.RawMessage `json:"data"`
			Ename     string                     `json:"ename"`
			Evalue    string                     `json:"evalue"`
			Traceback []string                   `json:"traceback"`
		}
		if json.Unmarshal(raw, &o) != nil {
			continue
		}
		switch o.Type {
		case "stream":
			t, _ := multiline(o.Text)
			t = tail(collapseCR(t), maxStreamChars)
			if o.Name == "stderr" {
				b.WriteString("[stderr]\n")
			}
			b.WriteString(withNL(t))
		case "execute_result", "display_data":
			line, im := dataSummary(cellID, o.Data)
			b.WriteString(withNL(line))
			imgs = append(imgs, im...)
		case "error":
			tb := StripANSI(strings.Join(o.Traceback, "\n"))
			msg := o.Ename + ": " + o.Evalue
			if tb != "" {
				msg = tail(tb, maxErrorChars)
			}
			b.WriteString("[error] " + withNL(msg))
		}
	}
	return b.String(), imgs
}

// dataSummary tria què ensenyar d'un bundle MIME: la figura s'adjunta, el
// text pla és el que es llegeix (de les taules HTML de pandas, el text pla
// ja és la taula).
func dataSummary(cellID string, data map[string]json.RawMessage) (string, []Image) {
	var parts []string
	var imgs []Image
	for _, mime := range []string{"image/png", "image/jpeg"} {
		if raw, ok := data[mime]; ok {
			b64, _ := multiline(raw)
			imgs = append(imgs, Image{Mime: mime, Base64: b64, Cell: cellID})
			parts = append(parts, "[figure "+mime+" attached]")
			break
		}
	}
	if _, ok := data["image/svg+xml"]; ok && len(imgs) == 0 {
		parts = append(parts, "[SVG figure, not attached]")
	}
	for k := range data {
		if strings.HasPrefix(k, "application/vnd.plotly") {
			parts = append(parts, "[plotly figure: export it as PNG to look at it]")
			break
		}
	}
	if raw, ok := data["text/plain"]; ok && len(imgs) == 0 {
		t, _ := multiline(raw)
		parts = append(parts, head(t, maxDataChars))
	} else if raw, ok := data["text/markdown"]; ok && len(imgs) == 0 {
		t, _ := multiline(raw)
		parts = append(parts, head(t, maxDataChars))
	}
	return strings.Join(parts, "\n"), imgs
}

// collapseCR deixa de cada línia el que hi queda després de l'últim \r: el
// que es veu d'una barra de progrés.
func collapseCR(s string) string {
	if !strings.Contains(s, "\r") {
		return s
	}
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		l = strings.TrimSuffix(l, "\r")
		if j := strings.LastIndexByte(l, '\r'); j >= 0 {
			l = l[j+1:]
		}
		lines[i] = l
	}
	return strings.Join(lines, "\n")
}

func tail(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cut := len(s) - n
	for cut < len(s) && (s[cut]&0xC0) == 0x80 {
		cut++
	}
	return fmt.Sprintf("… (%d earlier chars cut)\n", cut) + s[cut:]
}

func head(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cut := n
	for cut > 0 && (s[cut]&0xC0) == 0x80 {
		cut--
	}
	return s[:cut] + fmt.Sprintf("\n… (%d more chars)", len(s)-cut)
}

func withNL(s string) string {
	if s == "" || strings.HasSuffix(s, "\n") {
		return s
	}
	return s + "\n"
}
