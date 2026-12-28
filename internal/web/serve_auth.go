package web

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"os/exec"
	"path/filepath"
	"strings"

	"gregal/internal/mcp"
	"gregal/internal/session"
	"gregal/internal/tools"
)

// handleGitHub ofereix la mateixa superfície read-only que l'agent per a la
// web: issues, PRs, diff i checks. La UI no accepta una ordre gh arbitrària;
// tools.GitHub tradueix l'acció a arguments tancats.
func (s *Server) handleGitHub(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		_, err := exec.LookPath("gh")
		writeJSON(w, map[string]any{"available": err == nil, "cwd": s.cwd})
		return
	}
	if r.Method != "POST" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Tool   string `json:"tool"`
		Action string `json:"action"`
		Number int    `json:"number"`
		Query  string `json:"query"`
		Repo   string `json:"repo"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "json invàlid", http.StatusBadRequest)
		return
	}
	tool := strings.ToLower(strings.TrimSpace(req.Tool))
	if tool != "gh_issue" && tool != "gh_pr" {
		http.Error(w, "tool GitHub invàlida", http.StatusBadRequest)
		return
	}
	args, _ := json.Marshal(map[string]any{"action": req.Action, "number": req.Number, "query": req.Query, "repo": req.Repo})
	out, err := tools.GitHubCtx(r.Context(), tool, string(args))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	writeJSON(w, map[string]string{"tool": tool, "action": req.Action, "output": out})
}

// requireToken exigeix el token a /api/* només per capçalera Bearer.
// El ?token= a la query ja no s'accepta (queda als logs i a l'historial).
// L'única excepció és l'arrencada de la pàgina (/): el JS llegeix ?token=
// un sol cop, el desa a localStorage i el neteja de la barra.
// --- qui és qui ---

// ctxKeyUser és la clau del context on viatja l'usuari resolt.
type ctxKeyUser struct{}

// userFrom treu l'usuari de la petició (nil en mode local, sense auth).
func userFrom(r *http.Request) *User {
	u, _ := r.Context().Value(ctxKeyUser{}).(*User)
	return u
}

// requireUser resol qui fa la petició: el token únic de sempre (admin) o un
// token de sessió emès per /api/login. Sense cap dels dos, 401.
//
// /api/login queda obert perquè és la porta. Si no hi ha ni token ni
// usuaris, aquest middleware no s'instal·la i tot queda com abans.
func (s *Server) requireUser(next http.Handler) http.Handler {
	senseAuth := strings.TrimSpace(s.Token) == "" && (s.users == nil || !s.users.Actiu())
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// L'extensió de Chrome s'autentica al primer missatge del websocket.
		if senseAuth || !strings.HasPrefix(r.URL.Path, "/api/") || (r.URL.Path == "/api/login" || r.URL.Path == "/api/register") || r.URL.Path == mcp.OAuthCallbackPath || r.URL.Path == browserExtensionPath || r.URL.Path == githubWebhookPath {
			next.ServeHTTP(w, r)
			return
		}
		// Convidats d'un producte (l'espectador de l'Arena a Gregal Jocs):
		// només el que el producte deixa veure, amb la clau de l'enllaç.
		if productGuest(s, r) {
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKeyGuest{}, true)))
			return
		}
		got := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		var (
			u  *User
			ok bool
		)
		if s.users != nil {
			u, ok = s.users.Resolve(got)
		}
		// El token fixat a mà (tests, desktops) també val: es tracta com
		// l'admin, amb les arrels que li doni el config si en té.
		if !ok && s.Token != "" && !subtleCompare(s.Token, got) {
			u, ok = s.legacyAdmin(), true
		}
		if !ok {
			http.Error(w, `{"error":"cal token"}`, http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKeyUser{}, u)))
	})
}

// legacyAdmin és el qui entra amb el token únic quan ningú no l'ha
// registrat a Users (tests, arrencades a mà).
func (s *Server) legacyAdmin() *User {
	if s.users != nil {
		return s.users.legacyUser
	}
	return &User{Name: "local", Admin: true, Tothom: true}
}

// usuari és el nom de qui fa la petició (buit en mode local).
// windUserName és el nom de la persona per als vents: el del compte si és un
// nom de debò. «local» (sense comptes) i el compte compartit no són noms, i
// un vent no ha de dir-li així a ningú.
func (s *Server) windUserName() string {
	if s == nil || s.user == nil || s.user.Tothom {
		return ""
	}
	switch strings.ToLower(strings.TrimSpace(s.user.Name)) {
	case "", "local", "tothom", "admin", "default", "user", "usuari":
		return ""
	}
	return s.user.Name
}

func (s *Server) usuari() string {
	if s == nil || s.user == nil {
		return ""
	}
	return s.user.Name
}

// userSkillsDirs són els directoris de skills propis de l'usuari de la
// sessió: users/<nom>/skills. Sense usuari, cap (les globals ja hi són).
func (s *Server) userSkillsDirs() []string {
	if s.user == nil || s.user.Tothom {
		return nil
	}
	dir := userStateDir(s.cfgPath, s.user.Name)
	return []string{filepath.Join(dir, "skills")}
}

// sessDir és la carpeta de converses de l'usuari d'aquesta sessió.
// Els principals compartits (mode local: cap usuari, o Tothom amb token
// únic) usen la carpeta compartida de sempre, perquè la conversa és la
// mateixa des de qualsevol client.
func (s *Server) sessDir() string {
	name := ""
	if s.user != nil && !s.user.Tothom {
		name = s.user.Name
	}
	return session.DirFor(name)
}

// handleLogin bescanvia usuari i contrasenya per un token de sessió.
//
// Els intents fallits es compten per adreça: una contrasenya de debò no es
// pot anar provant. La resposta d'error és sempre la mateixa, tant si el
// nom no existeix com si la contrasenya no hi és.
func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "cal POST", http.StatusMethodNotAllowed)
		return
	}
	if s.users == nil || !s.users.Actiu() {
		http.Error(w, `{"error":"aquest servidor no té usuaris: fes servir el token"}`, http.StatusBadRequest)
		return
	}
	var req struct {
		User     string `json:"user"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"cos invàlid"}`, http.StatusBadRequest)
		return
	}
	ip := clientIP(r)
	if !s.users.Permes(ip) {
		http.Error(w, `{"error":"massa intents fallits; espera uns minuts"}`, http.StatusTooManyRequests)
		return
	}
	tok, u, err := s.users.Login(req.User, req.Password)
	if err != nil {
		s.users.Fallit(ip)
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	s.users.Encertat(ip)
	writeJSON(w, map[string]any{
		"token": tok, "user": u.Name, "roots": u.Arrels(), "admin": u.Admin, "draftScope": windDraftScope(u),
	})
}

// windDraftScope is an ownership hint for a tab's unsent draft, never an
// authentication token. No account name or server path is exposed.
func windDraftScope(u *User) string {
	if u == nil {
		return "local"
	}
	return respHash("vents-draft-v1", u.Name, u.Home)
}

// handleLogout oblida el token de qui el demana.
func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	tok := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
	if s.users != nil {
		s.users.Logout(tok)
	}
	writeJSON(w, map[string]any{"ok": true})
}

// handleMe diu qui ets i on pots treballar (l'app ho fa servir per saber si
// ha de mostrar la pantalla d'entrada i quines carpetes oferir).
func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	if u == nil {
		writeJSON(w, map[string]any{"local": true, "user": "", "roots": []string{}, "admin": true, "photo": s.profilePhotoURL()})
		return
	}
	quants := 0
	if s.users != nil {
		quants = len(s.users.Noms())
	}
	writeJSON(w, map[string]any{
		"user": u.Name, "roots": u.Arrels(), "admin": u.Admin,
		"home": u.Home, "usuaris": quants, "local": false, "photo": s.profilePhotoURL(),
	})
}

// clientIP treu l'adreça del client per al límit d'intents d'entrada.
//
// X-Forwarded-For només es creu si la connexió ve d'un proxy de la mateixa
// màquina (Caddy, nginx al davant), i aleshores se n'agafa l'última adreça:
// és la que hi ha afegit el proxy. Les anteriors les pot escriure qualsevol.
// Abans s'agafava la primera sempre: amb el servidor obert a internet, un
// atacant canviava aquella capçalera a cada intent i el límit no
// l'aturava mai.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return host
	}
	xf := strings.TrimSpace(r.Header.Get("X-Forwarded-For"))
	if xf == "" {
		return host
	}
	parts := strings.Split(xf, ",")
	if last := strings.TrimSpace(parts[len(parts)-1]); last != "" {
		return last
	}
	return host
}

// subtleCompare compara en temps constant (true = no coincideix).
func subtleCompare(want, got string) bool {
	if len(got) != len(want) {
		return true
	}
	bad := 0
	for i := range want {
		bad |= int(got[i]) ^ int(want[i])
	}
	return bad != 0
}
