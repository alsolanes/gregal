package web

import (
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"regexp"
	"strings"
	"sync"
	"time"
)

// The LAN endpoint only redeems an expiring ticket after the local operator
// confirms the phone's number. The permanent key never enters the browser.
type phonePairing struct {
	mu                   sync.Mutex
	address, token, lang string
	ticket               string
	expires              time.Time
	pending              *phoneRequest
	state                string
}

type phoneRequest struct {
	number   string
	decision chan bool
}

func phoneSecret() string {
	var b [24]byte
	rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// StartPhonePanel runs before Hub.Run, only on the explicit --phone path.
// Only the local browser can generate a ticket or approve a pending phone.
func (s *Server) StartPhonePanel(address, lang string) (string, func(), error) {
	addr, err := netip.ParseAddrPort(address)
	if err != nil || !addr.Addr().Is4() || !addr.Addr().IsPrivate() || addr.Port() == 0 || s.Token == "" || (s.users != nil && s.users.Actiu()) {
		return "", nil, fmt.Errorf("phone pairing requires a private IPv4 address and single-key authentication")
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}
	p := &phonePairing{address: address, token: s.Token, lang: lang}
	s.phone = p
	local := listener.Addr().String()
	path := "/" + phoneSecret() + "/"
	server := newHTTPServer(local, p.panel(local, path))
	go func() { _ = server.Serve(listener) }()
	return "http://" + local + path, func() { _ = server.Close() }, nil
}

//go:embed phone_panel.html
var phonePanelHTML string

//go:embed app/ventet.svg
var phoneLogo []byte

func phoneHeaders(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; font-src data:; img-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'")
}

func (p *phonePairing) panel(local, path string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		phoneHeaders(w)
		if r.Host != local || !strings.HasPrefix(r.URL.Path, path) {
			http.NotFound(w, r)
			return
		}
		action := strings.TrimPrefix(r.URL.Path, path)
		if r.Method == "GET" {
			switch action {
			case "":
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				_, _ = w.Write(calaPage(phonePanelHTML))
			case "logo.svg":
				w.Header().Set("Content-Type", "image/svg+xml")
				_, _ = w.Write(phoneLogo)
			default:
				http.NotFound(w, r)
			}
			return
		}
		if r.Method != "POST" || r.Header.Get("Origin") != "http://"+local || r.Header.Get("X-Gregal-Panel") != "1" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		p.mu.Lock()
		defer p.mu.Unlock()
		now := time.Now()
		result := map[string]any{"address": p.address, "ca": p.lang == "ca"}
		switch action {
		case "new":
			if p.pending != nil {
				http.Error(w, "pending", http.StatusConflict)
				return
			}
			p.ticket = phoneSecret()
			p.expires = now.Add(2 * time.Minute)
			p.state = "ready"
			result["rows"] = qrRows("http://" + p.address + "/phone#" + p.ticket)
		case "allow", "deny":
			if p.pending == nil || p.pending.number != r.Header.Get("X-Gregal-Number") {
				http.Error(w, "expired", http.StatusConflict)
				return
			}
			p.pending.decision <- action == "allow"
			p.pending = nil
			p.state = "denied"
			if action == "allow" {
				p.state = "allowed"
			}
		case "status":
		default:
			http.NotFound(w, r)
			return
		}
		if p.state == "ready" && !now.Before(p.expires) {
			p.state = "expired"
			p.ticket = ""
		}
		if p.pending != nil {
			result["number"] = p.pending.number
		}
		result["state"] = p.state
		result["seconds"] = max(0, int(p.expires.Sub(now).Seconds()))
		writeJSON(w, result)
	})
}

var phoneNumber = regexp.MustCompile("^[1-9][0-9]{5}$")

func (p *phonePairing) exchange(w http.ResponseWriter, r *http.Request) {
	phoneHeaders(w)
	if r.Host != p.address || r.Method != "POST" || r.Header.Get("Origin") != "" || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		http.NotFound(w, r)
		return
	}
	var req struct{ Ticket, Number string }
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req) != nil || !phoneNumber.MatchString(req.Number) {
		http.Error(w, "invalid", 400)
		return
	}
	p.mu.Lock()
	if p.ticket == "" || !time.Now().Before(p.expires) || subtle.ConstantTimeCompare([]byte(req.Ticket), []byte(p.ticket)) != 1 {
		p.mu.Unlock()
		http.Error(w, "expired", http.StatusForbidden)
		return
	}
	wait := &phoneRequest{number: req.Number, decision: make(chan bool, 1)}
	p.ticket = ""
	p.pending = wait
	p.state = "waiting"
	p.mu.Unlock()
	defer func() {
		p.mu.Lock()
		defer p.mu.Unlock()
		if p.pending == wait {
			p.pending = nil
			p.state = "expired"
		}
	}()
	select {
	case <-r.Context().Done():
		return
	case <-time.After(55 * time.Second):
		http.Error(w, "expired", http.StatusRequestTimeout)
	case allowed := <-wait.decision:
		if !allowed {
			http.Error(w, "declined", http.StatusForbidden)
			return
		}
		writeJSON(w, map[string]string{"token": p.token})
	}
}

// A normal camera opens HTTP. The fragment stays in the camera browser
// and is passed to the app only when the person taps the link.
func (p *phonePairing) landing(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" || r.Host != p.address {
		http.NotFound(w, r)
		return
	}
	phoneHeaders(w)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(calaPage(phoneLandingHTML))
}

//go:embed phone_landing.html
var phoneLandingHTML string
