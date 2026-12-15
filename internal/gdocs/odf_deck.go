package gdocs

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"gregal/internal/ooxml"
)

func (w *odfWriter) deckColor(name, fallback string) string {
	v, ok := w.theme.NamedColor(name)
	if !ok || !odfColour.MatchString(v) {
		return xmlSafe(fallback)
	}
	return v
}

func boxAttrs(b ooxml.SlideBox) string {
	return fmt.Sprintf(`svg:x="%.4fcm" svg:y="%.4fcm" svg:width="%.4fcm" svg:height="%.4fcm"`, b.X*28, b.Y*15.75, b.W*28, b.H*15.75)
}

func (w *odfWriter) slideText(text, colour string, size int, bold, center bool) string {
	attrs := fmt.Sprintf(` fo:font-size="%dpt" fo:font-family="%s" fo:color="#%s"`, size, xmlSafe(w.theme.BodyFont), xmlSafe(colour))
	if bold {
		attrs += ` fo:font-weight="bold"`
	}
	align := "left"
	if center {
		align = "center"
	}
	style := w.style("paragraph", `<style:paragraph-properties fo:text-align="`+align+`" fo:margin-bottom="0.22cm"/><style:text-properties`+attrs+`/>`)
	var out strings.Builder
	for _, line := range strings.Split(text, "\n") {
		out.WriteString(`<text:p text:style-name="` + style + `">` + w.inline(ooxml.PlainInlines(line)) + "</text:p>")
	}
	return out.String()
}

func (w *odfWriter) slideShape(s ooxml.SlideShape) {
	fill := `draw:fill="solid" draw:fill-color="#` + w.deckColor(s.Fill, w.theme.Accent) + `"`
	fg := "FFFFFF"
	if s.Fill == "none" || s.Type == "line" {
		fill = `draw:fill="none"`
		fg = w.theme.Text
	}
	stroke := `draw:stroke="none"`
	if s.Type == "line" || s.Line != "" && s.Line != "none" {
		stroke = `draw:stroke="solid" svg:stroke-width="0.035cm" svg:stroke-color="#` + w.deckColor(s.Line, w.theme.Primary) + `"`
	}
	id := w.style("graphic", `<style:graphic-properties draw:textarea-vertical-align="middle" `+fill+" "+stroke+`/>`)
	if s.Type == "line" {
		fmt.Fprintf(&w.body, `<draw:line draw:style-name="%s" draw:name="%s" svg:x1="%.4fcm" svg:y1="%.4fcm" svg:x2="%.4fcm" svg:y2="%.4fcm"/>`, id, xmlSafe(s.DrawingName()), 28*s.X, 15.75*s.Y, 28*(s.X+s.W), 15.75*(s.Y+s.H))
		return
	}
	tag, extra := "draw:rect", ""
	if s.Type == "ellipse" {
		tag = "draw:ellipse"
	}
	if s.Type == "rounded" {
		extra = ` draw:corner-radius="0.35cm"`
	}
	attrs := boxAttrs(ooxml.SlideBox{X: s.X, Y: s.Y, W: s.W, H: s.H})
	text := ""
	if s.Text != "" {
		text = w.slideText(s.Text, w.deckColor(s.Color, fg), 16, true, true)
	}
	fmt.Fprintf(&w.body, `<%s draw:style-name="%s" draw:name="%s" %s%s>%s</%s>`, tag, id, xmlSafe(s.DrawingName()), attrs, extra, text, tag)
}

func (w *odfWriter) presentation(slides []Block) error {
	if len(slides) == 0 {
		slides = []Block{{Slide: &ooxml.SlideSpec{Layout: "blank"}}}
	}
	flat := w.style("graphic", `<style:graphic-properties draw:stroke="none" draw:fill="none" draw:auto-grow-height="false" fo:padding="0cm"/>`)
	for i, b := range slides {
		if w.body.Len() > maxODFXML {
			return errors.New("presentation too large")
		}
		if b.Slide == nil {
			return errors.New("missing slide")
		}
		s := *b.Slide
		bg := "FFFFFF"
		if s.Background != nil {
			bg = w.deckColor(s.Background.Color, bg)
		}
		pageStyle := w.style("drawing-page", `<style:drawing-page-properties draw:fill="solid" draw:fill-color="#`+bg+`"/>`)
		fmt.Fprintf(&w.body, `<draw:page draw:name="Slide %d · Gregal %s" draw:style-name="%s" draw:master-page-name="Standard">`, i+1, xmlSafe(s.Layout), pageStyle)
		if s.Background != nil && s.Background.Image != "" {
			f, e := w.photo(s.Background.Image)
			if e != nil {
				return e
			}
			fmt.Fprintf(&w.body, `<draw:frame draw:name="background" svg:x="0cm" svg:y="0cm" svg:width="28cm" svg:height="15.75cm">%s</draw:frame>`, f.element())
		}
		for _, shape := range s.Shapes {
			if !shape.Front {
				w.slideShape(shape)
				// Full-page rectangles in a theme sit above the page fill.
				// Choose text contrast against what the reader will see.
				if shape.Type == "rect" && shape.X <= .01 && shape.Y <= .01 && shape.W >= .98 && shape.H >= .98 && shape.Fill != "none" {
					bg = w.deckColor(shape.Fill, bg)
				}
			}
		}
		pos := func(role string, x, y, width, height float64) ooxml.SlideBox {
			if p, ok := s.Boxes[role]; ok {
				return p
			}
			return ooxml.SlideBox{X: x, Y: y, W: width, H: height}
		}
		add := func(role, text string, p ooxml.SlideBox, size int, bold bool) {
			if text == "" {
				return
			}
			color := w.theme.Text
			if bold {
				color = w.theme.Primary
			}
			if rgb, err := strconv.ParseUint(bg, 16, 24); err == nil && ((rgb>>16)*299+(rgb>>8&255)*587+(rgb&255)*114) < 120000 {
				color = "FFFFFF"
			}
			name := "Gregal frame " + s.Layout + " " + role
			if _, manual := s.Boxes[role]; manual && role != "left" && role != "right" {
				name += " manual"
			}
			fmt.Fprintf(&w.body, `<draw:frame draw:name="%s" draw:style-name="%s" %s><draw:text-box>%s</draw:text-box></draw:frame>`, xmlSafe(name), flat, boxAttrs(p), w.slideText(text, color, size, bold, false))
		}
		titleY := .065
		if s.Title != "" && s.Body == "" && len(s.Bullets) == 0 && s.Left == "" && s.Right == "" && s.Number == "" && s.Image == "" && len(s.Table) == 0 && s.Chart == nil {
			titleY = .32
		}
		add("title", s.Title, pos("title", .06, titleY, .88, .17), 32, true)
		add("subtitle", s.Subtitle, pos("subtitle", .06, titleY+.18, .88, .14), 19, false)
		top := .255
		if s.Subtitle != "" {
			top = .39
		}
		body := s.Body
		for _, li := range s.Bullets {
			body += "\n• " + li
		}
		body = strings.TrimSpace(body)
		bodyW, visualX, visualW := .88, .06, .88
		if body != "" && (s.Image != "" || len(s.Table) > 0 || s.Chart != nil) {
			bodyW, visualX, visualW = .42, .53, .41
		}
		add("body", body, pos("body", .06, top, bodyW, .94-top), 19, false)
		column := func(role, heading, content string, frame ooxml.SlideBox) {
			if heading != "" {
				head := frame
				head.H = min(.105, frame.H/3)
				add(role+"_title", heading, head, 20, true)
				frame.Y += head.H
				frame.H -= head.H
			}
			add(role, content, frame, 18, false)
		}
		column("left", s.LeftTitle, s.Left, pos("left", .06, top, .415, .94-top))
		column("right", s.RightTitle, s.Right, pos("right", .52, top, .42, .94-top))
		add("number", s.Number, pos("number", .06, .35, .88, .24), 58, true)
		add("caption", s.Caption, pos("caption", .06, .64, .88, .24), 22, false)
		if s.Image != "" {
			f, e := w.photo(s.Image)
			if e != nil {
				return e
			}
			p := pos("image", visualX, top, visualW, .94-top)
			oldW, oldH := p.W, p.H
			p.W = min(p.W, p.H*15.75*f.ratio/28)
			p.H = min(p.H, p.W*28/(15.75*f.ratio))
			p.X += (oldW - p.W) / 2
			p.Y += (oldH - p.H) / 2
			fmt.Fprintf(&w.body, `<draw:frame draw:name="image" %s>%s</draw:frame>`, boxAttrs(p), f.element())
		}
		if len(s.Table) > 0 || s.Chart != nil {
			if err := w.deckVisual(&s, pos("visual", visualX, top, visualW, .94-top)); err != nil {
				return err
			}
		}
		for _, shape := range s.Shapes {
			if shape.Front {
				w.slideShape(shape)
			}
		}
		if s.Notes != "" {
			fmt.Fprintf(&w.body, `<presentation:notes><draw:frame presentation:class="notes" svg:x="1cm" svg:y="12cm" svg:width="19cm" svg:height="14cm"><draw:text-box><text:p>%s</text:p></draw:text-box></draw:frame></presentation:notes>`, odfText(s.Notes))
		}
		w.body.WriteString("</draw:page>")
	}
	return nil
}

func (w *odfWriter) deckVisual(s *ooxml.SlideSpec, box ooxml.SlideBox) error {
	role := "Gregal frame " + s.Layout + " visual"
	if _, manual := s.Boxes["visual"]; manual {
		role += " manual"
	}
	table := s.Table
	if c := s.Chart; c != nil {
		if drawn, err := w.deckChart(c, box, role); err != nil || drawn {
			return err
		}
		table = [][]string{{c.Title}}
		for _, series := range c.Series {
			table[0] = append(table[0], series.Name)
		}
		for j, name := range c.Categories {
			row := []string{name}
			for _, series := range c.Series {
				row = append(row, strconv.FormatFloat(series.Values[j], 'g', -1, 64))
			}
			table = append(table, row)
		}
	}
	rows := make([][][]ooxml.Inline, len(table))
	for j, row := range table {
		for _, v := range row {
			rows[j] = append(rows[j], ooxml.PlainInlines(v))
		}
	}
	fmt.Fprintf(&w.body, `<draw:frame draw:name="%s" %s>`, xmlSafe(role), boxAttrs(box))
	w.table(rows)
	w.body.WriteString("</draw:frame>")
	return nil
}
