package agent

import (
	"context"
	"fmt"
	"log"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"encoding/json"
	"gregal/internal/knowledge"
	"gregal/internal/tools"
)

// formatMida és la mida d'un fitxer en paraules d'humà.
func formatMida(b int64) string {
	switch {
	case b >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(b)/(1<<30))
	case b >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(b)/(1<<20))
	case b >= 1<<10:
		return fmt.Sprintf("%.0f kB", float64(b)/(1<<10))
	}
	return fmt.Sprintf("%d B", b)
}

// Exec executa una eina amb l'etiqueta de sessió per defecte (TUI,
// headless, Telegram: allà només n'hi ha una).
func Exec(name, argsJSON string) (out string, images []string, err error) {
	return ExecSess(procSession, name, argsJSON)
}

// ExecSess és el mateix dient de quina sessió ve. Importa per als
// processos de segon pla: queden etiquetats amb ella, i és el que fa que
// surtin al Terminal de la pestanya que els ha engegat i que es matin en
// tancar-la. Abans tots duien "agent" i cap de les dues coses passava.
func ExecSess(session, name, argsJSON string) (out string, images []string, err error) {
	return ExecIn(session, "", name, argsJSON)
}

// ExecIn és el mateix dient també ON: el workspace de la sessió. Amb dir
// buit es treballa al directori del procés, que és el que volen el TUI i
// el headless. Vegeu resolArgs.
func ExecIn(session, dir, name, argsJSON string) (out string, images []string, err error) {
	return ExecCtx(context.Background(), session, dir, name, argsJSON)
}

// execCtxEina és el cos d'ExecCtx (lifecycle.go), sense els hooks
// post_tool: executa l'eina amb el context del torn.
func execCtxEina(ctx context.Context, session, dir, name, argsJSON string) (out string, images []string, err error) {
	if err := ctx.Err(); err != nil {
		return "", nil, err
	}
	// El que ve de fora (web, navegador, GitHub, MCP) arriba al model marcat
	// com a dades (extern.go). El text de l'error no: és del Gregal.
	defer func() { out = MarcaExtern(name, out) }()
	// Foto git abans d'una ordre de shell que pot escriure (gitcheckpoint.go):
	// el propietari és el de MarkConvoFor ("" al TUI i al Telegram).
	checkpointAbansDe(session, dir, name, argsJSON)
	owner := session
	session = executionSession(ctx, session, name)
	argsJSON = resolArgs(dir, argsJSON)
	// Última porta dels magatzems de claus del Gregal (secrets.go): val per
	// a tot executor, també els que no passen per la política.
	if err := BlocaSecretPropi(dir, name, argsJSON); err != nil {
		return "", nil, err
	}
	// Què ha llegit i editat el model (tools/seguiment.go): la guarda de
	// lectura abans d'editar i el «sense canvis» de les relectures.
	seg := tools.SeguimentDe(session)
	seg.NouPas()
	switch name {
	case "preview":
		return previewRequest(argsJSON)
	case "dashboard_save":
		return "", nil, fmt.Errorf("dashboard_save requires the Gregal web server (web, desktop or Android), not the CLI; show the charts as gregal-plot blocks instead")
	case "connector":
		// Al procés (TUI, Telegram): els comptes de Google locals.
		if out, ok, err := runLocalConnector(ctx, argsJSON); ok {
			return out, nil, err
		}
		return "", nil, fmt.Errorf("%s requires the Gregal web server (web, desktop or Android), not the CLI", name)
	case "app", "publish", "wind", "tunnel", "calendar", "mail", "notes":
		return "", nil, fmt.Errorf("%s requires the Gregal web server (web, desktop or Android), not the CLI", name)
	case "read":
		var a struct {
			Path   string `json:"path"`
			Offset int    `json:"offset"`
			Limit  int    `json:"limit"`
		}
		if err := json.Unmarshal([]byte(argsJSON), &a); err != nil {
			return "", nil, err
		}
		if esNotebook(a.Path) {
			return readNotebook(seg, a.Path)
		}
		out, err := seg.Read(a.Path, a.Offset, a.Limit)
		if err != nil {
			return "", nil, err
		}
		return "llegit " + a.Path + "\n" + out, nil, nil
	case "office_read":
		var oa struct {
			Path   string `json:"path"`
			Detail string `json:"detail"`
		}
		if err := json.Unmarshal([]byte(argsJSON), &oa); err != nil {
			return "", nil, err
		}
		oout, oerr := tools.OfficeReadDetail(oa.Path, oa.Detail)
		if oerr != nil {
			return "", nil, oerr
		}
		limit := 12000
		if oa.Detail == "full" {
			limit = 40000
		}
		if len(oout) > limit {
			oout = oout[:limit] + "\n… (retallat; demana detail=full o llegeix per parts)"
		}
		return "llegit " + oa.Path + "\n" + oout, nil, nil
	case "notebook":
		return execNotebook(ctx, seg, dir, argsJSON)
	case "office_render":
		var orr struct {
			Path   string `json:"path"`
			Pages  string `json:"pages"`
			QAOnly bool   `json:"qa_only"`
		}
		if err := json.Unmarshal([]byte(argsJSON), &orr); err != nil {
			return "", nil, err
		}
		out, imgs, err := tools.OfficeRender(ctx, tools.RenderOpts{Path: orr.Path, Pages: orr.Pages, QAOnly: orr.QAOnly})
		if err != nil {
			return "", nil, err
		}
		return out, imgs, nil
	case "office_open":
		var oo struct {
			Path string `json:"path"`
		}
		if err := json.Unmarshal([]byte(argsJSON), &oo); err != nil {
			return "", nil, err
		}
		oout, oerr := tools.OfficeOpen(oo.Path)
		if oerr != nil {
			return "", nil, oerr
		}
		return oout, nil, nil
	case "office_edit":
		var oe struct {
			Path       string          `json:"path"`
			Op         string          `json:"op"`
			Sheet      string          `json:"sheet"`
			Cell       string          `json:"cell"`
			Value      json.RawMessage `json:"value"`
			Find       string          `json:"find"`
			Replace    string          `json:"replace"`
			Content    string          `json:"content"`
			Anchor     string          `json:"anchor"`
			Position   string          `json:"position"`
			Text       string          `json:"text"`
			Author     string          `json:"author"`
			Regex      bool            `json:"regex"`
			IgnoreCase bool            `json:"ignore_case"`
			Track      bool            `json:"track"`
			All        bool            `json:"all"`
			Slide      int             `json:"slide"`
			To         int             `json:"to"`
			Layout     string          `json:"layout"`
			Spec       json.RawMessage `json:"spec"`
			Shapes     map[string]any  `json:"shapes"`
			Cells      map[string]any  `json:"cells"`
			Vars       map[string]any  `json:"vars"`
		}
		if err := json.Unmarshal([]byte(argsJSON), &oe); err != nil {
			return "", nil, err
		}
		out, err := tools.OfficeEdit(tools.EditOpts{
			Path: oe.Path, Op: oe.Op, Sheet: oe.Sheet, Cell: oe.Cell, Value: rawText(oe.Value),
			Find: oe.Find, Replace: oe.Replace, Content: oe.Content, Anchor: oe.Anchor, Position: oe.Position,
			Text: oe.Text, Author: oe.Author, Regex: oe.Regex, IgnoreCase: oe.IgnoreCase, Track: oe.Track, All: oe.All,
			Slide: oe.Slide, To: oe.To, Layout: oe.Layout, Spec: rawText(oe.Spec),
			Shapes: strMap(oe.Shapes), Cells: strMap(oe.Cells), Vars: strMap(oe.Vars),
		})
		if err != nil {
			return "", nil, err
		}
		return out, nil, nil
	case "pdf_read":
		var pr struct {
			Path   string `json:"path"`
			Pages  string `json:"pages"`
			Detail string `json:"detail"`
		}
		if err := json.Unmarshal([]byte(argsJSON), &pr); err != nil {
			return "", nil, err
		}
		pout, pimgs, perr := tools.PdfRead(ctx, tools.PdfReadOpts{Path: pr.Path, Pages: pr.Pages, Detail: pr.Detail})
		if perr != nil {
			return "", nil, perr
		}
		if len(pout) > 40000 {
			pout = pout[:40000] + "\n… (retallat; demana pages=\"N-M\" per llegir la resta)"
		}
		return "llegit " + pr.Path + "\n" + pout, pimgs, nil
	case "pdf_create":
		var pc struct {
			Path        string `json:"path"`
			Title       string `json:"title"`
			Author      string `json:"author"`
			Content     string `json:"content"`
			Page        string `json:"page"`
			Landscape   bool   `json:"landscape"`
			PageNumbers *bool  `json:"page_numbers"`
			Overwrite   bool   `json:"overwrite"`
		}
		if err := json.Unmarshal([]byte(argsJSON), &pc); err != nil {
			return "", nil, err
		}
		out, err := tools.PdfCreate(ctx, tools.PdfCreateOpts{Path: pc.Path, Title: pc.Title, Author: pc.Author, Content: pc.Content,
			Page: pc.Page, Landscape: pc.Landscape, NoPageNumbers: pc.PageNumbers != nil && !*pc.PageNumbers, Overwrite: pc.Overwrite})
		if err != nil {
			return "", nil, err
		}
		return out, nil, nil
	case "pdf_edit":
		var pe struct {
			Path      string          `json:"path"`
			Op        string          `json:"op"`
			Out       string          `json:"out"`
			Paths     []string        `json:"paths"`
			Pages     json.RawMessage `json:"pages"`
			Degrees   int             `json:"degrees"`
			Span      int             `json:"span"`
			At        json.RawMessage `json:"at"`
			Text      string          `json:"text"`
			Position  string          `json:"position"`
			X         float64         `json:"x"`
			Y         float64         `json:"y"`
			W         float64         `json:"w"`
			H         float64         `json:"h"`
			Size      int             `json:"size"`
			Color     string          `json:"color"`
			Opacity   float64         `json:"opacity"`
			Rotation  float64         `json:"rotation"`
			Kind      string          `json:"kind"`
			URL       string          `json:"url"`
			Author    string          `json:"author"`
			Fields    map[string]any  `json:"fields"`
			Overwrite bool            `json:"overwrite"`
		}
		if err := json.Unmarshal([]byte(argsJSON), &pe); err != nil {
			return "", nil, err
		}
		// "path" ja ve resolt (resolArgs); out i paths, contra el projecte.
		abs := func(p string) string {
			if p != "" && dir != "" && !tools.IsRooted(p) {
				return filepath.Join(dir, p)
			}
			return p
		}
		for i := range pe.Paths {
			pe.Paths[i] = abs(pe.Paths[i])
		}
		out, err := tools.PdfEdit(ctx, tools.PdfEditOpts{
			Path: pe.Path, Op: pe.Op, Out: abs(pe.Out), Paths: pe.Paths, Pages: rawText(pe.Pages),
			Degrees: pe.Degrees, Span: pe.Span, At: rawText(pe.At), Text: pe.Text, Position: pe.Position,
			X: pe.X, Y: pe.Y, W: pe.W, H: pe.H, Size: pe.Size, Color: pe.Color, Opacity: pe.Opacity,
			Rotation: pe.Rotation, Kind: pe.Kind, URL: pe.URL, Author: pe.Author, Fields: strMap(pe.Fields),
			Overwrite: pe.Overwrite,
		})
		if err != nil {
			return "", nil, err
		}
		return out, nil, nil
	case "screenshot":
		var sa tools.ScreenshotArgs
		if err := json.Unmarshal([]byte(argsJSON), &sa); err != nil {
			return "", nil, err
		}
		if sa.Target == "page" {
			return tools.ScreenshotPage(ctx, sa)
		}
		path, err := tools.Screenshot(ctx, sa)
		if err != nil {
			return "", nil, err
		}
		dataURL, err := tools.ReadImageDataURL(path)
		if err != nil {
			return "", nil, err
		}
		return "captura adjunta: " + path, []string{dataURL}, nil
	case "read_image":
		var ia struct {
			Path string `json:"path"`
		}
		if err := json.Unmarshal([]byte(argsJSON), &ia); err != nil {
			return "", nil, err
		}
		dataURL, err := tools.ReadImageDataURL(ia.Path)
		if err != nil {
			return "", nil, err
		}
		return "imatge adjunta: " + ia.Path, []string{dataURL}, nil
	case "bash":
		var a struct {
			Command string          `json:"command"`
			Timeout json.RawMessage `json:"timeout"`
		}
		if err := json.Unmarshal([]byte(argsJSON), &a); err != nil {
			return "", nil, err
		}
		if len(a.Timeout) == 0 && tools.RecursiveSearch(a.Command) {
			// A timed-out scan must not keep walking in the background. A
			// deliberate long search says so with its own timeout.
			out, err := tools.BashCtx(ctx, dir, a.Command, searchTimeout)
			if err != nil && strings.Contains(err.Error(), "timeout") {
				return out, nil, fmt.Errorf("search timeout (%s): narrow the directory or use the bounded grep/glob tools, which skip dependencies and nested checkouts. If the whole tree is really needed, pass a larger timeout", searchTimeout)
			}
			return out, nil, err
		}
		// The detached process store is available through bash_output. A
		// command with vault values must finish on the path that masks them.
		if bashDetachOn(ctx) && len(tools.ExtraEnv(ctx)) == 0 {
			out, err := bashForeground(ctx, session, dir, a.Command, BashTimeout(a.Timeout))
			return out, nil, err
		}
		out, err := tools.BashCtx(ctx, dir, a.Command, BashTimeout(a.Timeout))
		return out, nil, err
	case "bash_background":
		var a struct {
			Command string  `json:"command"`
			Capture string  `json:"capture"`
			Settle  float64 `json:"settle"`
			Keep    bool    `json:"keep"`
		}
		if err := json.Unmarshal([]byte(argsJSON), &a); err != nil {
			return "", nil, err
		}
		if t := titolDeFinestra(a.Capture); t != "" {
			return engegaICaptura(ctx, session, procDirOr(dir), a.Command, t, a.Settle, a.Keep)
		}
		p, err := Procs().StartCtx(ctx, session, procDirOr(dir), a.Command)
		if err != nil {
			return "", nil, err
		}
		// Un procés que peta de seguida (ordre inexistent) ha de dir-ho
		// ara, no d'aquí a tres passos.
		if p.Wait(400 * time.Millisecond) {
			return p.Describe() + "\n" + p.Tail(40), nil, nil
		}
		return "engegat en segon pla amb id " + p.ID + " (" + a.Command + "). Llegeix-ne la sortida amb bash_output.", nil, nil
	case "bash_output":
		var a struct {
			ID    string  `json:"id"`
			Lines int     `json:"lines"`
			Wait  float64 `json:"wait"`
			Until string  `json:"until"`
		}
		if err := json.Unmarshal([]byte(argsJSON), &a); err != nil {
			return "", nil, err
		}
		p := Procs().GetForSession(session, a.ID)
		if p == nil {
			return "", nil, fmt.Errorf("procés %q desconegut", a.ID)
		}
		n := a.Lines
		if n <= 0 || n > 400 {
			n = 120
		}
		nota := ""
		if a.Wait > 0 || a.Until != "" {
			nota = esperaProces(ctx, p, a.Wait, a.Until)
		}
		return nota + p.Describe() + "\n" + p.Tail(n), nil, nil
	case "bash_kill":
		var a struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal([]byte(argsJSON), &a)
		if strings.TrimSpace(a.ID) == "" {
			list := Procs().ListForSession(session)
			if len(list) == 0 {
				return "cap procés en segon pla", nil, nil
			}
			var b strings.Builder
			for _, sn := range list {
				estat := "acabat"
				if sn.Running {
					estat = "en marxa"
				}
				fmt.Fprintf(&b, "%s · %s · %s\n", sn.ID, estat, sn.Cmd)
			}
			return b.String(), nil, nil
		}
		if !Procs().KillForSession(session, a.ID) {
			return "", nil, fmt.Errorf("procés %q desconegut", a.ID)
		}
		return "aturat " + a.ID, nil, nil
	case "write":
		var a struct {
			Path    string  `json:"path"`
			Content *string `json:"content"`
			Append  bool    `json:"append"`
		}
		if err := json.Unmarshal([]byte(argsJSON), &a); err != nil {
			return "", nil, err
		}
		// Sense content (no "" explícit) és una resposta tallada pel límit de
		// sortida de la qual només ha arribat el path: escriure-la buidaria
		// el fitxer i el model ho tornaria a provar igual.
		if a.Content == nil {
			return "", nil, fmt.Errorf("write %s: the content argument did not arrive, most likely because your reply was cut off by the output token limit; nothing was written. Write the file in parts: the first part with write, then the rest with write and append: true, each call under ~8,000 tokens", a.Path)
		}
		if esNotebook(a.Path) {
			return "", nil, errNotebookAmbText(a.Path)
		}
		if err := seg.GuardaEscriptura(a.Path); err != nil {
			return "", nil, err
		}
		// «escrit …» també per a append: els clients hi reconeixen un write
		// que ha anat bé.
		escriu, nota := tools.Write, ""
		if a.Append {
			escriu, nota = tools.Append, " afegits al final"
		}
		n, err := escriu(a.Path, []byte(*a.Content))
		if err != nil {
			return "", nil, err
		}
		apendix := apendixEdicio(ctx, a.Path, *a.Content)
		seg.Coneix(a.Path)
		return fmt.Sprintf("escrit %s (%d bytes%s)", a.Path, n, nota) + apendix, nil, nil
	case "edit":
		var a struct {
			Path string `json:"path"`
			Old  string `json:"old_string"`
			New  string `json:"new_string"`
			All  bool   `json:"replace_all"`
		}
		if err := json.Unmarshal([]byte(argsJSON), &a); err != nil {
			return "", nil, err
		}
		if esNotebook(a.Path) {
			return "", nil, errNotebookAmbText(a.Path)
		}
		edit := seg.Edit
		if a.All {
			edit = seg.EditAll
		}
		nota, err := edit(a.Path, a.Old, a.New)
		if err != nil {
			return "", nil, err
		}
		apendix := apendixEdicio(ctx, a.Path, a.New)
		seg.Coneix(a.Path)
		return "edit aplicat a " + a.Path + nota + apendix, nil, nil
	case "patch":
		var pa struct {
			Path  string `json:"path"`
			Edits []struct {
				Old       string `json:"old"`
				New       string `json:"new"`
				AfterLine int    `json:"after_line"`
			} `json:"edits"`
		}
		if err := json.Unmarshal([]byte(argsJSON), &pa); err != nil {
			return "", nil, err
		}
		if esNotebook(pa.Path) {
			return "", nil, errNotebookAmbText(pa.Path)
		}
		ops := make([]tools.PatchOp, 0, len(pa.Edits))
		for _, e := range pa.Edits {
			ops = append(ops, tools.PatchOp{Old: e.Old, New: e.New, AfterLine: e.AfterLine})
		}
		nota, err := seg.Patch(pa.Path, ops)
		if err != nil {
			return "", nil, err
		}
		changes := make([]string, len(ops))
		for i, op := range ops {
			changes[i] = op.New
		}
		apendix := apendixEdicio(ctx, pa.Path, changes...)
		seg.Coneix(pa.Path)
		return fmt.Sprintf("patch aplicat a %s (%d edicions)", pa.Path, len(ops)) + nota + apendix, nil, nil
	case "grep":
		var a struct {
			Pattern string `json:"pattern"`
			Dir     string `json:"dir"`
			Include string `json:"include"`
		}
		if err := json.Unmarshal([]byte(argsJSON), &a); err != nil {
			return "", nil, err
		}
		// Els .env del projecte es busquen; els de fora, no (tools/secrets.go).
		out, err := tools.GrepProjecte(a.Pattern, a.Dir, a.Include, 50, procDirOr(dir))
		return shortPaths(out, dir, a.Dir), nil, err
	case "glob":
		var a struct {
			Pattern string `json:"pattern"`
			Dir     string `json:"dir"`
		}
		if err := json.Unmarshal([]byte(argsJSON), &a); err != nil {
			return "", nil, err
		}
		out, err := tools.Glob(a.Pattern, a.Dir, 100)
		return shortPaths(out, dir, a.Dir), nil, err
	case "symbols":
		out, err := symbolsTool(dir, argsJSON)
		return out, nil, err
	case "lsp":
		out, err := lspTool(ctx, dir, seg, argsJSON)
		return out, nil, err
	case "web_search":
		var a struct {
			Query string `json:"query"`
			Count int    `json:"count"`
		}
		if err := json.Unmarshal([]byte(argsJSON), &a); err != nil {
			return "", nil, err
		}
		out, err := tools.WebSearchCtx(ctx, a.Query, a.Count)
		return out, nil, err
	case "web_images":
		var a struct {
			Query string `json:"query"`
			Count int    `json:"count"`
		}
		if err := json.Unmarshal([]byte(argsJSON), &a); err != nil {
			return "", nil, err
		}
		out, err := tools.WebImages(ctx, a.Query, a.Count)
		return out, nil, err
	case "send_file":
		var a struct {
			Path string `json:"path"`
		}
		if err := json.Unmarshal([]byte(argsJSON), &a); err != nil {
			return "", nil, err
		}
		enllac, nom, mida, err := tools.PublicaFitxer(ctx, a.Path)
		if err != nil {
			return "no s'ha pogut enviar: " + err.Error(), nil, nil
		}
		// El model ha de copiar l'enllaç tal qual: si el retoca, el mòbil no el pot obrir.
		return "Enviat. Copia aquesta línia a la resposta, sense canviar-la: [" + nom + "](" + enllac + ") (" + formatMida(mida) + ")", nil, nil
	case "web_fetch":
		var a struct {
			URL      string `json:"url"`
			Find     string `json:"find"`
			MaxChars int    `json:"max_chars"`
			Raw      bool   `json:"raw"`
		}
		if err := json.Unmarshal([]byte(argsJSON), &a); err != nil {
			return "", nil, err
		}
		out, err := tools.WebFetchOpts_Ctx(ctx, a.URL, tools.WebFetchOpts{MaxChars: a.MaxChars, Find: a.Find, Raw: a.Raw})
		return out, nil, err
	case "gh_issue", "gh_pr":
		out, err := tools.GitHubCtx(ctx, name, argsJSON)
		return out, nil, err
	case "git_commit":
		out, err := tools.GitCommitTool(owner, procDirOr(dir), argsJSON)
		return out, nil, err
	case "gh_pr_create":
		out, err := tools.GHPRCreateTool(ctx, procDirOr(dir), argsJSON)
		return out, nil, err
	case "browser":
		var ba map[string]any
		if err := json.Unmarshal([]byte(argsJSON), &ba); err != nil {
			return "", nil, err
		}
		action, _ := ba["action"].(string)
		// Els fitxers a pujar (upload) són relatius a la carpeta del projecte.
		ba["_dir"] = procDirOr(dir)
		return tools.AgentBrowserAction(ctx, session, action, ba)
	case "office_create":
		var oc struct {
			Path               string          `json:"path"`
			Title              string          `json:"title"`
			Subtitle           string          `json:"subtitle"`
			Content            string          `json:"content"`
			Template           string          `json:"template"`
			Theme              string          `json:"theme"`
			Author             string          `json:"author"`
			Spec               json.RawMessage `json:"spec"`
			Vars               map[string]any  `json:"vars"`
			Page               string          `json:"page"`
			Landscape          bool            `json:"landscape"`
			PageNumbers        *bool           `json:"page_numbers"`
			KeepTemplateSlides bool            `json:"keep_template_slides"`
			Overwrite          bool            `json:"overwrite"`
		}
		if err := json.Unmarshal([]byte(argsJSON), &oc); err != nil {
			return "", nil, err
		}
		tpl := oc.Template
		if tpl != "" && !filepath.IsAbs(tpl) && dir != "" {
			tpl = filepath.Join(dir, tpl)
		}
		out, err := tools.OfficeCreateOpts(tools.CreateOpts{
			Path: oc.Path, Title: oc.Title, Subtitle: oc.Subtitle, Content: oc.Content, Template: tpl,
			Theme: oc.Theme, Author: oc.Author, Spec: rawText(oc.Spec), Vars: strMap(oc.Vars), Page: oc.Page,
			Landscape: oc.Landscape, NoPageNumbers: oc.PageNumbers != nil && !*oc.PageNumbers,
			KeepTemplateSlides: oc.KeepTemplateSlides, Overwrite: oc.Overwrite, BaseDir: dir,
		})
		if err != nil {
			return "", nil, err
		}
		return out, nil, nil
	case "question":
		// Sense UI interactiva (headless/loop) no es pot triar: es guia
		// el model perquè demani per text en comptes de bloquejar-se.
		q, opts, err := tools.ParseQuestion(argsJSON)
		if err != nil {
			return "", nil, err
		}
		_ = q
		_ = opts
		return PreguntaSenseUI, nil, nil
	case "todowrite":
		var tw struct {
			Items []struct {
				Title  string `json:"title"`
				Status string `json:"status"`
			} `json:"items"`
		}
		if err := json.Unmarshal([]byte(argsJSON), &tw); err != nil {
			return "", nil, err
		}
		items := make([]tools.TodoItem, 0, len(tw.Items))
		for _, it := range tw.Items {
			items = append(items, tools.TodoItem{Title: it.Title, Status: it.Status})
		}
		tools.TodoSet(items)
		return tools.TodoRender(), nil, nil
	case "todoread":
		return tools.TodoRender(), nil, nil
	case "skill":
		// El paràmetre es diu `name`; `nom` era el d'abans i encara arriba
		// de models i sessions que el van aprendre.
		var a struct {
			Name string `json:"name"`
			Nom  string `json:"nom"`
			File string `json:"file"`
			// save: la skill que l'agent desa (vegeu DesaSkill).
			Action      string `json:"action"`
			Description string `json:"description"`
			Body        string `json:"body"`
		}
		if err := json.Unmarshal([]byte(argsJSON), &a); err != nil {
			return "", nil, err
		}
		if strings.EqualFold(strings.TrimSpace(a.Action), "search") {
			return SearchSkills(dir, firstOf(a.Name, a.Nom), SkillsDirsOf(ctx)...), nil, nil
		}
		if strings.EqualFold(strings.TrimSpace(a.Action), "save") {
			out, err := DesaSkill(SkillsDirsOf(ctx), firstOf(a.Name, a.Nom), a.Description, a.Body)
			return out, nil, err
		}
		return readSkillFile(ctx, dir, firstOf(a.Name, a.Nom), a.File, SkillsDirsOf(ctx)...)
	case "knowledge_search":
		out, err := knowledge.SearchTool(ctx, knowledge.Where{Project: procDirOr(dir), Session: session}, argsJSON)
		return out, nil, err
	case "backlog":
		out, err := backlogExec(dir, session, argsJSON)
		return out, nil, err
	case "doc":
		out, err := docExec(dir, session, argsJSON)
		return out, nil, err
	case "memory":
		out, err := memoryExec(dir, argsJSON)
		return out, nil, err
	case "knowledge_note":
		out, err := knowledge.NoteTool(knowledge.Where{Project: procDirOr(dir), Session: session}, argsJSON)
		return out, nil, err
	case "delegate":
		// Els subagents són torns de model sencers dins del torn: es mesuren
		// a part de les eines perquè el recompte «eines Xs» els amaga.
		t0 := time.Now()
		out, err := delegateExec(withDelegateScope(ctx, session, dir), argsJSON)
		log.Printf("subagent: %.1fs · %d tasques · %d caràcters de sortida",
			time.Since(t0).Seconds(), contaTasques(argsJSON), len(out))
		return out, nil, err
	default:
		if fn, ok := extraFn(name); ok {
			if !ExtraAllowed(ctx, session, name) {
				return "", nil, ErrExtraNotForAccount
			}
			out, err := fn(ctx, argsJSON)

			return out, nil, err
		}
		return "", nil, fmt.Errorf("eina desconeguda: %s", name)
	}
}

func firstOf(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// rawText accepta un camp JSON que pot ser text o un objecte/llista (els
// models passen spec de les dues maneres) i el torna com a text.
func rawText(r json.RawMessage) string {
	t := strings.TrimSpace(string(r))
	if t == "" || t == "null" {
		return ""
	}
	if strings.HasPrefix(t, `"`) {
		var s string
		if json.Unmarshal(r, &s) == nil {
			return s
		}
	}
	return t
}

// strMap converteix valors JSON qualssevol (números, booleans) a text.
func strMap(m map[string]any) map[string]string {
	if len(m) == 0 {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		switch x := v.(type) {
		case string:
			out[k] = x
		case nil:
			out[k] = ""
		case float64:
			out[k] = strconv.FormatFloat(x, 'f', -1, 64)
		default:
			b, _ := json.Marshal(x)
			out[k] = string(b)
		}
	}
	return out
}

// resolArgs resol les rutes relatives dels arguments d'una eina contra el
// directori de la sessió.
//
// El bug que això tanca: `bash` i les eines de fitxers treballaven al
// directori del PROCÉS, no al workspace de la sessió. A l'escriptori, una
// pestanya que havia canviat de projecte seguia llegint i executant a
// l'altre —el panell de fitxers sí que el respectava, i les eines no—, i
// amb dues pestanyes en projectes diferents la cosa era pitjor encara.
//
// Es fa aquí, sobre el JSON, i no a cada cas: són dotze llocs i n'hi
// hauria hagut prou que un s'oblidés. Les claus són sempre rutes a les
// nostres eines ("path" a read/write/edit/patch/office/read_image, "dir" a
// grep/glob); "url", "repo" i companyia no s'hi toquen.
//
// Aquí també els camins de Git Bash (/c/dev/x → C:/dev/x a Windows,
// tools.GitBashArgs), amb o sense directori de sessió: Go hi llegia una
// arrel de la unitat actual i un write creava C:/c/dev/x dient «escrit».
// Policy.Decide fa la mateixa traducció, perquè el permís miri el camí que
// l'eina farà servir.
// ResolveArgs és resolArgs per a les eines que executa el servidor web
// (app, publish): "path" i "dir" relatius van contra el projecte.
func ResolveArgs(dir, argsJSON string) string { return resolArgs(dir, argsJSON) }

func resolArgs(dir, argsJSON string) string {
	argsJSON = tools.GitBashArgs(argsJSON)
	if strings.TrimSpace(dir) == "" || strings.TrimSpace(argsJSON) == "" {
		return argsJSON
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(argsJSON), &m); err != nil {
		return argsJSON // que falli on toca, amb el seu error
	}
	canviat := false
	if p, ok := m["path"].(string); ok && strings.TrimSpace(p) != "" && !tools.IsRooted(p) {
		m["path"] = filepath.Join(dir, p)
		canviat = true
	}
	// "dir" buit o absent vol dir «el projecte»: abans era el del procés.
	if d, ok := m["dir"].(string); !ok || strings.TrimSpace(d) == "" {
		if _, hiEs := m["dir"]; hiEs || esDeDirectori(m) {
			m["dir"] = dir
			canviat = true
		}
	} else if !tools.IsRooted(d) {
		m["dir"] = filepath.Join(dir, d)
		canviat = true
	}
	if !canviat {
		return argsJSON
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return argsJSON
	}
	return string(raw)
}

// esDeDirectori diu si els arguments són d'una eina que cerca dins d'un
// directori (grep/glob): tenen "pattern" i, si no diuen "dir", han de
// començar pel projecte.
func esDeDirectori(m map[string]any) bool {
	_, te := m["pattern"]
	return te
}

// contaTasques diu quantes tasques porta un delegate (per als registres).
// Un JSON il·legible compta com una: la crida ha passat pel bucle igual.
func contaTasques(argsJSON string) int {
	var a struct {
		Tasks []struct{} `json:"tasks"`
	}
	if json.Unmarshal([]byte(argsJSON), &a) != nil || len(a.Tasks) == 0 {
		return 1
	}
	return len(a.Tasks)
}

// browserWantsChrome diu si la crida va al Chrome de l'usuari (chrome:true).
func browserWantsChrome(args map[string]any) bool {
	v, _ := args["chrome"].(bool)
	return v
}

// browserSafeRead: la crida només mira (també al Chrome de l'usuari, on el
// torn hi posa el permís de lloc amb tools.BrowserGate).
func browserSafeRead(argsJSON string) bool {
	var m map[string]any
	if json.Unmarshal([]byte(argsJSON), &m) != nil || m == nil {
		return false
	}
	return tools.BrowserCallSegura(m)
}

// shortPaths writes search results relative to the working folder. A search
// that starts above or beside it keeps full paths: read against the folder
// searched, a shortened one names a file that does not exist.
func shortPaths(out, dir, searched string) string {
	if searched != "" && !tools.IsRooted(searched) {
		searched = filepath.Join(dir, searched)
	}
	if searched != "" && !InsideProject(dir, searched) {
		return out
	}
	return tools.CaminsRelatius(out, dir)
}
