// Package google connecta un compte de Google d'una persona (OAuth 2.0 amb
// PKCE, accés offline) i en llegeix el calendari, el correu, el Drive i els
// contactes, i hi prepara esdeveniments i esborranys. No guarda res: qui el
// fa servir li passa com carregar i desar el token (el Vault xifrat de
// connexions).
//
// El consentiment és gradual: en connectar només es demana lectura
// (ReadScopes); els permisos d'escriptura (ActionScopes) es demanen a part,
// quan la persona permet accions, i el compte ha de ser el mateix.
//
// El client OAuth el registra qui instal·la Gregal (Google Cloud Console, en
// mode de prova per a ús personal): «Desktop app» per a l'escriptori i el
// terminal (qualsevol port del loopback), «Web application» per a un servidor
// amb domini. Google no té registre dinàmic de clients. Vegeu docs/google.md.
package google

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
)

// Les adreces de Google (variables perquè els tests hi posin un servidor fals).
var (
	authURL     = "https://accounts.google.com/o/oauth2/v2/auth"
	tokenURL    = "https://oauth2.googleapis.com/token"
	revokeURL   = "https://oauth2.googleapis.com/revoke"
	userinfoURL = "https://openidconnect.googleapis.com/v1/userinfo"
	apiBase     = "https://www.googleapis.com"
	gmailBase   = "https://gmail.googleapis.com"
	peopleBase  = "https://people.googleapis.com"
)

// Els àmbits que fa servir Gregal.
const (
	scopeCalendarRead = "https://www.googleapis.com/auth/calendar.readonly"
	scopeCalendarAll  = "https://www.googleapis.com/auth/calendar"
	scopeEvents       = "https://www.googleapis.com/auth/calendar.events"
	scopeEventsRead   = "https://www.googleapis.com/auth/calendar.events.readonly"
	scopeGmailRead    = "https://www.googleapis.com/auth/gmail.readonly"
	scopeGmailModify  = "https://www.googleapis.com/auth/gmail.modify"
	scopeGmailCompose = "https://www.googleapis.com/auth/gmail.compose"
	scopeMailAll      = "https://mail.google.com/"
	scopeDriveRead    = "https://www.googleapis.com/auth/drive.readonly"
	scopeDriveAll     = "https://www.googleapis.com/auth/drive"
	scopeContactsRead = "https://www.googleapis.com/auth/contacts.readonly"
	scopeContactsAll  = "https://www.googleapis.com/auth/contacts"
)

// ReadScopes és el que es demana en connectar un compte: identitat i lectura
// del calendari, el correu, el Drive i els contactes. Gmail i Drive són
// àmbits «restringits»: una app en mode de prova (ús personal, <100 usuaris)
// els pot demanar sense l'avaluació CASA.
var ReadScopes = []string{
	"openid", "email", "profile",
	scopeCalendarRead, scopeGmailRead, scopeDriveRead, scopeContactsRead,
}

// ActionScopes és el que es demana a més quan la persona permet accions:
// crear esdeveniments i fer esborranys. Mai gmail.send: Gregal no envia.
var ActionScopes = []string{scopeEvents, scopeGmailCompose}

// Doer fa peticions HTTP (un *http.Client, o el del servidor amb els seus límits).
type Doer interface {
	Do(*http.Request) (*http.Response, error)
}

// ErrNotConfigured: el servidor no té client OAuth de Google.
var ErrNotConfigured = errors.New("google: no OAuth client configured (google.client_id and google.client_secret in config.yaml)")

// ErrRevoked: Google ja no accepta el token (revocat, caducat o sense refresh).
var ErrRevoked = errors.New("google: the account needs to be connected again")

// Config és el client OAuth. ClientSecret pot ser ${VAR}: s'expandeix en
// fer-lo servir. Scopes substitueix ReadScopes (el que es demana en
// connectar); LoopbackPort fixa el port del loopback del terminal (0 = un de
// lliure, que és el que vol un client «Desktop app»).
type Config struct {
	ClientID     string   `yaml:"client_id,omitempty"`
	ClientSecret string   `yaml:"client_secret,omitempty"`
	Scopes       []string `yaml:"scopes,omitempty"`
	LoopbackPort int      `yaml:"loopback_port,omitempty"`
}

func (c Config) id() string     { return strings.TrimSpace(os.ExpandEnv(c.ClientID)) }
func (c Config) secret() string { return strings.TrimSpace(os.ExpandEnv(c.ClientSecret)) }

// Configured diu si hi ha un client OAuth complet.
func (c Config) Configured() bool { return c.id() != "" && c.secret() != "" }

// scopes és el que es demana: la lectura (o els del config) i, per permetre
// accions, també ActionScopes.
func (c Config) scopes(actions bool) []string {
	base := ReadScopes
	if len(c.Scopes) > 0 {
		base = c.Scopes
	}
	out := append([]string(nil), base...)
	if actions {
		for _, s := range ActionScopes {
			if !slices.Contains(out, s) {
				out = append(out, s)
			}
		}
	}
	return out
}

// Pending és el que cal recordar entre el consentiment i el callback.
// Actions: és l'ampliació per permetre accions d'un compte ja connectat.
type Pending struct {
	State    string `json:"state"`
	Verifier string `json:"verifier"`
	Redirect string `json:"redirect"`
	Actions  bool   `json:"actions,omitempty"`
}

// BeginOpts: Actions demana també ActionScopes; LoginHint preselecciona el
// compte (el correu de la connexió que s'amplia).
type BeginOpts struct {
	Actions   bool
	LoginHint string
}

// Token és el que es desa xifrat per compte.
type Token struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	Expiry       time.Time `json:"expiry"`
	Scope        string    `json:"scope,omitempty"`
	Email        string    `json:"email,omitempty"`
}

// Has diu si el token porta l'àmbit.
func (t Token) Has(scope string) bool {
	return slices.Contains(strings.Fields(t.Scope), scope)
}

// HasAny diu si el token porta algun dels àmbits. Un token sense la llista
// d'àmbits (Google no l'ha dita) no es pot jutjar: compta com que sí.
func (t Token) HasAny(scopes []string) bool {
	if strings.TrimSpace(t.Scope) == "" {
		return true
	}
	for _, s := range scopes {
		if t.Has(s) {
			return true
		}
	}
	return false
}

// Capabilities és el que el token permet fer, en el vocabulari de les
// connexions: «read» sempre, «send» si porta l'àmbit d'alguna acció.
func (t Token) Capabilities() []string {
	caps := []string{"read"}
	for _, tool := range Tools {
		if !tool.Read && t.HasAny(tool.Scopes) {
			return append(caps, "send")
		}
	}
	return caps
}

func random() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// Begin prepara el consentiment: l'adreça on enviar la persona i el pendent.
func Begin(cfg Config, redirect string, opt BeginOpts) (string, Pending, error) {
	if !cfg.Configured() {
		return "", Pending{}, ErrNotConfigured
	}
	state, err := random()
	if err != nil {
		return "", Pending{}, err
	}
	verifier, err := random()
	if err != nil {
		return "", Pending{}, err
	}
	sum := sha256.Sum256([]byte(verifier))
	q := url.Values{
		"client_id":              {cfg.id()},
		"redirect_uri":           {redirect},
		"response_type":          {"code"},
		"scope":                  {strings.Join(cfg.scopes(opt.Actions), " ")},
		"state":                  {state},
		"code_challenge":         {base64.RawURLEncoding.EncodeToString(sum[:])},
		"code_challenge_method":  {"S256"},
		"access_type":            {"offline"},
		"prompt":                 {"consent"},
		"include_granted_scopes": {"true"},
	}
	if h := strings.TrimSpace(opt.LoginHint); h != "" {
		q.Set("login_hint", h)
	}
	return authURL + "?" + q.Encode(), Pending{State: state, Verifier: verifier, Redirect: redirect, Actions: opt.Actions}, nil
}

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	Scope        string `json:"scope"`
	Error        string `json:"error"`
	Description  string `json:"error_description"`
}

func postToken(ctx context.Context, hc Doer, form url.Values) (tokenResponse, error) {
	var tr tokenResponse
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return tr, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := hc.Do(req)
	if err != nil {
		return tr, err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	_ = json.Unmarshal(body, &tr)
	if res.StatusCode != http.StatusOK || tr.AccessToken == "" {
		if tr.Error == "invalid_grant" {
			return tr, ErrRevoked
		}
		msg := strings.TrimSpace(tr.Error + " " + tr.Description)
		if msg == "" {
			msg = res.Status
		}
		return tr, fmt.Errorf("google token: %s", msg)
	}
	return tr, nil
}

// ErrNoOffline: Google ha donat accés però cap token de refresc. En ampliar
// els permisos d'un compte ja connectat passa i es queda el d'abans (Upgrade);
// en un compte nou vol dir que cal treure Gregal de l'accés de tercers.
var ErrNoOffline = errors.New("google did not give offline access; remove Gregal from your Google account's third-party access and connect again")

// ErrNoActions: la persona ha tornat de l'ampliació sense concedir els
// àmbits d'escriptura (els ha desmarcat a la pàgina de Google).
var ErrNoActions = errors.New("google did not grant the permissions to create events and drafts; tick them on the consent page")

// Exchange canvia el codi del callback per tokens i hi afegeix el correu del
// compte. Sense token de refresc torna el token i ErrNoOffline: vegeu Upgrade.
func Exchange(ctx context.Context, hc Doer, cfg Config, p Pending, code string) (Token, error) {
	if !cfg.Configured() {
		return Token{}, ErrNotConfigured
	}
	tr, err := postToken(ctx, hc, url.Values{
		"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {p.Redirect},
		"client_id": {cfg.id()}, "client_secret": {cfg.secret()}, "code_verifier": {p.Verifier},
	})
	if err != nil {
		return Token{}, err
	}
	t := Token{AccessToken: tr.AccessToken, RefreshToken: tr.RefreshToken, Scope: tr.Scope,
		Expiry: time.Now().Add(time.Duration(tr.ExpiresIn) * time.Second)}
	var who struct {
		Email string `json:"email"`
	}
	if err := getJSON(ctx, hc, t.AccessToken, userinfoURL, &who); err == nil {
		t.Email = who.Email
	}
	if t.RefreshToken == "" {
		return t, ErrNoOffline
	}
	return t, nil
}

// Upgrade combina el resultat d'Exchange amb el token que la connexió ja
// tenia (zero si és nova): ha de ser el mateix compte de Google, i si Google
// no ha tornat un refresc nou (una ampliació de permisos), es queda l'anterior.
func Upgrade(prev, next Token, err error) (Token, error) {
	if err != nil && !errors.Is(err, ErrNoOffline) {
		return next, err
	}
	if prev.Email != "" && next.Email != "" && !strings.EqualFold(prev.Email, next.Email) {
		return next, fmt.Errorf("you chose another Google account (%s); this connection is %s: choose that one, or connect the other as a new account", next.Email, prev.Email)
	}
	if next.RefreshToken == "" {
		next.RefreshToken = prev.RefreshToken
	}
	if next.RefreshToken == "" {
		return next, ErrNoOffline
	}
	if next.Email == "" {
		next.Email = prev.Email
	}
	return next, nil
}

// Refresh renova el token d'accés amb el de refresc.
func Refresh(ctx context.Context, hc Doer, cfg Config, t Token) (Token, error) {
	if t.RefreshToken == "" {
		return t, ErrRevoked
	}
	tr, err := postToken(ctx, hc, url.Values{
		"grant_type": {"refresh_token"}, "refresh_token": {t.RefreshToken},
		"client_id": {cfg.id()}, "client_secret": {cfg.secret()},
	})
	if err != nil {
		return t, err
	}
	t.AccessToken = tr.AccessToken
	t.Expiry = time.Now().Add(time.Duration(tr.ExpiresIn) * time.Second)
	if tr.Scope != "" {
		t.Scope = tr.Scope
	}
	if tr.RefreshToken != "" {
		t.RefreshToken = tr.RefreshToken
	}
	return t, nil
}

// Revoke retira el permís a Google (el de refresc arrossega l'accés).
func Revoke(ctx context.Context, hc Doer, t Token) error {
	tok := t.RefreshToken
	if tok == "" {
		tok = t.AccessToken
	}
	if tok == "" {
		return nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, revokeURL, strings.NewReader(url.Values{"token": {tok}}.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := hc.Do(req)
	if err != nil {
		return err
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusBadRequest {
		return fmt.Errorf("google revoke: %s", res.Status)
	}
	return nil
}

func getJSON(ctx context.Context, hc Doer, access, u string, out any) error {
	return doJSON(ctx, hc, access, http.MethodGet, u, nil, out)
}

type apiError struct {
	Status int
	Msg    string
}

func (e *apiError) Error() string { return fmt.Sprintf("google api %d: %s", e.Status, e.Msg) }

// AccountError diu si l'error ve del compte o de Google (token rebutjat,
// resposta d'error de l'API, xarxa) i no d'uns arguments o d'un permís de
// Gregal: només aquests diuen alguna cosa de l'estat de la connexió.
func AccountError(err error) bool {
	var ae *apiError
	var ue *url.Error
	return errors.Is(err, ErrRevoked) || errors.As(err, &ae) || errors.As(err, &ue)
}

func doJSON(ctx context.Context, hc Doer, access, method, u string, body any, out any) error {
	data, err := doRaw(ctx, hc, access, method, u, body)
	if err != nil || out == nil {
		return err
	}
	return json.Unmarshal(data, out)
}

// doRaw fa la crida i en torna el cos (com a molt 8 MiB); un estat que no és
// 2xx és un *apiError amb el missatge de Google.
func doRaw(ctx context.Context, hc Doer, access, method, u string, body any) ([]byte, error) {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, rd)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+access)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if res.StatusCode/100 != 2 {
		var e struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		_ = json.Unmarshal(data, &e)
		msg := e.Error.Message
		if msg == "" {
			msg = res.Status
		}
		return nil, &apiError{res.StatusCode, msg}
	}
	return data, nil
}

// Client fa crides en nom d'un compte i renova el token quan cal.
type Client struct {
	HTTP Doer
	Cfg  Config
	Load func() (Token, error)
	Save func(Token) error
	// OnRevoked s'avisa quan Google ja no accepta el compte.
	OnRevoked func(error)

	mu   sync.Mutex
	tok  *Token
	warm bool // la cerca de contactes ja s'ha escalfat (People API)
}

func (c *Client) token(ctx context.Context, force bool) (Token, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.tok == nil {
		t, err := c.Load()
		if err != nil {
			return Token{}, ErrRevoked
		}
		c.tok = &t
	}
	if force || time.Until(c.tok.Expiry) < time.Minute {
		t, err := Refresh(ctx, c.HTTP, c.Cfg, *c.tok)
		if err != nil {
			if errors.Is(err, ErrRevoked) && c.OnRevoked != nil {
				c.OnRevoked(err)
			}
			return Token{}, err
		}
		c.tok = &t
		if c.Save != nil {
			_ = c.Save(t)
		}
	}
	return *c.tok, nil
}

// Token torna el token vigent (renovat si calia).
func (c *Client) Token(ctx context.Context) (Token, error) { return c.token(ctx, false) }

func (c *Client) call(ctx context.Context, method, u string, body, out any) error {
	data, err := c.raw(ctx, method, u, body)
	if err != nil || out == nil {
		return err
	}
	return json.Unmarshal(data, out)
}

// raw és call sense descodificar: torna el cos (exportacions del Drive).
func (c *Client) raw(ctx context.Context, method, u string, body any) ([]byte, error) {
	t, err := c.token(ctx, false)
	if err != nil {
		return nil, err
	}
	data, err := doRaw(ctx, c.HTTP, t.AccessToken, method, u, body)
	var ae *apiError
	if errors.As(err, &ae) && ae.Status == http.StatusUnauthorized {
		if t, err = c.token(ctx, true); err != nil {
			return nil, err
		}
		data, err = doRaw(ctx, c.HTTP, t.AccessToken, method, u, body)
	}
	if errors.As(err, &ae) && ae.Status == http.StatusForbidden && strings.Contains(strings.ToLower(ae.Msg), "insufficient") {
		return nil, fmt.Errorf("google: this account did not grant the permission for that (%s); the user disconnects it and connects it again in Connections (or `gregal google connect` in a terminal)", ae.Msg)
	}
	return data, err
}

// Whoami comprova que el compte respon i en torna el correu.
func (c *Client) Whoami(ctx context.Context) (string, error) {
	var who struct {
		Email string `json:"email"`
	}
	if err := c.call(ctx, http.MethodGet, userinfoURL, nil, &who); err != nil {
		return "", err
	}
	return who.Email, nil
}

// UseEndpoints apunta el paquet a un servidor fals (tests d'altres paquets):
// base serveix /auth, /token, /revoke, /userinfo i les API (calendar, gmail,
// drive, people).
func UseEndpoints(base string) (restore func()) {
	a, t, r, u, api, g, p := authURL, tokenURL, revokeURL, userinfoURL, apiBase, gmailBase, peopleBase
	authURL, tokenURL, revokeURL, userinfoURL, apiBase, gmailBase, peopleBase = base+"/auth", base+"/token", base+"/revoke", base+"/userinfo", base, base, base
	return func() {
		authURL, tokenURL, revokeURL, userinfoURL, apiBase, gmailBase, peopleBase = a, t, r, u, api, g, p
	}
}
