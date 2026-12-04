package config

import (
	"testing"

	"gopkg.in/yaml.v3"
)

func TestValidateSubagents(t *testing.T) {
	base := func() *Config {
		return &Config{Roles: map[string]Role{"fast": {Provider: "p", Model: "m"}}}
	}
	ok := base()
	ok.Agent.Subagents = map[string]SubagentCfg{"explore": {Description: "reads", Role: "fast", Mode: "inspect", MaxSteps: 8, TimeoutS: 60}}
	ok.Agent.SubagentSingle = "auto"
	if err := ok.validateSubagents(); err != nil {
		t.Fatal(err)
	}
	cases := map[string]func(*Config){
		"description": func(c *Config) { c.Agent.Subagents = map[string]SubagentCfg{"x": {}} },
		"role":        func(c *Config) { c.Agent.Subagents = map[string]SubagentCfg{"x": {Description: "d", Role: "nope"}} },
		"mode":        func(c *Config) { c.Agent.Subagents = map[string]SubagentCfg{"x": {Description: "d", Mode: "write"}} },
		"negative":    func(c *Config) { c.Agent.Subagents = map[string]SubagentCfg{"x": {Description: "d", TimeoutS: -1}} },
		"single":      func(c *Config) { c.Agent.SubagentSingle = "sometimes" },
	}
	for name, mutate := range cases {
		c := base()
		mutate(c)
		if err := c.validateSubagents(); err == nil {
			t.Errorf("%s: should be rejected", name)
		}
	}
}

func TestSubagentsYAML(t *testing.T) {
	var c Config
	src := "agent:\n  subagent_timeout_s: 120\n  subagents:\n    explore:\n      description: reads\n      model: local/qwen\n      tools: [read, grep]\n      timeout_s: 45\n"
	if err := yaml.Unmarshal([]byte(src), &c); err != nil {
		t.Fatal(err)
	}
	s := c.Agent.Subagents["explore"]
	if c.Agent.SubagentTimeoutS != 120 || s.Model != "local/qwen" || len(s.Tools) != 2 || s.TimeoutS != 45 {
		t.Fatalf("%+v", c.Agent)
	}
}
