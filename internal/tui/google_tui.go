package tui

import (
	"context"
	"slices"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"gregal/internal/connexions"
	"gregal/internal/googlelocal"
)

// /google al TUI: els comptes de Google (docs/google.md). El TUI no té
// servidor web: el consentiment torna a un servidor efímer al loopback
// (googlelocal), i el compte queda al mateix registre i Vault que l'app.
//
//	/google                         els comptes, l'estat i què hi pot fer l'agent
//	/google connect [compte]        connecta'n un (només lectura), o el torna a iniciar
//	/google actions <compte> on|off permet (segon consentiment) o treu les accions
//	/google disconnect <compte>     revoca a Google i l'oblida

// googleDoneMsg arriba quan un consentiment de Google acaba (o falla).
type googleDoneMsg struct {
	conn    connexions.Connexio
	err     error
	actions bool
}

const googleUsage = "google: /google · /google connect [account] · /google actions <account> on|off · /google disconnect <account>"

func (m Model) googleCommand(args []string) (tea.Model, tea.Cmd) {
	if m.google == nil {
		m.push(badStyle.Render("google: not available"))
		return m, nil
	}
	args = append(args, "", "", "")
	switch strings.ToLower(args[0]) {
	case "", "list", "status":
		return m.googleList()
	case "connect", "reconnect":
		return m.googleLogin(args[1], false)
	case "actions":
		return m.googleActions(args[1], strings.ToLower(args[2]))
	case "disconnect", "logout", "remove":
		return m.googleDisconnect(args[1])
	}
	m.push(systemLine(googleUsage))
	return m, nil
}

func (m Model) googleActions(ref, mode string) (tea.Model, tea.Cmd) {
	switch mode {
	case "off":
		c, err := m.google.ReadOnly(ref)
		if err != nil {
			m.push(badStyle.Render("✗ google: " + err.Error()))
			return m, nil
		}
		m.push(systemLine("google: " + c.AccountLabel + " is read-only now (the agent can still read it)"))
	case "on", "":
		c, grant, err := m.google.AllowActions(ref)
		if err != nil {
			m.push(badStyle.Render("✗ google: " + err.Error()))
			return m, nil
		}
		if grant {
			return m.googleLogin(c.ID, true)
		}
		m.push(systemLine("google: " + c.AccountLabel + " can now create events and drafts; each one asks you first"))
	default:
		m.push(systemLine(googleUsage))
	}
	return m, nil
}

func (m Model) googleDisconnect(ref string) (tea.Model, tea.Cmd) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	c, revoked, err := m.google.Disconnect(ctx, ref)
	cancel()
	if err != nil {
		m.push(badStyle.Render("✗ google: " + err.Error()))
		return m, nil
	}
	note := "permission revoked at Google"
	if !revoked {
		note = "Google did not confirm the revocation: remove Gregal at myaccount.google.com/permissions"
	}
	m.push(systemLine("google: " + c.AccountLabel + " disconnected and forgotten · " + note))
	return m, nil
}

func (m Model) googleList() (tea.Model, tea.Cmd) {
	list := m.google.List()
	if len(list) == 0 {
		if !m.google.Cfg.Configured() {
			m.push(systemLine("google: " + googlelocal.ErrNotConfigured.Error()))
			return m, nil
		}
		m.push(systemLine("google: no account yet → /google connect"))
		return m, nil
	}
	m.push(systemLine("google: accounts the agent can use (connector tool)"))
	for _, c := range list {
		line := "  " + googlelocal.Describe(c)
		switch {
		case c.Status == connexions.NeedsSession || c.Status == connexions.Error:
			line += " → /google connect " + c.ID
		case !slices.Contains(c.Capabilities, connexions.CapSend):
			line += " → /google actions " + c.ID + " on"
		}
		m.push(dimStyle.Render(line))
	}
	m.push(dimStyle.Render("  " + googleUsage))
	return m, nil
}

// googleLogin obre el consentiment: pinta l'adreça, prova d'obrir el
// navegador i espera la tornada en segon pla (com a molt 10 minuts).
func (m Model) googleLogin(ref string, actions bool) (tea.Model, tea.Cmd) {
	l, err := m.google.StartLogin(ref, actions)
	if err != nil {
		m.push(badStyle.Render("✗ google: " + err.Error()))
		return m, nil
	}
	what := "connect a Google account (read only: calendar, Gmail, Drive and contacts)"
	if actions {
		what = "allow creating events and drafts on this account (Gregal never sends email)"
	}
	m.push(systemLine("google: open this URL to " + what + ":"))
	m.push(l.URL)
	_ = googlelocal.OpenBrowser(l.URL)
	return m, func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		c, err := l.Wait(ctx)
		return googleDoneMsg{conn: c, err: err, actions: actions}
	}
}

func (m Model) onGoogleDone(msg googleDoneMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		m.push(badStyle.Render("✗ google: " + msg.err.Error()))
		return m, nil
	}
	if msg.actions {
		m.push(systemLine("google: " + msg.conn.AccountLabel + " can now create events and drafts; each one asks you first"))
		return m, nil
	}
	m.push(systemLine("google: connected as " + msg.conn.AccountLabel + " (read only) · the agent uses it with the connector tool · to create events and drafts: /google actions " + msg.conn.ID + " on"))
	return m, nil
}
