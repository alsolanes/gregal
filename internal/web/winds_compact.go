package web

import (
	"gregal/internal/config"
	"gregal/internal/llm"
)

// windThinkFor tria el raonament d'un torn de vent. Un Mistral Nano local amb
// el rol sense think explícit (o en auto) va sense raonament: a Crucible el
// default és high i fins i tot low gasta centenars o milers de tokens abans de
// respondre; en un torn amb eines això són desenes de segons. Un think
// explícit del rol o del selector de la interfície sempre mana.
func windThinkFor(role config.Role, p config.Provider) string {
	think := role.Think
	if (think == "" || think == "auto") && llm.IsMistralNano(role.Model) && llm.LocalProfileApplies(p.BaseURL) {
		return "no"
	}
	return think
}
