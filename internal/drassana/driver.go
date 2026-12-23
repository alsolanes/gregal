package drassana

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"gregal/internal/backlog"
)

// Les dependències del món. Totes són interfícies perquè la màquina
// d'estats es provi sencera sense xarxa, sense gh i sense model (driver_test).

// Git és el que el conductor fa amb git. Mai força, mai push a la base.
type Git interface {
	// EnsureBase crea la branca d'integració al remot des de `from` si no
	// hi és (un push d'una branca nova, mai sobre una que existeix).
	EnsureBase(ctx context.Context, root, base, from string) error
	// Fetch porta origin/<base> i en torna el commit.
	Fetch(ctx context.Context, root, base string) (string, error)
	// Worktree crea (o reprèn) .gregal/worktrees/<name>: amb detached, sense
	// branca i situat a sha; si no, a la branca gregal/<name> creada des de sha.
	Worktree(ctx context.Context, root, name, sha string, detached bool) (dir, branch string, err error)
	RemoveWorktree(ctx context.Context, root, name string) error
	// Diff és tot el que ha canviat des de baseSHA: commits, canvis sense
	// desar i fitxers nous.
	Diff(ctx context.Context, dir, baseSHA string) (DiffInfo, error)
	CommitAll(ctx context.Context, dir, msg string) (bool, error)
	Head(ctx context.Context, dir string) (string, error)
	Push(ctx context.Context, dir, branch string) error
	// MergeBase fusiona origin/<base> a la branca de la peça (sense
	// rebase: res de reescriure la història publicada). clean=false vol
	// dir conflictes, i la fusió s'avorta. sha és el commit de la base que
	// s'hi ha fusionat: el diff de la peça es compta des d'aquí en endavant.
	MergeBase(ctx context.Context, dir, base string) (clean bool, sha string, err error)
}

// DiffInfo resumeix un diff.
type DiffInfo struct {
	Files   []string `json:"files"`
	Added   int      `json:"added"`
	Deleted int      `json:"deleted"`
}

// Issue és una issue de GitHub.
type Issue struct {
	Number int      `json:"number"`
	Title  string   `json:"title"`
	Body   string   `json:"body"`
	Labels []string `json:"labels"`
}

// PR és una pull request.
type PR struct {
	Number     int    `json:"number"`
	URL        string `json:"url"`
	State      string `json:"state"`     // OPEN, MERGED, CLOSED
	HeadSHA    string `json:"head_sha"`  // headRefOid
	Mergeable  string `json:"mergeable"` // MERGEABLE, CONFLICTING, UNKNOWN
	MergeState string `json:"merge_state,omitempty"`
}

// CICheck és un check de la PR. Bucket és el de `gh pr checks`:
// pass, fail, pending, skipping o cancel.
type CICheck struct {
	Name   string `json:"name"`
	Bucket string `json:"bucket"`
	Link   string `json:"link,omitempty"`
}

// GitHub és el que el conductor fa amb gh.
type GitHub interface {
	EnsureLabels(ctx context.Context, root string) error
	Issues(ctx context.Context, root, label string) ([]Issue, error)
	CreateIssue(ctx context.Context, root, title, body string, labels []string) (int, error)
	Label(ctx context.Context, root string, n int, add, remove []string) error
	Comment(ctx context.Context, root string, n int, body string) error
	CloseIssue(ctx context.Context, root string, n int, comment string) error
	FindPR(ctx context.Context, root, branch string) (PR, bool, error)
	CreatePR(ctx context.Context, root, branch, base, title, body string) (PR, error)
	PR(ctx context.Context, root string, n int) (PR, error)
	Checks(ctx context.Context, root string, n int) ([]CICheck, error)
	FailedLogs(ctx context.Context, root string, checks []CICheck) string
	Merge(ctx context.Context, root string, n int, method string, admin bool, sha string) error
}

// Worker és el model que treballa (implementa o arregla).
type Worker interface {
	Work(ctx context.Context, dir, task string) (WorkResult, error)
}

// WorkResult és el que torna una tirada del worker.
type WorkResult struct {
	Answer     string `json:"answer"`
	Steps      int    `json:"steps"`
	NoProgress bool   `json:"no_progress,omitempty"`
}

// Reviewer revisa la tasca del backlog (que és a in_review) amb les
// comprovacions que el conductor ja ha corregut.
type Reviewer interface {
	Review(ctx context.Context, root string, item int, checks []CheckResult) (backlog.Item, error)
}

// Scout proposa peces noves llegint el repo (només lectura).
type Scout interface {
	Propose(ctx context.Context, dir, prompt string) (string, error)
}

// Checker corre una comanda de shell en un directori.
type Checker interface {
	Run(ctx context.Context, dir, command string) CheckResult
}

// Etiquetes de les issues: la cua de feina viu a GitHub.
const (
	LabelProposed   = "drassana:proposed"
	LabelReady      = "drassana:ready"
	LabelInProgress = "drassana:in-progress"
	LabelDone       = "drassana:done"
	LabelBlocked    = "drassana:blocked"
	LabelScout      = "drassana:scout"
)

// Labels són totes les etiquetes, amb color i descripció.
var Labels = [][3]string{
	{LabelProposed, "c5def5", "Drassana: proposed work"},
	{LabelReady, "0e8a16", "Drassana: ready to be worked on"},
	{LabelInProgress, "fbca04", "Drassana: being worked on"},
	{LabelDone, "5319e7", "Drassana: merged into the integration branch"},
	{LabelBlocked, "d93f0b", "Drassana: blocked, needs a person"},
	{LabelScout, "bfdadc", "Drassana: found by the scout"},
}

// Límits fixos d'intents per peça.
const (
	MaxImplement    = 2
	MaxFix          = 4
	MaxReviewNotMet = 2
	MaxBlockedInRow = 3
	MaxErrors       = 8
)

// Options són els límits i les regles d'un recorregut.
type Options struct {
	Checks       []string
	Tolerate     []string
	Issues       bool
	MergeMethod  string // rebase|squash|merge
	MergeAdmin   bool
	ReleaseBump  string
	ReleaseAfter []string
	MaxDiffLines int
	Protected    []string
	CITimeout    time.Duration
	CIPoll       time.Duration
	CINoneGrace  time.Duration
	IdleWait     time.Duration
	SyncEvery    time.Duration
	ScoutEnabled bool
	ScoutPerDay  int
	ScoutEvery   time.Duration
}

// WithDefaults omple el que no s'ha dit.
func (o Options) WithDefaults() Options {
	if o.MergeMethod == "" {
		o.MergeMethod = "rebase"
	}
	if o.MaxDiffLines <= 0 {
		o.MaxDiffLines = 800
	}
	if o.Protected == nil {
		o.Protected = []string{"config.yaml", ".github/workflows/*"}
	}
	if o.CITimeout <= 0 {
		o.CITimeout = time.Hour
	}
	if o.CIPoll <= 0 {
		o.CIPoll = time.Minute
	}
	if o.CINoneGrace <= 0 {
		o.CINoneGrace = 2 * time.Minute
	}
	if o.IdleWait <= 0 {
		o.IdleWait = 30 * time.Minute
	}
	if o.SyncEvery <= 0 {
		o.SyncEvery = 5 * time.Minute
	}
	if o.ScoutPerDay <= 0 {
		o.ScoutPerDay = 5
	}
	if o.ScoutEvery <= 0 {
		o.ScoutEvery = 6 * time.Hour
	}
	return o
}

// Driver és el conductor d'un projecte.
type Driver struct {
	Dir      string // on viu l'estat (StateDir)
	Opts     Options
	Git      Git
	GH       GitHub
	Worker   Worker
	Reviewer Reviewer
	Scout    Scout
	Checks   Checker
	// Forge és el nom de la forja (github, gitea) per mostrar-lo.
	Forge string
	// Notify avisa la persona (bloquejos, esperes, releases). Pot ser nil.
	Notify func(kind, text string)
	Now    func() time.Time

	st *State

	ctrl    sync.Mutex
	running bool
	queue   []func(*State) error
	cancel  context.CancelFunc
	// wake desperta el bucle quan la persona hi fa alguna cosa: si no,
	// una acció en espera (IdleWait, 30 min) no s'aplicava fins a la volta.
	wake     chan struct{}
	snapMu   sync.Mutex
	snap     []byte
	lastNote string
}

func (d *Driver) now() time.Time {
	if d.Now != nil {
		return d.Now()
	}
	return time.Now()
}

// ErrBusy vol dir que ja hi ha un recorregut viu al projecte.
var ErrBusy = errors.New("a drassana run is already open in this project: stop it first")

// Start comença un recorregut nou amb el pla. Si n'hi ha un de viu, error.
func (d *Driver) Start(root string, plan Plan, dryRun bool) error {
	if d.otherDriver() {
		return ErrBusy
	}
	if old, err := Load(d.Dir); err == nil && old.Status != StatusStopped && hasOpen(old) {
		return ErrBusy
	}
	now := d.now()
	st := &State{
		Version: 1, Root: root, Base: plan.Base, BaseFrom: plan.From, PlanTitle: plan.Title,
		DryRun: dryRun, Status: StatusRunning, Current: -1, Started: now, Updated: now,
		RunID: strconv.FormatInt(now.Unix(), 36),
	}
	if dryRun {
		// Un assaig no toca el remot: treballa des de la base d'origen.
		st.Base = st.BaseFrom
	}
	for _, pc := range plan.Pieces {
		st.Pieces = append(st.Pieces, &PieceState{Piece: pc, Phase: PhaseQueued})
	}
	swap := func(*State) error {
		d.st = st
		d.log(nil, "", fmt.Sprintf("started plan «%s»: %d pieces, base %s (from %s)%s", plan.Title, len(plan.Pieces), st.Base, st.BaseFrom, map[bool]string{true: ", dry run (nothing is pushed)"}[dryRun]))
		return nil
	}
	// Amb el bucle viu (esperant feina), l'estat nou entra entre dos passos:
	// canviar-lo per sota del bucle era una cursa i, en espera, el pla nou no
	// començava fins al cap de mitja hora.
	d.ctrl.Lock()
	if d.running {
		d.queue = append(d.queue, swap)
		d.ctrl.Unlock()
		d.wakeUp()
		return nil
	}
	d.ctrl.Unlock()
	_ = swap(nil)
	return d.save()
}

// otherDriver diu si un ALTRE procés (el servidor o un `gregal drassana
// run`) condueix ara aquest recorregut: tocar-ne l'estat des d'aquí el
// trepitjaria, i l'altre el tornaria a desar per sobre.
func (d *Driver) otherDriver() bool {
	if !Alive(d.Dir) {
		return false
	}
	raw, err := os.ReadFile(filepath.Join(d.Dir, heartbeatFile))
	return err != nil || strings.TrimSpace(string(raw)) != strconv.Itoa(os.Getpid())
}

func hasOpen(s *State) bool {
	for _, p := range s.Pieces {
		if p.Open() {
			return true
		}
	}
	return false
}

// Resume carrega l'estat desat (en arrencar el servidor, p. ex.).
func (d *Driver) Load() error {
	st, err := Load(d.Dir)
	if err != nil {
		return err
	}
	d.st = st
	d.updateSnap()
	return nil
}

// Snapshot és una còpia de l'estat per mostrar-la (no bloqueja el pas).
func (d *Driver) Snapshot() *State {
	d.snapMu.Lock()
	raw := d.snap
	d.snapMu.Unlock()
	if raw == nil {
		st, err := Load(d.Dir)
		if err != nil {
			return nil
		}
		return st
	}
	var s State
	_ = json.Unmarshal(raw, &s)
	return &s
}

// Running diu si el bucle és viu.
func (d *Driver) Running() bool {
	d.ctrl.Lock()
	defer d.ctrl.Unlock()
	return d.running
}

// Control aplica una acció de la persona. Amb el bucle viu, entre dos
// passos (mai a mitja fase); si no, ara mateix.
func (d *Driver) Control(fn func(*State) error) error {
	d.ctrl.Lock()
	if d.running {
		d.queue = append(d.queue, fn)
		d.ctrl.Unlock()
		d.wakeUp()
		return nil
	}
	d.ctrl.Unlock()
	if d.otherDriver() {
		return ErrBusy
	}
	if d.st == nil {
		if err := d.Load(); err != nil {
			return err
		}
	}
	if err := fn(d.st); err != nil {
		return err
	}
	return d.save()
}

// Stop atura ara: talla el pas en curs i deixa l'estat «stopped».
func (d *Driver) Stop(reason string) error {
	err := d.Control(func(s *State) error {
		s.Status, s.Reason = StatusStopped, reason
		d.log(nil, "", "stopped: "+reason)
		return nil
	})
	d.Cancel()
	return err
}

// Cancel talla el bucle ara sense tocar l'estat: és el tancament del
// servidor, i en tornar a arrencar el recorregut es reprèn.
func (d *Driver) Cancel() {
	d.ctrl.Lock()
	if d.cancel != nil {
		d.cancel()
	}
	d.ctrl.Unlock()
}

func (d *Driver) wakeUp() {
	d.ctrl.Lock()
	w := d.wake
	d.ctrl.Unlock()
	if w == nil {
		return
	}
	select {
	case w <- struct{}{}:
	default:
	}
}

// Pause atura en acabar el pas en curs.
func (d *Driver) Pause(reason string) error {
	return d.Control(func(s *State) error {
		if s.Status == StatusRunning || s.Status == StatusWaiting {
			s.Status, s.Reason = StatusPaused, reason
			d.log(nil, "", "paused: "+reason)
		}
		return nil
	})
}

// Resume torna a posar en marxa un recorregut aturat o en espera.
func (d *Driver) Resume() error {
	return d.Control(func(s *State) error {
		s.Status, s.Reason, s.BlockedInRow, s.Errors = StatusRunning, "", 0, 0
		d.log(nil, "", "resumed")
		return nil
	})
}

// Answer desbloqueja una peça amb una nota de la persona.
func (d *Driver) Answer(key, note string) error {
	return d.Control(func(s *State) error {
		p := s.Find(key)
		if p == nil {
			return fmt.Errorf("unknown piece %s", key)
		}
		if p.Phase != PhaseBlocked {
			return fmt.Errorf("piece %s is not blocked (it is %s)", key, p.Phase)
		}
		p.Note = strings.TrimSpace(note)
		p.Attempts, p.Blocked, p.Fix, p.FixFrom = nil, "", "", ""
		p.Phase = PhaseQueued
		if s.Status == StatusWaiting {
			s.Status, s.Reason = StatusRunning, ""
		}
		s.BlockedInRow = 0
		d.log(p, "", "answered by the person: "+oneLine(p.Note, 300))
		return nil
	})
}

// Skip treu una peça de la feina.
func (d *Driver) Skip(key string) error {
	return d.Control(func(s *State) error {
		p := s.Find(key)
		if p == nil {
			return fmt.Errorf("unknown piece %s", key)
		}
		if !p.Open() && p.Phase != PhaseBlocked {
			return fmt.Errorf("piece %s is already %s", key, p.Phase)
		}
		if cur := s.Cur(); cur == p {
			s.Current = -1
		}
		p.Phase = PhaseSkipped
		if p.Item > 0 {
			if st, err := backlog.Open(s.Root); err == nil {
				_, _ = st.Move(p.Item, backlog.StatusDropped, "skipped by the person in Drassana", "drassana")
			}
		}
		d.log(p, "", "skipped by the person")
		return nil
	})
}

// ForgeName és la forja on viuen les issues i les PRs.
func (d *Driver) ForgeName() string {
	if d.Forge == "" {
		return "github"
	}
	return d.Forge
}

// OpenIssues són les issues obertes del repo (totes, per al selector).
func (d *Driver) OpenIssues(ctx context.Context, root string) ([]Issue, error) {
	if d.GH == nil {
		return nil, errors.New("no forge configured")
	}
	return d.GH.Issues(ctx, root, "")
}

// Attack posa una issue a la cua: l'etiqueta «ready» és tot el que cal, i
// la propera sincronització (que es força) la recull.
func (d *Driver) Attack(ctx context.Context, root string, n int) error {
	if d.GH == nil {
		return errors.New("no forge configured")
	}
	if err := d.GH.EnsureLabels(ctx, root); err != nil {
		return err
	}
	if err := d.GH.Label(ctx, root, n, []string{LabelReady}, []string{LabelProposed, LabelBlocked}); err != nil {
		return err
	}
	return ignoreNoState(d.Control(func(s *State) error {
		s.LastSync = time.Time{}
		if s.Status == StatusWaiting {
			s.Status, s.Reason = StatusRunning, ""
		}
		d.log(nil, "", fmt.Sprintf("issue #%d chosen in the panel", n))
		return nil
	}))
}

// Sense recorregut encara (o amb un altre procés que el condueix i que la
// sincronització portarà), l'etiqueta ja és tot el que calia.
func ignoreNoState(err error) error {
	if errors.Is(err, ErrNoState) || errors.Is(err, ErrBusy) {
		return nil
	}
	return err
}

// Dismiss treu una issue de la cua (i la peça, si encara no s'ha començat).
func (d *Driver) Dismiss(ctx context.Context, root string, n int) error {
	if d.GH == nil {
		return errors.New("no forge configured")
	}
	if err := d.GH.Label(ctx, root, n, nil, []string{LabelReady, LabelProposed}); err != nil {
		return err
	}
	return ignoreNoState(d.Control(func(s *State) error {
		if p := s.FindIssue(n); p != nil && (p.Phase == PhaseQueued || p.Phase == PhaseBlocked) {
			p.Phase = PhaseSkipped
		}
		d.log(nil, "", fmt.Sprintf("issue #%d dismissed in the panel", n))
		return nil
	}))
}

// Run és el bucle: un pas darrere l'altre fins que el recorregut s'atura o
// el context es cancel·la. Un context cancel·lat (el servidor es tanca)
// deixa l'estat «running» a disc: en tornar a arrencar es reprèn.
func (d *Driver) Run(ctx context.Context) error {
	if d.st == nil {
		// Avoid opening the state file while a live driver replaces it on Windows.
		if Alive(d.Dir) {
			return ErrBusy
		}
		if err := d.Load(); err != nil {
			return err
		}
	}
	ctx, cancel := context.WithCancel(ctx)
	if !d.claim(cancel) {
		cancel()
		return ErrBusy
	}
	stopBeat := heartbeat(ctx, d.Dir)
	defer stopBeat()
	defer func() {
		d.ctrl.Lock()
		d.running, d.cancel = false, nil
		q := d.queue
		d.queue = nil
		d.ctrl.Unlock()
		for _, fn := range q {
			_ = fn(d.st)
		}
		_ = d.save()
		cancel()
	}()
	d.Opts = d.Opts.WithDefaults()
	for {
		d.applyQueue()
		if ctx.Err() != nil {
			return nil
		}
		switch d.st.Status {
		case StatusRunning:
			d.sleep(ctx, d.runStep(ctx))
		case StatusWaiting:
			d.sleep(ctx, d.Opts.IdleWait)
			d.applyQueue()
			if d.st.Status == StatusWaiting && ctx.Err() == nil {
				d.st.Status = StatusRunning // torna a mirar si hi ha feina nova
				_ = d.save()
			}
		default:
			return nil
		}
	}
}

// claim marca el conductor com a actiu si ningú no el condueix ja, ni aquest
// procés ni un altre (el servidor o un `gregal drassana run`): dos conductors
// sobre el mateix estat es trepitjarien.
func (d *Driver) claim(cancel context.CancelFunc) bool {
	d.ctrl.Lock()
	defer d.ctrl.Unlock()
	if d.running || Alive(d.Dir) {
		return false
	}
	d.running, d.cancel = true, cancel
	if d.wake == nil {
		d.wake = make(chan struct{}, 1)
	}
	return true
}

// RunWhenFree és Run per reprendre en arrencar: el batec que un procés
// mort (un reinici, una fallada) ha deixat a disc encara sembla viu una
// estona, i Run el refusaria. Espera que caduqui i ho torna a provar; si
// el batec continua viu és que un altre procés condueix de debò, i ErrBusy.
func (d *Driver) RunWhenFree(ctx context.Context) error {
	limit := time.Now().Add(4 * heartbeatEvery)
	for {
		err := d.Run(ctx)
		if !errors.Is(err, ErrBusy) || d.Running() || time.Now().After(limit) || ctx.Err() != nil {
			return err
		}
		sleep(ctx, heartbeatEvery/2)
	}
}

// runStep fa un pas i torna quant cal esperar. Els errors seguits allarguen
// l'espera i, si n'hi ha massa, aturen el recorregut.
func (d *Driver) runStep(ctx context.Context) time.Duration {
	wait, err := d.Step(ctx)
	if err == nil {
		if d.st.Errors > 0 {
			d.st.Errors = 0
			_ = d.save()
		}
		return wait
	}
	if ctx.Err() != nil {
		return 0
	}
	d.st.Errors++
	d.log(d.st.Cur(), phaseOf(d.st.Cur()), "error: "+oneLine(err.Error(), 400))
	if d.st.Errors >= MaxErrors {
		d.pauseRun(fmt.Sprintf("%d errors in a row, the last one: %s", d.st.Errors, oneLine(err.Error(), 200)))
	}
	_ = d.save()
	return backoff(d.st.Errors)
}

func (d *Driver) applyQueue() {
	d.ctrl.Lock()
	q := d.queue
	d.queue = nil
	d.ctrl.Unlock()
	for _, fn := range q {
		_ = fn(d.st)
	}
	if len(q) > 0 {
		_ = d.save()
	}
}

// heartbeatFile és el batec del procés que condueix el recorregut.
const heartbeatFile = "heartbeat"

// heartbeatEvery és cada quant es renova; Alive el dona per viu fins a 3 vegades això.
var heartbeatEvery = 30 * time.Second

// Alive diu si algun procés condueix ara aquest recorregut.
func Alive(dir string) bool {
	fi, err := os.Stat(filepath.Join(dir, heartbeatFile))
	return err == nil && time.Since(fi.ModTime()) < 3*heartbeatEvery
}

func heartbeat(ctx context.Context, dir string) func() {
	f := filepath.Join(dir, heartbeatFile)
	_ = os.MkdirAll(dir, 0o755)
	beat := func() { _ = os.WriteFile(f, []byte(fmt.Sprint(os.Getpid())), 0o644) }
	beat()
	done := make(chan struct{})
	go func() {
		t := time.NewTicker(heartbeatEvery)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-ctx.Done():
				return
			case <-t.C:
				beat()
			}
		}
	}()
	return func() {
		close(done)
		_ = os.Remove(f)
	}
}

func backoff(n int) time.Duration {
	w := 30 * time.Second
	for i := 1; i < n && w < 30*time.Minute; i++ {
		w *= 2
	}
	if w > 30*time.Minute {
		w = 30 * time.Minute
	}
	return w
}

func sleep(ctx context.Context, d time.Duration) {
	if d <= 0 {
		return
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	}
}

// sleep del bucle: també s'acaba quan la persona hi fa alguna cosa.
func (d *Driver) sleep(ctx context.Context, dur time.Duration) {
	if dur <= 0 {
		return
	}
	d.ctrl.Lock()
	w := d.wake
	d.ctrl.Unlock()
	t := time.NewTimer(dur)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	case <-w:
	}
}

func phaseOf(p *PieceState) string {
	if p == nil {
		return ""
	}
	return p.Phase
}

// Step fa una transició. Torna quant cal esperar abans de la següent.
func (d *Driver) Step(ctx context.Context) (time.Duration, error) {
	if d.st == nil {
		return 0, ErrNoState
	}
	d.Opts = d.Opts.WithDefaults()
	cur := d.st.Cur()
	if cur == nil {
		return d.pick(ctx)
	}
	switch cur.Phase {
	case PhaseQueued, PhaseStart:
		return d.start(ctx, cur)
	case PhaseBranch:
		return d.branch(ctx, cur)
	case PhaseImplement:
		return d.implement(ctx, cur)
	case PhaseBump:
		return d.bump(ctx, cur)
	case PhaseCheck:
		return d.check(ctx, cur)
	case PhaseFix:
		return d.fix(ctx, cur)
	case PhaseReview:
		return d.review(ctx, cur)
	case PhasePR:
		return d.pr(ctx, cur)
	case PhaseCI:
		return d.ci(ctx, cur)
	case PhaseMerge:
		return d.merge(ctx, cur)
	case PhaseAfter:
		return d.after(ctx, cur)
	default:
		d.st.Current = -1
		return 0, d.save()
	}
}

// --- transicions ---

func (d *Driver) usesGitHub() bool { return d.GH != nil && !d.st.DryRun }

func (d *Driver) pick(ctx context.Context) (time.Duration, error) {
	st := d.st
	if d.usesGitHub() && d.Opts.Issues && d.now().Sub(st.LastSync) >= d.Opts.SyncEvery {
		if err := d.syncIssues(ctx); err != nil {
			return 0, err
		}
	}
	if i := d.next(); i >= 0 {
		st.Current = i
		p := st.Pieces[i]
		p.Phase, p.Started = PhaseStart, d.now()
		d.log(p, PhaseStart, "picked: "+p.Piece.Title)
		return 0, d.save()
	}
	if d.scoutDue() {
		n, err := d.scout(ctx)
		if err != nil {
			return 0, err
		}
		if n > 0 {
			return 0, nil
		}
	}
	reason := "nothing left to do: the plan is finished; new ready issues or the scout will bring more"
	var blocked []string
	for _, p := range st.Pieces {
		if p.Phase == PhaseBlocked {
			blocked = append(blocked, p.Piece.Key+": "+oneLine(p.Blocked, 120))
		}
	}
	if len(blocked) > 0 {
		reason = "everything left is blocked and needs you: " + strings.Join(blocked, "; ")
	} else if hasOpen(st) {
		reason = "the pieces left wait on blocked or skipped dependencies"
	}
	st.Status, st.Reason = StatusWaiting, reason
	if reason != d.lastNote {
		d.lastNote = reason
		d.notify("waiting", reason)
		d.log(nil, "", "waiting: "+reason)
	}
	return 0, d.save()
}

// next és la primera peça a la cua amb les dependències fetes.
func (d *Driver) next() int {
	for i, p := range d.st.Pieces {
		if p.Phase != PhaseQueued && p.Phase != PhaseStart {
			continue
		}
		ok := true
		for _, dep := range p.Piece.DependsOn {
			if q := d.st.Find(dep); q == nil || q.Phase != PhaseDone {
				ok = false
				break
			}
		}
		if ok {
			return i
		}
	}
	return -1
}

func (d *Driver) syncIssues(ctx context.Context) error {
	st := d.st
	if err := d.GH.EnsureLabels(ctx, st.Root); err != nil {
		return err
	}
	issues, err := d.GH.Issues(ctx, st.Root, LabelReady)
	if err != nil {
		return err
	}
	for _, is := range issues {
		if p := st.FindIssue(is.Number); p != nil {
			if p.Phase == PhaseBlocked {
				// La persona l'ha tornada a marcar «ready» a GitHub.
				p.Phase, p.Attempts, p.Blocked = PhaseQueued, nil, ""
				d.log(p, "", fmt.Sprintf("issue #%d marked ready again: back in the queue", is.Number))
			}
			continue
		}
		pc, err := PieceFromIssue(is.Number, is.Title, is.Body)
		if err != nil {
			_ = d.GH.Comment(ctx, st.Root, is.Number, "Drassana cannot work on this issue yet: "+err.Error())
			_ = d.GH.Label(ctx, st.Root, is.Number, []string{LabelBlocked}, []string{LabelReady})
			d.log(nil, "", fmt.Sprintf("issue #%d refused: %v", is.Number, err))
			continue
		}
		st.Pieces = append(st.Pieces, &PieceState{Piece: pc, Issue: is.Number, Phase: PhaseQueued})
		d.log(st.Pieces[len(st.Pieces)-1], "", fmt.Sprintf("issue #%d added to the queue", is.Number))
	}
	st.LastSync = d.now()
	return d.save()
}

func (d *Driver) scoutDue() bool {
	if !d.Opts.ScoutEnabled || d.Scout == nil {
		return false
	}
	day := d.now().Format("2006-01-02")
	if d.st.Scout.Day != day {
		d.st.Scout.Day, d.st.Scout.Count = day, 0
	}
	return d.st.Scout.Count < d.Opts.ScoutPerDay && d.now().Sub(d.st.Scout.Last) >= d.Opts.ScoutEvery
}

func (d *Driver) scout(ctx context.Context) (int, error) {
	st := d.st
	st.Scout.Last = d.now()
	sha, err := d.Git.Fetch(ctx, st.Root, st.Base)
	if err != nil {
		return 0, err
	}
	dir, _, err := d.Git.Worktree(ctx, st.Root, "drassana-scout", sha, true)
	if err != nil {
		return 0, err
	}
	room := d.Opts.ScoutPerDay - st.Scout.Count
	d.log(nil, "scout", fmt.Sprintf("looking for problems at %s (up to %d)", short(sha), room))
	_ = d.save()
	out, err := d.Scout.Propose(ctx, dir, scoutPrompt(st, room, d.Opts.Checks))
	if err != nil {
		return 0, err
	}
	good, bad := ParsePieces(out)
	for _, b := range bad {
		d.log(nil, "scout", "proposal refused: "+oneLine(b, 200))
	}
	added := 0
	for _, pc := range good {
		if added >= room {
			break
		}
		if d.known(pc.Title) {
			d.log(nil, "scout", "already known: "+pc.Title)
			continue
		}
		pc.DependsOn, pc.Release = nil, nil
		p := &PieceState{Piece: pc, Phase: PhaseQueued}
		if d.usesGitHub() && d.Opts.Issues {
			n, err := d.GH.CreateIssue(ctx, st.Root, pc.Title, issueBody(p), []string{LabelReady, LabelScout})
			if err != nil {
				return added, err
			}
			p.Issue = n
			p.Piece.Key = fmt.Sprintf("I%d", n)
		} else {
			p.Piece.Key = fmt.Sprintf("S%d", len(st.Pieces)+1)
		}
		st.Pieces = append(st.Pieces, p)
		st.Scout.Count++
		added++
		d.log(p, "scout", "proposed: "+pc.Title)
	}
	if added == 0 {
		d.log(nil, "scout", "nothing new and solid found")
	}
	return added, d.save()
}

var reNoAlnum = regexp.MustCompile(`[^a-z0-9]+`)

func (d *Driver) known(title string) bool {
	n := reNoAlnum.ReplaceAllString(strings.ToLower(title), "")
	for _, p := range d.st.Pieces {
		if reNoAlnum.ReplaceAllString(strings.ToLower(p.Piece.Title), "") == n {
			return true
		}
	}
	return false
}

func (d *Driver) start(ctx context.Context, p *PieceState) (time.Duration, error) {
	st := d.st
	if p.Kind == KindRelease {
		return d.to(p, PhaseBranch, "release "+p.Piece.Release.Version)
	}
	bl, err := backlog.Open(st.Root)
	if err != nil {
		return 0, err
	}
	if why := d.startItem(bl, p); why != "" {
		return d.block(ctx, p, why)
	}
	if d.usesGitHub() && d.Opts.Issues {
		if err := d.startIssue(ctx, p); err != nil {
			return 0, err
		}
	}
	return d.to(p, PhaseBranch, fmt.Sprintf("backlog #%d in progress", p.Item))
}

// startItem crea l'element del backlog (si cal) i el posa en curs. Torna el
// motiu per bloquejar la peça si el backlog no ho accepta.
func (d *Driver) startItem(bl *backlog.Store, p *PieceState) string {
	if p.Item == 0 {
		typ := p.Piece.Type
		if typ == "" {
			typ = backlog.TypeTask
		}
		it := backlog.Item{Type: typ, Title: p.Piece.Title, Why: p.Piece.Why, Size: p.Piece.Size, OutOfScope: p.Piece.OutOfScope}
		for _, c := range p.Piece.Criteria {
			it.Criteria = append(it.Criteria, backlog.Criterion{Text: c})
		}
		it, err := bl.Create(it, "drassana")
		if err != nil {
			return "cannot create the backlog item: " + err.Error()
		}
		p.Item = it.ID
		if _, err := bl.Move(it.ID, backlog.StatusReady, "", "drassana"); err != nil {
			return "the backlog does not accept it as ready: " + err.Error()
		}
		_ = d.save()
	}
	if it, err := bl.Get(p.Item); err == nil && it.Status != backlog.StatusInProgress {
		if _, err := bl.Move(p.Item, backlog.StatusInProgress, "", "drassana"); err != nil {
			return "the backlog does not let it start: " + err.Error()
		}
	}
	return ""
}

// startIssue obre la issue de la peça, o etiqueta en curs la que ja tenia.
func (d *Driver) startIssue(ctx context.Context, p *PieceState) error {
	root := d.st.Root
	if err := d.GH.EnsureLabels(ctx, root); err != nil {
		return err
	}
	if p.Issue != 0 {
		return d.GH.Label(ctx, root, p.Issue, []string{LabelInProgress}, []string{LabelReady, LabelBlocked})
	}
	// Un tall entre crear la issue i desar-ho (un reinici, un Stop) la
	// deixava oberta sense que l'estat ho sabés, i en reprendre se n'obria
	// una altra d'igual: abans de crear-la, es busca la que ja hi pugui ser.
	if open, err := d.GH.Issues(ctx, root, LabelInProgress); err == nil {
		for _, is := range open {
			if is.Title == p.Piece.Title && strings.Contains(is.Body, issueMarker) &&
				strings.Contains(is.Body, "## "+p.Piece.Key+" — ") && d.st.FindIssue(is.Number) == nil {
				p.Issue = is.Number
				d.log(p, PhaseStart, fmt.Sprintf("issue #%d was already open: reused", is.Number))
				return d.save()
			}
		}
	}
	n, err := d.GH.CreateIssue(ctx, root, p.Piece.Title, issueBody(p), []string{LabelInProgress})
	if err != nil {
		return err
	}
	p.Issue = n
	d.log(p, PhaseStart, fmt.Sprintf("issue #%d opened", n))
	_ = d.save()
	return nil
}

func (d *Driver) branch(ctx context.Context, p *PieceState) (time.Duration, error) {
	st := d.st
	if !st.DryRun && st.Base != st.BaseFrom {
		if err := d.Git.EnsureBase(ctx, st.Root, st.Base, st.BaseFrom); err != nil {
			return 0, err
		}
	}
	sha, err := d.Git.Fetch(ctx, st.Root, st.Base)
	if err != nil {
		return 0, err
	}
	if p.BaseSHA == "" {
		p.BaseSHA = sha
	}
	dir, br, err := d.Git.Worktree(ctx, st.Root, d.worktreeName(p), p.BaseSHA, false)
	if err != nil {
		return d.block(ctx, p, "cannot create the worktree: "+err.Error())
	}
	p.Worktree, p.Branch = dir, br
	if p.Item > 0 {
		if bl, err := backlog.Open(st.Root); err == nil {
			_, _ = bl.SetWork(p.Item, dir, p.BaseSHA)
		}
	}
	next := PhaseImplement
	if p.Kind == KindRelease {
		next = PhaseBump
	}
	return d.to(p, next, fmt.Sprintf("worktree %s on %s from %s", dir, br, short(p.BaseSHA)))
}

// worktreeName és el nom del worktree (i de la branca gregal/<nom>) de la
// peça. Porta l'id del recorregut: les claus (P1, P2…) i les versions es
// repeteixen d'un pla a l'altre, i la branca d'una peça d'un recorregut
// anterior ja existeix (en local i potser al remot, amb la seva PR).
func (d *Driver) worktreeName(p *PieceState) string {
	var n string
	if p.Kind == KindRelease {
		n = "drassana-release-" + strings.ReplaceAll(p.Piece.Release.Version, ".", "-")
	} else {
		n = "drassana-" + strings.Trim(reNoAlnum.ReplaceAllString(strings.ToLower(p.Piece.Key), "-"), "-")
	}
	if id := d.st.RunID; id != "" {
		// 48 caràcters com a molt, amb lloc per a «-after».
		if len(n) > 35 {
			n = strings.TrimRight(n[:35], "-.")
		}
		n += "-" + id
	}
	return n
}

func (d *Driver) attempt(p *PieceState, k string) int {
	if p.Attempts == nil {
		p.Attempts = map[string]int{}
	}
	p.Attempts[k]++
	return p.Attempts[k]
}

func (d *Driver) implement(ctx context.Context, p *PieceState) (time.Duration, error) {
	if n := d.attempt(p, "implement"); n > MaxImplement {
		return d.block(ctx, p, fmt.Sprintf("%d attempts made no usable change; the plan may be wrong about where to look or what to do", MaxImplement))
	}
	_ = d.save()
	d.log(p, PhaseImplement, fmt.Sprintf("worker starts (attempt %d)", p.Attempts["implement"]))
	res, err := d.Worker.Work(ctx, p.Worktree, implementTask(p, d.Opts))
	if err != nil {
		if ctx.Err() != nil {
			p.Attempts["implement"]-- // un tall no gasta un intent
		}
		return 0, err
	}
	if q := blockedLine(res.Answer); q != "" {
		return d.block(ctx, p, "the worker says it is blocked: "+q)
	}
	info, err := d.Git.Diff(ctx, p.Worktree, p.BaseSHA)
	if err != nil {
		return 0, err
	}
	if len(info.Files) == 0 {
		why := "the previous attempt changed no file"
		if res.NoProgress {
			why = "the previous attempt was stopped after many steps without changing any file"
		}
		p.Fix = why
		d.log(p, PhaseImplement, why)
		return 0, d.save()
	}
	if stop := d.guard(info); stop != "" {
		return d.block(ctx, p, stop)
	}
	p.Fix = ""
	return d.to(p, PhaseCheck, fmt.Sprintf("worker changed %d files (+%d −%d) in %d steps", len(info.Files), info.Added, info.Deleted, res.Steps))
}

// guard aplica els límits del diff: camins protegits i mida màxima.
func (d *Driver) guard(info DiffInfo) string {
	for _, f := range info.Files {
		for _, pat := range d.Opts.Protected {
			if ok, _ := path.Match(pat, f); ok || f == pat {
				return "the change touches a protected path: " + f
			}
		}
	}
	if n := info.Added + info.Deleted; n > d.Opts.MaxDiffLines {
		return fmt.Sprintf("the change is too big (%d lines, limit %d): split the piece", n, d.Opts.MaxDiffLines)
	}
	return ""
}

func (d *Driver) bump(ctx context.Context, p *PieceState) (time.Duration, error) {
	if strings.TrimSpace(d.Opts.ReleaseBump) == "" {
		return d.block(ctx, p, "the plan asks for a release but drassana.release.bump is not configured")
	}
	cmd := releaseCommand(d.Opts.ReleaseBump, p.Piece.Release)
	r := d.Checks.Run(ctx, p.Worktree, cmd)
	if r.Code != 0 {
		return d.block(ctx, p, fmt.Sprintf("the release bump failed (exit %d): %s", r.Code, tail(r.Output, 600)))
	}
	info, err := d.Git.Diff(ctx, p.Worktree, p.BaseSHA)
	if err != nil {
		return 0, err
	}
	if len(info.Files) == 0 {
		return d.block(ctx, p, "the release bump changed nothing")
	}
	return d.to(p, PhaseCheck, "bump: "+cmd)
}

func releaseCommand(tmpl string, r *Release) string {
	title := strings.NewReplacer(`"`, "'", "`", "'", "$", "").Replace(r.Title)
	return strings.NewReplacer("{version}", r.Version, "{title}", title).Replace(tmpl)
}

func (d *Driver) check(ctx context.Context, p *PieceState) (time.Duration, error) {
	cmds := []string{}
	if c := strings.TrimSpace(p.Piece.Check); c != "" {
		cmds = append(cmds, c)
	}
	cmds = append(cmds, d.Opts.Checks...)
	var passed []CheckResult
	var tolerated []string
	for _, c := range cmds {
		r := d.Checks.Run(ctx, p.Worktree, c)
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
		ok, tol := Evaluate(r, d.Opts.Tolerate)
		if !ok {
			if p.Kind == KindRelease {
				return d.block(ctx, p, fmt.Sprintf("check `%s` fails on the release branch: %s", c, tail(r.Output, 600)))
			}
			if n := d.attempt(p, "fix"); n > MaxFix {
				return d.block(ctx, p, fmt.Sprintf("check `%s` still fails after %d fixes: %s", c, MaxFix, tail(r.Output, 400)))
			}
			p.FixFrom = "check"
			p.Fix = fmt.Sprintf("The check `%s` fails (exit code %d). Its output (end):\n%s", c, r.Code, tail(r.Output, 4000))
			return d.to(p, PhaseFix, fmt.Sprintf("check `%s` failed (exit %d)", c, r.Code))
		}
		tolerated = append(tolerated, tol...)
		r.Output = tail(r.Output, 800)
		if len(tol) == 0 {
			passed = append(passed, r)
		}
	}
	p.Tolerated = tolerated
	p.Fix, p.FixFrom = "", ""
	if err := d.saveChecks(p, passed); err != nil {
		return 0, err
	}
	msg := fmt.Sprintf("%d checks passed", len(cmds))
	if len(tolerated) > 0 {
		msg += "; tolerated known failures: " + strings.Join(tolerated, ", ")
	}
	if p.Kind == KindRelease || d.Reviewer == nil || p.Item == 0 {
		return d.to(p, PhasePR, msg)
	}
	return d.to(p, PhaseReview, msg)
}

// Les comprovacions que han passat les llegeix el revisor; es desen a
// l'estat perquè un reinici entre check i review no les perdi.
func (d *Driver) saveChecks(p *PieceState, r []CheckResult) error {
	p.LastChecks = r
	return nil
}

func (d *Driver) loadChecks(p *PieceState) []CheckResult { return p.LastChecks }

func (d *Driver) fix(ctx context.Context, p *PieceState) (time.Duration, error) {
	d.log(p, PhaseFix, "worker fixes: "+oneLine(p.Fix, 160))
	_ = d.save()
	res, err := d.Worker.Work(ctx, p.Worktree, fixTask(p, d.Opts))
	if err != nil {
		return 0, err
	}
	if q := blockedLine(res.Answer); q != "" {
		return d.block(ctx, p, "the worker says it is blocked: "+q)
	}
	info, err := d.Git.Diff(ctx, p.Worktree, p.BaseSHA)
	if err != nil {
		return 0, err
	}
	if stop := d.guard(info); stop != "" {
		return d.block(ctx, p, stop)
	}
	return d.to(p, PhaseCheck, fmt.Sprintf("fix done in %d steps", res.Steps))
}

func (d *Driver) review(ctx context.Context, p *PieceState) (time.Duration, error) {
	bl, err := backlog.Open(d.st.Root)
	if err != nil {
		return 0, err
	}
	// El conductor corre la revisió ell mateix: sense el ganxo OnInReview,
	// que en començaria una altra en paral·lel amb comprovacions pròpies.
	if _, err := bl.MoveQuiet(p.Item, backlog.StatusInReview, "", "drassana"); err != nil {
		return d.block(ctx, p, "the backlog does not let it go to review: "+err.Error())
	}
	it, err := d.Reviewer.Review(ctx, d.st.Root, p.Item, d.loadChecks(p))
	if err != nil {
		return 0, err
	}
	rv := it.Review
	switch {
	case rv != nil && rv.Status == backlog.ReviewMet:
		for n, c := range rv.Criteria {
			if n < len(it.Criteria) && c.Status == "MET" {
				_, _ = bl.Check(p.Item, n+1, true, firstNonEmpty(c.Evidence, "MET in the review"), "reviewer")
			}
		}
		return d.to(p, PhasePR, "review: MET")
	case rv != nil && rv.Status == backlog.ReviewNotMet:
		return d.reviewNotMet(ctx, p, rv)
	default:
		summary := "no verdict"
		if rv != nil {
			summary = rv.Summary
		}
		if n := d.attempt(p, "review_error"); n > 2 {
			return d.block(ctx, p, "the reviewer failed: "+oneLine(summary, 300))
		}
		d.log(p, PhaseReview, "the reviewer failed, retrying: "+oneLine(summary, 200))
		return time.Minute, d.save()
	}
}

// reviewNotMet torna la peça a arreglar amb els criteris que la revisió no
// dona per complerts, o la bloqueja si ja ha fallat massa revisions.
func (d *Driver) reviewNotMet(ctx context.Context, p *PieceState, rv *backlog.Review) (time.Duration, error) {
	if n := d.attempt(p, "review"); n > MaxReviewNotMet {
		return d.block(ctx, p, "the review still finds unmet criteria: "+oneLine(rv.Summary, 300))
	}
	var b strings.Builder
	fmt.Fprintf(&b, "The independent review says the change does not meet the criteria yet: %s\n", rv.Summary)
	for n, c := range rv.Criteria {
		if c.Status != "MET" {
			fmt.Fprintf(&b, "- criterion %d (%s): %s — %s\n", n+1, c.Status, c.Text, c.Evidence)
		}
	}
	p.FixFrom, p.Fix = "review", b.String()
	return d.to(p, PhaseFix, "review: NOT MET: "+oneLine(rv.Summary, 200))
}

func (d *Driver) pr(ctx context.Context, p *PieceState) (time.Duration, error) {
	st := d.st
	msg := commitMessage(p)
	if _, err := d.Git.CommitAll(ctx, p.Worktree, msg); err != nil {
		return 0, err
	}
	head, err := d.Git.Head(ctx, p.Worktree)
	if err != nil {
		return 0, err
	}
	if head == p.BaseSHA {
		return d.block(ctx, p, "there is nothing to commit: the branch has no change")
	}
	// Les comprovacions corren al worktree i hi poden deixar fitxers (sortides
	// de build, informes): el que es puja ha de passar els mateixos límits.
	info, err := d.Git.Diff(ctx, p.Worktree, p.BaseSHA)
	if err != nil {
		return 0, err
	}
	if stop := d.guard(info); stop != "" {
		return d.block(ctx, p, stop)
	}
	p.CheckedSHA = head
	if st.DryRun {
		return d.finish(ctx, p, "dry run: committed on "+p.Branch+" ("+short(head)+"), nothing pushed")
	}
	if err := d.Git.Push(ctx, p.Worktree, p.Branch); err != nil {
		return 0, err
	}
	if p.PR == 0 {
		pr, found, err := d.GH.FindPR(ctx, st.Root, p.Branch)
		if err != nil {
			return 0, err
		}
		// Una PR tancada o fusionada d'aquesta branca amb un altre cap no és
		// la d'aquesta feina: adoptar-la feia passar per fusionada una peça
		// que no ho era.
		if found && pr.State != "OPEN" && pr.HeadSHA != head {
			found = false
		}
		if !found {
			pr, err = d.GH.CreatePR(ctx, st.Root, p.Branch, st.Base, prTitle(p), prBody(p, d.Opts))
			if err != nil {
				return 0, err
			}
		}
		p.PR, p.PRURL = pr.Number, pr.URL
	}
	p.CIWaitFrom = d.now()
	return d.to(p, PhaseCI, fmt.Sprintf("pushed %s, PR #%d %s", short(head), p.PR, p.PRURL))
}

func (d *Driver) ci(ctx context.Context, p *PieceState) (time.Duration, error) {
	waited := d.now().Sub(p.CIWaitFrom)
	// La CI que es llegeix és la del cap de la PR. Just després d'un push la
	// forja pot ensenyar encara el cap d'abans, amb la CI d'abans (verda, si
	// la peça tornava d'actualitzar-se amb la base): cal que el cap sigui
	// el commit comprovat abans de creure-se'n els checks.
	pr, err := d.GH.PR(ctx, d.st.Root, p.PR)
	if err != nil {
		return 0, err
	}
	if pr.HeadSHA != p.CheckedSHA {
		if waited < d.Opts.CINoneGrace {
			return 15 * time.Second, nil
		}
		return d.block(ctx, p, fmt.Sprintf("the PR head (%s) is not the commit that was checked (%s): someone else pushed to the branch, or the forge did not take the push", short(pr.HeadSHA), short(p.CheckedSHA)))
	}
	checks, err := d.GH.Checks(ctx, d.st.Root, p.PR)
	if err != nil {
		return 0, err
	}
	if len(checks) == 0 {
		if waited < d.Opts.CINoneGrace {
			return 30 * time.Second, nil
		}
		return d.to(p, PhaseMerge, "no CI checks on the PR: the local checks are the gate")
	}
	var pending, failed []CICheck
	for _, c := range checks {
		switch c.Bucket {
		case "pending":
			pending = append(pending, c)
		case "fail", "cancel":
			failed = append(failed, c)
		}
	}
	if len(failed) > 0 {
		if p.Kind == KindRelease {
			return d.block(ctx, p, "CI fails on the release PR: "+checkNames(failed))
		}
		if n := d.attempt(p, "fix"); n > MaxFix {
			return d.block(ctx, p, fmt.Sprintf("CI still fails after %d fixes: %s", MaxFix, checkNames(failed)))
		}
		logs := d.GH.FailedLogs(ctx, d.st.Root, failed)
		p.FixFrom = "ci"
		p.Fix = fmt.Sprintf("CI fails on the PR: %s.\nLogs of the failing jobs (end):\n%s", checkNames(failed), tail(logs, 4000))
		return d.to(p, PhaseFix, "CI failed: "+checkNames(failed))
	}
	if len(pending) > 0 {
		if waited > d.Opts.CITimeout {
			return d.block(ctx, p, fmt.Sprintf("CI did not finish in %s: %s", d.Opts.CITimeout, checkNames(pending)))
		}
		return d.Opts.CIPoll, nil
	}
	return d.to(p, PhaseMerge, fmt.Sprintf("CI green (%d checks)", len(checks)))
}

func (d *Driver) merge(ctx context.Context, p *PieceState) (time.Duration, error) {
	st := d.st
	pr, err := d.GH.PR(ctx, st.Root, p.PR)
	if err != nil {
		return 0, err
	}
	switch pr.State {
	case "MERGED":
		// Només és aquesta feina si el que s'ha fusionat és el commit comprovat.
		if pr.HeadSHA != p.CheckedSHA {
			return d.block(ctx, p, fmt.Sprintf("PR #%d is merged, but at %s, not at the commit that was checked (%s)", p.PR, short(pr.HeadSHA), short(p.CheckedSHA)))
		}
		return d.finish(ctx, p, fmt.Sprintf("PR #%d was already merged", p.PR))
	case "CLOSED":
		return d.block(ctx, p, fmt.Sprintf("PR #%d was closed by someone", p.PR))
	}
	if pr.HeadSHA != p.CheckedSHA {
		return d.block(ctx, p, fmt.Sprintf("the PR head (%s) is not the commit that was checked (%s): someone else pushed to the branch", short(pr.HeadSHA), short(p.CheckedSHA)))
	}
	unknown := pr.Mergeable == "UNKNOWN" || pr.Mergeable == ""
	if unknown && p.Attempts["mergeable"] < 10 {
		d.attempt(p, "mergeable")
		return 20 * time.Second, d.save()
	}
	// Si la forja no ho aclareix, la fusió local amb la base ho diu.
	if unknown || pr.Mergeable == "CONFLICTING" || pr.MergeState == "BEHIND" || pr.MergeState == "DIRTY" {
		return d.updateBranch(ctx, p)
	}
	if err := d.GH.Merge(ctx, st.Root, p.PR, d.Opts.MergeMethod, d.Opts.MergeAdmin, p.CheckedSHA); err != nil {
		if n := d.attempt(p, "merge"); n > 3 {
			return d.block(ctx, p, "merging fails: "+oneLine(err.Error(), 300))
		}
		d.log(p, PhaseMerge, "merge failed, retrying: "+oneLine(err.Error(), 200))
		return time.Minute, d.save()
	}
	return d.finish(ctx, p, fmt.Sprintf("PR #%d merged into %s (%s, at %s)", p.PR, st.Base, d.Opts.MergeMethod, short(p.CheckedSHA)))
}

// updateBranch fusiona la base a la branca de la PR (mai no la rebasa) i torna
// a comprovar-la; si hi ha conflictes, o la base no para d'avançar, la bloqueja.
func (d *Driver) updateBranch(ctx context.Context, p *PieceState) (time.Duration, error) {
	base := d.st.Base
	if p.Attempts != nil {
		delete(p.Attempts, "mergeable")
	}
	if n := d.attempt(p, "update"); n > 3 {
		return d.block(ctx, p, "the branch keeps falling behind the base")
	}
	clean, sha, err := d.Git.MergeBase(ctx, p.Worktree, base)
	if err != nil {
		return 0, err
	}
	if !clean {
		return d.block(ctx, p, fmt.Sprintf("PR #%d conflicts with %s and the merge is not clean: resolve it by hand", p.PR, base))
	}
	// Des d'ara la peça es mesura (límits, revisió) contra la base fusionada:
	// contra l'antiga, el diff hi sumava tot el que la base havia avançat.
	if sha != "" {
		p.BaseSHA = sha
		if p.Item > 0 {
			if bl, err := backlog.Open(d.st.Root); err == nil {
				_, _ = bl.SetWork(p.Item, p.Worktree, sha)
			}
		}
	}
	return d.to(p, PhaseCheck, "merged "+base+" ("+short(sha)+") into the branch: checking again")
}

// finishItem dona per fet l'element del backlog, amb l'evidència de la fusió.
func (d *Driver) finishItem(p *PieceState, msg string) {
	bl, err := backlog.Open(d.st.Root)
	if err != nil {
		return
	}
	it, err := bl.Get(p.Item)
	if err != nil {
		return
	}
	if it.Status != backlog.StatusInReview {
		_, _ = bl.MoveQuiet(p.Item, backlog.StatusInReview, "", "drassana")
	}
	for n, c := range it.Criteria {
		if !c.Done || c.Evidence == "" {
			_, _ = bl.Check(p.Item, n+1, true, "checks passed and the change was merged ("+short(p.CheckedSHA)+")", "drassana")
		}
	}
	if _, err := bl.Move(p.Item, backlog.StatusDone, "", "drassana"); err != nil {
		d.log(p, PhaseDone, "backlog not closed: "+err.Error())
		return
	}
	_, _ = bl.AddLog(p.Item, msg, "drassana")
}

// finish tanca una peça fusionada (o desada, en un assaig).
func (d *Driver) finish(ctx context.Context, p *PieceState, msg string) (time.Duration, error) {
	st := d.st
	if p.Item > 0 {
		d.finishItem(p, msg)
	}
	if d.usesGitHub() && p.Issue > 0 {
		_ = d.GH.Label(ctx, st.Root, p.Issue, []string{LabelDone}, []string{LabelInProgress, LabelReady, LabelBlocked})
		_ = d.GH.CloseIssue(ctx, st.Root, p.Issue, fmt.Sprintf("Merged into `%s` in #%d by Drassana.", st.Base, p.PR))
	}
	if !st.DryRun {
		_ = d.Git.RemoveWorktree(ctx, st.Root, d.worktreeName(p))
	}
	st.BlockedInRow = 0
	if p.Kind == KindRelease && !st.DryRun {
		return d.to(p, PhaseAfter, msg)
	}
	// Peça feta i release demanada van en un sol desat: entre dos, un
	// reinici deixava la peça feta i la release perduda.
	p.Phase, p.Updated = PhaseDone, d.now()
	d.log(p, PhaseDone, msg)
	st.Current = -1
	if r := p.Piece.Release; r != nil {
		rel := &PieceState{Kind: KindRelease, Phase: PhaseStart, Started: d.now(), Piece: Piece{
			Key: "release-" + r.Version, Title: "Release v" + r.Version + " — " + r.Title, Release: r,
			Why: "The plan asks for this release after " + p.Piece.Key + ".",
		}}
		st.Pieces = append(st.Pieces, rel)
		st.Current = len(st.Pieces) - 1 // la release va just després, abans de cap altra peça
		d.log(rel, PhaseStart, "release requested by "+p.Piece.Key)
	}
	return 0, d.save()
}

func (d *Driver) after(ctx context.Context, p *PieceState) (time.Duration, error) {
	st := d.st
	r := p.Piece.Release
	if len(d.Opts.ReleaseAfter) > 0 {
		sha, err := d.Git.Fetch(ctx, st.Root, st.Base)
		if err != nil {
			return 0, err
		}
		dir, _, err := d.Git.Worktree(ctx, st.Root, d.worktreeName(p)+"-after", sha, true)
		if err != nil {
			return 0, err
		}
		for _, c := range d.Opts.ReleaseAfter {
			cmd := releaseCommand(c, r)
			res := d.Checks.Run(ctx, dir, cmd)
			if res.Code != 0 {
				return d.block(ctx, p, fmt.Sprintf("after the release was merged, `%s` failed (exit %d): %s", cmd, res.Code, tail(res.Output, 600)))
			}
			d.log(p, PhaseAfter, "ran: "+cmd)
		}
		_ = d.Git.RemoveWorktree(ctx, st.Root, d.worktreeName(p)+"-after")
	}
	if _, err := d.to(p, PhaseDone, "release v"+r.Version+" merged"); err != nil {
		return 0, err
	}
	st.Current = -1
	why := fmt.Sprintf("release v%s is merged into %s; ", r.Version, st.Base)
	if len(d.Opts.ReleaseAfter) == 0 {
		why += "tag, build and publish are yours. Resume when you want the next pieces"
	} else {
		why += "the after-release commands ran. Resume when you want the next pieces"
	}
	d.pauseRun(why)
	d.notify("release", why)
	return 0, d.save()
}

// block deixa la peça bloquejada amb el motiu i continua amb la següent.
func (d *Driver) block(ctx context.Context, p *PieceState, reason string) (time.Duration, error) {
	st := d.st
	p.Phase, p.Blocked, p.Updated = PhaseBlocked, reason, d.now()
	d.log(p, PhaseBlocked, reason)
	if p.Item > 0 {
		if bl, err := backlog.Open(st.Root); err == nil {
			_, _ = bl.MoveQuiet(p.Item, backlog.StatusBlocked, oneLine(reason, 500), "drassana")
		}
	}
	if d.usesGitHub() && p.Issue > 0 {
		_ = d.GH.Label(ctx, st.Root, p.Issue, []string{LabelBlocked}, []string{LabelInProgress, LabelReady})
		_ = d.GH.Comment(ctx, st.Root, p.Issue, "Drassana is blocked on this issue:\n\n> "+strings.ReplaceAll(reason, "\n", "\n> ")+
			"\n\nAnswer in the Drassana panel, or label it `"+LabelReady+"` again to retry.")
	}
	st.Current = -1
	st.BlockedInRow++
	d.notify("blocked", p.Piece.Key+": "+reason)
	if st.BlockedInRow >= MaxBlockedInRow {
		d.pauseRun(fmt.Sprintf("%d pieces blocked in a row: something is probably wrong with the setup (model, checks, repository)", st.BlockedInRow))
	}
	return 0, d.save()
}

func (d *Driver) pauseRun(reason string) {
	d.st.Status, d.st.Reason = StatusPaused, reason
	d.log(nil, "", "paused: "+reason)
	d.notify("paused", reason)
}

func (d *Driver) to(p *PieceState, phase, msg string) (time.Duration, error) {
	p.Phase, p.Updated = phase, d.now()
	d.log(p, phase, msg)
	return 0, d.save()
}

func (d *Driver) notify(kind, text string) {
	if d.Notify != nil {
		d.Notify(kind, text)
	}
}

func (d *Driver) log(p *PieceState, phase, text string) {
	e := LogEntry{At: d.now(), Phase: phase, Text: text}
	if p != nil {
		e.Piece = p.Piece.Key
	}
	_ = AppendLog(d.Dir, e)
}

func (d *Driver) save() error {
	if d.st == nil {
		return nil
	}
	d.st.Updated = d.now()
	if err := Save(d.Dir, d.st); err != nil {
		return err
	}
	d.updateSnap()
	return nil
}

func (d *Driver) updateSnap() {
	raw, err := json.Marshal(d.st)
	if err != nil {
		return
	}
	d.snapMu.Lock()
	d.snap = raw
	d.snapMu.Unlock()
}

// --- petites ajudes ---

func short(sha string) string {
	if len(sha) > 10 {
		return sha[:10]
	}
	return sha
}

func tail(s string, n int) string {
	s = strings.TrimSpace(s)
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return "…" + string(r[len(r)-n:])
}

func oneLine(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	r := []rune(s)
	if len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

func checkNames(cs []CICheck) string {
	var n []string
	for _, c := range cs {
		n = append(n, c.Name)
	}
	return strings.Join(n, ", ")
}

var reBlocked = regexp.MustCompile(`(?m)^\s*BLOCKED:\s*(.+)$`)

// blockedLine és la línia «BLOCKED: …» de la resposta del worker.
func blockedLine(answer string) string {
	if m := reBlocked.FindStringSubmatch(answer); m != nil {
		return strings.TrimSpace(m[1])
	}
	return ""
}
