package web

import (
	"context"
	"strings"
	"testing"
)

func stubHeartbeat(t *testing.T, replies ...string) *[]string {
	t.Helper()
	var briefs []string
	old := windHeartbeatLoop
	i := 0
	windHeartbeatLoop = func(_ *Server, _ context.Context, brief string) (exploracio, error) {
		briefs = append(briefs, brief)
		r := replies[min(i, len(replies)-1)]
		i++
		return exploracio{text: r}, nil
	}
	t.Cleanup(func() { waitBackground(); windHeartbeatLoop = old })
	return &briefs
}

// «Quan acabi el partit avisa'm del resultat»: l'avís porta una feina i a
// l'hora el vent fa un torn de debò i diu el resultat.
func TestActionReminderRunsARealTurn(t *testing.T) {
	s := remindTestServer(t)
	briefs := stubHeartbeat(t, "El Barça ha guanyat 2-1.")
	j, err := saveWindReminderTask(s, "xaloc", "+30m", "Resultat del partit", "Busca el resultat final del Barça-Madrid", 0)
	if err != nil {
		t.Fatal(err)
	}
	if j.Task == "" {
		t.Fatal("la feina no s'ha desat")
	}
	run, err := s.executeWindRemind(context.Background(), j)
	if err != nil || run.Status != "ok" {
		t.Fatalf("run = %+v err = %v", run, err)
	}
	if !strings.Contains((*briefs)[0], "Busca el resultat final") {
		t.Fatal("la consigna no porta la feina")
	}
	if run.Output != "Xaloc: El Barça ha guanyat 2-1." {
		t.Fatalf("output = %q", run.Output)
	}
	if list, _ := s.jobs.List(); list[0].Enabled {
		t.Fatal("hauria d'apagar-se un cop fet")
	}
}
