package drassana

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Estats del recorregut.
const (
	StatusRunning = "running" // treballa
	StatusPaused  = "paused"  // aturat per la persona o per un límit; resume el reprèn
	StatusWaiting = "waiting" // no hi ha res a fer ara (o tot el que queda està bloquejat)
	StatusStopped = "stopped" // aturat del tot
)

// Fases d'una peça. L'ordre normal és el de la llista; fix torna a check.
const (
	PhaseQueued    = "queued"
	PhaseStart     = "start"
	PhaseBranch    = "branch"
	PhaseImplement = "implement"
	PhaseBump      = "bump" // només la peça de release
	PhaseCheck     = "check"
	PhaseFix       = "fix"
	PhaseReview    = "review"
	PhasePR        = "pr"
	PhaseCI        = "ci"
	PhaseMerge     = "merge"
	PhaseAfter     = "after" // release: comandes de després del merge
	PhaseDone      = "done"
	PhaseBlocked   = "blocked"
	PhaseSkipped   = "skipped"
)

// KindRelease és la peça sintètica que fa la PR d'una release.
const KindRelease = "release"

// PieceState és on és una peça. Tot el que cal per reprendre-la després
// d'un reinici hi és: cada fase mira el món abans d'actuar.
type PieceState struct {
	Piece      Piece          `json:"piece"`
	Kind       string         `json:"kind,omitempty"`
	Issue      int            `json:"issue,omitempty"`
	Item       int            `json:"item,omitempty"`
	Phase      string         `json:"phase"`
	Branch     string         `json:"branch,omitempty"`
	Worktree   string         `json:"worktree,omitempty"`
	BaseSHA    string         `json:"base_sha,omitempty"`
	PR         int            `json:"pr,omitempty"`
	PRURL      string         `json:"pr_url,omitempty"`
	CheckedSHA string         `json:"checked_sha,omitempty"`
	Attempts   map[string]int `json:"attempts,omitempty"`
	Fix        string         `json:"fix,omitempty"`
	FixFrom    string         `json:"fix_from,omitempty"`
	Tolerated  []string       `json:"tolerated,omitempty"`
	LastChecks []CheckResult  `json:"last_checks,omitempty"`
	Blocked    string         `json:"blocked,omitempty"`
	Note       string         `json:"note,omitempty"`
	CIWaitFrom time.Time      `json:"ci_wait_from,omitempty"`
	Started    time.Time      `json:"started,omitempty"`
	Updated    time.Time      `json:"updated,omitempty"`
}

// Open diu si la peça encara és feina pendent o en curs.
func (p *PieceState) Open() bool {
	return p.Phase != PhaseDone && p.Phase != PhaseBlocked && p.Phase != PhaseSkipped
}

// ScoutState és el que l'explorador ha fet avui.
type ScoutState struct {
	Day   string    `json:"day,omitempty"`
	Count int       `json:"count,omitempty"`
	Last  time.Time `json:"last,omitempty"`
}

// State és el recorregut sencer, tal com es desa a state.json.
type State struct {
	Version   int    `json:"version"`
	Root      string `json:"root"`
	Base      string `json:"base"`
	BaseFrom  string `json:"base_from,omitempty"`
	PlanTitle string `json:"plan_title"`
	// RunID distingeix les branques d'aquest recorregut de les d'un altre
	// amb les mateixes claus (vegeu Driver.worktreeName).
	RunID        string        `json:"run_id,omitempty"`
	DryRun       bool          `json:"dry_run,omitempty"`
	Status       string        `json:"status"`
	Reason       string        `json:"reason,omitempty"`
	Current      int           `json:"current"`
	Pieces       []*PieceState `json:"pieces"`
	BlockedInRow int           `json:"blocked_in_row,omitempty"`
	Errors       int           `json:"errors,omitempty"`
	Scout        ScoutState    `json:"scout"`
	LastSync     time.Time     `json:"last_sync,omitempty"`
	Started      time.Time     `json:"started"`
	Updated      time.Time     `json:"updated"`
}

// Cur és la peça en curs (nil si no n'hi ha).
func (s *State) Cur() *PieceState {
	if s.Current < 0 || s.Current >= len(s.Pieces) {
		return nil
	}
	return s.Pieces[s.Current]
}

// Find torna la peça amb aquesta clau.
func (s *State) Find(key string) *PieceState {
	for _, p := range s.Pieces {
		if strings.EqualFold(p.Piece.Key, key) {
			return p
		}
	}
	return nil
}

// FindIssue torna la peça d'aquesta issue.
func (s *State) FindIssue(n int) *PieceState {
	for _, p := range s.Pieces {
		if n > 0 && p.Issue == n {
			return p
		}
	}
	return nil
}

// StateDir és on viu el recorregut d'un projecte, dins les dades de l'app.
func StateDir(dataDir, root string) string {
	h := sha256.Sum256([]byte(strings.ToLower(filepath.Clean(root))))
	nom := regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(strings.ToLower(filepath.Base(root)), "-")
	nom = strings.Trim(nom, "-")
	if nom == "" {
		nom = "projecte"
	}
	return filepath.Join(dataDir, "drassana", nom+"-"+hex.EncodeToString(h[:4]))
}

// ErrNoState vol dir que el projecte no té cap recorregut.
var ErrNoState = errors.New("no drassana run in this project")

// Load llegeix state.json.
func Load(dir string) (*State, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "state.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNoState
	}
	if err != nil {
		return nil, err
	}
	var s State
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, fmt.Errorf("state.json: %w", err)
	}
	return &s, nil
}

// Save escriu state.json de manera atòmica: un tall a mitja escriptura
// deixa el fitxer anterior, mai un de mig escrit.
func Save(dir string, s *State) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, "state.json.tmp")
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	// A Windows un antivirus o l'indexador poden tenir el fitxer obert un
	// moment: el rename falla amb «Access is denied». Es reintenta una mica.
	for i := 0; ; i++ {
		err = os.Rename(tmp, filepath.Join(dir, "state.json"))
		if err == nil || i >= 10 {
			return err
		}
		time.Sleep(time.Duration(i+1) * 20 * time.Millisecond)
	}
}

// LogEntry és una línia del log: què ha fet i per què.
type LogEntry struct {
	At    time.Time `json:"at"`
	Piece string    `json:"piece,omitempty"`
	Phase string    `json:"phase,omitempty"`
	Text  string    `json:"text"`
}

var logMu sync.Mutex

// AppendLog afegeix una línia a log.jsonl i a LOG.md (el llegible).
func AppendLog(dir string, e LogEntry) error {
	logMu.Lock()
	defer logMu.Unlock()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	raw, _ := json.Marshal(e)
	if err := appendFile(filepath.Join(dir, "log.jsonl"), string(raw)+"\n"); err != nil {
		return err
	}
	who := ""
	if e.Piece != "" {
		who = " **" + e.Piece + "**"
		if e.Phase != "" {
			who += " · " + e.Phase
		}
	}
	line := fmt.Sprintf("- %s%s — %s\n", e.At.Local().Format("2006-01-02 15:04"), who, strings.ReplaceAll(strings.TrimSpace(e.Text), "\n", " "))
	return appendFile(filepath.Join(dir, "LOG.md"), line)
}

func appendFile(path, text string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err = f.WriteString(text); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// ReadLog torna les últimes n línies de log.jsonl.
func ReadLog(dir string, n int) []LogEntry {
	raw, err := os.ReadFile(filepath.Join(dir, "log.jsonl"))
	if err != nil {
		return []LogEntry{}
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if n > 0 && len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	out := make([]LogEntry, 0, len(lines))
	for _, l := range lines {
		var e LogEntry
		if json.Unmarshal([]byte(l), &e) == nil {
			out = append(out, e)
		}
	}
	return out
}
