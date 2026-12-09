// Package googlelocal porta els comptes de Google als agents que corren dins
// del procés, sense servidor web: el TUI i Telegram. Fa servir el mateix
// registre de connexions (connexions.json al costat del config) i el mateix
// Vault xifrat que l'app d'escriptori i la web d'un sol usuari, de manera que
// un compte connectat en un lloc es veu a l'altre.
//
// El login és OAuth 2.0 amb PKCE i redirecció al loopback
// (http://127.0.0.1:<port>/): amb un client «Desktop app» Google accepta
// qualsevol port; amb un client «Web application» cal fixar-lo
// (google.loopback_port) i registrar-ne l'adreça. Vegeu docs/google.md.
//
// El registre i el Vault es bloquegen dins del procés; dos processos que
// escriguin exactament alhora (l'app i el terminal) podrien perdre l'últim
// canvi d'estat, mai un secret d'un altre compte (cada un té la seva ref).
package googlelocal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"gregal/internal/config"
	"gregal/internal/connexions"
	"gregal/internal/google"
)

// Accounts són els comptes de Google d'una instal·lació d'un sol usuari.
type Accounts struct {
	Cfg   google.Config
	Store *connexions.Store
	Vault *connexions.Vault
	Owner string
	HTTP  google.Doer
}

// Open obre els comptes de la instal·lació del config (owner buit: el mateix
// que fa servir el servidor web d'un sol usuari).
func Open(cfg *config.Config, cfgPath string) *Accounts {
	var g google.Config
	if cfg != nil {
		g = google.Config{ClientID: cfg.Google.ClientID, ClientSecret: cfg.Google.ClientSecret,
			Scopes: cfg.Google.Scopes, LoopbackPort: cfg.Google.LoopbackPort}
	}
	return &Accounts{
		Cfg:   g,
		Store: connexions.Open(config.StateDirFor(cfgPath), ""),
		Vault: connexions.DefaultVault(),
		HTTP:  &http.Client{Timeout: 60 * time.Second},
	}
}

// ErrNotConfigured explica què cal posar al config.
var ErrNotConfigured = errors.New("google is not set up: add google.client_id and google.client_secret to config.yaml (a «Desktop app» OAuth client; see docs/google.md)")

// List torna les connexions de Google.
func (a *Accounts) List() []connexions.Connexio {
	var out []connexions.Connexio
	for _, c := range a.Store.List() {
		if c.Service == connexions.ServiceGoogle {
			out = append(out, c)
		}
	}
	return out
}

// Find troba un compte de Google pel seu id o pel correu. Amb ref buit i un
// sol compte, és aquell.
func (a *Accounts) Find(ref string) (connexions.Connexio, error) {
	list := a.List()
	ref = strings.TrimSpace(ref)
	if ref == "" {
		if len(list) == 1 {
			return list[0], nil
		}
		if len(list) == 0 {
			return connexions.Connexio{}, errors.New("no Google account is connected")
		}
		return connexions.Connexio{}, errors.New("there are several Google accounts: say which one (id or email)")
	}
	for _, c := range list {
		if c.ID == ref || strings.EqualFold(c.AccountLabel, ref) {
			return c, nil
		}
	}
	return connexions.Connexio{}, fmt.Errorf("no Google account %q", ref)
}

func (a *Accounts) token(c connexions.Connexio) (google.Token, error) {
	var t google.Token
	err := a.Vault.GetJSON(a.Owner, c.AuthRef, &t)
	return t, err
}

// Client fa crides en nom d'una connexió, amb el token del Vault (el refresc
// es desa) i marca la connexió quan Google ja no l'accepta.
func (a *Accounts) Client(c connexions.Connexio) *google.Client {
	return &google.Client{
		HTTP: a.HTTP,
		Cfg:  a.Cfg,
		Load: func() (google.Token, error) { return a.token(c) },
		Save: func(t google.Token) error { return a.Vault.PutJSON(a.Owner, c.AuthRef, t) },
		OnRevoked: func(err error) {
			_, _ = a.Store.Modify(c.ID, func(x *connexions.Connexio) error {
				x.MarkChecked(connexions.NeedsSession, err.Error(), time.Now())
				return nil
			})
		},
	}
}

// --- login amb loopback ---

// Login és un consentiment en curs: URL és l'adreça que la persona obre; Wait
// espera la tornada del navegador i desa el compte.
type Login struct {
	URL string

	a       *Accounts
	ln      net.Listener
	srv     *http.Server
	pending google.Pending
	conn    connexions.Connexio // la connexió que es torna a iniciar o s'amplia (ID buit: una de nova)
	prev    google.Token
	done    chan callback
}

type callback struct {
	code string
	err  error
}

// StartLogin obre el loopback i prepara el consentiment. ref buit connecta
// un compte nou; ref d'un compte el torna a iniciar. actions amplia un compte
// connectat amb els permisos d'escriptura (crear esdeveniments i esborranys).
func (a *Accounts) StartLogin(ref string, actions bool) (*Login, error) {
	if !a.Cfg.Configured() {
		return nil, ErrNotConfigured
	}
	l := &Login{a: a, done: make(chan callback, 1)}
	if strings.TrimSpace(ref) != "" || actions {
		c, err := a.Find(ref)
		if err != nil {
			return nil, err
		}
		l.conn = c
		l.prev, _ = a.token(c)
	}
	if actions && l.prev.RefreshToken == "" {
		return nil, errors.New("connect the Google account first (it needs to be connected to allow actions)")
	}
	ln, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(a.Cfg.LoopbackPort))
	if err != nil {
		return nil, fmt.Errorf("cannot listen on 127.0.0.1 for Google's answer: %w", err)
	}
	redirect := "http://127.0.0.1:" + strconv.Itoa(ln.Addr().(*net.TCPAddr).Port) + "/"
	u, p, err := google.Begin(a.Cfg, redirect, google.BeginOpts{Actions: actions, LoginHint: l.prev.Email})
	if err != nil {
		_ = ln.Close()
		return nil, err
	}
	l.URL, l.pending, l.ln = u, p, ln
	l.srv = &http.Server{Handler: http.HandlerFunc(l.serve), ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = l.srv.Serve(ln) }()
	return l, nil
}

// serve rep la tornada de Google. Només el state d'aquest login compta: una
// altra petició al port (el favicon, un altre programa) no l'acaba.
func (l *Login) serve(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if r.URL.Path != "/" || q.Get("state") == "" {
		http.NotFound(w, r)
		return
	}
	if q.Get("state") != l.pending.State {
		http.Error(w, "unknown authorization", http.StatusBadRequest)
		return
	}
	cb := callback{code: q.Get("code")}
	title, body := "Fet · Done", "Torna al terminal: Gregal ja ho té. · Go back to the terminal: Gregal has it."
	if e := q.Get("error"); e != "" {
		msg := e
		if d := q.Get("error_description"); d != "" {
			msg += ": " + d
		}
		cb = callback{err: errors.New("google did not authorize: " + msg)}
		title, body = "No s'ha connectat · Not connected", msg
	} else if cb.code == "" {
		cb = callback{err: errors.New("google answered without a code")}
		title, body = "No s'ha connectat · Not connected", "Google answered without a code."
	}
	select {
	case l.done <- cb:
	default: // ja n'hi havia una: la primera mana
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = fmt.Fprintf(w, `<!doctype html><meta charset="utf-8"><title>%s</title><body style="font-family:system-ui,sans-serif;max-width:36rem;margin:3rem auto;line-height:1.5"><h1 style="font-size:1.25rem">%s</h1><p>%s</p></body>`,
		html.EscapeString(title), html.EscapeString(title), html.EscapeString(body))
}

// Close tanca el loopback.
func (l *Login) Close() {
	if l.srv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		_ = l.srv.Shutdown(ctx)
		cancel()
	}
}

// Wait espera la tornada (o el ctx), canvia el codi per tokens, els desa
// xifrats i deixa la connexió connectada. Tanca el loopback.
func (l *Login) Wait(ctx context.Context) (connexions.Connexio, error) {
	defer l.Close()
	var cb callback
	select {
	case cb = <-l.done:
	case <-ctx.Done():
		return l.conn, errors.New("the Google authorization was not finished in time")
	}
	if cb.err != nil {
		return l.conn, cb.err
	}
	a := l.a
	next, err := google.Exchange(ctx, a.HTTP, a.Cfg, l.pending, cb.code)
	tok, err := google.Upgrade(l.prev, next, err)
	if err != nil {
		return l.conn, err
	}
	conn := l.conn
	if conn.ID == "" {
		conn = connexions.Connexio{ID: connexions.NewID(), AuthRef: connexions.NewAuthRef(), Method: connexions.MethodAPI,
			Service: connexions.ServiceGoogle, Provider: "google", Allowed: []string{connexions.CapRead}}
	}
	if err := a.Vault.PutJSON(a.Owner, conn.AuthRef, tok); err != nil {
		return l.conn, errors.New("cannot store the account securely: " + err.Error())
	}
	caps := tok.Capabilities()
	if tok.Email != "" && (conn.AccountLabel == "" || conn.AccountLabel == "Google") {
		conn.AccountLabel = tok.Email
	}
	if conn.AccountLabel == "" {
		conn.AccountLabel = "Google"
	}
	conn.Capabilities = caps
	if len(conn.Allowed) == 0 {
		conn.Allowed = []string{connexions.CapRead}
	}
	if l.pending.Actions {
		if !slices.Contains(caps, connexions.CapSend) {
			return l.conn, google.ErrNoActions
		}
		if !slices.Contains(conn.Allowed, connexions.CapSend) {
			conn.Allowed = append(conn.Allowed, connexions.CapSend)
		}
	}
	conn.MarkChecked(connexions.Connected, "", time.Now())
	return a.Store.Put(conn)
}

// --- permisos i desconnexió ---

// AllowActions afegeix «send» a una connexió que ja té els permisos de Google.
// grant vol dir que Google encara no els ha concedit: cal StartLogin(ref, true).
func (a *Accounts) AllowActions(ref string) (conn connexions.Connexio, grant bool, err error) {
	c, err := a.Find(ref)
	if err != nil {
		return c, false, err
	}
	if !slices.Contains(c.Capabilities, connexions.CapSend) {
		return c, true, nil
	}
	c, err = a.Store.Modify(c.ID, func(x *connexions.Connexio) error {
		if !slices.Contains(x.Allowed, connexions.CapSend) {
			x.Allowed = append(x.Allowed, connexions.CapSend)
		}
		return nil
	})
	return c, false, err
}

// ReadOnly treu «send»: el compte torna a ser només de lectura (els permisos
// de Google es queden, per tornar-ho a permetre sense consentiment).
func (a *Accounts) ReadOnly(ref string) (connexions.Connexio, error) {
	c, err := a.Find(ref)
	if err != nil {
		return c, err
	}
	return a.Store.Modify(c.ID, func(x *connexions.Connexio) error {
		x.Allowed = slices.DeleteFunc(x.Allowed, func(s string) bool { return s == connexions.CapSend })
		return nil
	})
}

// Disconnect revoca el permís a Google, esborra el token del Vault i treu la
// connexió del registre. revoked diu si Google ha confirmat la revocació.
func (a *Accounts) Disconnect(ctx context.Context, ref string) (conn connexions.Connexio, revoked bool, err error) {
	c, err := a.Find(ref)
	if err != nil {
		return c, false, err
	}
	if tok, terr := a.token(c); terr == nil {
		rctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		revoked = google.Revoke(rctx, a.HTTP, tok) == nil
		cancel()
	}
	if err := a.Vault.Delete(a.Owner, c.AuthRef); err != nil && !errors.Is(err, connexions.ErrNoSecret) {
		return c, revoked, err
	}
	out, err := a.Store.Remove(c.ID)
	return out, revoked, err
}

// Describe és una línia per a una persona: compte, estat i permisos.
func Describe(c connexions.Connexio) string {
	can := "reads"
	switch {
	case !c.Can(connexions.CapRead):
		can = "paused"
	case c.Can(connexions.CapSend):
		can = "reads and acts (asks you each time)"
	case slices.Contains(c.Capabilities, connexions.CapSend):
		can = "reads (actions granted at Google but not allowed here)"
	}
	line := fmt.Sprintf("%s · %s · %s · %s", c.ID, c.AccountLabel, c.Status, can)
	if c.Error != "" {
		line += " · " + c.Error
	}
	return line
}

// --- l'eina connector dins del procés ---

// connectorArgs són els arguments de l'eina connector.
type connectorArgs struct {
	Action     string          `json:"action"`
	Connection string          `json:"connection"`
	Provider   string          `json:"provider"`
	Tool       string          `json:"tool"`
	Arguments  json.RawMessage `json:"arguments"`
}

// RunConnector és l'eina connector per a l'agent del procés: list, request
// i, amb els comptes de Google, tools, read i act. Els altres connectors
// (MCP, calendaris iCal, bústies, sessions al navegador) passen per l'app.
func (a *Accounts) RunConnector(ctx context.Context, argsJSON string) (string, error) {
	var args connectorArgs
	if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
		return "", errors.New("unreadable arguments")
	}
	switch act := strings.ToLower(strings.TrimSpace(args.Action)); act {
	case "", "list":
		return a.listText(), nil
	case "request":
		return a.requestText(args.Connection), nil
	case "tools", "read", "act":
		return a.runGoogle(ctx, act, args)
	}
	return "", fmt.Errorf("unknown action %q (list, tools, read, act, request)", args.Action)
}

// requestText: aquí no es pot esperar que la persona connecti el compte.
func (a *Accounts) requestText(id string) string {
	for _, c := range a.List() {
		if (c.ID == id || id == "") && c.Status == connexions.Connected {
			return c.ID + " (" + c.AccountLabel + ") is already connected: use it."
		}
	}
	return "The Google account is not connected and this run cannot wait for it. Tell the user to connect it with /google connect (in the terminal) or in Connections in the Gregal app, then ask again. Never ask for passwords or tokens in chat."
}

// connection troba la connexió per id (o, si és de Google, pel correu).
func (a *Accounts) connection(ref string) (connexions.Connexio, error) {
	ref = strings.TrimSpace(ref)
	for _, c := range a.Store.List() {
		if c.ID == ref || (c.Service == connexions.ServiceGoogle && strings.EqualFold(c.AccountLabel, ref)) {
			if c.Service != connexions.ServiceGoogle {
				return c, fmt.Errorf("%s is a %s connection: here only Google accounts run; the others work through the Gregal app or server", c.ID, c.Service)
			}
			return c, nil
		}
	}
	return connexions.Connexio{}, fmt.Errorf("no connection %q; use list", ref)
}

func (a *Accounts) runGoogle(ctx context.Context, act string, args connectorArgs) (string, error) {
	conn, err := a.connection(args.Connection)
	if err != nil {
		return "", err
	}
	if conn.Status == connexions.Disconnected || conn.Status == connexions.NeedsSession {
		return "", fmt.Errorf("%s is %s: the user connects it again with /google connect %s (or in Connections in the app)", conn.ID, conn.Status, conn.ID)
	}
	acc := google.Account{ID: conn.ID, Label: conn.AccountLabel, CanRead: conn.Can(connexions.CapRead), CanAct: conn.Can(connexions.CapSend)}
	out, err := google.Connector(ctx, a.Client(conn), acc, act, args.Tool, string(args.Arguments))
	if act != "tools" && (err == nil || google.AccountError(err)) {
		a.noteUse(conn, err)
	}
	if errors.Is(err, google.ErrRevoked) {
		return "", fmt.Errorf("%s needs the user to sign in again: /google connect %s (or Connections in the app)", conn.ID, conn.ID)
	}
	return out, err
}

// noteUse desa el resultat real d'una crida com a estat (com a molt un cop
// cada 5 minuts si no canvia res).
func (a *Accounts) noteUse(c connexions.Connexio, err error) {
	status, msg := connexions.Connected, ""
	if err != nil {
		status, msg = connexions.Error, err.Error()
		if errors.Is(err, google.ErrRevoked) {
			status = connexions.NeedsSession
		}
	}
	if c.Status == status && c.Error == msg {
		if t, perr := time.Parse(time.RFC3339, c.LastCheckedAt); perr == nil && time.Since(t) < 5*time.Minute {
			return
		}
	}
	_, _ = a.Store.Modify(c.ID, func(x *connexions.Connexio) error {
		if x.Status != connexions.Disconnected {
			x.MarkChecked(status, msg, time.Now())
		}
		return nil
	})
}

func (a *Accounts) listText() string {
	all := a.Store.List()
	var b strings.Builder
	if len(all) == 0 {
		b.WriteString("No connected accounts.")
	} else {
		b.WriteString("Connected accounts (status is the last real check):\n")
		others := false
		for _, c := range all {
			what := c.Service
			if c.Provider != "" && c.Provider != c.Service {
				what += ":" + c.Provider
			}
			eff := strings.Join(c.Effective(), ", ")
			if eff == "" {
				eff = "nothing (paused by the user)"
			}
			note := ""
			if c.Service != connexions.ServiceGoogle {
				note, others = " · only through the Gregal app", true
			}
			fmt.Fprintf(&b, "- %s · %s · %s · %s · can: %s%s\n", c.ID, c.AccountLabel, what, c.Status, eff, note)
		}
		if others {
			b.WriteString("Here (terminal) only Google accounts run; the others work through the Gregal app or server.\n")
		}
	}
	if a.Cfg.Configured() {
		b.WriteString("\nThe user connects a Google account with /google connect in the terminal (or Connections in the app). Google accounts: calendar, Gmail, Drive and contacts (tools lists them).")
	} else {
		b.WriteString("\nGoogle is not set up on this installation (google.client_id in config.yaml; docs/google.md).")
	}
	return b.String()
}
