package web

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"gregal/internal/agent"
	"gregal/internal/companion"
	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/session"
)

// Xat amb mascota: conversa llança amb la veu de cada mascota.
//
//	POST /api/companion/chat {pet,message} → {reply,pet}
//
// Historial propi per mascota i usuari (en memòria: és xat de company, no
// sessions de feina). La persona de la mascota + la memòria d'usuari fan el
// system; l'ancoratge de «mai inventar» ve del PetCheckinSystem? No: aquí es
// pot xerrar lliurement — és conversa, no check-in. Però sense dades reals:
// la persona ho diu clar («no tinc accés a dades, xerra amb mi»).

// petHistoryEntry conserva l'historial en memòria i el desa al magatzem
// durador de converses de l'usuari després de cada resposta.
type petHistoryEntry struct {
	mu       sync.Mutex
	loadOnce sync.Once
	messages []llm.Message
}

var petHistories sync.Map // conversationHistoryKey -> *petHistoryEntry

func petHistory(s *Server, petID string) *petHistoryEntry {
	h, _ := petHistories.LoadOrStore(historyKey(s, "pet", petID), &petHistoryEntry{})
	entry := h.(*petHistoryEntry)
	entry.loadOnce.Do(func() {
		if saved, err := session.Load(s.sessDir(), "company-"+petID); err == nil {
			entry.messages = append([]llm.Message(nil), saved.Convo...)
		}
	})
	return entry
}

func savePetHistory(s *Server, pet companion.Pet, history []llm.Message) error {
	_, err := session.SaveSession(s.sessDir(), session.Session{
		Name:  "company-" + pet.ID,
		Title: "Company — " + pet.Name,
		Role:  "chat",
		Convo: append([]llm.Message(nil), history...),
	})
	return err
}

func petHistoryJSON(history []llm.Message) []map[string]any {
	out := make([]map[string]any, 0, len(history))
	for _, m := range history {
		from := "pet"
		if m.Role == "user" {
			from = "user"
		}
		text := m.Content
		if m.Kind == memoryKind {
			// Keep the original message ID for history cursors and never alter normal chat.
			var shown []string
			for line := range strings.SplitSeq(text, "\n") {
				if !companion.EmptyWindNote(line) {
					shown = append(shown, line)
				}
			}
			if len(shown) == 0 {
				continue
			}
			text = strings.Join(shown, "\n")
		}
		row := map[string]any{"id": messageID(m), "from": from, "text": text}
		// «📝 Ho recordaré»: el que ha après d'aquest torn (winds_apres.go).
		if strings.HasPrefix(m.Kind, "auto-") || m.Kind == memoryKind || m.Kind == turnErrorKind || m.Kind == windDraftKind || m.Kind == windProgressKind || m.Kind == windPendingKind {
			row["kind"] = m.Kind
		}
		// Un altre vent convidat al fil (winds_invite.go) o consultat (winds_consult.go): la seva cara i el seu nom.
		if m.Kind == guestKind || m.Kind == consultKind {
			row["kind"] = m.Kind
			row["speaker_id"], row["speaker_name"] = m.SpeakerID, m.SpeakerName
		}
		// Un encàrrec d'un altre vent (o de Gregal) amb l'eina wind.
		if m.Role == "user" && m.SpeakerID != "" {
			row["by"] = map[string]string{"id": m.SpeakerID, "name": m.SpeakerName}
		}
		if m.Ts > 0 {
			row["ts"] = m.Ts
		}
		// Un missatge proactiu (B6) porta el run que l'ha preparat i els
		// resultats: les apps hi posen «per què ho has fet?».
		if m.RelatedRunID > 0 {
			row["relatedRunId"] = m.RelatedRunID
		}
		if len(m.ResultRefs) > 0 {
			row["resultRefs"] = m.ResultRefs
		}
		// Captures del que ha fet a l'ordinador en aquest torn.
		if len(m.Shots) > 0 {
			shots := make([]map[string]any, 0, len(m.Shots))
			for _, sh := range m.Shots {
				shots = append(shots, map[string]any{"id": sh.ID, "title": sh.Title, "url": sh.URL,
					"shotUrl": "/api/ordinador/accions/captura?id=" + sh.ID})
			}
			row["shots"] = shots
		}
		// El que ha fet per arribar-hi (winds_work.go): plegat damunt la resposta.
		if m.Work != nil {
			row["work"] = m.Work
		}
		out = append(out, row)
	}
	return out
}

// petChatter és la via de xat amb mascota; els tests la substitueixen.
var petChatter = defaultPetChat

func defaultPetChat(ctx context.Context, client *llm.Client, cfg *config.Config, p config.Provider, role config.Role, msgs []llm.Message) (string, error) {
	return agent.SideCallLateral(ctx, client, cfg, p, role, msgs)
}

// petChatSystem compon el system del xat amb mascota: persona + com es
// comporta en conversa (curt, càlid, sense inventar dades externes).
func petChatSystem(pet companion.Pet, memory string) string {
	sys := pet.Persona + `
CONVERSATION MODE. You are chatting with your human. Rules:
- Short replies (1-4 sentences), warm, in their language (Catalan if unsure).
- Stay in character as ` + pet.Name + ` at all times.
- You have NO access to external data (no news, no system status, no metrics). If you would need it, say so playfully and ask them instead.
- Never invent facts about the user or the world. What you know about the user comes from the memory below; anything else, ask.
- Keep it fun: personality over information.`
	if strings.TrimSpace(memory) == "" {
		memory = "(still empty: get to know them by asking)"
	}
	sys += "\n\nWHAT YOU KNOW ABOUT THEM:\n" + memory
	return sys
}

// stripQuoteTrim neteja la resposta del model: cometes d'eco i espais.
// stripQuoteTrim neteja una resposta d'un vent: treu les cometes que
// l'envolten i repara el bloc de respostes ràpides (choices.go).
func stripQuoteTrim(s string) string { return repairChoicesBlock(stripQuotes(s)) }

func stripQuotes(s string) string {
	s = strings.TrimSpace(s)
	pairs := map[rune]rune{'"': '"', '«': '»', '\'': '\''}
	for {
		if s == "" {
			return ""
		}
		first := []rune(s)[0:1]
		o, isOpen := pairs[first[0]]
		if !isOpen || len(s) < 2 {
			return strings.TrimSpace(s)
		}
		last, _ := utf8.DecodeLastRuneInString(s)
		if last != o {
			return strings.TrimSpace(s)
		}
		s = strings.TrimSpace(s[len(string(first[0])) : len(s)-len(string(last))])
	}
}

// handleCompanionPetChat carrega o l'historial durador o xateja amb una mascota.
func (s *Server) handleCompanionPetChat(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		pet, ok := companion.PetByID(strings.TrimSpace(r.URL.Query().Get("pet")))
		if !ok {
			http.Error(w, "unknown pet", http.StatusBadRequest)
			return
		}
		hist := petHistory(s, pet.ID)
		hist.mu.Lock()
		messages := append([]llm.Message(nil), hist.messages...)
		hist.mu.Unlock()
		writeJSON(w, map[string]any{"pet": pet.ID, "history": petHistoryJSON(messages)})
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "GET or POST required", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Pet     string `json:"pet"`
		Message string `json:"message"`
	}
	if !decodeSmall(w, r, &req) {
		return
	}
	pet, ok := companion.PetByID(strings.TrimSpace(req.Pet))
	if !ok {
		http.Error(w, "unknown pet", http.StatusBadRequest)
		return
	}
	msg := strings.TrimSpace(req.Message)
	if msg == "" {
		http.Error(w, "missatge buit", http.StatusBadRequest)
		return
	}
	p, role, ok2 := s.windSideRoleRef()
	if !ok2 {
		http.Error(w, "no side role available", http.StatusServiceUnavailable)
		return
	}
	s.mu.Lock()
	cfg, client := s.cfg, s.client
	s.mu.Unlock()

	hist := petHistory(s, pet.ID)
	hist.mu.Lock()
	defer hist.mu.Unlock() // the entire turn is a conversation transaction
	conversation := append(append([]llm.Message(nil), hist.messages...), llm.Message{Role: "user", Content: msg})

	memory := s.personalMemory()
	msgs := []llm.Message{{Role: "system", Content: petChatSystem(pet, memory)}}
	msgs = append(msgs, conversation...)
	// Compte: si l'historial creix molt, talla els últims 16 torns.
	if len(msgs) > 33 {
		msgs = append(msgs[:1], msgs[len(msgs)-32:]...)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	out, err := petChatter(ctx, client, cfg, p, role, msgs)
	if err != nil {
		http.Error(w, redactError(err), http.StatusBadGateway)
		return
	}
	reply := stripQuoteTrim(out)
	history := append(conversation, llm.Message{Role: "assistant", Content: reply})
	if err := savePetHistory(s, pet, history); err != nil {
		http.Error(w, s.tr("No s'ha pogut desar la conversa.", "The conversation could not be saved."), http.StatusInternalServerError)
		return
	}
	hist.messages = history
	writeJSON(w, map[string]any{"reply": reply, "pet": pet.ID, "history": petHistoryJSON(history)})
}
