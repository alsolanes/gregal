package web

import (
	"testing"

	"gregal/internal/agent"
	"gregal/internal/config"
)

// La decisió de córrer el scout en paral·lel depèn del proveïdor, no del gust:
// amb una sola ranura (model local) el paral·lel empitjora el torn, mesurat
// (58 s → 2m18s a la mateixa pregunta).
func TestScoutEnParallelNomesAmbRancures(t *testing.T) {
	casos := []struct {
		nom  string
		mode string
		cfg  *config.Config
		vol  bool
	}{
		{
			nom:  "mode inspect sempre espera: el brief és la resposta",
			mode: "inspect",
			cfg:  &config.Config{Providers: map[string]config.Provider{"p": {BaseURL: "https://api.exemple.com/v1"}}},
			vol:  false,
		},
		{
			nom:  "local (loopback) = una ranura = en sèrie",
			mode: "code",
			cfg: &config.Config{
				Providers: map[string]config.Provider{"p": {BaseURL: "http://127.0.0.1:8731/v1"}},
				Roles:     map[string]config.Role{"code": {Provider: "p", Model: "m"}},
			},
			vol: false,
		},
		{
			nom:  "núvol = pot servir dues crides = en paral·lel",
			mode: "code",
			cfg: &config.Config{
				Providers: map[string]config.Provider{"p": {BaseURL: "https://api.exemple.com/v1"}},
				Roles:     map[string]config.Role{"code": {Provider: "p", Model: "m"}},
			},
			vol: true,
		},
		{
			nom:  "parallel_subagents forçat a 4 guanya la detecció de local",
			mode: "code",
			cfg: &config.Config{
				Providers: map[string]config.Provider{"p": {BaseURL: "http://127.0.0.1:8731/v1"}},
				Roles:     map[string]config.Role{"code": {Provider: "p", Model: "m"}},
				Agent:     config.AgentCfg{ParallelSubagents: 4},
			},
			vol: true,
		},
		{
			nom:  "scout_parallel: off ho apaga del tot",
			mode: "code",
			cfg: &config.Config{
				Providers: map[string]config.Provider{"p": {BaseURL: "https://api.exemple.com/v1"}},
				Roles:     map[string]config.Role{"code": {Provider: "p", Model: "m"}},
				Agent:     config.AgentCfg{ScoutParallel: "off"},
			},
			vol: false,
		},
	}
	for _, c := range casos {
		s := &Server{cfg: c.cfg}
		if got := s.scoutEnParallel(c.cfg, c.mode); got != c.vol {
			t.Fatalf("%s: scoutEnParallel(%q) = %v, volia %v", c.nom, c.mode, got, c.vol)
		}
	}
}

// El torn mana: si l'usuari tria un model propi mentre el rol code del
// config és al núvol, el scout no ha de córrer alhora amb el coordinador (ni
// en diversos). La decisió mira la config del torn (la còpia amb el rol
// triat), no s.cfg.
func TestScoutEnParallelMiraLaConfigDelTorn(t *testing.T) {
	global := &config.Config{
		Providers: map[string]config.Provider{
			"cloud": {BaseURL: "https://api.exemple.com/v1"},
			"propi": {Type: "llamacpp", BaseURL: "https://llm.example.com/v1"},
		},
		Roles: map[string]config.Role{"code": {Provider: "cloud", Model: "m"}},
	}
	s := &Server{cfg: global}
	if !s.scoutEnParallel(global, "code") {
		t.Fatal("amb el rol code al núvol el scout va alhora")
	}
	torn := *global
	torn.Roles = map[string]config.Role{"code": {Provider: "propi", Model: "m"}}
	if s.scoutEnParallel(&torn, "code") {
		t.Fatal("amb el model propi triat per al torn el scout no ha d'anar alhora")
	}
	if agent.ParallelSubagents(&torn) != 1 {
		t.Fatalf("ParallelSubagents del torn = %d, volia 1", agent.ParallelSubagents(&torn))
	}
}
