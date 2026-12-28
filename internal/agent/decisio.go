package agent

// Decisió de disseny abans de començar: en una tasca autònoma sobre un
// projecte nou, la tria de l'stack condiciona totes les hores que vénen i
// ningú no la revisa. Mesurat el 2026-12-04 amb «fes un IDE en Rust» tres
// vegades: l'agent va triar sempre una interfície nativa (egui) raonant des
// d'un sol requisit («ràpid»), sense comparar opcions ni comptar la feina
// que hi afegia, i va començar a escriure codi al minut 5. Una interfície
// web amb components madurs cobria millor els altres requisits (sortides
// riques dels notebooks, editor, terminal).
//
// Aquest pas és una sola crida al rol que pensa (think; si no, reviewer)
// abans del primer pas: numera els requisits, puntua dues o tres opcions
// contra tots, en tria una i diu quin requisit cal provar primer. El
// resultat s'afegeix a la tasca. Si la tasca no deixa cap tria oberta, el
// model respon NONE i no s'afegeix res.

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gregal/internal/config"
	"gregal/internal/llm"
)

// Decisio és el resultat del pas de decisió.
type Decisio struct {
	// Text és la comparació i la tria ("" = la tasca no deixa res obert).
	Text  string
	Model string
}

// DecisioFunc és el ganxo del motor.
type DecisioFunc func(ctx context.Context, task string) (Decisio, error)

// decisioPrompt és la consigna de qui decideix.
const decisioPrompt = `You are a senior architect. A coding agent is about to start the task below on its own, in a new and almost empty project, and nobody will review its first choices.
Decide whether the task leaves an important design choice open: the stack, the UI technology, the architecture or a key library.
If it does not (the task names them, or the task is small), reply with exactly: NONE
Otherwise reply in this exact shape, under 350 words:
REQUIREMENTS: number every requirement of the task, one short line each. Include the inconvenient ones.
OPTIONS: 2 or 3 realistic options. For each: how it meets EACH numbered requirement in a few words (say plainly "must be built by hand" or "not possible" where that is true), and the requirement it is weakest at.
DECISION: the option to build, in one line, and what decided it.
RISK FIRST: the riskiest requirement under that option, and a check of about ten minutes to do before building the rest.
Rules:
- Never decide from one requirement alone (for example "fast"): weigh all of them.
- Count the work each option adds. Prefer mature components the agent can use without reading a library's source (an existing editor, terminal, renderer, framework) over building them by hand, unless a requirement rules them out.
- The user must be able to use the result as soon as the agent finishes. Unless the task mentions it, do not choose an option that needs an account or a key nobody has given: build what works without one, and say in DECISION only what truly cannot work that way. Open services that need neither are fine.
- The agent can search the web and download free photos, fonts and libraries. Do not plan placeholders for something it can get by itself; keep them for facts only the user knows.
- No preamble and no code.
`

// BuildDecisioPrompt munta la consigna amb la tasca.
func BuildDecisioPrompt(task, lang string) string {
	return decisioPrompt + config.LanguageDirective(lang) + " Keep the REQUIREMENTS:/OPTIONS:/DECISION:/RISK FIRST:/NONE markers in English.\n\nTASK:\n" + strings.TrimSpace(task)
}

// ParseDecisio neteja la resposta: NONE (o una resposta sense DECISION) és
// «res a decidir».
func ParseDecisio(text string) string {
	t := strings.TrimSpace(senseThink(text))
	if t == "" || strings.EqualFold(strings.Trim(t, ".* "), "NONE") || !strings.Contains(strings.ToUpper(t), "DECISION") {
		return ""
	}
	return t
}

// senseThink treu el bloc de raonament que alguns models deixen al text.
func senseThink(s string) string {
	if i := strings.LastIndex(s, "</think>"); i >= 0 {
		return s[i+len("</think>"):]
	}
	return s
}

// GuiaDecisio és el que s'afegeix a la tasca.
func GuiaDecisio(d Decisio) string {
	return "\n\n[DESIGN DECISION, made before you start because the task leaves the stack open (" + d.Model + ")]\n" + d.Text +
		"\nBuild on this decision. Do the RISK FIRST check before the rest. If you find concrete evidence that the decision is wrong, change course early and say why."
}

// DecisioRole tria qui decideix: el rol think i, si no n'hi ha, el reviewer
// del mode autònom.
func DecisioRole(cfg *config.Config) (config.Provider, config.Role, bool) {
	if cfg == nil {
		return config.Provider{}, config.Role{}, false
	}
	if r, ok := cfg.Roles["think"]; ok && strings.TrimSpace(r.Provider) != "" && strings.TrimSpace(r.Model) != "" {
		if p, ok := cfg.Providers[r.Provider]; ok {
			return p, r, true
		}
	}
	return CriticRole(cfg)
}

// projecteNou diu si a dir encara no hi ha cap fitxer, tret de documents
// (.md): amb codi, per poc que sigui, l'stack ja està triat. No compta
// carpetes ocultes ni les de dependències o sortida.
func projecteNou(dir string) bool {
	if strings.TrimSpace(dir) == "" {
		return false
	}
	nou := true
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		nom := d.Name()
		if d.IsDir() {
			if p != dir && (strings.HasPrefix(nom, ".") || nom == "node_modules" || nom == "target" || nom == "dist" || nom == "build") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(nom, ".") || strings.EqualFold(filepath.Ext(nom), ".md") {
			return nil
		}
		nou = false
		return filepath.SkipAll
	})
	return nou
}

// DecisioHook torna el ganxo del motor: nil amb plan.decision: off, sense
// rol per decidir o en un projecte que ja existeix.
func DecisioHook(client *llm.Client, cfg *config.Config, dir string) DecisioFunc {
	if client == nil || cfg == nil || !cfg.PlanDecisionOn() {
		return nil
	}
	p, r, ok := DecisioRole(cfg)
	if !ok {
		return nil
	}
	return func(ctx context.Context, task string) (Decisio, error) {
		if strings.TrimSpace(task) == "" || !projecteNou(dir) {
			return Decisio{}, nil
		}
		cctx, cancel := context.WithTimeout(llm.WithSideCall(ctx), 180*time.Second)
		defer cancel()
		out, _, err := client.ChatFO(cctx, cfg.PrimTarget(p, r), cfg.FallbackTarget(r),
			[]llm.Message{{Role: "user", Content: BuildDecisioPrompt(task, cfg.Lang())}}, r.Temperature, r.MaxTokens, nil)
		if err != nil {
			return Decisio{}, err
		}
		return Decisio{Text: ParseDecisio(out), Model: r.Provider + "/" + r.Model}, nil
	}
}

// decisioInici fa el pas de decisió al començament d'un torn autònom nou
// (no en reprendre una conversa). Un error no atura res: es continua sense.
func (t *Torn) decisioInici() {
	if !t.autonom() || t.o.Decisio == nil || t.teAssistant() {
		return
	}
	tasca := t.o.Tasca
	if tasca == "" {
		tasca = t.ultimUsuari()
	}
	d, err := t.o.Decisio(t.ctxTorn(), tasca)
	if err != nil {
		t.evsInici = append(t.evsInici, nota("design decision: "+err.Error()))
		return
	}
	if d.Text == "" {
		return
	}
	t.afegeixAlPrompt(GuiaDecisio(d))
	t.evsInici = append(t.evsInici, avis("design decision ("+d.Model+")\n"+d.Text))
}
