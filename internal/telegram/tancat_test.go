package telegram

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gregal/internal/config"
)

// Un bot de Telegram es troba pel nom. Amb `telegram.allowed_users` buit hi
// entrava en privat qualsevol persona, amb les eines de lectura sobre la
// màquina on corre el Gregal. Ara, sense llista ni compte lligat, ningú.
func TestBotWithoutAllowedUsersIsClosed(t *testing.T) {
	tg := newFakeTG(t)
	llm := newFakeLLM(t, replyText("no hauria de passar"))
	dir := t.TempDir()
	// Una cosa que un desconegut podia fer llegir.
	if err := os.WriteFile(filepath.Join(dir, "secret.txt"), []byte("no"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{
		Language:  "ca",
		Providers: map[string]config.Provider{"t": {BaseURL: llm.srv.URL}},
		Roles: map[string]config.Role{
			"chat":  {Provider: "t", Model: "m", MaxTokens: 100},
			"think": {Provider: "t", Model: "mt", MaxTokens: 100},
			"code":  {Provider: "t", Model: "m", MaxTokens: 100},
		},
		Verify: config.VerifyCfg{Mode: "off"},
		Agent:  config.AgentCfg{MaxSteps: 4},
		Mode:   "code",
	}
	bot := New(Options{
		Cfg: cfg, CfgPath: filepath.Join(dir, "config.yaml"), Cwd: dir,
		Token:       "123:abc", // sense AllowedUsers
		SessionsDir: filepath.Join(dir, "sessions"), GoalsDir: dir,
	})
	bot.api = &API{Token: "123:abc", BaseURL: tg.srv.URL, HTTP: tg.srv.Client()}

	for _, chat := range []Chat{{ID: 42, Type: "private"}, {ID: -100, Type: "group"}, {ID: -200, Type: "supergroup"}} {
		if bot.authorized(&User{ID: 42}, chat) {
			t.Fatalf("sense allowed_users no ha d'entrar ningú (%s)", chat.Type)
		}
	}
	if bot.authorized(nil, Chat{ID: 42, Type: "private"}) {
		t.Fatal("un missatge sense remitent no entra")
	}

	bot.handleMessage(context.Background(), msg(42, "llegeix secret.txt"))
	bot.handleMessage(context.Background(), msg(42, "/new"))
	time.Sleep(150 * time.Millisecond)
	llm.mu.Lock()
	calls := llm.calls
	llm.mu.Unlock()
	if calls != 0 {
		t.Fatalf("el model no s'ha de cridar per a un desconegut: %d crides", calls)
	}
	// Rep el seu id i on s'ha d'afegir, i res més.
	avis, ok := tg.find("No autoritzat.")
	if !ok || !strings.Contains(avis.Text, "42") || !strings.Contains(avis.Text, "telegram.allowed_users") {
		t.Fatalf("l'avís ha de dir l'id i on afegir-lo: %+v", tg.all())
	}
	for _, m := range tg.all() {
		if !strings.Contains(m.Text, "No autoritzat.") {
			t.Fatalf("un desconegut només rep l'avís: %+v", m)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "sessions")); err == nil {
		if ents, _ := os.ReadDir(filepath.Join(dir, "sessions")); len(ents) > 0 {
			t.Fatalf("no s'ha de crear cap sessió per a un desconegut: %v", ents)
		}
	}
}

// La llista i els comptes lligats continuen entrant com sempre.
func TestBotStillLetsTheOwnerAndLinkedAccountsIn(t *testing.T) {
	dir := t.TempDir()
	cfg := &config.Config{
		Language: "ca", Mode: "code",
		Providers: map[string]config.Provider{}, Roles: map[string]config.Role{},
		Users: map[string]config.UserCfg{
			"userb": {Roots: []string{dir + "/userb"}, Home: dir + "/userb", TelegramID: 777},
		},
	}
	// Només comptes lligats, sense allowed_users.
	lligats := New(Options{Cfg: cfg, Cwd: dir, Token: "123:abc"})
	if !lligats.authorized(&User{ID: 777}, Chat{ID: 777, Type: "private"}) {
		t.Fatal("un compte lligat ha d'entrar encara que allowed_users sigui buit")
	}
	if lligats.authorized(&User{ID: 999}, Chat{ID: 999, Type: "private"}) {
		t.Fatal("amb comptes lligats i sense llista, un desconegut tampoc entra")
	}
	if lligats.authorized(&User{ID: 777}, Chat{ID: -1, Type: "group"}) {
		t.Fatal("als grups només si allow_groups")
	}

	amo := New(Options{Cfg: cfg, Cwd: dir, Token: "123:abc", AllowedUsers: []int64{1234567}})
	if !amo.authorized(&User{ID: 1234567}, Chat{ID: 1234567, Type: "private"}) {
		t.Fatal("l'amo ha d'entrar")
	}
	if amo.authorized(&User{ID: 1234567}, Chat{ID: -1, Type: "group"}) {
		t.Fatal("l'amo en un grup: només amb allow_groups")
	}
	grups := New(Options{Cfg: cfg, Cwd: dir, Token: "123:abc", AllowedUsers: []int64{1234567}, AllowGroups: true})
	if !grups.authorized(&User{ID: 1234567}, Chat{ID: -1, Type: "group"}) || grups.authorized(&User{ID: 999}, Chat{ID: -1, Type: "group"}) {
		t.Fatal("amb allow_groups, al grup hi entra l'amo i no un desconegut")
	}
}
