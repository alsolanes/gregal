package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/gdocs"
	"gregal/internal/llm"
)

// L'assistent de Gregal Docs: el xat del costat del document obert. Cada
// petició és un torn curt amb una sola eina, doc, que només pot llegir i
// canviar aquest document; els canvis arriben a l'editor pel stream del
// document (/api/docs/{id}/stream), com els de l'agent.

const (
	docAskMaxSteps   = 12
	docAskMaxText    = 8000
	docAskMaxHistory = 20
)

type docAskTurn struct {
	Role string `json:"role"`
	Text string `json:"text"`
}

type docAskReq struct {
	Message   string       `json:"message"`
	History   []docAskTurn `json:"history"`
	Selection string       `json:"selection"`
}

// docAskRun és el que cal per a un torn de l'assistent, ja comprovat.
type docAskRun struct {
	st     *gdocs.Store
	doc    gdocs.Doc
	msgs   []llm.Message
	client *llm.Client
	prim   llm.Target
	fb     *llm.Target
	role   config.Role
}

// handleDocAsk respon com a SSE: `token` {token} mentre el model escriu,
// `tool` {action, ok} per cada crida a doc, i `done` {text, changed} o
// `error` {error} al final.
//
//	POST /api/docs/{id}/ask[?scope=mine] {message, history?, selection?}
func (s *Server) handleDocAsk(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	run, status, err := s.docAskPrepare(w, r)
	if err != nil {
		if status != 0 {
			writeJSONStatus(w, status, map[string]string{"error": err.Error()})
		}
		return
	}
	emit, stop := sseWithHeartbeat(w, r.Context(), 15*time.Second)
	defer stop()
	w.WriteHeader(http.StatusOK)
	if fl, ok := w.(http.Flusher); ok {
		fl.Flush()
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()
	text, changed, err := s.docAskLoop(ctx, run, emit)
	if err != nil {
		emit("error", map[string]string{"error": redactError(err)})
		return
	}
	emit("done", map[string]any{"text": text, "changed": changed})
}

// docAskPrepare llegeix el document, la petició i el model. Un error amb
// status 0 ja s'ha respost (decodeSmall o docStore).
func (s *Server) docAskPrepare(w http.ResponseWriter, r *http.Request) (docAskRun, int, error) {
	st, ok := s.docStore(w, r)
	if !ok {
		return docAskRun{}, 0, errors.New("no store")
	}
	d, err := st.Get(r.PathValue("id"))
	if errors.Is(err, gdocs.ErrNotFound) {
		return docAskRun{}, http.StatusNotFound, err
	}
	if err != nil {
		return docAskRun{}, http.StatusInternalServerError, err
	}
	var req docAskReq
	if !decodeSmall(w, r, &req) {
		return docAskRun{}, 0, errors.New("invalid request")
	}
	req.Message = strings.TrimSpace(req.Message)
	if req.Message == "" || len(req.Message) > docAskMaxText || len(req.Selection) > docAskMaxText {
		return docAskRun{}, http.StatusBadRequest, fmt.Errorf("message required (max %d characters)", docAskMaxText)
	}
	p, role, ok := s.sideRoleRef()
	s.mu.Lock()
	cfg, client := s.cfg, s.client
	s.mu.Unlock()
	if !ok || cfg == nil || client == nil {
		return docAskRun{}, http.StatusBadRequest, errors.New("configure an active model first")
	}
	current, err := agent.DocExecIn(st, s.id, docAskArgs(d.ID, "read"))
	if err != nil {
		return docAskRun{}, http.StatusInternalServerError, err
	}
	return docAskRun{st: st, doc: d, msgs: docAskMessages(d, current, req), client: client,
		prim: cfg.PrimTarget(p, role), fb: cfg.FallbackTarget(role), role: role}, 0, nil
}

// docAskLoop fa voltes de model i eina fins que el model respon sense
// eines (o se li acaben les voltes) i torna la resposta i quants canvis.
func (s *Server) docAskLoop(ctx context.Context, run docAskRun, emit func(string, any)) (string, int, error) {
	maxTokens := run.role.MaxTokens
	if maxTokens <= 0 {
		maxTokens = 4096
	}
	specs := []llm.ToolSpec{agent.DocToolSpec()}
	onToken := func(t string) { emit("token", map[string]string{"token": t}) }
	msgs, changed := run.msgs, 0
	for step := 0; ; step++ {
		if step == docAskMaxSteps {
			// Prou eines: l'última volta només pot respondre.
			specs = nil
		}
		text, calls, _, err := run.client.ChatStreamWithToolsFO(ctx, run.prim, run.fb, msgs, run.role.Temperature, maxTokens, specs, onToken, nil, nil)
		if err != nil {
			return "", changed, err
		}
		if len(calls) == 0 || specs == nil {
			return strings.TrimSpace(text), changed, nil
		}
		msgs = append(msgs, llm.Message{Role: "assistant", Content: text, ToolCalls: calls})
		for _, c := range calls {
			action, out, err := docAskTool(run.st, s.id, run.doc.ID, c.Function.Arguments)
			if err != nil {
				out = "error: " + err.Error()
			} else if action != "read" {
				changed++
			}
			emit("tool", map[string]any{"action": action, "ok": err == nil})
			msgs = append(msgs, agent.ToolMsg(c, out))
		}
	}
}

func docAskArgs(id, action string) string {
	b, _ := json.Marshal(map[string]string{"action": action, "id": id})
	return string(b)
}

// docAskTool fa una crida a doc de l'assistent: sempre sobre el document
// obert (l'id que porti la crida no compta) i sense crear, llistar ni
// copiar fitxers del disc.
func docAskTool(st *gdocs.Store, session, id, argsJSON string) (string, string, error) {
	var args map[string]any
	if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
		return "", "", fmt.Errorf("invalid arguments: %v", err)
	}
	action, _ := args["action"].(string)
	action = strings.ToLower(strings.TrimSpace(action))
	switch action {
	case "read", "insert", "replace", "delete", "set_cells":
	default:
		return action, "", fmt.Errorf("in Gregal Docs only read, insert, replace, delete and set_cells work, on the open document")
	}
	args["action"], args["id"] = action, id
	b, _ := json.Marshal(args)
	out, err := agent.DocExecIn(st, session, string(b))
	return action, out, err
}

func docAskMessages(d gdocs.Doc, current string, req docAskReq) []llm.Message {
	kind := map[string]string{gdocs.KindDoc: "text document (Word)", gdocs.KindDeck: "presentation (PowerPoint)", gdocs.KindSheet: "spreadsheet (Excel)"}[d.Kind]
	sys := "You are the writing partner inside Gregal Docs, an office suite. The person has the " + kind + " «" + d.Title + "» open next to this chat, " +
		"and every change you make with the doc tool appears on their screen at once.\n" +
		"- Work only on this document (id " + d.ID + "): the tool's read, insert, replace, delete and set_cells actions. Creating, listing other documents and images from disk are not available here.\n" +
		"- When asked to write, rewrite, translate, shorten, format or restructure, do it in the document, block by block, keeping the blocks you do not need to touch. Write finished, polished content: real headings, tight paragraphs, tables where they help; never placeholders like «[insert here]».\n" +
		"- For a presentation, one slide per block, using the layouts the tool describes (title, section, content, two_columns, comparison, big_number, closing…): few words per slide, a clear story.\n" +
		"- When the person only asks a question about the document, answer it without editing.\n" +
		"- Reply in the person's language in one to three short sentences saying what you changed. Do not paste the document back into the chat.\n" +
		"- Keep the document's own language unless asked to translate it.\n\n" +
		"THE DOCUMENT NOW (each block with its id and version):\n" + clip(current, 60000)
	msgs := []llm.Message{{Role: "system", Content: sys}}
	hist := req.History
	if len(hist) > docAskMaxHistory {
		hist = hist[len(hist)-docAskMaxHistory:]
	}
	for _, h := range hist {
		role := "user"
		if h.Role == "assistant" {
			role = "assistant"
		}
		if t := strings.TrimSpace(clip(h.Text, docAskMaxText)); t != "" {
			msgs = append(msgs, llm.Message{Role: role, Content: t})
		}
	}
	msg := req.Message
	if sel := strings.TrimSpace(req.Selection); sel != "" {
		msg = "Selected in the document:\n«" + sel + "»\n\n" + msg
	}
	return append(msgs, llm.Message{Role: "user", Content: msg})
}

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return strings.ToValidUTF8(s[:n], "") + "\n…(cut)"
}
