package web

import (
	"strings"
	"time"
)

// Màxim de text que viatja a l'avís del torn acabat. El fil sencer ja és a
// l'app; l'avís només ha de dir de què anava sense omplir la pantalla.
const tornAvísMax = 400

// recordTornAcabat deixa una novetat quan el torn de Gregal s'ha acabat, perquè
// el mòbil ho sàpiga amb l'app tancada o en segon pla.
//
// Reaprofita el camí de les novetats —que ja porta el push, el sondeig de
// quinze minuts, el registre de duplicats de l'app i el toc per obrir el fil—
// en lloc de muntar un segon sistema d'avisos. No crea cap targeta de la
// safata «Avui»: un torn no és una cosa per decidir, només una cosa que has
// demanat i s'ha acabat.
func (s *Server) recordTornAcabat(reply, conversa string) {
	_ = s.recordTornText(tornLloc{Conversa: conversa}, reply)
}

// tornLloc és on porta l'avís quan el toques: el vent que espera o la
// conversa de Codi. Abans tot sortia com a novetat del vent Gregal i, al
// mòbil, tocar l'avís d'un torn de Codi o del permís d'un altre vent obria el
// xat de Gregal en lloc de la conversa que esperava.
type tornLloc struct {
	Wind, Name string // el vent; buit, Gregal
	Conversa   string // la conversa de Codi desada
	// Session: el fil del vent on espera (company-…): l'avís hi porta, no a
	// l'última conversa del vent.
	Session string
}

// windLloc és el lloc d'un vent que espera, amb el seu nom per a l'avís.
func (s *Server) windLloc(wind string) tornLloc {
	if wind == "" || wind == gregalWindID {
		return tornLloc{}
	}
	l := tornLloc{Wind: wind}
	if s.winds != nil {
		if w, ok := s.winds.ByID(wind); ok {
			l.Name = w.Name
		}
	}
	return l
}

// conversaDesada és el nom de la conversa de Codi d'aquesta sessió (el que
// l'app obre amb /api/resume). Si encara no s'ha desat, la desa ara: el permís
// del primer torn també ha de saber on porta.
func (s *Server) conversaDesada() string {
	if s == nil {
		return ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.convoFile == "" {
		s.autosaveLocked()
	}
	return s.convoFile
}

// recordTornNecessita avisa que el torn no pot seguir sense el teu permís o la
// teva resposta. Sense això, un torn aturat esperant no es veia fins que
// obries l'app: era el buit que tapava la notificació fixa de «torn en curs».
func (s *Server) recordTornNecessita(lloc tornLloc, què string) string {
	return s.recordTornText(lloc, tornNecessitaText(què))
}

func tornNecessitaText(què string) string {
	què = strings.TrimSpace(què)
	if què == "" {
		return ""
	}
	return "Espero el teu permís per a «" + què + "»: obre l'app i decideix-ho."
}

// recordTornText és el camí comú: una novetat (source «torn») que viatja pel
// push, el sondeig i el registre de duplicats de l'app, amb el lloc on porta.
func (s *Server) recordTornText(lloc tornLloc, reply string) string {
	return s.publishTorn(s.newTornNotice(lloc, reply))
}

func (s *Server) newTornNotice(lloc tornLloc, reply string) windNovetat {
	text := strings.TrimSpace(reply)
	if s == nil || text == "" {
		return windNovetat{}
	}
	if r := []rune(text); len(r) > tornAvísMax {
		text = strings.TrimSpace(string(r[:tornAvísMax])) + "…"
	}
	n := windNovetat{
		Ts:           time.Now().Unix(),
		Wind:         gregalWindID,
		Name:         "Gregal",
		Source:       "torn",
		Text:         text,
		ID:           newNovetatID(),
		Owner:        s.usuari(),
		Conversation: lloc.Conversa,
		Session:      lloc.Session,
	}
	if lloc.Wind != "" {
		n.Wind, n.Name = lloc.Wind, firstNonEmpty(lloc.Name, lloc.Wind)
	} else if n.Conversation != "" {
		// Un torn de Codi no és el xat de Gregal: l'avís ho ha de dir així.
		n.Name = "Code"
		if s.cornerLang() == "Catalan" {
			n.Name = "Codi"
		}
	}
	return n
}

func (s *Server) publishTorn(n windNovetat) string {
	if n.ID == "" {
		return ""
	}
	novetatsMu.Lock()
	err := saveNovetats(s, append(loadNovetats(s), n))
	novetatsMu.Unlock()
	if err != nil {
		return ""
	}
	s.appendNovetatEvent(eventNovetat, novetatEventPayload{
		ID: n.ID, Wind: n.Wind, Source: n.Source, Ts: n.Ts,
	})
	s.pushNovetat(n)
	return n.ID
}

// forgetTorn esborra una novetat del torn que ja no té sentit (el permís s'ha
// contestat o ha caducat): si no, l'app podria avisar d'una espera que ja no hi
// és quan la trobés en el sondeig.
func (s *Server) forgetTorn(id string) {
	if s == nil || id == "" {
		return
	}
	novetatsMu.Lock()
	all := loadNovetats(s)
	out := make([]windNovetat, 0, len(all))
	for _, n := range all {
		if n.ID != id {
			out = append(out, n)
		}
	}
	saveNovetats(s, out)
	novetatsMu.Unlock()
}
