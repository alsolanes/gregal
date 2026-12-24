package config

// Un sol model: quan la persona en tria un, tots els rols de text (revisor,
// raonament, subagents, resums…) fan servir aquell. Els rols només hi posen
// la temperatura, els límits i el prompt.

// mediaRoles fan imatges o veu: un model de text no els pot substituir.
var mediaRoles = map[string]bool{"image": true, "speech": true, "transcribe": true}

// IsTextRole diu si el model triat per la persona val per a aquest rol.
func IsTextRole(name string) bool { return !mediaRoles[name] }

// UseModel torna r amb el model que la persona ha triat i sense reserva.
func (r Role) UseModel(provider, model string) Role {
	r.Provider, r.Model = provider, model
	r.FallbackProvider, r.FallbackModel = "", ""
	r.Chosen = true
	return r
}

// For és el config amb què treballa el rol r: el mateix c o, si la persona
// n'ha triat el model, una còpia on tots els rols de text fan servir aquell
// model i el router no en canvia. La còpia no s'ha de desar.
func (c *Config) For(r Role) *Config {
	if c == nil || !r.Chosen {
		return c
	}
	out := *c
	out.Roles = OneModel(c.Roles, r)
	out.Router.Mode, out.Router.EscalateAfter = "off", 0
	return &out
}

// OneModel torna una còpia de roles amb el model de r a tots els de text. La
// finestra i el permís de tirades llargues són del model, no del rol.
func OneModel(roles map[string]Role, r Role) map[string]Role {
	out := make(map[string]Role, len(roles))
	for name, role := range roles {
		if IsTextRole(name) {
			role = role.UseModel(r.Provider, r.Model)
			role.ContextWindow, role.LongRun = r.ContextWindow, r.LongRun
		}
		out[name] = role
	}
	return out
}
