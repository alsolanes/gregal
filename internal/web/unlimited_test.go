package web

import (
	"reflect"
	"testing"

	"gregal/internal/config"
	"gregal/internal/llm"
)

// Els proveïdors sense cost per crida: locals, llama-server propis i els marcats.
func TestUnlimitedProviders(t *testing.T) {
	llm.RegisterProviderType("https://llm.exemple.cat/v1", "llamacpp")
	defer llm.RegisterProviderType("https://llm.exemple.cat/v1", "")
	s := &Server{cfg: &config.Config{Providers: map[string]config.Provider{
		"zen":   {BaseURL: "https://opencode.ai/zen/go/v1"},
		"strix": {BaseURL: "https://llm.exemple.cat/v1"},
		"local": {BaseURL: "http://127.0.0.1:8080/v1"},
		"pla":   {BaseURL: "https://api.exemple.com/v1", Unlimited: true},
	}}}
	if got, want := s.unlimitedProviders(), []string{"local", "pla", "strix"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("%v, vull %v", got, want)
	}
}
