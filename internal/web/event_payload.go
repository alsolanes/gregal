package web

import "encoding/json"

// payloadFields és el contracte del `payload` dels events durables
// (/api/v2/events i el seu stream): per a cada tipus d'event, els camps que
// es desen. Un tipus que no hi és es desa sense payload. Els camps que no hi
// surten no es desen mai: el valor SSE pot dur metadades o secrets que no
// calen per reprendre una aprovació, una pregunta o pintar el torn.
//
// docs/api-contract.md descriu aquests camps; event_payload_test.go
// comprova que tot el que el contracte promet hi és (fins a la PR #219,
// `progress` perdia `tail`, `tool_name` i `tool_target` aquí).
var payloadFields = map[string][]string{
	"approve_request":       {"key", "call_id", "name", "args", "timeout_s", "auto_approve_allowed", "reason", "forced", "conversation"},
	"question_request":      {"key", "call_id", "query", "options", "timeout_s", "conversation"},
	"approve_timeout":       {"call_id", "name"},
	"question_timeout":      {"call_id"},
	"approve_resolved":      {"key", "call_id", "approved"},
	"question_resolved":     {"key", "call_id", "approved"},
	"steps_exhausted":       {"max", "steps", "tools", "reason"},
	"tool_call":             {"id", "name", "args"},
	"tool_result":           {"id", "name", "output", "exit_code", "visual", "visual_kind", "visual_second", "visual_asset"},
	"visual_checkpoint":     {"visual", "visual_kind"},
	"thinking":              {"text"},
	"blocked":               {"id", "reason"},
	"review":                {"id", "name", "decision", "reason"},
	"bet":                   {"id", "p", "passed", "command", "source"}, // apostes de confiança (caps.go)
	"autonomous_checkpoint": {"number", "checks", "review"},
	"progress":              {"phase", "state", "reasoning", "text", "tool", "tools", "since", "tail", "tool_name", "tool_target"},
	"delegate":              {"id", "task", "agent", "status", "model", "step", "max_steps", "tool", "message", "output", "up_tokens", "down_tokens", "calls", "usage_known", "started_at", "updated_at"},
	"lane":                  {"seq", "step", "role", "kind", "target", "n", "tools", "files", "command", "result", "done", "agent", "started_at", "duration_ms"}, // carrils de la sala (workshop_roles.go)
	"handoff":               {"seq", "step", "from", "to", "kind", "n", "target", "files", "at"},
	"backlog_item":          {"item", "created", "note"}, // el mode objectiu ha desat una tasca (goal.go)
	"doc_changed":           {"id", "title"},             // l'agent ha escrit un document viu (docs_api.go)
	"retro_message":         {"key", "message"},          // #retro (retro.go)
	"retro_reaction":        {"key", "message_id", "emoji", "by", "action", "reactions"},
	"retro_typing":          {"key", "agents", "typing"},
}

// interactiveEventPayload filtra el valor d'un event amb payloadFields.
// Retorna nil si el tipus no té payload o no en queda cap camp.
func interactiveEventPayload(event string, value any) json.RawMessage {
	allowed, ok := payloadFields[event]
	if !ok {
		return nil
	}
	// La sortida d'una eina pot ser llarga: la UI en pinta 3000 caràcters.
	// La de preview no: és el JSON que el client obre (fins a 200 KB, ho
	// limita l'eina) i retallat ja no es pot llegir.
	if m, ok := value.(map[string]string); ok && event == "tool_result" && m["name"] != "preview" && len([]rune(m["output"])) > 3000 {
		c := make(map[string]string, len(m))
		for k, v := range m {
			c[k] = v
		}
		c["output"] = string([]rune(m["output"])[:3000]) + "…"
		value = c
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil
	}
	out := make(map[string]json.RawMessage, len(allowed))
	for _, key := range allowed {
		if field, ok := fields[key]; ok && json.Valid(field) {
			out[key] = field
		}
	}
	if len(out) == 0 {
		return nil
	}
	payload, err := json.Marshal(out)
	if err != nil {
		return nil
	}
	return payload
}
