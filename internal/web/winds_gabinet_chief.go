package web

import (
	"errors"
	"net/http"
	"os"
)

// El cap de gabinet a qualsevol fil: una rotllana feta amb els teus vents
// pot passar a tenir cap (que reparteix la feina entre treballadors per rol)
// i deixar de tenir-ne. Sense cap torna a ser una rotllana normal; els
// resultats d'abans queden al fil.
//
//	POST /api/winds/gabinet {rotllana, chief:true|false} → {rotllana, gabinet?}

func (s *Server) handleGabinetChief(w http.ResponseWriter, id string, on bool) {
	rot, ok := s.rotllanaByID(id)
	if !ok {
		http.Error(w, "unknown rotllana", http.StatusNotFound)
		return
	}
	rot, err := s.gabinetSetChief(rot, on)
	if errors.Is(err, errGabinetBusy) {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	out := map[string]any{"rotllana": rot}
	if st, ok := gabinetLoad(s, rot.ID); ok {
		out["gabinet"] = st
	}
	writeJSON(w, out)
}

// gabinetSetChief posa el cap (Gregal entra als membres si no hi era) o el
// treu. Mentre el fil treballa no es pot treure.
func (s *Server) gabinetSetChief(rot Rotllana, on bool) (Rotllana, error) {
	if s.windTurnBusy("rotllana", rot.ID) {
		return rot, errGabinetBusy
	}
	if !on {
		gabinetMu.Lock()
		defer gabinetMu.Unlock()
		gabinetStates.Delete(gabinetKey(s, rot.ID))
		if err := os.Remove(gabinetPath(s, rot.ID)); err != nil && !os.IsNotExist(err) {
			return rot, err
		}
		return rot, nil
	}
	if chief := s.gabinetChief(); !containsString(rot.Members, chief.ID) {
		rot.Members = append(rot.Members, chief.ID)
		saved, err := s.saveRotllana(rot)
		if err != nil {
			return rot, err
		}
		rot = saved
	}
	if _, ok := gabinetLoad(s, rot.ID); ok {
		return rot, nil
	}
	_, err := gabinetUpdate(s, rot.ID, true, func(st *gabinetState) { st.Lang, st.Run = gabinetLang(s, rot.Name), "idle" })
	return rot, err
}
