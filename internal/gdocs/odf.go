package gdocs

// OpenDocument 1.3, parts 2, 3 and 4. We exchange editable content, not
// macros, embedded applications, external links to images or templates.

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"gregal/internal/ooxml"
)

const (
	odfNS = ` xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0"
 xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0"
 xmlns:style="urn:oasis:names:tc:opendocument:xmlns:style:1.0"
 xmlns:fo="urn:oasis:names:tc:opendocument:xmlns:xsl-fo-compatible:1.0"
 xmlns:number="urn:oasis:names:tc:opendocument:xmlns:datastyle:1.0"
 xmlns:table="urn:oasis:names:tc:opendocument:xmlns:table:1.0"
 xmlns:draw="urn:oasis:names:tc:opendocument:xmlns:drawing:1.0"
 xmlns:chart="urn:oasis:names:tc:opendocument:xmlns:chart:1.0"
 xmlns:presentation="urn:oasis:names:tc:opendocument:xmlns:presentation:1.0"
 xmlns:svg="urn:oasis:names:tc:opendocument:xmlns:svg-compatible:1.0"
 xmlns:xlink="http://www.w3.org/1999/xlink"
 xmlns:of="urn:oasis:names:tc:opendocument:xmlns:of:1.2"
 office:version="1.3"`
	odfXML         = `<?xml version="1.0" encoding="UTF-8"?>`
	maxODFXML      = 16 << 20
	maxODFInflated = 72 << 20
)

func xmlSafe(v string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(v))
	return b.String()
}

func safeDocLink(s string) bool {
	u, e := url.Parse(s)
	return e == nil && u.User == nil && ((u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" || u.Scheme == "mailto")
}

var (
	odfRef     = regexp.MustCompile(`(?i)^(?:(\$?(?:'(?:[^']|'')+'|[a-z_][a-z0-9_]*))!)?(\$?[a-z]{1,3}\$?[0-9]+)(?::(\$?[a-z]{1,3}\$?[0-9]+))?`)
	odfBackRef = regexp.MustCompile(`(?i)^\[(?:\$?('(?:[^']|'')+'|[a-z_][a-z0-9_]*))?\.(\$?[a-z]{1,3}\$?[0-9]+)(?::\.(\$?[a-z]{1,3}\$?[0-9]+))?\]`)
	odfColour  = regexp.MustCompile(`(?i)^[a-f0-9]{6}$`)
	odfParts   = map[string]string{"odt": "office:text", "ods": "office:spreadsheet", "odp": "office:presentation"}
)

func refChar(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '.' || c == '$'
}

// Translate ordinary A1 references and argument separators outside quoted
// strings. Unknown external references must never become executable formulas.
func odfFormula(formula string, toODF bool) (string, error) {
	var b strings.Builder
	s := strings.TrimSpace(formula)
	if toODF {
		b.WriteString("of:=")
		s = strings.TrimPrefix(s, "=")
	} else {
		b.WriteByte('=')
		s = strings.TrimPrefix(strings.TrimPrefix(s, "of:"), "oooc:")
		if !strings.HasPrefix(s, "=") {
			return "", errors.New("unsupported formula dialect")
		}
		s = strings.TrimPrefix(s, "=")
	}
	if len(s) > maxValue || s == "" {
		return "", errors.New("invalid formula")
	}
	quoted := false
	for i := 0; i < len(s); {
		c := s[i]
		if c == '"' {
			quoted = !quoted
		}
		if quoted || c == '"' {
			b.WriteByte(c)
			i++
			continue
		}
		if toODF && (i == 0 || !refChar(s[i-1])) && (refChar(c) || c == '\'') {
			m := odfRef.FindStringSubmatch(s[i:])
			if m != nil {
				end := i + len(m[0])
				if end == len(s) || !refChar(s[end]) && s[end] != '(' {
					b.WriteByte('[')
					if m[1] != "" {
						b.WriteByte('$')
						b.WriteString(strings.TrimPrefix(m[1], "$"))
					}
					b.WriteString("." + m[2])
					if m[3] != "" {
						b.WriteString(":." + m[3])
					}
					b.WriteByte(']')
					i = end
					continue
				}
			}
		}
		if !toODF && c == '[' {
			m := odfBackRef.FindStringSubmatch(s[i:])
			if m == nil {
				return "", errors.New("unsupported range or external reference")
			}
			if m[1] != "" {
				b.WriteString(m[1] + "!")
			}
			b.WriteString(m[2])
			if m[3] != "" {
				b.WriteString(":" + m[3])
			}
			i += len(m[0])
			continue
		}
		if c == '[' || c == ']' || c == '|' || c == '\n' {
			return "", errors.New("external or unsupported reference")
		}
		if toODF && c == ',' {
			c = ';'
		} else if !toODF && c == ';' {
			c = ','
		}
		b.WriteByte(c)
		i++
	}
	if quoted {
		return "", errors.New("unterminated string")
	}
	return b.String(), nil
}

type odfReader struct {
	parts    map[string]*zip.File
	image    ooxml.ImageFunc
	images   map[string]string
	styles   map[string]*ooxml.Node
	expanded int
}

func (r *odfReader) part(name string, limit int) ([]byte, error) {
	f, ok := r.parts[name]
	if !ok || f.UncompressedSize64 > uint64(limit) {
		return nil, errors.New("missing or oversized OpenDocument part")
	}
	reader, e := f.Open()
	if e != nil {
		return nil, e
	}
	defer func() { _ = reader.Close() }()
	data, e := io.ReadAll(io.LimitReader(reader, int64(limit)+1))
	if e != nil || len(data) > limit {
		return nil, errors.New("invalid OpenDocument part")
	}
	r.expanded += len(data)
	if r.expanded > maxODFInflated {
		return nil, errors.New("OpenDocument data too large")
	}
	return data, nil
}

func (r *odfReader) tree(name string) (*ooxml.Node, error) {
	data, e := r.part(name, maxODFXML)
	if e != nil {
		return nil, e
	}
	if bytes.Count(data, []byte("<")) > 700000 || bytes.Contains(data, []byte("<!DOCTYPE")) {
		return nil, errors.New("unsupported OpenDocument XML")
	}
	doc, e := ooxml.Parse(data)
	if e != nil {
		return nil, e
	}
	// Check bounds iteratively before using recursive tree walkers.
	queue := []*ooxml.Node{doc}
	for depth := 0; len(queue) > 0; depth++ {
		if depth > 96 {
			return nil, errors.New("OpenDocument nesting too deep")
		}
		var next []*ooxml.Node
		for _, n := range queue {
			if n.Name == "style:style" || n.Name == "text:list-style" || strings.HasPrefix(n.Name, "number:") && n.Has("style:name") {
				r.styles[n.Get("style:name")] = n
			}
			next = append(next, n.Children...)
		}
		queue = next
	}
	return doc.Root(), nil
}

func readOpenDocument(format string, data []byte, image ooxml.ImageFunc, paper **ooxml.PageSetup) ([]Block, string, error) {
	files, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if e != nil || len(files.File) > 3000 {
		return nil, "", errors.New("not an OpenDocument package")
	}
	r := &odfReader{parts: map[string]*zip.File{}, image: image, images: map[string]string{}, styles: map[string]*ooxml.Node{}}
	for _, f := range files.File {
		if r.parts[f.Name] != nil {
			return nil, "", errors.New("duplicate package part")
		}
		r.parts[f.Name] = f
	}
	mime, e := r.part("mimetype", 256)
	if e != nil || strings.TrimSpace(string(mime)) != portableTypes[format].mime {
		return nil, "", fmt.Errorf("file is not a valid .%s document", format)
	}
	var styles *ooxml.Node
	if r.parts["styles.xml"] != nil {
		if styles, e = r.tree("styles.xml"); e != nil {
			return nil, "", e
		}
	}
	root, e := r.tree("content.xml")
	if e != nil {
		return nil, "", e
	}
	body := root.Path("office:body", odfParts[format])
	if body == nil {
		return nil, "", errors.New("missing OpenDocument content")
	}
	switch format {
	case "odt":
		*paper = r.pageSetup(styles, body)
		md, e := r.document(body)
		return nil, md, e
	case "ods":
		sheets, e := r.sheets(body)
		if e == nil {
			r.restoreWorksheetViews(sheets)
		}
		return sheets, "", e
	case "odp":
		pages, e := r.slides(body)
		return pages, "", e
	}
	return nil, "", errors.New("unsupported OpenDocument format")
}

func odfCount(n *ooxml.Node, key string, maxN int) (int, error) {
	val := n.Get(key)
	if val == "" {
		return 1, nil
	}
	count, e := strconv.Atoi(val)
	if e != nil || count < 1 || count > maxN {
		return 0, errors.New("OpenDocument repetition outside limits")
	}
	return count, nil
}
