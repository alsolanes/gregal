package web

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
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

func TestProjectRepairCheckedRestore(t *testing.T) {
	r := newWebsRig(t, "example.org")
	r.publish("anna", "forn", "<h1>one</h1>", "public", 200)
	r.publish("anna", "forn", "<h1>two</h1>", "public", 200)
	const path = "/api/project-monitor"
	const key = "named:forn"
	r.api("anna", "POST", path, `{"project":"named:forn","enabled":true}`, 200)
	if err := os.Remove(filepath.Join(webVersionDir("forn", 2), "index.html")); err != nil {
		t.Fatal(err)
	}
	s := r.s.Hub().SessionFor(r.s.users.Usuari("anna"), "project-monitor")
	s.checkProjects(context.Background(), time.Unix(1000, 0))
	s.checkProjects(context.Background(), time.Unix(1300, 0))
	d := r.api("anna", "GET", path, "", 200)["diagnoses"].(map[string]any)[key].(map[string]any)
	if d["action"] != "restore" || d["version"] != float64(1) {
		t.Fatal(d)
	}
	req := func(user string, checked int, status int) map[string]any {
		b, _ := json.Marshal(map[string]any{"project": key, "checked": checked, "diagnosis": d})
		return r.api(user, "POST", "/api/project-repair", string(b), status)
	}
	req("bert", 1300, 409)
	req("anna", 1000, 409)
	d["version"] = 3
	req("anna", 1300, 409)
	d["version"] = 1
	if req("anna", 1300, 200)["verified"] != true {
		t.Fatal("not verified")
	}
	if site := getWeb("forn"); site.Current != 1 || site.Visibility != "public" {
		t.Fatal(site)
	}
	req("anna", 1300, 409)
}

func TestProjectRepairRespectsStoppedApp(t *testing.T) {
	run := &appRun{rec: appRecord{Owner: "anna", Want: false}}
	m := appManager{apps: map[string]*appRun{"id": run}}
	if m.repairRun("anna", "id", 0) {
		t.Fatal("manually stopped")
	}
	run.rec.Want = true
	if m.repairRun("bert", "id", 0) || m.repairRun("anna", "id", 1) {
		t.Fatal("not authorized or stale")
	}
}
