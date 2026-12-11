package web

import "net/http"

// GET /api/winds/working → {winds:[id], rotllanes:[id]}: qui té feina en marxa ara mateix, l'hagi començada
// qui l'hagi començada (aquest mòbil, un altre dispositiu, un recordatori, un encàrrec o la colla). Abans el
// mòbil només marcava «treballant» els torns que havia engegat ell, i un grup que treballava semblava aturat.
func (s *Server) handleWindsWorking(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "GET required", http.StatusMethodNotAllowed)
		return
	}
	out := s.windsWorking()
	out.Code = s.codeWorking(userFrom(r))
	writeJSON(w, out)
}

type windsWorkingReply struct {
	Winds     []string `json:"winds"`
	Rotllanes []string `json:"rotllanes"`
	// Code: les converses de Codi (el nom desat) amb un torn en marxa en alguna sessió viva d'aquest compte.
	Code []string `json:"code"`
}

func (s *Server) windsWorking() windsWorkingReply {
	out := windsWorkingReply{Winds: []string{}, Rotllanes: []string{}, Code: []string{}}
	if winds, err := s.winds.List(); err == nil {
		for _, wd := range winds {
			if s.windTurnBusy("wind", wd.ID) || s.windThreadWorking(wd.ID) {
				out.Winds = append(out.Winds, wd.ID)
			}
		}
	}
	if rots, err := s.listRotllanes(); err == nil {
		for _, rot := range rots {
			st, _ := gabinetLoadAt(gabinetPath(s, rot.ID))
			if s.windTurnBusy("rotllana", rot.ID) || crewChatBusyFor(s, rot.ID) || gabinetRunning(st.Run) {
				out.Rotllanes = append(out.Rotllanes, rot.ID)
			}
		}
	}
	return out
}

// windThreadWorking: algun fil del vent té un torn a mig fer (windInflightBegin), sigui el fil que sigui.
func (s *Server) windThreadWorking(windID string) bool {
	dir := historyKey(s, "wind", "").dir
	windInflightRegistry.Lock()
	defer windInflightRegistry.Unlock()
	for key := range windInflightRegistry.turns {
		if key.dir == dir && key.kind == "wind" && isWindSessionOf(windID, key.id) {
			return true
		}
	}
	return false
}

// codeWorking: les converses de Codi que treballen ara, de les sessions vives que són de qui pregunta.
func (s *Server) codeWorking(user *User) []string {
	out := []string{}
	if s.hub == nil {
		return out
	}
	for _, item := range s.hub.listFor(user) {
		busy, _ := item["busy"].(bool)
		conv, _ := item["conversation"].(string)
		if busy && conv != "" {
			out = append(out, conv)
		}
	}
	return out
}
