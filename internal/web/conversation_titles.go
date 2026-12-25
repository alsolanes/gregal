package web

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"gregal/internal/llm"
	"gregal/internal/session"
)

// The first message is a poor name for a conversation: «Hola», or half of a
// long request. Once there is an answer, the model names what it is about.
// Names live beside the sessions, because a turn rewrites its whole file.

const titleSystem = `Name this conversation for a list, so its owner can find it later.
Write 2 to 6 words in the language the person writes in: the concrete subject, with the name of the project, place or thing if there is one. No quotes, no final period, no emoji, only the first word and proper names capitalised. Describe the subject, not the act of asking.
If they have only greeted or nothing has a subject yet, answer only: -
Answer with the name and nothing else.`

const maxTitleRunes = 60

var (
	titlesMu sync.Mutex
	// titleTries: how long each conversation was when it was last tried, so a
	// failed or empty name is only retried once there is more to go on.
	titleTries sync.Map
	titleBusy  sync.Map
)

func (s *Server) titlesPath() string { return filepath.Join(s.sessDir(), ".conversation-titles") }

func (s *Server) conversationTitles() map[string]string {
	titles := map[string]string{}
	if b, err := os.ReadFile(s.titlesPath()); err == nil {
		_ = json.Unmarshal(b, &titles)
	}
	return titles
}

func (s *Server) saveConversationTitle(name, title string) error {
	titlesMu.Lock()
	defer titlesMu.Unlock()
	titles := s.conversationTitles()
	titles[name] = title
	b, err := json.Marshal(titles)
	if err != nil {
		return err
	}
	return writeFileAtomic(s.titlesPath(), b)
}

// nameConversations names, in the background and one at a time, those that
// have an answer and no name yet. msgs is the length of each conversation.
func (s *Server) nameConversations(names []string, msgs map[string]int) {
	dir := s.sessDir()
	titles := s.conversationTitles()
	var todo []string
	for _, n := range names {
		if last, ok := titleTries.Load(dir + "/" + n); titles[n] == "" && msgs[n] >= 2 && (!ok || last.(int) < msgs[n]) {
			todo = append(todo, n)
		}
	}
	if len(todo) == 0 {
		return
	}
	if _, busy := titleBusy.LoadOrStore(dir, true); busy {
		return
	}
	goBackground(func() {
		defer titleBusy.Delete(dir)
		for _, n := range todo {
			titleTries.Store(dir+"/"+n, msgs[n])
			sess, err := session.Load(dir, n)
			if err != nil {
				continue
			}
			title, err := s.titleFor(sess.Convo)
			if err != nil {
				log.Printf("conversation title: %s", redactError(err))
				return
			}
			if title != "" {
				_ = s.saveConversationTitle(n, title)
			}
		}
	})
}

func (s *Server) titleFor(convo []llm.Message) (string, error) {
	excerpt := titleExcerpt(convo)
	p, role, ok := s.windSideRoleRef()
	if !ok || excerpt == "" {
		return "", nil
	}
	s.mu.Lock()
	cfg, client := s.cfg, s.client
	s.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	out, err := petChatter(ctx, client, cfg, p, role, []llm.Message{{Role: "system", Content: titleSystem}, {Role: "user", Content: excerpt}})
	if err != nil {
		return "", err
	}
	title := strings.TrimRight(stripQuotes(oneLine(out, 200)), ". ")
	if title == "-" || utf8.RuneCountInString(title) > maxTitleRunes {
		return "", nil
	}
	return title, nil
}

// titleExcerpt is the start of the conversation: what was asked and answered.
func titleExcerpt(convo []llm.Message) string {
	var b strings.Builder
	n, answered := 0, false
	for _, m := range convo {
		if m.Kind != "" || (m.Role != "user" && m.Role != "assistant") {
			continue
		}
		text := m.Content
		if m.Role == "user" {
			text, _, _ = strings.Cut(text, "\n\n[")
		}
		if text = oneLine(session.StripPhotos(text), 400); text == "" {
			continue
		}
		answered = answered || m.Role == "assistant"
		b.WriteString(m.Role + ": " + text + "\n")
		if n++; n == 8 {
			break
		}
	}
	if !answered {
		return ""
	}
	return b.String()
}
