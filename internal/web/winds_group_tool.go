package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"gregal/internal/companion"
)

// Xats de grup demanats parlant. «Fes un xat amb la Mar i en Pau i parlem de la
// Champions» o «munteu un equip i feu-me la web»: Gregal no consulta els vents
// d'amagat (acció all), sinó que obre la rotllana i l'app hi porta la persona
// amb el seu missatge. Allà els vents parlen entre ells i, si és feina, la
// colla se la reparteix (winds_crew_chat.go).

// groupMaxAuto: quants vents entren en un grup quan la persona no en tria cap.
const groupMaxAuto = 4

// groupMaxMessage: el missatge d'obertura és una frase de la persona, no un document.
const groupMaxMessage = 2000

type groupAct struct {
	owner, wind string
	when        time.Time
	act         map[string]string
}

var groupActsMu sync.Mutex
var groupActs []groupAct

func recordGroupAct(owner, windID string, act map[string]string) {
	groupActsMu.Lock()
	defer groupActsMu.Unlock()
	groupActs = append(groupActs, groupAct{owner, windID, time.Now(), act})
	// Anell curt: només cal el torn en curs.
	if len(groupActs) > 32 {
		groupActs = groupActs[len(groupActs)-32:]
	}
}

func groupActionsSince(owner, windID string, t0 time.Time) []map[string]string {
	groupActsMu.Lock()
	defer groupActsMu.Unlock()
	var out []map[string]string
	for _, e := range groupActs {
		if e.owner == owner && e.wind == windID && !e.when.Before(t0) {
			out = append(out, e.act)
		}
	}
	return out
}

// turnActionsSince és el camp `actions` de `done`: el que el vent ha fet de debò
// en aquest torn (avisos programats, xats oberts) i que l'app ensenya o executa.
func (s *Server) turnActionsSince(windID string, t0 time.Time) []map[string]string {
	owner := s.remindOwner()
	return append(remindActionsSince(owner, windID, t0), groupActionsSince(owner, windID, t0)...)
}

// looseNames llegeix una llista que els models envien de tres maneres: una
// llista JSON, un sol text, o noms separats per comes (o «i»/«and»).
func looseNames(raw json.RawMessage) []string {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var list []string
	if err := json.Unmarshal(raw, &list); err != nil {
		var one string
		if err := json.Unmarshal(raw, &one); err != nil {
			return nil
		}
		one = strings.NewReplacer(";", ",", "\n", ",", " i ", ",", " and ", ",", " y ", ",").Replace(one)
		list = strings.Split(one, ",")
	}
	var out []string
	for _, v := range list {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// groupResolveWinds tradueix el que diu el model (ids o noms) a vents; els que
// no existeixen tornen a part perquè el model ho pugui dir a la persona.
func (s *Server) groupResolveWinds(refs []string) (found []companion.Wind, unknown []string) {
	all := mustWinds(s)
	seen := map[string]bool{}
	for _, ref := range refs {
		w, ok := s.winds.ByRef(ref)
		if !ok {
			if named := windsNamedIn(all, ref); len(named) == 1 {
				w, ok = named[0], true
			}
		}
		if ok && w.ID == gregalWindID {
			// Gregal és qui obre el grup: no hi entra com un especialista més.
			continue
		}
		if !ok {
			unknown = append(unknown, ref)
			continue
		}
		if !seen[w.ID] {
			seen[w.ID] = true
			found = append(found, w)
		}
	}
	return found, unknown
}

// groupPickWinds tria el grup quan la persona només ha dit «un grup de vents»:
// els que més hi tenen a dir pel tema i, si cap destaca, els primers de la llista.
func (s *Server) groupPickWinds(topic string) []companion.Wind {
	cards := s.windSpecialists(topic)
	byID := map[string]companion.Wind{}
	for _, w := range mustWinds(s) {
		byID[w.ID] = w
	}
	var out []companion.Wind
	take := func(onlyMatching bool) {
		for _, c := range cards {
			if len(out) == groupMaxAuto {
				return
			}
			w, ok := byID[c.ID]
			if !ok || (onlyMatching && c.Score <= 0) {
				continue
			}
			dup := false
			for _, o := range out {
				dup = dup || o.ID == w.ID
			}
			if !dup {
				out = append(out, w)
			}
		}
	}
	take(true)
	if len(out) < 2 {
		take(false)
	}
	return out
}

func groupNames(ws []companion.Wind) string {
	names := make([]string, 0, len(ws))
	for _, w := range ws {
		names = append(names, w.Name)
	}
	return strings.Join(names, ", ")
}

// groupFind troba una rotllana pel seu id o pel nom (sense distingir majúscules);
// un tros del nom val si només n'hi ha una que el porti.
func (s *Server) groupFind(ref string) (Rotllana, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return Rotllana{}, errors.New("group is required: the id or the name of the group chat")
	}
	list, err := s.listRotllanes()
	if err != nil {
		return Rotllana{}, err
	}
	low := strings.ToLower(ref)
	var partial []Rotllana
	for _, rot := range list {
		name := strings.ToLower(rot.Name)
		if rot.ID == ref || name == low {
			return rot, nil
		}
		if strings.Contains(name, low) {
			partial = append(partial, rot)
		}
	}
	if len(partial) == 1 {
		return partial[0], nil
	}
	var names []string
	for _, rot := range list {
		names = append(names, "«"+rot.Name+"»")
	}
	if len(names) == 0 {
		return Rotllana{}, errors.New("the user has no group chats yet: create one with action group")
	}
	return Rotllana{}, fmt.Errorf("no group chat matches %q; the group chats are: %s", ref, strings.Join(names, ", "))
}

// runWindGroup és `wind` amb action group: obre (o reaprofita) una rotllana.
func (s *Server) runWindGroup(refs []string, name, message string) (string, error) {
	message = strings.TrimSpace(message)
	if len([]rune(message)) > groupMaxMessage {
		message = string([]rune(message)[:groupMaxMessage])
	}
	name = strings.TrimSpace(name)
	members, unknown := s.groupResolveWinds(refs)
	if len(unknown) > 0 {
		return "", fmt.Errorf("unknown winds: %s. Use action list to see the winds, then call group again", strings.Join(unknown, ", "))
	}
	picked := false
	if len(members) == 0 {
		members, picked = s.groupPickWinds(name+" "+message), true
	}
	switch len(members) {
	case 0:
		return "The user has no winds yet: a group chat needs at least two. Offer to create some.", nil
	case 1:
		// Amb un sol vent no hi ha grup: s'obre la seva conversa.
		w := members[0]
		recordGroupAct(s.remindOwner(), gregalWindID, map[string]string{"kind": "chat", "link": "wind:" + w.ID, "id": w.ID, "name": w.Name, "message": message})
		return "A group chat needs at least two winds and only " + w.Name + " is available, so the app opens the chat with " + w.Name +
			" for the user" + groupOpening(message) + ". Tell the user in one short line.", nil
	}
	ids := make([]string, 0, len(members))
	for _, w := range members {
		ids = append(ids, w.ID)
	}
	rot, created, err := s.groupOpen(name, ids, members)
	if err != nil {
		return "", err
	}
	recordGroupAct(s.remindOwner(), gregalWindID, map[string]string{"kind": "chat", "link": "rot:" + rot.ID, "id": rot.ID, "name": rot.Name, "message": message})
	var b strings.Builder
	if created {
		fmt.Fprintf(&b, "Group chat «%s» created with %s.", rot.Name, groupNames(members))
	} else {
		fmt.Fprintf(&b, "The group chat «%s» with %s already existed, so it is reused.", rot.Name, groupNames(members))
	}
	if picked {
		b.WriteString(" The user named nobody, so these winds were picked for the topic.")
	}
	b.WriteString(" The app opens it for the user now" + groupOpening(message) +
		". The winds answer THERE, talk to each other and split the work between them; you are not in that chat." +
		" Reply here with one short line saying who is in the group. Do not answer the topic yourself and do not consult the winds in the background.")
	return b.String(), nil
}

func groupOpening(message string) string {
	if message == "" {
		return ""
	}
	return " and posts their opening message there"
}

// groupOpen torna la rotllana on parlar: amb nom, la que ja es diu així o una de
// nova; sense nom, la que ja té exactament aquests vents o una de nova.
func (s *Server) groupOpen(name string, ids []string, members []companion.Wind) (Rotllana, bool, error) {
	if name != "" {
		list, err := s.listRotllanes()
		if err != nil {
			return Rotllana{}, false, err
		}
		for _, rot := range list {
			if strings.EqualFold(rot.Name, name) && sameMembers(rot.Members, ids) {
				return rot, false, nil
			}
		}
	} else if id := s.capRotllanaWith(ids); id != "" {
		if rot, ok := s.rotllanaByID(id); ok {
			return rot, false, nil
		}
	}
	if name == "" {
		name = groupNames(members)
	}
	s.mu.Lock()
	workspace := s.cwd
	s.mu.Unlock()
	rot, err := s.saveRotllana(Rotllana{Name: name, Members: ids, Workspace: workspace})
	return rot, err == nil, err
}

func sameMembers(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	want := map[string]bool{}
	for _, id := range a {
		want[id] = true
	}
	for _, id := range b {
		if !want[id] {
			return false
		}
	}
	return true
}

// runWindInvite és `wind` amb action invite: afegeix vents a una rotllana que ja existeix.
func (s *Server) runWindInvite(group string, refs []string, message string) (string, error) {
	rot, err := s.groupFind(group)
	if err != nil {
		return "", err
	}
	if len(refs) == 0 {
		return "", errors.New("winds is required: who joins the group chat")
	}
	add, unknown := s.groupResolveWinds(refs)
	if len(unknown) > 0 {
		return "", fmt.Errorf("unknown winds: %s. Use action list to see the winds", strings.Join(unknown, ", "))
	}
	have := map[string]bool{}
	for _, m := range rot.Members {
		have[m] = true
	}
	var joined []companion.Wind
	for _, w := range add {
		if !have[w.ID] {
			have[w.ID] = true
			rot.Members = append(rot.Members, w.ID)
			joined = append(joined, w)
		}
	}
	message = strings.TrimSpace(message)
	if len(joined) == 0 {
		recordGroupAct(s.remindOwner(), gregalWindID, map[string]string{"kind": "chat", "link": "rot:" + rot.ID, "id": rot.ID, "name": rot.Name, "message": message})
		return "They were already in «" + rot.Name + "». The app opens that group chat for the user" + groupOpening(message) + ".", nil
	}
	// Mentre el grup treballa, la colla té la llista de membres en ús: s'hi entra quan acaba.
	if s.windTurnBusy("rotllana", rot.ID) || crewChatBusyFor(s, rot.ID) {
		return "", fmt.Errorf("the group chat «%s» is working right now: add them when it finishes", rot.Name)
	}
	saved, err := s.saveRotllana(rot)
	if err != nil {
		return "", err
	}
	recordGroupAct(s.remindOwner(), gregalWindID, map[string]string{"kind": "chat", "link": "rot:" + saved.ID, "id": saved.ID, "name": saved.Name, "message": message})
	return fmt.Sprintf("%s joined the group chat «%s». The app opens it for the user now%s. Reply with one short line.",
		groupNames(joined), saved.Name, groupOpening(message)), nil
}
