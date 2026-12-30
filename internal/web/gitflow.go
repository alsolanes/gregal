package web

import (
	"context"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"gregal/internal/llm"
	"gregal/internal/tools"
)

// Worktrees, commit i PR des de la web.
//
//   GET    /api/worktrees            llista els worktrees de gregal del repo
//   POST   /api/worktrees            {name, open_session?:true} crea (i obre
//                                    una sessió nova dins seu)
//   DELETE /api/worktrees?name=…     treu-lo (mai --force); &delete_branch=1
//   POST   /api/worktrees/apply      {name, how: diff|patch|merge}
//   POST   /api/git/commit           {message, paths?, revisions?, all?}
//   POST   /api/git/pr               {title, body, base?, draft?, branch?}
//   POST   /api/git/suggest          {kind: commit|pr, paths?, revisions?} → proposta del rol chat
//
// Commit i PR des d'aquí són accions de l'usuari (botó i diàleg): no passen
// per la política de l'agent, però sí pel mateix codi que les eines.

func (s *Server) sessionCwd() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cwd
}

func (s *Server) handleWorktrees(w http.ResponseWriter, r *http.Request) {
	cwd := s.sessionCwd()
	switch r.Method {
	case http.MethodGet:
		list, err := tools.WorktreeList(cwd)
		if err != nil {
			writeJSON(w, map[string]any{"available": false, "error": err.Error(), "worktrees": []tools.Worktree{}})
			return
		}
		if list == nil {
			list = []tools.Worktree{}
		}
		main, _ := tools.MainRepoRoot(cwd)
		writeJSON(w, map[string]any{"available": true, "main": main, "current": tools.WorktreeNameOf(cwd), "worktrees": list})
	case http.MethodPost:
		var req struct {
			Name        string `json:"name"`
			OpenSession *bool  `json:"open_session"`
			Title       string `json:"title"`
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil {
			http.Error(w, "json invàlid", 400)
			return
		}
		name := strings.TrimSpace(req.Name)
		if name == "" {
			name = "s-" + time.Now().Format("0102-150405")
		}
		wt, err := tools.WorktreeCreate(cwd, name)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		out := map[string]any{"worktree": wt}
		if req.OpenSession == nil || *req.OpenSession {
			if s.hub == nil {
				http.Error(w, "sense hub de sessions", 500)
				return
			}
			// Ningú no obre un worktree fora de les seves carpetes. No va als
			// workspaces recents (setWorkspace): és temporal per naturalesa.
			if err := s.user.Allow(wt.Path); err != nil {
				http.Error(w, err.Error(), http.StatusForbidden)
				return
			}
			// La sessió del worktree és filla de la conversa d'on surt: la
			// barra lateral la mostra a sota (session.Session.Parent).
			s.mu.Lock()
			parent := s.convoFile
			s.mu.Unlock()
			ns := s.hub.SessionFor(userFrom(r), newSessionID())
			ns.mu.Lock()
			ns.parentConvo = parent
			ns.cwd = wt.Path
			if ns.policy != nil {
				ns.policy.ProjectDir = wt.Path
			}
			ns.title = firstNonEmpty(strings.TrimSpace(req.Title), "⎇ "+wt.Name)
			out["session"] = map[string]any{"id": ns.id, "title": ns.title, "cwd": ns.cwd, "project": projectName(ns.cwd), "worktree": wt.Name}
			ns.mu.Unlock()
		}
		writeJSON(w, out)
	case http.MethodDelete:
		name := strings.TrimSpace(r.URL.Query().Get("name"))
		if name == "" || !tools.ValidWorktreeName(name) {
			http.Error(w, "cal ?name=", 400)
			return
		}
		// Cap sessió viva no pot quedar-se sense carpeta.
		if s.hub != nil {
			for _, item := range s.hub.listFor(userFrom(r)) {
				if c, _ := item["cwd"].(string); tools.WorktreeNameOf(c) == name {
					http.Error(w, "una sessió oberta treballa en aquest worktree: tanca-la primer", 409)
					return
				}
			}
		}
		del := r.URL.Query().Get("delete_branch") == "1"
		msg, err := tools.WorktreeRemove(cwd, name, del)
		if err != nil {
			http.Error(w, err.Error(), 409)
			return
		}
		writeJSON(w, map[string]string{"summary": msg})
	default:
		http.Error(w, "GET, POST o DELETE", 405)
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func (s *Server) handleWorktreeApply(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "només POST", 405)
		return
	}
	var req struct {
		Name string `json:"name"`
		How  string `json:"how"`
	}
	if json.NewDecoder(r.Body).Decode(&req) != nil || !tools.ValidWorktreeName(req.Name) {
		http.Error(w, "cal {\"name\": …, \"how\": \"diff|patch|merge\"}", 400)
		return
	}
	cwd := s.sessionCwd()
	if req.How == "" || req.How == "diff" {
		patch, wt, err := tools.WorktreeDiff(cwd, req.Name)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		const max = 200000
		trunc := len(patch) > max
		if trunc {
			patch = patch[:max]
		}
		writeJSON(w, map[string]any{"worktree": wt, "diff": patch, "truncated": trunc})
		return
	}
	out, err := tools.WorktreeApply(cwd, req.Name, req.How)
	if err != nil {
		http.Error(w, err.Error(), 409)
		return
	}
	writeJSON(w, map[string]string{"summary": out})
}

func (s *Server) handleGitCommit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "només POST", 405)
		return
	}
	var req struct {
		tools.GitCommitArgs
		Revisions map[string]string `json:"revisions"`
	}
	if json.NewDecoder(r.Body).Decode(&req) != nil {
		http.Error(w, "json invàlid", 400)
		return
	}
	cwd := s.sessionCwd()
	if req.Revisions != nil {
		files, ok := s.reviewedFiles(w, cwd, req.Paths, req.Revisions)
		if !ok {
			return
		}
		for _, f := range files {
			if f.Status == "renamed" && f.OldPath != "" && f.OldPath != f.Path {
				req.Paths = append(req.Paths, f.OldPath)
			}
		}
	} else if req.Paths == nil {
		// Older clients omitted paths to commit the whole workspace.
		req.All = true
	} else if len(req.Paths) == 0 {
		http.Error(w, s.tr("Tria almenys un fitxer.", "Select at least one file."), http.StatusBadRequest)
		return
	}
	out, err := tools.GitCommit(s.id, cwd, req.GitCommitArgs)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	writeJSON(w, map[string]string{"summary": out})
}

func (s *Server) handleGitPR(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "només POST", 405)
		return
	}
	var req tools.PRArgs
	if json.NewDecoder(r.Body).Decode(&req) != nil {
		http.Error(w, "json invàlid", 400)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
	defer cancel()
	out, err := tools.GHPRCreate(ctx, s.sessionCwd(), req)
	if err != nil {
		msg := err.Error()
		if out != "" {
			msg = out + "\n" + msg
		}
		http.Error(w, msg, 400)
		return
	}
	writeJSON(w, map[string]string{"summary": out})
}

// Bind the selection to exactly the files the user saw. Validate before
// staging anything or sending any patch to the chat role.
func (s *Server) reviewedFiles(w http.ResponseWriter, cwd string, paths []string, revisions map[string]string) ([]tools.DiffFile, bool) {
	if len(paths) == 0 || (revisions != nil && len(paths) != len(revisions)) {
		http.Error(w, s.tr("Selecció incompleta.", "Incomplete selection."), http.StatusBadRequest)
		return nil, false
	}
	files, err := tools.GitReviewPaths(cwd, paths)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return nil, false
	}
	byPath := make(map[string]tools.DiffFile, len(files))
	for _, f := range files {
		byPath[f.Path] = f
	}
	selected := make([]tools.DiffFile, 0, len(paths))
	for _, path := range paths {
		f, ok := byPath[path]
		if !ok || path == "" || (revisions != nil && revisions[path] != diffRevision(cwd, f)) {
			http.Error(w, s.tr("Els fitxers han canviat. Torna a revisar la selecció.", "Files have changed. Review the selection again."), http.StatusConflict)
			return nil, false
		}
		selected = append(selected, f)
		delete(byPath, path)
	}
	return selected, true
}

// GitDiff's workspace-wide untracked list must not enter a scoped prompt.
func selectionDiff(files []tools.DiffFile) string {
	var diff strings.Builder
	for _, f := range files {
		diff.WriteString(f.Status + " " + f.Path + "\n")
		if f.Status == "renamed" {
			diff.WriteString("from " + f.OldPath + "\n")
		}
		if f.Binary {
			diff.WriteString("(binary)\n")
		}
		for _, h := range f.Hunks {
			diff.WriteString(h.Header + "\n")
			for _, line := range h.Lines {
				prefix := " "
				switch line.Kind {
				case "add":
					prefix = "+"
				case "del":
					prefix = "-"
				}
				diff.WriteString(prefix + line.Text + "\n")
				if diff.Len() > 12000 {
					return diff.String()
				}
			}
		}
		if f.Truncated {
			diff.WriteString("…(truncated)\n")
		}
	}
	return diff.String()
}

// handleGitSuggest demana al rol chat un missatge de commit (o títol i cos
// de PR) a partir del diff del workspace. És només una proposta: l'usuari
// l'edita al diàleg abans de fer res.
func (s *Server) handleGitSuggest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "només POST", 405)
		return
	}
	var req struct {
		Kind      string            `json:"kind"`
		Paths     []string          `json:"paths"`
		Revisions map[string]string `json:"revisions"`
	}
	if json.NewDecoder(r.Body).Decode(&req) != nil || (req.Kind != "commit" && req.Kind != "pr") {
		http.Error(w, "cal kind=commit|pr", http.StatusBadRequest)
		return
	}
	cwd := s.sessionCwd()
	var diff string
	switch {
	case req.Kind == "pr":
		// A PR only contains committed work. Keep drafts and local memory
		// out of the model's context, even when origin/HEAD is unavailable.
		if log, err := gitLogForPR(cwd); err == nil && log != "" {
			diff = "Commits on this branch:\n" + log
		}
	case req.Paths != nil || req.Revisions != nil:
		files, ok := s.reviewedFiles(w, cwd, req.Paths, req.Revisions)
		if !ok {
			return
		}
		diff = selectionDiff(files)
	default:
		diff = strings.TrimSpace(tools.GitDiff(cwd, "."))
	}
	if diff == "" {
		http.Error(w, s.tr("no hi ha canvis per resumir", "there are no changes to summarise"), 400)
		return
	}
	if len(diff) > 12000 {
		diff = diff[:12000] + "\n…(truncated)"
	}
	instr := "Write a git commit message for these changes: one summary line in the imperative mood (max 72 characters), a blank line, then a few short bullet points if useful. Output only the message."
	if req.Kind == "pr" {
		instr = "Write a GitHub pull request for these changes. First line: the title (max 72 characters, no prefix). Then a blank line, then the body in Markdown: a short summary and a bullet list of the main changes. Output only the title and body."
	}
	if s.cfg.Language == "ca" {
		instr += " Write it in Catalan."
	}
	roleName := "chat"
	if _, ok := s.cfg.Roles[roleName]; !ok {
		roleName = s.role
	}
	s.mu.Lock()
	p, role := s.roleRefFor(roleName)
	s.mu.Unlock()
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	msgs := []llm.Message{
		{Role: "system", Content: "You write concise, accurate git commit messages and pull request descriptions. Never invent changes that are not in the diff."},
		{Role: "user", Content: instr + "\n\n" + diff},
	}
	out, err := s.client.Chat(llm.WithSideCall(ctx), p.BaseURL, p.APIKey, role.Model, msgs, 0.2, 800)
	if err != nil {
		http.Error(w, err.Error(), 502)
		return
	}
	out = strings.TrimSpace(strings.Trim(strings.TrimSpace(out), "`"))
	if req.Kind == "pr" {
		title, body, _ := strings.Cut(out, "\n")
		writeJSON(w, map[string]string{"title": strings.TrimSpace(strings.TrimLeft(title, "# ")), "body": strings.TrimSpace(body)})
		return
	}
	writeJSON(w, map[string]string{"message": out})
}

// gitLogForPR dona els commits de la branca actual que la base remota no té.
func gitLogForPR(dir string) (string, error) {
	base := "origin/HEAD"
	out, err := gitText(dir, "log", "--oneline", "--no-decorate", "-n", "30", base+"..HEAD")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

func gitText(dir string, args ...string) (string, error) {
	return tools.GitText(filepath.Clean(dir), args...)
}
