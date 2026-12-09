package cli

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"gregal/internal/config"
	"gregal/internal/googlelocal"
)

const googleUsage = `usage: gregal google <command> [--config path] [--no-browser] [account] [on|off]
  list                       the Google accounts, their status and what the agent may do
  connect [account]          connect an account (read only: calendar, Gmail, Drive, contacts),
                             or sign in again to one
  actions <account> on|off   allow creating events and drafts (Google asks once), or go back to read only
  disconnect <account>       revoke the permission at Google and forget the account
An account is its id (con-…) or its email. See docs/google.md to create the OAuth client.`

// runGoogle implementa `gregal google`: el mateix que /google al TUI, per
// connectar un compte de Google des d'una terminal (loopback a 127.0.0.1).
func runGoogle(args []string) {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		fmt.Println(googleUsage)
		return
	}
	sub := args[0]
	fs := flag.NewFlagSet("google "+sub, flag.ContinueOnError)
	cfgPath := fs.String("config", "", "configuration path (default ~/.config/gregal/config.yaml; Gregal Jocs: ~/.config/gregal-jocs/config.yaml)")
	noBrowser := fs.Bool("no-browser", false, "connect: only print the URL, do not open the browser")
	if err := fs.Parse(args[1:]); err != nil {
		os.Exit(2)
	}
	cfg, path, err := config.Load(*cfgPath)
	if err != nil {
		fatalCfg(err, configLanguage(path))
	}
	a := googlelocal.Open(cfg, path)
	rest := append(fs.Args(), "", "")
	switch sub {
	case "list", "status":
		googleList(a)
	case "connect", "reconnect":
		googleLogin(a, rest[0], false, *noBrowser)
	case "actions":
		googleActions(a, rest[0], strings.ToLower(rest[1]), *noBrowser)
	case "disconnect", "logout", "remove":
		googleDisconnect(a, rest[0])
	default:
		fmt.Fprintln(os.Stderr, googleUsage)
		os.Exit(2)
	}
}

func googleFail(err error) {
	fmt.Fprintln(os.Stderr, "gregal google:", err)
	os.Exit(1)
}

func googleList(a *googlelocal.Accounts) {
	list := a.List()
	switch {
	case len(list) > 0:
		for _, c := range list {
			fmt.Println(googlelocal.Describe(c))
		}
	case !a.Cfg.Configured():
		fmt.Println(googlelocal.ErrNotConfigured)
	default:
		fmt.Println("No Google account yet: gregal google connect")
	}
}

func googleActions(a *googlelocal.Accounts, ref, mode string, noBrowser bool) {
	switch mode {
	case "off":
		c, err := a.ReadOnly(ref)
		if err != nil {
			googleFail(err)
		}
		fmt.Println(c.AccountLabel + " is read-only now.")
	case "on", "":
		c, grant, err := a.AllowActions(ref)
		if err != nil {
			googleFail(err)
		}
		if grant {
			googleLogin(a, c.ID, true, noBrowser)
			return
		}
		fmt.Println(c.AccountLabel + " can now create events and drafts; the agent asks you before each one.")
	default:
		fmt.Fprintln(os.Stderr, googleUsage)
		os.Exit(2)
	}
}

func googleDisconnect(a *googlelocal.Accounts, ref string) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	c, revoked, err := a.Disconnect(ctx, ref)
	if err != nil {
		googleFail(err)
	}
	fmt.Println(c.AccountLabel + " disconnected and forgotten.")
	if !revoked {
		fmt.Println("Google did not confirm the revocation: remove Gregal at https://myaccount.google.com/permissions")
	}
}

// googleLogin fa el consentiment amb el loopback i espera la tornada.
func googleLogin(a *googlelocal.Accounts, ref string, actions, noBrowser bool) {
	l, err := a.StartLogin(ref, actions)
	if err != nil {
		googleFail(err)
	}
	fmt.Println("Open this URL in your browser and choose the account:")
	fmt.Println()
	fmt.Println(l.URL)
	fmt.Println()
	if !noBrowser {
		_ = googlelocal.OpenBrowser(l.URL)
	}
	fmt.Println("Waiting for Google (Ctrl+C to cancel)…")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	c, err := l.Wait(ctx)
	if err != nil {
		googleFail(err)
	}
	if actions {
		fmt.Println(c.AccountLabel + " can now create events and drafts; the agent asks you before each one.")
		return
	}
	fmt.Printf("Connected as %s (read only). The agent uses it with the connector tool in the TUI and Telegram, and the app sees it too.\nTo let it create events and drafts: gregal google actions %s on\n", c.AccountLabel, c.ID)
}
