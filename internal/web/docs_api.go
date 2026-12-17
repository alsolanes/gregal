package web

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gregal/internal/brand"
	"gregal/internal/gdocs"
	"gregal/internal/ooxml"
	"gregal/internal/tema"
)

// handleDocExport baixa un document viu del projecte de la sessió com a
// fitxer d'Office, fet dels blocs amb el tema de la marca activa: un
// document de text en Word, una presentació en PowerPoint, un full de
// càlcul en Excel.
//
//	GET /api/docs/{id}/export?format=docx|pptx|xlsx|odt|odp|ods|md|txt|csv|tsv[&version=N]
func (s *Server) handleDocExport(w http.ResponseWriter, r *http.Request) {
	st, d, ok := s.sessionDoc(w, r)
	if !ok {
		return
	}
	// Native save dialogs can stay open while another editor updates the
	// document. Pin the requested snapshot before rendering or streaming.
	w.Header().Set("Cache-Control", "no-store")
	if v := r.URL.Query().Get("version"); v != "" && v != strconv.Itoa(d.Version) {
		writeJSONStatus(w, http.StatusConflict, map[string]string{"error": "document version changed"})
		return
	}
	format := map[string]string{gdocs.KindDoc: "docx", gdocs.KindDeck: "pptx", gdocs.KindSheet: "xlsx"}[d.Kind]
	if f := r.URL.Query().Get("format"); f != "" && f != format {
		data, ctype, err := st.ExportPortable(d, f, r.URL.Query().Get("sheet"))
		if err != nil {
			writeJSONStatus(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeDocFile(w, d.Title+"."+f, ctype, data)
		return
	}
	// El tema: el del document (Doc.Theme) o, sense, docsTheme. ?theme= el
	// canvia només per a aquesta baixada (els clients que encara el passen).
	theme := d.Theme
	if q := r.URL.Query().Get("theme"); q != "" {
		theme = q
	}
	// Les imatges només surten de la carpeta del document.
	images := func(src string) (string, error) { return st.ImagePath(d.ID, src) }
	var pkg *ooxml.Package
	var data []byte
	var err error
	ctype := "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	switch d.Kind {
	case gdocs.KindSheet:
		data, err = sheetXlsx(d)
		ctype = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	case gdocs.KindDeck:
		spec := ooxml.DeckSpec{Title: d.Title}
		for _, b := range d.Blocks {
			spec.Slides = append(spec.Slides, *b.Slide)
		}
		p, err := deckPptx(d, theme)
		if err != nil {
			writeJSONStatus(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		p.ResolveImage = images
		warns, err := p.BuildSlides(spec)
		if err != nil {
			writeJSONStatus(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		// Una imatge que falta no ha d'impedir la baixada.
		for _, warn := range warns {
			log.Printf("docs: %s: %s", d.ID, warn)
		}
		pkg = p.Pkg
		ctype = "application/vnd.openxmlformats-officedocument.presentationml.presentation"
	default:
		x, md, err := docDocx(d, theme)
		if err != nil {
			writeJSONStatus(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		x.ResolveImage = images
		x.AppendMarkdown(md)
		pkg = x.Pkg
	}
	if pkg != nil {
		data, err = pkg.Bytes()
	}
	if err != nil {
		writeJSONStatus(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeDocFile(w, d.Title+"."+format, ctype, data)
}

func writeDocFile(w http.ResponseWriter, name, ctype string, data []byte) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Content-Disposition", "attachment; filename=\""+senseEspais(name)+"\"; filename*=UTF-8''"+url.PathEscape(name))
	_, _ = w.Write(data)
}

// docDocx prepara el Word i retorna el text exacte que cal afegir al cos.
// Només el constructor amb l'estil Title propi pot suplir el primer títol.
func docDocx(d gdocs.Doc, theme string) (*ooxml.Docx, string, error) {
	md := d.Markdown()
	if tpl := brand.OfficeTemplate(theme, "docx"); tpl != "" && d.Paper == nil {
		x, err := ooxml.DocxFromTemplate(tpl)
		if err != nil {
			return nil, "", err
		}
		x.ReplaceBody("")
		return x, md, nil
	}
	title := d.Title
	if d.Paper == nil {
		body := withoutTitleHeading(md, title)
		if body == md && strings.HasPrefix(strings.TrimSpace(md), "# ") {
			// El nom del fitxer no ha d'introduir un títol diferent del de l'editor.
			title = ""
		}
		md = body
	}
	return ooxml.NewDocx(ooxml.DocxOptions{Title: title, Paper: d.Paper, PageNumbers: true, Theme: docsTheme(theme)}), md, nil
}

// deckPptx és el PowerPoint buit on va una presentació amb el tema theme:
// la plantilla del tema sense les diapositives, si és un tema importat
// d'un PowerPoint, o un de nou amb el tema (docsTheme).
func deckPptx(d gdocs.Doc, theme string) (*ooxml.Pptx, error) {
	if tpl := brand.OfficeTemplate(theme, "pptx"); tpl != "" {
		p, err := ooxml.PptxFromTemplate(tpl)
		if err != nil {
			return nil, err
		}
		for i := len(p.SlideParts()) - 1; i >= 0; i-- {
			if err := p.DeleteSlide(i); err != nil {
				return nil, err
			}
		}
		return p, nil
	}
	return ooxml.NewPptx(docsTheme(theme), d.Title), nil
}

// sheetXlsx és el llibre d'Excel d'un full de càlcul, amb les fórmules.
func sheetXlsx(d gdocs.Doc) ([]byte, error) {
	f, err := gdocs.Workbook(d)
	if err != nil {
		return nil, err
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, errors.Join(err, f.Close())
	}
	return buf.Bytes(), f.Close()
}

// docStore obre els documents del projecte de la sessió, o amb ?scope=mine
// els de la carpeta de documents dels vents de qui crida; si no pot, ja ha
// respost.
func (s *Server) docStore(w http.ResponseWriter, r *http.Request) (*gdocs.Store, bool) {
	st, err := gdocs.Open(s.sessionCwd())
	if r.URL.Query().Get("scope") == "mine" {
		st, err = gdocs.OpenAt(s.windDocsDir())
	}
	if err != nil {
		writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return nil, false
	}
	return st, true
}

// sessionDoc llegeix el document {id} del projecte de la sessió; si no pot,
// ja ha respost (404 si és d'un altre projecte o no existeix).
func (s *Server) sessionDoc(w http.ResponseWriter, r *http.Request) (*gdocs.Store, gdocs.Doc, bool) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET required", http.StatusMethodNotAllowed)
		return nil, gdocs.Doc{}, false
	}
	st, ok := s.docStore(w, r)
	if !ok {
		return nil, gdocs.Doc{}, false
	}
	d, err := st.Get(r.PathValue("id"))
	if errors.Is(err, gdocs.ErrNotFound) {
		writeJSONStatus(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return nil, d, false
	}
	if err != nil {
		writeJSONStatus(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return nil, d, false
	}
	return st, d, true
}

// handleDocs llista els documents del projecte de la sessió, l'últim
// canviat primer. Amb POST la persona en crea un de text buit, sense
// l'agent («Document nou» de Gregal Docs).
//
//	GET /api/docs
//	POST /api/docs {title, kind:"doc"|"deck"|"sheet"}
func (s *Server) handleDocs(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		s.handleDocCreate(w, r)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "GET or POST", http.StatusMethodNotAllowed)
		return
	}
	st, ok := s.docStore(w, r)
	if !ok {
		return
	}
	docs, err := st.Summaries()
	if err != nil {
		writeJSONStatus(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, map[string]any{"items": docs})
}

// A document can start with a Markdown draft, e.g. a Persistent result.
// Store all initial blocks under one version and one file replacement.
func (s *Server) handleDocCreate(w http.ResponseWriter, r *http.Request) {
	var q struct{ Title, Kind, MD string }
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&q) != nil || len(q.MD) > 1<<20 || (q.MD != "" && q.Kind != gdocs.KindDoc) {
		writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	if q.Kind != gdocs.KindDoc && q.Kind != gdocs.KindDeck && q.Kind != gdocs.KindSheet {
		writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "kind: only \"doc\", \"deck\" or \"sheet\" can be created here"})
		return
	}
	if strings.TrimSpace(q.Title) == "" {
		writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "title required"})
		return
	}
	st, ok := s.docStore(w, r)
	if !ok {
		return
	}
	var d gdocs.Doc
	var err error
	switch q.Kind {
	case gdocs.KindDeck:
		d, err = st.CreateDeck(q.Title)
	case gdocs.KindSheet:
		d, err = st.CreateSheet(q.Title, "", gdocs.AuthorUser)
	default:
		d, err = st.Create(q.Title, q.MD, gdocs.AuthorUser)
	}
	if err != nil {
		writeJSONStatus(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, d)
}

// handleDoc torna un document sencer; amb PATCH la persona en canvia el
// títol, i amb DELETE el treu de la llista (el document va a la paperera
// de la carpeta dels documents).
//
//	GET /api/docs/{id}
//	PATCH /api/docs/{id} {title}
//	DELETE /api/docs/{id}
func (s *Server) handleDoc(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPatch:
		var q struct {
			Title string `json:"title"`
		}
		if json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&q) != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
			return
		}
		st, ok := s.docStore(w, r)
		if !ok {
			return
		}
		d, err := st.Rename(r.PathValue("id"), q.Title, gdocs.AuthorUser)
		if !docWriteErr(w, err) {
			writeJSON(w, d)
		}
		return
	case http.MethodDelete:
		st, ok := s.docStore(w, r)
		if !ok {
			return
		}
		version := 0
		if raw := r.URL.Query().Get("version"); raw != "" {
			n, e := strconv.Atoi(raw)
			if e != nil || n < 1 {
				writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "invalid document version"})
				return
			}
			version = n
		}
		if !docWriteErr(w, st.RemoveAt(r.PathValue("id"), gdocs.AuthorUser, version)) {
			writeJSON(w, map[string]bool{"ok": true})
		}
		return
	}
	if _, d, ok := s.sessionDoc(w, r); ok {
		writeJSON(w, d)
	}
}

// handleDocDuplicate fa una còpia del document, amb un altre id: els
// mateixos blocs, el tema i les imatges.
//
//	POST /api/docs/{id}/duplicate {title?}
func (s *Server) handleDocDuplicate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	var q struct {
		Title string `json:"title"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&q); err != nil && !errors.Is(err, io.EOF) {
		writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	st, ok := s.docStore(w, r)
	if !ok {
		return
	}
	d, err := st.Duplicate(r.PathValue("id"), q.Title)
	if !docWriteErr(w, err) {
		writeJSON(w, d)
	}
}

// handleDocImport obre un fitxer d'Office com a document viu de la
// persona: un Word (.docx) es torna un document de text, un PowerPoint
// (.pptx) una presentació i un Excel (.xlsx) un full de càlcul. El cos és
// el fitxer tal qual; ?filename= en dona el nom (i el tipus), ?title= el
// títol (per defecte, el nom sense l'extensió).
//
//	POST /api/docs/import?filename=&title=
func (s *Server) handleDocImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, gdocs.MaxImport))
	var big *http.MaxBytesError
	if errors.As(err, &big) {
		writeJSONStatus(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "file: 50 MB at most"})
		return
	}
	if err != nil {
		writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	st, ok := s.docStore(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	d, err := st.Import(q.Get("filename"), data, q.Get("title"), gdocs.AuthorUser)
	if !docWriteErr(w, err) {
		writeJSON(w, d)
	}
}

// handleDocTheme dona les propietats CSS de la pàgina d'un document, tretes
// del tema amb què s'exporta (docsTheme), perquè la pàgina del web i el
// docx o el pptx s'assemblin, i els temes que es poden triar.
//
//	GET /api/docs/theme?name=<nom> (o ?theme=, el nom d'abans)
func (s *Server) handleDocTheme(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET required", http.StatusMethodNotAllowed)
		return
	}
	name := r.URL.Query().Get("name")
	if name == "" {
		name = r.URL.Query().Get("theme")
	}
	t := docsTheme(name)
	var list []map[string]string
	for _, n := range ooxml.ThemeNames() {
		x := ooxml.GetTheme(n)
		list = append(list, map[string]string{"name": n, "heading_font": x.HeadingFont, "body_font": x.BodyFont,
			"dark": "#" + x.Dark, "primary": "#" + x.Primary, "accent": "#" + x.Accent, "accent2": "#" + x.Accent2, "light": "#" + x.Light,
			"text": "#" + x.Text, "muted": "#" + x.Muted, "rules": map[bool]string{true: "1"}[x.Rules]})
	}
	writeJSON(w, map[string]any{"vars": ooxml.PageCSS(t), "active": themeItem(t, r.URL.Query().Get("lang"), gdocs.DefaultTheme()), "name": t.Name, "default": docsTheme("").Name, "themes": list})
}

// withoutTitleHeading treu el «# Títol» del principi de md si és el títol
// del document: el docx ja el posa a dalt, amb l'estil Title.
func withoutTitleHeading(md, title string) string {
	first, rest, _ := strings.Cut(strings.TrimLeft(md, "\n"), "\n")
	if h, ok := strings.CutPrefix(first, "# "); ok && strings.EqualFold(strings.TrimSpace(h), strings.TrimSpace(title)) {
		return strings.TrimLeft(rest, "\n")
	}
	return md
}

// docsTheme és el tema d'un document de Gregal Docs (gdocs.ThemeOf): el
// que s'hagi triat o, sense, la marca activa si n'hi ha una i, si no,
// «gregal». Un nom desconegut és com no triar-ne cap.
func docsTheme(name string) ooxml.Theme { return gdocs.ThemeOf(name) }

// handleDocStream envia un event `block` per cada canvi del document des
// que s'obre. Les capçaleres surten de seguida, ja subscrit, perquè el
// client pugui llegir el document després sense perdre cap canvi.
//
//	GET /api/docs/{id}/stream
func (s *Server) handleDocStream(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET required", http.StatusMethodNotAllowed)
		return
	}
	st, ok := s.docStore(w, r)
	if !ok {
		return
	}
	d, changes, stop, err := st.ReadAndWatch(r.PathValue("id"))
	if docWriteErr(w, err) {
		return
	}
	defer stop()
	w.Header().Set("X-Accel-Buffering", "no")
	if r.URL.Query().Get("snapshot") == "1" {
		w.Header().Set("X-Gregal-Doc-Snapshot", "1")
	}
	emit, stopHeartbeat := sseWithHeartbeat(w, r.Context(), 15*time.Second)
	defer stopHeartbeat()
	snapshot := r.URL.Query().Get("snapshot") == "1"
	if snapshot {
		d.Deleted = nil
		emit("snapshot", struct {
			gdocs.Doc
			Pending int `json:"pending_suggestions,omitempty"`
		}{d, d.PendingSuggestions()})
	} else {
		emit("ping", map[string]any{})
	}
	d = gdocs.Doc{}
	for {
		select {
		case <-r.Context().Done():
			return
		case c, open := <-changes:
			if !open {
				return
			}
			if c.Op == "batch" && !snapshot {
				for _, item := range c.Batch {
					emit("block", item)
				}
			} else {
				emit("block", c)
			}
		}
	}
}

// maxDocImage és la mida més gran d'una imatge que la persona posa en un document.
const maxDocImage = 10 << 20

// handleDocImages desa a la carpeta del document una imatge que la persona
// hi posa. El cos és la imatge (PNG, JPEG o GIF); la resposta, la ruta que
// va al markdown, ![peu](images/<nom>).
//
//	POST /api/docs/{id}/images → {path}
func (s *Server) handleDocImages(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	st, ok := s.docStore(w, r)
	if !ok {
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxDocImage))
	var big *http.MaxBytesError
	if errors.As(err, &big) {
		writeJSONStatus(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "image: 10 MB at most"})
		return
	}
	if err != nil {
		writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	path, err := st.AddImage(r.PathValue("id"), data)
	if !docWriteErr(w, err) {
		writeJSON(w, map[string]string{"path": path})
	}
}

// handleDocImage serveix una imatge de la carpeta del document; cap altra.
//
//	GET /api/docs/{id}/images/{name}
func (s *Server) handleDocImage(w http.ResponseWriter, r *http.Request) {
	st, d, ok := s.sessionDoc(w, r)
	if !ok {
		return
	}
	p, err := st.ImagePath(d.ID, "images/"+r.PathValue("name"))
	if err != nil {
		writeJSONStatus(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeFile(w, r, p)
}

// handleDocPage serveix un document a pàgina sencera, la finestra pròpia
// que s'obre des del panell: el mateix panell (docs-panel.js) sense la
// resta de l'app, amb el menú «Fitxer» i la descàrrega però sense «Obre en
// una finestra» ni tancar (a Android, sense capçalera: l'app hi posa la seva). Sense comptes, un id que no és del projecte de la sessió
// (?session=) és un 404. Amb comptes la navegació no porta el token i no
// se sap de qui és la sessió (ni se'n crea cap): ho diu la pàgina en llegir
// /api/docs/{id}.
//
//	GET /app/doc/{id}?session=
func (h *Hub) handleDocPage(w http.ResponseWriter, r *http.Request) {
	if d := h.def; d.Token == "" && (d.users == nil || !d.users.Actiu()) {
		if _, _, ok := h.resolve(r).sessionDoc(w, r); !ok {
			return
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = io.WriteString(w, `<!doctype html><html lang="ca"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Gregal</title><style>`+tema.CSSRoot()+
		`html,body{margin:0;height:100%;background:var(--panel);color:var(--ink);font:14px/1.55 system-ui,sans-serif}#workbench{display:flex;height:100%}`+
		`body #docsPanel{position:static;flex:1;width:auto;border:0;box-shadow:none}body #docsPanel :is(#docsWindow,#docsClose){display:none}html.android #docsPanel header{display:none}`+
		// El diàleg de confirmació de l'app (ask.js), amb els seus estils: sense ells cauria al del navegador.
		`.ask-dialog{border:1px solid var(--line-hi);border-radius:10px;background:var(--panel);color:inherit;padding:0;max-width:440px;width:calc(100% - 32px)}.ask-dialog::backdrop{background:rgba(0,0,0,.45)}`+
		`.ask-form{display:flex;flex-direction:column;gap:14px;padding:18px}.ask-text{margin:0;line-height:1.5;white-space:pre-line;overflow-wrap:anywhere}.ask-actions{display:flex;justify-content:flex-end;gap:8px}`+
		`.ask-actions button{font:inherit;padding:7px 14px;border-radius:8px;border:1px solid var(--line-hi);background:transparent;color:inherit;cursor:pointer}`+
		`.ask-actions button[type=submit]{background:var(--accent);border-color:var(--accent);color:var(--on-accent,#fff)}.ask-actions button.danger[type=submit]{background:var(--red);border-color:var(--red);color:#fff}</style>`+
		`<script>(()=>{let t='';try{t=(JSON.parse(localStorage.getItem('gregal_brand_cache')||'null')||{}).theme||localStorage.getItem('gregal_tema')||''}catch(e){}`+
		`if(!t||t==='sistema')t=matchMedia('(prefers-color-scheme: dark)').matches?'dark':'light';document.documentElement.setAttribute('data-theme',t);if(window.GregalAndroid)document.documentElement.classList.add('android')})()</script>`+
		`<link rel="stylesheet" href="/app/design-studio.css"></head><body><div id="workbench"></div><script src="/app/md.js"></script><script src="/app/vendor/prosemirror.min.js"></script><script src="/app/docs-paper.js"></script><script src="/app/docs-workspace.js"></script><script src="/app/docs-editor.js"></script><script src="/app/doc-view.js"></script><script src="/app/docs-inserts.js"></script><script src="/app/deck-view.js"></script><script src="/app/sheet-model.js"></script><script src="/app/sheet-summary.js"></script><script src="/app/ask.js"></script><script src="/app/deck-data.js"></script><script src="/app/deck-player.js"></script><script src="/app/deck-workspace.js"></script><script src="/app/sheet-tools.js"></script><script src="/app/sheet-view.js"></script><script src="/app/docs-studio.js"></script><script src="/app/docs-ai.js"></script>`+
		`<script type="module" src="/app/design-studio.js"></script><script type="module" src="/app/doc-page.js"></script></body></html>`)
}

// handleDocBlocks insereix blocs que escriu la persona: md es parteix com
// fa l'eina, i la resposta porta els blocs nous en ordre.
//
//	POST /api/docs/{id}/blocks {after, md}
//	POST /api/docs/{id}/blocks {after, slide} (una presentació)
//	POST /api/docs/{id}/blocks {after, name} (un full nou en un full de càlcul)
func (s *Server) handleDocBlocks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	var q struct {
		After, MD, Name string
		Slide           *ooxml.SlideSpec
	}
	if json.NewDecoder(r.Body).Decode(&q) != nil || (strings.TrimSpace(q.MD) == "" && q.Slide == nil && strings.TrimSpace(q.Name) == "") {
		writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "md, slide or name required"})
		return
	}
	st, ok := s.docStore(w, r)
	if !ok {
		return
	}
	var d gdocs.Doc
	var err error
	switch {
	case q.Slide != nil:
		d, err = st.InsertSlide(r.PathValue("id"), q.After, *q.Slide, gdocs.AuthorUser)
	case strings.TrimSpace(q.Name) != "":
		d, err = st.InsertSheet(r.PathValue("id"), q.After, q.Name, gdocs.AuthorUser)
	default:
		d, err = st.Insert(r.PathValue("id"), q.After, q.MD, gdocs.AuthorUser)
	}
	if docWriteErr(w, err) {
		return
	}
	nous := []gdocs.Block{}
	for _, b := range d.Blocks {
		if b.Since == d.Version {
			nous = append(nous, b)
		}
	}
	writeJSON(w, map[string]any{"version": d.Version, "blocks": nous})
}

// handleDocBlock canvia o esborra un bloc com a persona. base_version és
// la versió del bloc que la persona tenia: si algú l'ha canviat després,
// 409 amb el bloc d'ara, i no es toca res.
//
//	PUT /api/docs/{id}/blocks/{block} {md, base_version}
//	PUT /api/docs/{id}/blocks/{block} {cells, base_version} (un full)
//	PUT /api/docs/{id}/blocks/{block} {slide, base_version} (una diapositiva)
//	DELETE /api/docs/{id}/blocks/{block}?base_version=N
func (s *Server) handleDocBlock(w http.ResponseWriter, r *http.Request) {
	var q struct {
		MD string `json:"md"`
		gdocs.SheetPatch
		Slide *ooxml.SlideSpec `json:"slide"`
		Base  int              `json:"base_version"`
	}
	switch r.Method {
	case http.MethodPut:
		if json.NewDecoder(r.Body).Decode(&q) != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
			return
		}
		if q.Cells != nil && len(q.Cells) == 0 {
			writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "cells: no cells to set"})
			return
		}
	case http.MethodDelete:
		var err error
		if q.Base, err = strconv.Atoi(r.URL.Query().Get("base_version")); err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "base_version required"})
			return
		}
	default:
		http.Error(w, "PUT or DELETE", http.StatusMethodNotAllowed)
		return
	}
	st, ok := s.docStore(w, r)
	if !ok {
		return
	}
	id, block := r.PathValue("id"), r.PathValue("block")
	if r.Method == http.MethodDelete {
		d, err := st.Delete(id, block, gdocs.AuthorUser, q.Base)
		if !docWriteErr(w, err) {
			writeJSON(w, map[string]any{"version": d.Version})
		}
		return
	}
	var d gdocs.Doc
	var err error
	switch {
	case q.Cells != nil || q.Formats != nil || q.Charts != nil || q.Name != "" || q.Frozen != nil || q.Widths != nil:
		d, err = st.EditSheet(id, block, q.SheetPatch, gdocs.AuthorUser, q.Base)
	case q.Slide != nil:
		d, err = st.ReplaceSlide(id, block, *q.Slide, gdocs.AuthorUser, q.Base)
	default:
		d, err = st.Replace(id, block, q.MD, gdocs.AuthorUser, q.Base)
	}
	if docWriteErr(w, err) {
		return
	}
	for _, b := range d.Blocks {
		if b.ID == block {
			writeJSON(w, map[string]any{"version": d.Version, "block": b})
		}
	}
}

// docWriteErr respon l'error d'una escriptura, si n'hi ha.
func docWriteErr(w http.ResponseWriter, err error) bool {
	var c *gdocs.ConflictError
	switch {
	case err == nil:
		return false
	case errors.Is(err, gdocs.ErrNewerVersion):
		writeJSONStatus(w, http.StatusConflict, map[string]string{"error": err.Error()})
	case errors.As(err, &c):
		writeJSONStatus(w, http.StatusConflict, map[string]any{"error": err.Error(), "block": c.Block})
	case errors.Is(err, gdocs.ErrNotFound), errors.Is(err, gdocs.ErrBlockNotFound):
		writeJSONStatus(w, http.StatusNotFound, map[string]string{"error": err.Error()})
	case errors.Is(err, gdocs.ErrInvalid):
		writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	default:
		writeJSONStatus(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return true
}

// Les sortides de l'eina doc que han escrit: «Created document <id>» i
// «Document <id> · …» (agent/doc_tool.go).
var docToolOut = regexp.MustCompile(`^(?:Created document|Document) ([a-z0-9]+) `)

// docChangedID és el document que una crida a doc ha creat o canviat, o ""
// si la crida només l'ha llegit.
func docChangedID(argsJSON, out string) string {
	var a struct{ Action string }
	if json.Unmarshal([]byte(argsJSON), &a) != nil {
		return ""
	}
	switch strings.ToLower(strings.TrimSpace(a.Action)) {
	case "create", "insert", "replace", "set_cells", "delete":
	default:
		return ""
	}
	if m := docToolOut.FindStringSubmatch(out); m != nil {
		return m[1]
	}
	return ""
}

// emitDocChanged avisa la sessió que l'agent ha creat o canviat un
// document de root, perquè la web l'obri al panell lateral. scope, si no
// és buit, és el que el client ha de passar a les rutes (mine: els dels
// vents).
func (s *Server) emitDocChanged(emit func(string, any), root, scope, argsJSON, out string) {
	id := docChangedID(argsJSON, out)
	if id == "" {
		return
	}
	open := gdocs.Open
	if scope == "mine" {
		open = gdocs.OpenAt
	}
	st, err := open(root)
	if err != nil {
		return
	}
	if d, err := st.Get(id); err == nil {
		ev := map[string]string{"id": d.ID, "title": d.Title}
		if scope != "" {
			ev["scope"] = scope
		}
		emit("doc_changed", ev)
	}
}
