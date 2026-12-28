package web

import (
	"encoding/json"
	"net/http"
	"sort"
	"strings"
	"time"

	"gregal/internal/llm"
	"gregal/internal/session"
)

// windThread és una conversa a soles amb un vent tal com surt a la llista de
// converses: amb el títol de la primera cosa que li vas demanar.
type windThread struct {
	courtesy bool
	Project  string `json:"project,omitempty"`
	Wind     string `json:"wind"`
	Name     string `json:"name"`
	Title    string `json:"title"`
	At       string `json:"at"`
	Msgs     int    `json:"msgs"`
	// Only for the recent histories we already open to refresh their titles.
	// Msgs also includes internal messages and is not a user-facing count.
	Requests int    `json:"requests,omitempty"`
	WebTitle string `json:"web_title,omitempty"`
	// Working: el vent hi té un torn en marxa ara mateix.
	Working bool `json:"working,omitempty"`
}

// maxWindThreads són les converses a soles que surten a la barra lateral.
const maxWindThreads = 150

// freshTitles: les més noves agafen el títol de la història (el primer que vas
// escriure); les de més avall, el desat, si en tenen. Llegir 150 històries a
// cada refresc (cada 5 s mentre una conversa treballa) seria massa.
const freshTitles = 12

// recentWindThreads ajunta les converses a soles de tots els vents, de la més
// recent a la més vella. Per defecte una conversa nova la porta un sol vent
// («Automàtic»): sense aquesta llista no es podia tornar a trobar.
func (s *Server) recentWindThreads() []windThread {
	winds, _ := s.winds.List()
	var out []windThread
	// El primer missatge d'una conversa nova no es desa fins que el torn acaba:
	// fins ara la conversa no sortia a la barra fins al cap d'una estona. Un fil
	// amb un torn en marxa hi és des del primer moment, a dalt i «treballant».
	running := map[string]string{} // fil → el missatge del torn en marxa
	for _, w := range winds {
		for _, in := range s.windSessionList(w.ID) {
			turn, working := windInflightTurnOf(historyKey(s, "wind", in.Name))
			if in.Msgs == 0 && !working {
				continue
			}
			th := windThread{Wind: w.ID, Name: in.Name, Title: in.Title, At: in.At, Msgs: in.Msgs, Working: working}
			if working {
				th.At = laterRFC3339(th.At, turn.at)
				if in.Msgs == 0 {
					th.Msgs = 1
				}
				running[in.Name] = turn.text
			}
			out = append(out, th)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].At > out[j].At })
	if len(out) > maxWindThreads {
		out = out[:maxWindThreads]
	}
	links, _ := s.readThreadProjects()
	names := s.conversationTitles()
	for i := range out {
		out[i].Project = links[out[i].Name]
		if i >= freshTitles && strings.TrimSpace(out[i].Title) != "" {
			continue
		}
		msgs := threadMessages(s, out[i].Name)
		out[i].Requests, out[i].WebTitle = threadSubtitle(msgs)
		out[i].courtesy = lastWindCourtesy(msgs)
		if first := titleFromThread(msgs); first != "" {
			out[i].Title = first
		} else if text := strings.TrimSpace(running[out[i].Name]); text != "" {
			out[i].Title = oneLine(session.CompactTitleLinks(text), 75)
		}
	}
	for i := range out {
		if name := names[out[i].Name]; name != "" {
			out[i].Title = name
		}
	}
	return out
}

// laterRFC3339 és la més recent de dues dates RFC 3339 (una data que no es
// llegeix compta com la més vella).
func laterRFC3339(a string, b time.Time) string {
	if t, err := time.Parse(time.RFC3339, a); err == nil && !t.Before(b) {
		return a
	}
	return b.Format(time.RFC3339)
}

// threadTitle és el primer missatge de la persona, en una línia curta.
func threadTitle(s *Server, name string) string {
	if title := s.conversationTitles()[name]; title != "" {
		return title
	}
	return titleFromThread(threadMessages(s, name))
}

func threadMessages(s *Server, name string) []llm.Message {
	h := windHistoryFor(s, name)
	h.mu.RLock()
	defer h.mu.RUnlock()
	return append([]llm.Message(nil), h.messages...)
}

// Only expose the title of a server-rendered card, never its link or the
// directory. A steering note is part of an existing request.
func threadSubtitle(msgs []llm.Message) (requests int, title string) {
	const fence = "```gregal-web\n"
	for i := len(msgs) - 1; i >= 0; i-- {
		m := &msgs[i]
		if m.Kind != "" {
			continue
		}
		if m.Role == "user" && strings.TrimSpace(m.Content) != "" {
			requests++
		}
		if title != "" || m.Role != "assistant" {
			continue
		}
		_, tail, ok := strings.Cut(m.Content, fence)
		if !ok {
			continue
		}
		raw, _, closed := strings.Cut(tail, "\n```")
		var card webCard
		if !closed || len(raw) > 4096 || json.Unmarshal([]byte(raw), &card) != nil || card.URL == "" {
			continue
		}
		label := strings.Join(strings.Fields(card.Title), " ")
		if label != "" && !strings.ContainsAny(label, "/\\<>") {
			title = oneLine(label, 60)
		}
	}
	return requests, title
}

func titleFromThread(msgs []llm.Message) string {
	if first := session.TitleFrom(msgs); first != "" {
		return oneLine(first, 75)
	}
	// Si el vent ha parlat primer (rutina, cor), el títol és el que va dir.
	for _, m := range msgs {
		if line := strings.TrimSpace(strings.SplitN(m.Content, "\n", 2)[0]); m.Role == "assistant" && line != "" {
			return oneLine(session.CompactTitleLinks(line), 75)
		}
	}
	return ""
}

// handleWindThreads: GET /api/winds/threads → {threads:[{wind,name,title,at,msgs}]}
func (s *Server) handleWindThreads(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		s.linkWindThread(w, r)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "GET or POST", http.StatusMethodNotAllowed)
		return
	}
	threads := s.recentWindThreads()
	var fresh []string
	msgs := map[string]int{}
	for _, t := range threads[:min(len(threads), freshTitles)] {
		if !t.Working && !t.courtesy {
			fresh, msgs[t.Name] = append(fresh, t.Name), t.Msgs
		}
	}
	s.nameConversations(fresh, msgs)
	writeJSON(w, map[string]any{"threads": threads})
}
