package web

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"
)

func TestProjectMonitorCycle(t *testing.T) {
	r := newWebsRig(t, "example.org")
	r.publish("anna", "forn", "<h1>Hola</h1>", "public", 200)
	const path = "/api/project-monitor"
	const body = `{"project":"named:forn","enabled":true}`
	r.api("bert", "POST", path, body, 404)
	r.api("anna", "POST", path, body, 200)
	r.api("anna", "POST", path, `{"project":"named:https://invalid","enabled":true}`, 404)
	s := r.s.Hub().SessionFor(r.s.users.Usuari("anna"), "project-monitor")
	before := len(loadNovetats(s))
	tick := func(i int) {
		s.checkProjects(context.Background(), time.Unix(1700000000+int64(i)*300, 0))
	}
	tick(0)
	state, _ := readMonitors(s.sessDir())
	if state["named:forn"].Issue != "" {
		t.Fatal(state)
	}
	good := webCheckDial
	webCheckDial = func(context.Context, string, string) (net.Conn, error) { return nil, errors.New("offline") }
	tick(1)
	tick(1)
	if len(loadNovetats(s)) != before {
		t.Fatal("alert too early")
	}
	tick(2)
	tick(3)
	list := loadNovetats(s)
	if len(list) != before+1 || list[len(list)-1].Source != "project:named:forn" {
		t.Fatal(list)
	}
	webCheckDial = good
	tick(4)
	tick(5)
	if len(loadNovetats(s)) != before+2 {
		t.Fatal("expected one recovery")
	}
	r.api("anna", "POST", path, `{"project":"named:forn","enabled":false}`, 200)
	state, _ = readMonitors(s.sessDir())
	if len(state) != 0 {
		t.Fatal(state)
	}
}

func TestProjectMonitorPaused(t *testing.T) {
	m := projectMonitor{Failures: 2}
	m, notify := m.observe("paused", 123)
	if notify || m.Failures != 0 {
		t.Fatal("manual stop is not recovery")
	}
}
