package web

import (
	"gregal/internal/config"
	"gregal/internal/llm"
)

// windThinkFor tria el raonament d'un torn de vent. Un Mistral Nano local amb
// el rol sense think explícit arrenca en low: el seu default a Crucible és
// high i gasta molts més tokens abans de començar a respondre. Un think
// explícit del rol o del selector de la interfície sempre mana.
func windThinkFor(role config.Role, p config.Provider) string {
	think := role.Think
	if (think == "" || think == "auto") && llm.IsMistralNano(role.Model) && llm.LocalProfileApplies(p.BaseURL) {
		return "low"
	}
	return think
}
