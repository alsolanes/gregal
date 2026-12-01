package web

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
	"time"

	"gregal/internal/agent"
	"gregal/internal/tools"
)

// Sudo dels vents amb la contrasenya en un formulari segur.
//
// Quan un vent necessita root, crida bash amb una sola ordre «sudo …». El
// servidor:
//  1. la valida (tools.ParseSudo, SudoInnerCheck): una sola invocació,
//     primera ordre, res que mai no s'executa (aturar el Gregal, rm -rf /…);
//  2. la primera vegada del torn ensenya la targeta segura de contrasenya
//     amb l'ordre exacta (escriure-la = aprovar aquella ordre); les següents
//     del mateix torn, dins de windSudoKeep, demanen aprovació igualment
//     (targeta normal amb l'ordre), sense tornar a escriure la contrasenya;
//  3. l'executa amb sudo -S -k: la contrasenya va per l'entrada estàndard.
//
// La contrasenya no va mai al magatzem de secrets, ni a la decisió desada,
// ni a l'entorn, ni als arguments, ni al fil, ni als registres, ni al model.
// Viu en memòria: a la bústia (windSudoInbox) fins que el torn l'agafa, i a
// la sessió del torn fins a windSudoKeep o fins que el torn acaba; en tots
// dos casos s'esborra (bytes a zero).

// windSudoKeep és quant de temps un torn pot reaprofitar la contrasenya.
var windSudoKeep = 5 * time.Minute

// windSudoInboxTTL: una contrasenya que cap torn no ha recollit s'esborra.
var windSudoInboxTTL = 2 * time.Minute

// windSudoTimeout és el temps d'una ordre de sudo (instal·lar triga).
var windSudoTimeout = 10 * time.Minute

const windSudoKind = "sudo"

var windSudoInbox = struct {
	sync.Mutex
	m map[string]sudoInboxItem
}{m: map[string]sudoInboxItem{}}

type sudoInboxItem struct {
	pw []byte
	at time.Time
}

func sweepSudoInboxLocked(now time.Time) {
	for id, it := range windSudoInbox.m {
		if now.Sub(it.at) > windSudoInboxTTL {
			wipeBytes(it.pw)
			delete(windSudoInbox.m, id)
		}
	}
}

func putSudoPassword(id string, pw []byte) {
	windSudoInbox.Lock()
	defer windSudoInbox.Unlock()
	sweepSudoInboxLocked(time.Now())
	if old, ok := windSudoInbox.m[id]; ok {
		wipeBytes(old.pw)
	}
	windSudoInbox.m[id] = sudoInboxItem{pw: pw, at: time.Now()}
}

// takeSudoPassword treu la contrasenya de la bústia (només una vegada).
func takeSudoPassword(id string) []byte {
	windSudoInbox.Lock()
	defer windSudoInbox.Unlock()
	sweepSudoInboxLocked(time.Now())
	it, ok := windSudoInbox.m[id]
	if !ok {
		return nil
	}
	delete(windSudoInbox.m, id)
	return it.pw
}

func wipeBytes(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

// windSudoSession és la contrasenya i les ordres aprovades d'un torn.
type windSudoSession struct {
	mu       sync.Mutex
	pw       []byte
	at       time.Time
	approved map[string]bool
}

func newWindSudoSession() *windSudoSession {
	return &windSudoSession{approved: map[string]bool{}}
}

// password torna la contrasenya si encara és vigent; si ha caducat, l'esborra.
func (w *windSudoSession) password() []byte {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.pw != nil && time.Since(w.at) > windSudoKeep {
		wipeBytes(w.pw)
		w.pw = nil
	}
	return w.pw
}

func (w *windSudoSession) set(pw []byte) {
	w.mu.Lock()
	defer w.mu.Unlock()
	wipeBytes(w.pw)
	w.pw, w.at = pw, time.Now()
}

func (w *windSudoSession) approve(args string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.approved[args] = true
}

// take: l'aprovació d'aquesta crida exacta, una sola vegada.
func (w *windSudoSession) take(args string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	ok := w.approved[args]
	delete(w.approved, args)
	return ok
}

// close esborra la contrasenya en acabar el torn.
func (w *windSudoSession) close() {
	w.mu.Lock()
	defer w.mu.Unlock()
	wipeBytes(w.pw)
	w.pw = nil
	w.approved = map[string]bool{}
}

func sudoCommandOf(argsJSON string) string {
	var a struct {
		Command string `json:"command"`
	}
	_ = json.Unmarshal([]byte(argsJSON), &a)
	return a.Command
}

// windSudoDecide decideix una crida de bash que fa servir sudo. handled
// fals: no és sudo i la decisió segueix el camí normal.
func (s *Server) windSudoDecide(ctx context.Context, emit func(kind, text string), ses *windSudoSession, scope windTurnScope, canAsk bool, name, argsJSON string) (decision, reason string, handled bool) {
	if name != "bash" && name != "bash_background" {
		return "", "", false
	}
	cmd := sudoCommandOf(argsJSON)
	if !tools.IsSudoCommand(cmd) {
		return "", "", false
	}
	if why := s.windSudoRefusal(scope, canAsk, ses, name, cmd); why != "" {
		return "deny", why, true
	}
	if why := s.windSudoAuthorize(ctx, emit, ses, name, argsJSON, cmd); why != "" {
		return "deny", why, true
	}
	ses.approve(argsJSON)
	return "allow", "sudo approved by the user", true
}

// windSudoRefusal: per què aquesta ordre de sudo no pot ni preguntar-se
// (buit si es pot).
func (s *Server) windSudoRefusal(scope windTurnScope, canAsk bool, ses *windSudoSession, name, cmd string) string {
	if name == "bash_background" {
		return "NOT RUN: sudo only runs in bash, as its own command (not bash_background)."
	}
	if agent.ReadOnlyMode(scope.mode) {
		return s.tr("mode de només lectura: no s'executa cap ordre de shell", "read-only mode: shell execution is disabled")
	}
	if err := tools.SudoAvailable(); err != nil {
		return "NOT RUN: " + err.Error() + ". Tell the person plainly that this needs root and that it cannot be done from here; give them the exact command to run themselves."
	}
	sc, err := tools.ParseSudo(cmd)
	if err != nil {
		return "NOT RUN: " + err.Error()
	}
	var deny []string
	if scope.policy != nil {
		deny = scope.policy.BashDeny
	}
	if err := tools.SudoInnerCheck(sc.Inner, deny); err != nil {
		return "NOT RUN: " + err.Error()
	}
	if !canAsk || ses == nil {
		return "NOT RUN: sudo needs the person live in the chat to approve the command and type the password. Say what needs root and the exact command."
	}
	return ""
}

// windSudoAuthorize demana el sí de la persona: la targeta segura de
// contrasenya la primera vegada del torn, l'aprovació de l'ordre les
// següents. Buit si l'ha aprovada.
func (s *Server) windSudoAuthorize(ctx context.Context, emit func(kind, text string), ses *windSudoSession, name, argsJSON, cmd string) string {
	// Comodins i ~ s'expandeixen a la shell de root: la targeta ho diu.
	expands := ""
	if sc, err := tools.ParseSudo(cmd); err == nil && sc.Expands {
		expands = s.tr(" Els comodins (*, ?) i ~ s'expandeixen com a root: ~ és la casa de root.", " Wildcards (*, ?) and ~ expand as root: ~ is root's home.")
	}
	if ses.password() != nil {
		// Contrasenya d'aquest torn encara vigent: cada ordre es continua aprovant.
		if ok, msg := s.windApproveCall(ctx, emit, name, argsJSON, windSudoKind, cmd, s.tr("s'executa com a root amb sudo.", "runs as root with sudo.")+expands); !ok {
			return msg
		}
		return ""
	}
	mins := strconv.Itoa(int(windSudoKeep / time.Minute))
	req := &windAskReq{
		Type: "secret", Kind: windSudoKind, Name: "sudo", What: cmd,
		Query:  s.tr("la contrasenya de sudo per executar «"+cmd+"»", "the sudo password to run «"+cmd+"»"),
		Reason: s.tr("Escriure-la aprova aquesta ordre. Va a sudo per l'entrada estàndard: no es desa enlloc i s'oblida en "+mins+" minuts o en acabar el torn.", "Typing it approves this command. It goes to sudo through standard input: it is not stored anywhere and is forgotten after "+mins+" minutes or when the turn ends.") + expands,
	}
	ans, out := s.windAskWait(ctx, emit, req, argsJSON)
	pw := takeSudoPassword(req.ID)
	if out != askAnswered || !ans.Approve {
		wipeBytes(pw)
		return "NOT RUN: the person did not give the sudo password or declined. Do not retry it and never ask for the password in chat; say what you could not do."
	}
	if pw == nil {
		return "NOT RUN: the sudo password did not arrive in time. Do not ask for it in chat."
	}
	ses.set(pw)
	return ""
}

// windSudoRun executa una crida de sudo aprovada. ok fals: no ho és.
func windSudoRun(ctx context.Context, ses *windSudoSession, cwd, argsJSON string) (string, bool, error) {
	if ses == nil || !ses.take(argsJSON) {
		return "", false, nil
	}
	sc, err := tools.ParseSudo(sudoCommandOf(argsJSON))
	if err != nil {
		return "", true, err
	}
	pw := ses.password()
	if pw == nil {
		return "", true, errSudoExpired
	}
	// Una còpia per a aquesta execució: BashSudo l'esborra; la de la sessió
	// es queda fins a windSudoKeep.
	cp := append([]byte(nil), pw...)
	defer wipeBytes(cp)
	out, err := tools.BashSudo(ctx, cwd, sc, cp, windSudoTimeout)
	return out, true, err
}

type sudoExpiredError struct{}

func (sudoExpiredError) Error() string {
	return "NOT RUN: the sudo password expired before running. Run the sudo command again to be asked for it."
}

var errSudoExpired error = sudoExpiredError{}

// storeSecretOrSudo desa el valor d'un formulari segur: la contrasenya de
// sudo a la bústia en memòria («given»), qualsevol altre secret al magatzem
// xifrat («saved»). code: 0 bé, 404 caducada o desconeguda, 500 sense desar.
func (s *Server) storeSecretOrSudo(key, value string) (string, int) {
	if handled, ok := s.storeSudoAnswer(key, value); handled {
		if !ok {
			return "", http.StatusNotFound
		}
		return "given", 0
	}
	ok, err := s.storeSecretAnswer(key, value)
	if err != nil {
		return "", http.StatusInternalServerError
	}
	if !ok {
		return "", http.StatusNotFound
	}
	return "saved", 0
}

// storeSudoAnswer porta la contrasenya d'una targeta de sudo pendent i
// esperada en directe a la bústia en memòria (mai al magatzem). handled
// fals: la decisió no és de sudo i el secret segueix el camí normal.
func (s *Server) storeSudoAnswer(key string, value string) (handled, ok bool) {
	_ = s.withDecisions(func(st *decisionDir) error {
		cur, err := st.load(key)
		if err != nil || cur.Type != "secret" || cur.Kind != windSudoKind {
			return nil
		}
		handled = true
		if cur.Owner != s.remindOwner() {
			return nil
		}
		st.sweep(cur)
		if cur.State != "pending" {
			return nil
		}
		windLiveAsks.Lock()
		_, live := windLiveAsks.m[cur.ID]
		windLiveAsks.Unlock()
		if !live {
			return nil // ningú no l'espera: no es guarda
		}
		putSudoPassword(cur.ID, []byte(value))
		ok = true
		return nil
	})
	return handled, ok
}
