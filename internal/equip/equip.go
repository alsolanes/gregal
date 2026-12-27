package equip

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"gregal/internal/config"
	"gregal/internal/crida"
	"gregal/internal/despesa"
)

// Estats d'un objectiu i d'un lot.
const (
	StatusPlanning = "planning"
	StatusWorking  = "working"
	StatusWaiting  = "waiting" // espera la resposta d'una persona
	StatusDone     = "done"
	StatusFailed   = "failed"
	StatusStopped  = "stopped" // pressupost, interruptor o límit de voltes

	LotIdle    = "idle"
	LotWorking = "working"
	LotWaiting = "waiting"
	LotReady   = "ready" // ha fet la seva part i no hi ha res obert
)

// Brain fa les crides de pensar: contracte, objeccions, revisió i judici.
type Brain interface {
	Ask(ctx context.Context, system, user string) (string, error)
}

// WorkResult és el que torna un cap de rol després de treballar.
type WorkResult struct {
	Summary string
	CostUSD float64
}

// Worker fa la feina d'un lot dins del seu worktree (un agent amb eines que
// pot delegar en subagents).
type Worker interface {
	Work(ctx context.Context, lot Lot, dir, prompt string) (WorkResult, error)
}

// Options configura una tirada.
type Options struct {
	Roles  []RoleSpec
	Budget config.TeamBudget
	// Calls i Ledger: el registre de crides i el compte de la despesa.
	Calls  *crida.Store
	Ledger *despesa.Ledger
	// To és la persona a qui es criden les decisions ("" = qualsevol).
	To        string
	MaxRounds int
	// Parallel: quants caps de rol treballen alhora (per defecte 2).
	Parallel int
	// CheckTimeout per a cada comprovació (per defecte 10 minuts).
	CheckTimeout time.Duration
	OnEvent      func(Event)
	// OnCall s'avisa de cada crida nova (la web l'envia a les novetats).
	OnCall func(crida.Call)
}

// Event és una línia de progrés: qui (rol o "equip") i què.
type Event struct {
	At   int64  `json:"at"`
	Goal string `json:"goal"`
	Who  string `json:"who"`
	Kind string `json:"kind"` // contract | work | integrate | check | review | judge | call | done | stop
	Text string `json:"text"`
}

// LotState és com va un lot.
type LotState struct {
	Role    string   `json:"role"`
	Branch  string   `json:"branch"`
	Path    string   `json:"path"`
	Status  string   `json:"status"`
	Summary string   `json:"summary,omitempty"`
	Open    []string `json:"open,omitempty"` // el que ha de tancar a la volta següent
	CallID  string   `json:"call_id,omitempty"`
	Answers []string `json:"answers,omitempty"` // decisions de la persona que l'afecten
	Rounds  int      `json:"rounds"`
	CostUSD float64  `json:"cost_usd"`
}

// CheckResult és una comprovació de la integració.
type CheckResult struct {
	Command string `json:"command"`
	OK      bool   `json:"ok"`
	Output  string `json:"output,omitempty"`
}

// State és l'estat persistent d'un objectiu (es pot reprendre).
type State struct {
	ID        string        `json:"id"`
	Goal      string        `json:"goal"`
	Root      string        `json:"root"`
	Base      string        `json:"base"`
	Branch    string        `json:"branch"`
	Integrate string        `json:"integrate"`
	Created   int64         `json:"created"`
	Updated   int64         `json:"updated"`
	Status    string        `json:"status"`
	Why       string        `json:"why,omitempty"`
	Contract  Contract      `json:"contract"`
	Round     int           `json:"round"`
	Lots      []LotState    `json:"lots"`
	Met       []int         `json:"met,omitempty"` // criteris complerts (índex des de 0)
	Checks    []CheckResult `json:"checks,omitempty"`
	CostUSD   float64       `json:"cost_usd"`
	Log       []Event       `json:"log,omitempty"`
}

func (st *State) lot(role string) *LotState {
	for i := range st.Lots {
		if st.Lots[i].Role == role {
			return &st.Lots[i]
		}
	}
	return nil
}

// statePath és on es desa l'estat d'un objectiu.
func statePath(root, id string) string {
	return filepath.Join(root, ".gregal", "equip", id+".json")
}

// Save desa l'estat.
func (st *State) Save() error {
	st.Updated = time.Now().Unix()
	if len(st.Log) > 300 {
		st.Log = st.Log[len(st.Log)-300:]
	}
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	p := statePath(st.Root, st.ID)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

// Load llegeix l'estat d'un objectiu.
func Load(dir, id string) (*State, error) {
	root, err := RepoRoot(dir)
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(statePath(root, Slug(id)))
	if err != nil {
		return nil, err
	}
	var st State
	if err := json.Unmarshal(raw, &st); err != nil {
		return nil, err
	}
	return &st, nil
}

// List torna els objectius del repo, els més recents primer.
func List(dir string) ([]State, error) {
	root, err := RepoRoot(dir)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(filepath.Join(root, ".gregal", "equip"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []State
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(root, ".gregal", "equip", e.Name()))
		if err != nil {
			continue
		}
		var st State
		if json.Unmarshal(raw, &st) == nil && st.ID != "" { // manteniment.json viu a la mateixa carpeta
			st.Log = nil
			out = append(out, st)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Updated > out[j].Updated })
	return out, nil
}

// Runner fa córrer objectius.
type Runner struct {
	Brain  Brain
	Worker Worker
	Opts   Options
	mu     sync.Mutex // protegeix l'estat mentre els lots treballen en paral·lel
}

func (r *Runner) emit(st *State, who, kind, text string) {
	ev := Event{At: time.Now().Unix(), Goal: st.ID, Who: who, Kind: kind, Text: clip(strings.TrimSpace(text), 2000)}
	r.mu.Lock()
	st.Log = append(st.Log, ev)
	r.mu.Unlock()
	if r.Opts.OnEvent != nil {
		r.Opts.OnEvent(ev)
	}
}

// Start crea un objectiu nou: pacta el contracte i prepara les branques.
// No treballa encara: després cal Run (pot ser en segon pla).
func (r *Runner) Start(ctx context.Context, dir, goal string) (*State, error) {
	goal = strings.TrimSpace(goal)
	if goal == "" {
		return nil, errors.New("cal un objectiu")
	}
	root, err := RepoRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("l'equip treballa dins d'un repo git: %w", err)
	}
	base, err := git(root, "rev-parse", "HEAD")
	if err != nil {
		return nil, errors.New("el repo encara no té cap commit")
	}
	id := Slug(goal)
	if len(id) > 20 {
		id = strings.Trim(id[:20], "-")
	}
	id = fmt.Sprintf("%s-%s", id, time.Now().Format("0102-1504"))
	st := &State{ID: id, Goal: goal, Root: root, Base: base, Branch: goalBranch(id),
		Integrate: worktreePath(root, "eq-"+id), Created: time.Now().Unix(), Status: StatusPlanning}
	contract, err := r.agree(ctx, st)
	if err != nil {
		st.Status, st.Why = StatusFailed, err.Error()
		_ = st.Save()
		return st, err
	}
	st.Contract = contract
	if err := ensureWorktree(root, st.Integrate, st.Branch, base); err != nil {
		return st, err
	}
	for _, l := range contract.Lots {
		ls := LotState{Role: l.Role, Branch: lotBranch(id, l.Role), Path: worktreePath(root, "eq-"+id+"-"+l.Role), Status: LotIdle}
		if err := ensureWorktree(root, ls.Path, ls.Branch, st.Branch); err != nil {
			return st, err
		}
		st.Lots = append(st.Lots, ls)
	}
	st.Status = StatusWorking
	return st, st.Save()
}

// agree escriu el contracte, el fa llegir a cada cap de rol per ordre (pot
// objectar un cop o passar) i, si hi ha objeccions, el coordinador el revisa
// una vegada.
func (r *Runner) agree(ctx context.Context, st *State) (Contract, error) {
	system := "You coordinate a software team that works like a company. Before anyone writes code you write the contract the team agrees on. Reply with JSON only."
	var roles strings.Builder
	for _, ro := range r.Opts.Roles {
		fmt.Fprintf(&roles, "- %s: zone %s\n", ro.Name, strings.Join(ro.Zone, ", "))
	}
	user := "GOAL:\n" + st.Goal + "\n\n"
	if roles.Len() > 0 {
		user += "PERMANENT ROLES (use only these, at most " + fmt.Sprint(MaxLots) + "; a lot may leave its zone empty to use the role's zone):\n" + roles.String() + "\n"
	} else {
		user += fmt.Sprintf("Choose 1-%d roles (short names such as backend, frontend, security, docs) and give each a zone of the repository that no other role touches.\n\n", MaxLots)
	}
	user += "Write:\n- criteria: concrete, checkable acceptance criteria for the whole goal.\n- checks: shell commands the integrator runs at the repository root to verify (tests, build, linters); [] if none apply.\n- lots: one per role, with task (what this role delivers), zone (paths or globs it alone may edit, e.g. \"internal/web/\" or \"docs/*.md\"), depends_on (roles whose work it needs first) and interfaces (names, formats and contracts the other roles rely on).\nEvery file the goal needs must fall in exactly one zone; zones must not overlap. Keep the team small: one lot is fine for a small goal.\n" +
		`JSON: {"criteria":["…"],"checks":["…"],"lots":[{"role":"…","task":"…","zone":["…"],"depends_on":[],"interfaces":"…"}]}`
	c, err := r.draftContract(ctx, system, user)
	if err != nil {
		return Contract{}, err
	}
	r.emit(st, "equip", "contract", c.Summary())
	// Cada cap de rol llegeix el contracte per ordre: objecta o passa.
	objections, err := r.leadObjections(ctx, st, c)
	if err != nil {
		return Contract{}, err
	}
	if len(objections) == 0 {
		return c, nil
	}
	raw, err := r.Brain.Ask(ctx, system, user+"\n\nYOUR DRAFT:\n"+c.Summary()+"\nOBJECTIONS FROM THE LEADS:\n- "+strings.Join(objections, "\n- ")+"\nRevise the contract to resolve them and reply with the JSON only.")
	if err != nil {
		return Contract{}, err
	}
	revised, err := ParseContract(raw)
	if err == nil {
		err = revised.Normalize(r.Opts.Roles)
	}
	if err != nil {
		// La revisió no serveix: es queda el primer contracte, que era vàlid.
		r.emit(st, "equip", "contract", "la revisió del contracte no és vàlida ("+err.Error()+"); es queda el primer")
		return c, nil
	}
	r.emit(st, "equip", "contract", "contracte revisat:\n"+revised.Summary())
	return revised, nil
}

// draftContract demana el contracte al coordinador i, si no és vàlid, li
// torna a demanar un cop dient què falla.
func (r *Runner) draftContract(ctx context.Context, system, user string) (Contract, error) {
	raw, err := r.Brain.Ask(ctx, system, user)
	if err != nil {
		return Contract{}, err
	}
	c, err := ParseContract(raw)
	if err == nil {
		err = c.Normalize(r.Opts.Roles)
	}
	if err != nil {
		// Un segon intent dient què falla.
		raw, err2 := r.Brain.Ask(ctx, system, user+"\n\nYour previous contract was rejected: "+err.Error()+". Fix it and reply with the JSON only.")
		if err2 != nil {
			return Contract{}, err2
		}
		if c, err = ParseContract(raw); err == nil {
			err = c.Normalize(r.Opts.Roles)
		}
		if err != nil {
			return Contract{}, err
		}
	}
	return c, nil
}

// leadObjections fa llegir el contracte a cada cap de rol per ordre i en
// recull les objeccions.
func (r *Runner) leadObjections(ctx context.Context, st *State, c Contract) ([]string, error) {
	var objections []string
	for _, l := range c.Lots {
		ans, err := r.Brain.Ask(ctx, "You are the lead of the "+l.Role+" role in a software team. "+l.Prompt,
			"The coordinator proposes this contract:\n"+c.Summary()+"\nYour lot is "+l.Role+".\n"+
				"Previous objections from other leads: "+orNone(objections)+"\n"+
				"If something in it would make your lot fail or step on another role (a missing interface, a file outside your zone you will need, a wrong dependency, an unclear criterion), reply \"OBJECT: <one concrete change>\". Otherwise reply exactly \"OK\".")
		if err != nil {
			return nil, err
		}
		if i := strings.Index(strings.ToUpper(ans), "OBJECT:"); i >= 0 {
			obj := strings.TrimSpace(ans[i+len("OBJECT:"):])
			objections = append(objections, l.Role+": "+clip(obj, 500))
			r.emit(st, l.Role, "contract", "objecta: "+obj)
		} else {
			r.emit(st, l.Role, "contract", "d'acord")
		}
	}
	return objections, nil
}

func orNone(xs []string) string {
	if len(xs) == 0 {
		return "none"
	}
	return strings.Join(xs, "; ")
}

func (r *Runner) maxRounds() int {
	if r.Opts.MaxRounds > 0 {
		return r.Opts.MaxRounds
	}
	return 4
}

// Run treballa l'objectiu fins que acaba, s'atura o espera una persona. Es
// pot tornar a cridar amb el mateix estat: reprèn on era.
func (r *Runner) Run(ctx context.Context, st *State) error {
	for st.Status == StatusWorking || st.Status == StatusWaiting {
		if err := ctx.Err(); err != nil {
			return err
		}
		r.collectAnswers(st)
		if stop, err := r.roundGate(st); stop {
			return err
		}
		st.Status = StatusWorking
		st.Round++
		r.emit(st, "equip", "work", fmt.Sprintf("volta %d", st.Round))
		worked := r.workRound(ctx, st)
		if err := ctx.Err(); err != nil {
			_ = st.Save()
			return err
		}
		if err := st.Save(); err != nil {
			return err
		}
		if !worked && st.Round > 1 {
			// Ningú ha pogut treballar (pressupost): no té sentit seguir.
			return r.finish(st, StatusStopped, "cap lot ha pogut treballar en aquesta volta (pressupost?)")
		}
		r.integrate(ctx, st)
		r.check(ctx, st)
		r.review(ctx, st)
		done, err := r.judge(ctx, st)
		if err != nil {
			r.emit(st, "equip", "judge", "no s'ha pogut jutjar la volta: "+err.Error())
		}
		if err := st.Save(); err != nil {
			return err
		}
		if done {
			return r.finish(st, StatusDone, "tots els criteris complerts i les comprovacions passen")
		}
	}
	return nil
}

// roundGate diu si l'objectiu no pot fer una volta més (voltes esgotades,
// equip aturat o tots els lots esperant una persona) i, si és així, tanca
// o desa l'estat i en torna l'error.
func (r *Runner) roundGate(st *State) (bool, error) {
	if st.Round >= r.maxRounds() {
		return true, r.finish(st, StatusStopped, fmt.Sprintf("s'han fet les %d voltes i queden criteris oberts", r.maxRounds()))
	}
	if r.Opts.Ledger != nil {
		if stopped, why, _ := r.Opts.Ledger.Stopped(); stopped {
			return true, r.finish(st, StatusStopped, "l'equip està aturat: "+why)
		}
	}
	runnable := 0
	for _, l := range st.Lots {
		if l.Status != LotWaiting {
			runnable++
		}
	}
	if runnable == 0 {
		st.Status = StatusWaiting
		r.emit(st, "equip", "call", "tots els lots esperen una decisió d'una persona")
		return true, st.Save()
	}
	return false, nil
}

func (r *Runner) finish(st *State, status, why string) error {
	st.Status, st.Why = status, why
	r.emit(st, "equip", map[bool]string{true: "done", false: "stop"}[status == StatusDone], why)
	return st.Save()
}

// collectAnswers porta les respostes de les persones als lots que esperaven.
func (r *Runner) collectAnswers(st *State) {
	if r.Opts.Calls == nil {
		return
	}
	for i := range st.Lots {
		l := &st.Lots[i]
		if l.CallID == "" {
			continue
		}
		c, err := r.Opts.Calls.Get(l.CallID)
		if err != nil || c.State == crida.StateOpen {
			continue
		}
		if c.State == crida.StateAnswered {
			ans := "The person decided: " + c.Answer
			if c.Reason != "" {
				ans += " (because: " + c.Reason + ")"
			}
			l.Answers = append(l.Answers, c.Why+" → "+ans)
			l.Open = append(l.Open, "apply the person's decision: "+c.Answer)
			r.emit(st, l.Role, "call", "resposta: "+c.Answer)
		} else {
			l.Open = append(l.Open, "the person dismissed your question ("+c.Why+"): pick the safest option and say which")
		}
		l.CallID, l.Status = "", LotIdle
	}
}

// layers ordena els lots per dependències: cada capa pot anar en paral·lel.
func layers(c Contract, skip func(role string) bool) [][]Lot {
	done := map[string]bool{}
	var out [][]Lot
	left := append([]Lot(nil), c.Lots...)
	for len(left) > 0 {
		var layer, rest []Lot
		for _, l := range left {
			ready := true
			for _, d := range l.DependsOn {
				if !done[Slug(d)] && !skip(Slug(d)) {
					ready = false
				}
			}
			if ready {
				layer = append(layer, l)
			} else {
				rest = append(rest, l)
			}
		}
		if len(layer) == 0 { // no hauria de passar (Normalize treu els cercles)
			layer, rest = rest, nil
		}
		for _, l := range layer {
			done[l.Role] = true
		}
		out = append(out, layer)
		left = rest
	}
	return out
}

// workRound fa treballar els lots per capes; dins de cada capa, en paral·lel.
// Després de cada capa s'integra, perquè els que en depenen ho vegin.
func (r *Runner) workRound(ctx context.Context, st *State) bool {
	parallel := r.Opts.Parallel
	if parallel <= 0 {
		parallel = 2
	}
	worked := false
	waiting := func(role string) bool {
		l := st.lot(role)
		return l != nil && l.Status == LotWaiting
	}
	for _, layer := range layers(st.Contract, waiting) {
		sem := make(chan struct{}, parallel)
		var wg sync.WaitGroup
		for _, lot := range layer {
			ls := st.lot(lot.Role)
			if ls == nil || ls.Status == LotWaiting {
				continue
			}
			// Un lot que ja està llest i no té res obert no torna a treballar.
			if ls.Status == LotReady && len(ls.Open) == 0 {
				continue
			}
			if r.Opts.Ledger != nil {
				if err := r.Opts.Ledger.Check(r.Opts.Budget, st.ID, lot.Role); err != nil {
					r.emit(st, lot.Role, "stop", err.Error())
					continue
				}
			}
			worked = true
			wg.Add(1)
			sem <- struct{}{}
			go func(lot Lot, ls *LotState) {
				defer wg.Done()
				defer func() { <-sem }()
				r.workLot(ctx, st, lot, ls)
			}(lot, ls)
		}
		wg.Wait()
		if ctx.Err() != nil {
			return worked
		}
		r.integrate(ctx, st)
	}
	return worked
}

var (
	requestRe = regexp.MustCompile(`(?im)^\s*REQUEST\s+([A-Za-z0-9 _-]+?)\s*:\s*(.+)$`)
	askRe     = regexp.MustCompile(`(?im)^\s*ASK\s*:\s*(.+)$`)
)

func (r *Runner) workLot(ctx context.Context, st *State, lot Lot, ls *LotState) {
	r.mu.Lock()
	ls.Status = LotWorking
	open := append([]string(nil), ls.Open...)
	answers := append([]string(nil), ls.Answers...)
	r.mu.Unlock()
	r.emit(st, lot.Role, "work", "treballa: "+clip(lot.Task, 200))
	conflicts, err := syncFromGoal(ls.Path, st.Branch)
	if err != nil {
		r.emit(st, lot.Role, "work", "no s'ha pogut portar la feina integrada: "+err.Error())
	}
	res, err := r.Worker.Work(ctx, lot, ls.Path, lotPrompt(st, lot, ls, conflicts, open, answers))
	if r.Opts.Ledger != nil && res.CostUSD > 0 {
		_ = r.Opts.Ledger.Charge(st.ID, lot.Role, res.CostUSD)
	}
	r.mu.Lock()
	ls.CostUSD += res.CostUSD
	st.CostUSD += res.CostUSD
	ls.Rounds++
	r.mu.Unlock()
	if err != nil {
		r.mu.Lock()
		ls.Status, ls.Open = LotIdle, []string{"your last attempt failed (" + clip(err.Error(), 300) + "): try again"}
		r.mu.Unlock()
		r.emit(st, lot.Role, "work", "ha fallat: "+err.Error())
		return
	}
	undone, err := revertOutside(ls.Path, st.Branch, lot.Zone)
	if err != nil {
		r.emit(st, lot.Role, "work", "no s'ha pogut comprovar la zona: "+err.Error())
	}
	committed, err := commitAll(ls.Path, lot.Role+": "+firstLine(lot.Task))
	if err != nil {
		r.emit(st, lot.Role, "work", "no s'ha pogut fer el commit: "+err.Error())
	}
	var next []string
	if len(undone) > 0 {
		next = append(next, "your edits to "+strings.Join(undone, ", ")+" were outside your zone and were reverted: ask the owner with REQUEST")
		r.emit(st, lot.Role, "work", "fora de zona, desfet: "+strings.Join(undone, ", "))
	}
	// Peticions a altres rols.
	r.forwardRequests(st, lot, res.Summary)
	r.mu.Lock()
	ls.Summary, ls.Open, ls.Status = clip(res.Summary, 3000), next, LotIdle
	r.mu.Unlock()
	// Una decisió que només pot prendre una persona: crida i el lot s'espera.
	r.raiseAsk(st, lot, ls, res.Summary)
	r.emit(st, lot.Role, "work", fmt.Sprintf("acabat (commit: %v): %s", committed, clip(firstLine(stripTags(res.Summary)), 300)))
}

// lotPrompt escriu l'encàrrec d'un lot per a aquesta volta.
func lotPrompt(st *State, lot Lot, ls *LotState, conflicts, open, answers []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "You are the lead of the %s role in a software team working like a company. %s\n\n", lot.Role, lot.Prompt)
	b.WriteString("TEAM GOAL:\n" + st.Goal + "\n\n" + st.Contract.Summary() + "\n")
	fmt.Fprintf(&b, "YOUR LOT (%s): %s\nYOUR ZONE (you may only create or edit files here; edits elsewhere are reverted): %s\n", lot.Role, lot.Task, strings.Join(lot.Zone, ", "))
	if lot.Interfaces != "" {
		b.WriteString("INTERFACES YOU MUST HONOUR: " + lot.Interfaces + "\n")
	}
	if len(conflicts) > 0 {
		b.WriteString("\nMERGE IN PROGRESS: integrating the team's work conflicted in " + strings.Join(conflicts, ", ") + ". Resolve the conflict markers in the files of your zone first.\n")
	}
	if len(answers) > 0 {
		b.WriteString("\nDECISIONS THE PERSON TOOK FOR YOU:\n- " + strings.Join(answers, "\n- ") + "\n")
	}
	if len(open) > 0 {
		b.WriteString("\nSTILL OPEN FOR YOUR LOT (fix exactly this; keep what already works):\n- " + strings.Join(open, "\n- ") + "\n")
	} else if ls.Rounds > 0 {
		b.WriteString("\nYour lot was accepted last round; only change what the open items above require.\n")
	}
	b.WriteString("\nYou may delegate research or isolated sub-tasks to subagents. Work only in your zone. Do not commit: the team commits for you.\n" +
		"At the end of your answer, on their own lines and only if needed:\n" +
		"REQUEST <role>: <a change you need in another role's zone>\n" +
		"ASK: <a decision only the person can take> | <option 1> | <option 2>\n" +
		"Then a short summary of what you changed and why.")
	return b.String()
}

// forwardRequests porta les peticions REQUEST del resum als lots dels altres
// rols.
func (r *Runner) forwardRequests(st *State, lot Lot, summary string) {
	for _, m := range requestRe.FindAllStringSubmatch(summary, -1) {
		to := st.lot(Slug(m[1]))
		if to == nil || to.Role == lot.Role {
			continue
		}
		r.mu.Lock()
		to.Open = append(to.Open, "request from "+lot.Role+": "+strings.TrimSpace(m[2]))
		if to.Status == LotReady {
			to.Status = LotIdle
		}
		r.mu.Unlock()
		r.emit(st, lot.Role, "work", "demana a "+to.Role+": "+m[2])
	}
}

// raiseAsk obre una crida per la línia ASK del resum, si n'hi ha, i deixa
// el lot esperant la persona.
func (r *Runner) raiseAsk(st *State, lot Lot, ls *LotState, summary string) {
	if m := askRe.FindStringSubmatch(summary); m != nil && r.Opts.Calls != nil {
		parts := strings.Split(m[1], "|")
		var opts []crida.Option
		for _, p := range parts[1:] {
			if p = strings.TrimSpace(p); p != "" {
				opts = append(opts, crida.Option{Label: p})
			}
		}
		kind := crida.KindQuestion
		if len(opts) >= 2 {
			kind = crida.KindDecision
		}
		c, isNew, err := r.Opts.Calls.Raise(crida.Call{From: lot.Role, To: r.Opts.To, Kind: kind, Why: strings.TrimSpace(parts[0]),
			Options: opts, Link: "equip:" + st.ID + "/" + lot.Role, Source: "team", Ref: "equip:" + st.ID + ":" + lot.Role})
		if err == nil && isNew && r.Opts.OnCall != nil {
			r.Opts.OnCall(c)
		}
		if err == nil {
			r.mu.Lock()
			ls.CallID, ls.Status = c.ID, LotWaiting
			r.mu.Unlock()
			r.emit(st, lot.Role, "call", "crida: "+c.Why)
		}
	}
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	return clip(s, 72)
}

func stripTags(s string) string {
	s = requestRe.ReplaceAllString(s, "")
	return strings.TrimSpace(askRe.ReplaceAllString(s, ""))
}

// integrate fusiona les branques dels lots a la de l'objectiu.
func (r *Runner) integrate(ctx context.Context, st *State) {
	for i := range st.Lots {
		if ctx.Err() != nil {
			return
		}
		ls := &st.Lots[i]
		ahead, err := git(st.Integrate, "rev-list", "--count", st.Branch+".."+ls.Branch)
		if err != nil || strings.TrimSpace(ahead) == "0" {
			continue
		}
		conflicts, err := mergeInto(st.Integrate, ls.Branch, "integra "+ls.Role)
		switch {
		case len(conflicts) > 0:
			r.mu.Lock()
			ls.Open = append(ls.Open, "your branch conflicts with the integrated work in "+strings.Join(conflicts, ", ")+": the conflict is merged into your worktree next round; resolve it")
			ls.Status = LotIdle
			r.mu.Unlock()
			r.emit(st, ls.Role, "integrate", "conflicte a "+strings.Join(conflicts, ", "))
		case err != nil:
			r.emit(st, ls.Role, "integrate", "no s'ha pogut integrar: "+err.Error())
		default:
			r.emit(st, ls.Role, "integrate", "integrat")
		}
	}
}

// check executa les comprovacions del contracte a la integració.
func (r *Runner) check(ctx context.Context, st *State) {
	st.Checks = nil
	for _, c := range st.Contract.Checks {
		ok, out := runCheck(ctx, st.Integrate, c, r.Opts.CheckTimeout)
		st.Checks = append(st.Checks, CheckResult{Command: c, OK: ok, Output: out})
		r.emit(st, "integrador", "check", fmt.Sprintf("%s → %s", c, map[bool]string{true: "passa", false: "falla"}[ok]))
	}
}

type verdict struct {
	Approved *bool  `json:"approved"`
	Feedback string `json:"feedback"`
}

// review: cada canvi de la volta el revisa un altre rol, sobre el diff.
func (r *Runner) review(ctx context.Context, st *State) {
	if len(st.Lots) < 2 {
		return
	}
	for i := range st.Lots {
		ls := &st.Lots[i]
		if ls.Status == LotWaiting || ls.Summary == "" {
			continue
		}
		diff := diffSince(ls.Path, st.Base, 14000)
		if strings.TrimSpace(diff) == "" {
			continue
		}
		reviewer := st.Lots[(i+1)%len(st.Lots)].Role
		lot, _ := st.Contract.Lot(ls.Role)
		rev, _ := st.Contract.Lot(reviewer)
		raw, err := r.Brain.Ask(ctx, "You are the lead of the "+reviewer+" role reviewing another role's change. "+rev.Prompt+" Reply with JSON only.",
			st.Contract.Summary()+"\nTHE "+ls.Role+" LOT HAD TO: "+lot.Task+"\nITS SUMMARY: "+clip(stripTags(ls.Summary), 1500)+"\n\nDIFF:\n"+diff+
				"\n\nReview the actual diff from your role's point of view (correctness, your concerns as "+reviewer+", the interfaces). approved=false only for a concrete defect that must be fixed; feedback lists each defect and how to fix it.\n"+`JSON: {"approved": true|false, "feedback": "…"}`)
		if err != nil {
			r.emit(st, reviewer, "review", "no s'ha pogut revisar "+ls.Role+": "+err.Error())
			continue
		}
		var v verdict
		if obj := jsonObjRe.FindString(raw); obj == "" || json.Unmarshal([]byte(obj), &v) != nil || v.Approved == nil {
			r.emit(st, reviewer, "review", "veredicte il·legible sobre "+ls.Role)
			continue
		}
		if *v.Approved {
			r.emit(st, reviewer, "review", "aprova "+ls.Role)
			continue
		}
		r.mu.Lock()
		ls.Open = append(ls.Open, "review by "+reviewer+": "+clip(v.Feedback, 1200))
		r.mu.Unlock()
		r.emit(st, reviewer, "review", "demana canvis a "+ls.Role+": "+v.Feedback)
	}
}

type judgement struct {
	Met  []int `json:"met"`
	Open []struct {
		Criterion int    `json:"criterion"`
		Role      string `json:"role"`
		What      string `json:"what"`
	} `json:"open"`
}

// judge decideix si l'objectiu està complert. Continuar és una regla: no
// s'acaba mentre una comprovació falli, una revisió demani canvis o el
// jutge vegi un criteri obert.
func (r *Runner) judge(ctx context.Context, st *State) (bool, error) {
	prompt, checksOK, pending := judgePrompt(st)
	raw, err := r.Brain.Ask(ctx, "You are the integrator of a software team. You judge whether the goal is met. Reply with JSON only.", prompt)
	if err != nil {
		return false, err
	}
	var j judgement
	obj := jsonObjRe.FindString(raw)
	if obj == "" || json.Unmarshal([]byte(obj), &j) != nil {
		return false, errors.New("judici il·legible")
	}
	if applyJudgement(st, j) {
		pending = true
	}
	allMet := len(st.Met) == len(st.Contract.Criteria)
	r.emit(st, "integrador", "judge", fmt.Sprintf("criteris complerts %d/%d; comprovacions %s", len(st.Met), len(st.Contract.Criteria), map[bool]string{true: "bé", false: "fallen"}[checksOK]))
	if !checksOK {
		// Una comprovació que falla és feina oberta encara que el jutge no ho digui.
		reopenForFailedChecks(st)
	}
	return allMet && checksOK && !pending, nil
}

// judgePrompt escriu l'evidència per al jutge i diu si les comprovacions
// passen i si algun lot té feina oberta o espera una persona.
func judgePrompt(st *State) (prompt string, checksOK, pending bool) {
	var b strings.Builder
	b.WriteString(st.Contract.Summary())
	b.WriteString("\nCHECK RESULTS:\n")
	checksOK = true
	for _, c := range st.Checks {
		checksOK = checksOK && c.OK
		fmt.Fprintf(&b, "- %s: %v\n%s\n", c.Command, c.OK, clip(c.Output, 1500))
	}
	b.WriteString("\nLOTS:\n")
	pending = false
	for _, l := range st.Lots {
		fmt.Fprintf(&b, "- %s [%s]: %s\n", l.Role, l.Status, clip(stripTags(l.Summary), 800))
		if len(l.Open) > 0 {
			pending = true
			fmt.Fprintf(&b, "  open: %s\n", strings.Join(l.Open, " | "))
		}
		if l.Status == LotWaiting {
			pending = true
		}
	}
	b.WriteString("\nINTEGRATED DIFF:\n" + diffSince(st.Integrate, st.Base, 12000))
	b.WriteString("\n\nFor each acceptance criterion decide if the integrated work meets it, from the evidence above (not from the summaries' claims). For each criterion not met, say which role must do what.\n" +
		`JSON: {"met":[criterion numbers starting at 1],"open":[{"criterion":N,"role":"…","what":"…"}]}`)
	return b.String(), checksOK, pending
}

// applyJudgement apunta els criteris complerts, reparteix als lots el que
// queda obert i deixa llestos els lots sense res obert. Diu si ha repartit
// alguna feina.
func applyJudgement(st *State, j judgement) (pending bool) {
	st.Met = nil
	for _, n := range j.Met {
		if n >= 1 && n <= len(st.Contract.Criteria) {
			st.Met = append(st.Met, n-1)
		}
	}
	for _, o := range j.Open {
		role := Slug(o.Role)
		ls := st.lot(role)
		if ls == nil && len(st.Lots) > 0 {
			ls = &st.Lots[0]
		}
		if ls == nil || strings.TrimSpace(o.What) == "" {
			continue
		}
		what := strings.TrimSpace(o.What)
		if o.Criterion >= 1 && o.Criterion <= len(st.Contract.Criteria) {
			what = fmt.Sprintf("criterion %d (%s): %s", o.Criterion, st.Contract.Criteria[o.Criterion-1], what)
		}
		ls.Open = append(ls.Open, what)
		if ls.Status == LotReady {
			ls.Status = LotIdle
		}
		pending = true
	}
	markReadyLots(st)
	return pending
}

// markReadyLots: els lots sense res obert queden llestos.
func markReadyLots(st *State) {
	for i := range st.Lots {
		if len(st.Lots[i].Open) == 0 && st.Lots[i].Status == LotIdle && st.Lots[i].Rounds > 0 {
			st.Lots[i].Status = LotReady
		}
	}
}

// reopenForFailedChecks dona com a feina oberta de cada lot llest o aturat
// les comprovacions que fallen.
func reopenForFailedChecks(st *State) {
	for i := range st.Lots {
		if st.Lots[i].Status == LotReady || st.Lots[i].Status == LotIdle {
			for _, c := range st.Checks {
				if !c.OK {
					st.Lots[i].Open = appendOnce(st.Lots[i].Open, "the integrator check `"+c.Command+"` fails; fix what belongs to your zone:\n"+clip(c.Output, 800))
				}
			}
			st.Lots[i].Status = LotIdle
		}
	}
}

func appendOnce(xs []string, x string) []string {
	for _, y := range xs {
		if y == x {
			return xs
		}
	}
	return append(xs, x)
}
