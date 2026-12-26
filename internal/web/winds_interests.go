package web

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
)

const curiositySource = "curiosity"

type interest struct {
	ID        string `json:"id"`
	Wind      string `json:"wind"`
	Name      string `json:"name"`
	Topic     string `json:"topic"`
	Confirmed bool   `json:"confirmed"`
	Public    bool   `json:"public"`
	Strength  int    `json:"strength"`
	Question  string `json:"question"`
	Next      int64  `json:"next"`
	Checked   int64  `json:"checked"`
}
type agendaView struct {
	Limit int        `json:"limit"`
	Items []interest `json:"items"`
}
type agendaChange struct {
	Limit  *int   `json:"limit"`
	ID     string `json:"id"`
	Topic  string `json:"topic"`
	Action string `json:"action"`
}
type initiative struct {
	Card, Interest, Key, Text string
	At                        int64
	Direct, Asked, Reacted    bool
}
type windAgenda struct {
	agendaView
	Seen               map[string]string
	Forgotten          []string
	Sent               []initiative
	LastStudy, LastAsk int64
	LastWind           string
}

var agendaMu = &crossLock{name: ".winds-agenda.lock"}

func (s *Server) agendaPath() string { return filepath.Join(s.sessDir(), "winds-agenda.json") }
func (s *Server) readAgenda() (windAgenda, string, error) {
	a := windAgenda{agendaView: agendaView{Limit: 3, Items: []interest{}}, Seen: map[string]string{}}
	raw, err := os.ReadFile(s.agendaPath())
	if errors.Is(err, os.ErrNotExist) {
		return a, "", nil
	}
	if err == nil {
		err = json.Unmarshal(raw, &a)
	}
	return a, respHash(string(raw)), err
}
func (s *Server) saveAgenda(a windAgenda) error {
	raw, err := json.Marshal(a)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(s.sessDir(), 0700); err != nil {
		return err
	}
	return writeFileAtomic(s.agendaPath(), raw)
}
func (s *Server) withAgenda(st avuiSettings) avuiSettings {
	if a, _, err := s.readAgenda(); err == nil {
		st.Agenda = &a.agendaView
	}
	return st
}
func topicKey(topic string) string { return respHash(respNormalize(topic)) }
func validTopic(t string) bool {
	if len([]rune(t)) < 2 || len([]rune(t)) > 72 || strings.Contains(t, "..") {
		return false
	}
	for _, r := range t {
		if !unicode.IsLetter(r) && !unicode.IsNumber(r) && !strings.ContainsRune(" -'+·&", r) {
			return false
		}
	}
	return true
}
func (a *windAgenda) find(id string) *interest {
	for i := range a.Items {
		if a.Items[i].ID == id {
			return &a.Items[i]
		}
	}
	return nil
}
func (a *windAgenda) forget(id string) {
	item := a.find(id)
	if item == nil {
		return
	}
	a.Forgotten = append(a.Forgotten, topicKey(item.Topic))
	a.Items = slices.DeleteFunc(a.Items, func(t interest) bool { return t.ID == id })
	for i, m := range a.Sent {
		if m.Interest == id {
			a.Sent[i].Text = ""
			a.Sent[i].Reacted = true
		}
	}
}
func (s *Server) changeAgenda(c agendaChange) error {
	agendaMu.Lock()
	defer agendaMu.Unlock()
	a, _, err := s.readAgenda()
	if err != nil {
		return err
	}
	if c.Limit != nil {
		if !slices.Contains([]int{0, 1, 3, 6, 12}, *c.Limit) {
			return errors.New("invalid limit")
		}
		a.Limit = *c.Limit
	}
	if c.Action != "" {
		t := a.find(c.ID)
		if t == nil {
			return errors.New("unknown interest")
		}
		switch c.Action {
		case "forget":
			a.forget(c.ID)
		case "local":
			t.Public = false
		case "confirm", "public":
			topic := strings.TrimSpace(c.Topic)
			if !validTopic(topic) {
				return errors.New(s.tr("Escriu un tema curt sense enllaços ni dades personals", "Enter a short topic without links or personal data"))
			}
			if topicKey(topic) != topicKey(t.Topic) {
				a.Forgotten = append(a.Forgotten, topicKey(t.Topic))
				t.Question = ""
				t.Checked = 0
			}
			t.Topic = topic
			t.Confirmed = true
			t.Public = c.Action == "public"
			t.Next = 0
			t.Strength = max(3, t.Strength)
		default:
			return errors.New("unknown agenda action")
		}
	}
	return s.saveAgenda(a)
}
func (t interest) delay() time.Duration {
	return time.Duration([]int{168, 72, 24, 12, 6, 3}[min(5, max(0, t.Strength))]) * time.Hour
}

// Only count a reaction once, even after restart. An ignored suggestion
// loses weight slowly. A snooze never counts as a rejection.
func (a *windAgenda) feedback(cards []avuiCard, now time.Time) {
	for i := range a.Sent {
		m := &a.Sent[i]
		t := a.find(m.Interest)
		if m.Reacted || t == nil {
			continue
		}
		for _, c := range cards {
			if c.ID != m.Card {
				continue
			}
			switch {
			case c.Feedback == "notuseful":
				a.forget(t.ID)
			case c.Feedback == "useful" || c.Saved:
				t.Strength = min(5, t.Strength+1)
				t.Next = min(t.Next, now.Add(t.delay()).Unix())
			case c.Until > now.Unix():
				t.Next = max(t.Next, c.Until)
				continue
			case c.State == avuiDismissed:
				t.Next = max(t.Next, now.Add(24*time.Hour).Unix())
			case c.State == avuiOpen && now.Unix()-max(c.Updated, m.At) > 72*3600:
				t.Strength = max(0, t.Strength-1)
				t.Next = max(t.Next, now.Add(t.delay()).Unix())
			default:
				continue
			}
			m.Reacted = true
			break
		}
	}
}
func (a *windAgenda) canSend(now time.Time, score int) bool {
	count := 0
	for _, m := range a.Sent {
		if !m.Direct {
			continue
		}
		if time.Unix(m.At, 0).In(now.Location()).Format(time.DateOnly) == now.Format(time.DateOnly) {
			count++
		}
		if score < 90 && now.Unix()-m.At < 3600 {
			return false
		}
	}
	return count < a.Limit
}
