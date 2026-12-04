package ownership

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Question és una pregunta de defensa sobre el projecte de la persona.
// L'espaiat és de capses de Leitner: encertar la puja de capsa (i allarga
// l'interval), fallar la torna a la primera.
type Question struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	// Kind: why | break | predict (per què, què es trenca si, què traurà).
	Kind string `json:"kind,omitempty"`
	// File o ADR on es pot comprovar la resposta; Module n'és el directori
	// de primer nivell (per al mapa de teoria).
	File   string `json:"file,omitempty"`
	ADR    string `json:"adr,omitempty"`
	Module string `json:"module,omitempty"`
	// Expected és el que el model espera trobar en una bona resposta; no
	// s'ensenya fins que la persona ha respost.
	Expected  string    `json:"expected,omitempty"`
	Box       int       `json:"box"`
	Due       time.Time `json:"due"`
	Created   time.Time `json:"created"`
	Right     int       `json:"right"`
	Wrong     int       `json:"wrong"`
	LastRight time.Time `json:"last_right,omitempty"`
	LastAt    time.Time `json:"last_at,omitempty"`
	// LastAnswer i LastFeedback: l'últim intent, per poder-lo revisar.
	LastAnswer   string `json:"last_answer,omitempty"`
	LastFeedback string `json:"last_feedback,omitempty"`
}

// Grade és la correcció d'una resposta.
type Grade struct {
	Correct  bool      `json:"correct"`
	Feedback string    `json:"feedback"`
	Expected string    `json:"expected,omitempty"`
	Box      int       `json:"box"`
	Due      time.Time `json:"due"`
}

// boxDays és l'interval de cada capsa (la 1 és «demà»).
var boxDays = []int{1, 3, 7, 16, 35}

// MaxQuestions és quantes preguntes es guarden per projecte.
const MaxQuestions = 200

var qMu sync.Mutex

// QuestionsPath és on es desen les preguntes del projecte.
func QuestionsPath(root string) string {
	return filepath.Join(root, ".gregal", "ownership", "questions.json")
}

// LoadQuestions llegeix les preguntes (cap fitxer = cap pregunta).
func LoadQuestions(root string) ([]Question, error) {
	raw, err := os.ReadFile(QuestionsPath(root))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var qs []Question
	if err := json.Unmarshal(raw, &qs); err != nil {
		return nil, fmt.Errorf("questions.json: %w", err)
	}
	return qs, nil
}

func saveQuestions(root string, qs []Question) error {
	if len(qs) > MaxQuestions {
		// Fora les més apreses i antigues.
		sort.SliceStable(qs, func(i, j int) bool {
			if qs[i].Box != qs[j].Box {
				return qs[i].Box < qs[j].Box
			}
			return qs[i].Created.After(qs[j].Created)
		})
		qs = qs[:MaxQuestions]
	}
	path := QuestionsPath(root)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(qs, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// DueQuestions són les preguntes que toquen ara, les més endarrerides
// primer.
func DueQuestions(root string, now time.Time) ([]Question, error) {
	qs, err := LoadQuestions(root)
	if err != nil {
		return nil, err
	}
	var out []Question
	for _, q := range qs {
		if !q.Due.After(now) {
			out = append(out, q)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Due.Before(out[j].Due) })
	return out, nil
}

const questionsSystem = `You help a developer stay the owner of their own project: they must be able to defend every part of it.
From the material below (a diff and/or the project's recorded decisions), write 3 to 5 short DEFENCE QUESTIONS about THIS project, not general trivia. Mix kinds:
- "why": why is it built this way and not another way ("why a queue here?")
- "break": what breaks if something changes ("what breaks if the cache is removed?")
- "predict": predict a concrete result ("what does this test print?", "which file must change to add X?")
Each question must be answerable by reading the code or the decision it cites. Answer ONLY with JSON:
[{"text":"...","kind":"why|break|predict","file":"path from the diff or \"\"","adr":"decision file name or \"\"","expected":"the key points of a good answer, 1-2 sentences"}]
Write the questions in the language of the user's instructions if any, otherwise in the language of the code comments.`

// GenerateQuestions crea 3-5 preguntes de defensa a partir d'un diff i dels
// ADR del projecte, les desa a la capsa 1 (toquen ara) i les torna.
func GenerateQuestions(ctx context.Context, chat Chat, root, diff string) ([]Question, error) {
	if chat == nil {
		return nil, errors.New("cap model configurat")
	}
	adrs, _ := ListADRs(root)
	prompt := questionsPrompt(diff, adrs)
	if prompt == "" {
		return nil, errors.New("no hi ha canvis ni decisions per preguntar")
	}
	out, err := chat(ctx, questionsSystem, prompt)
	if err != nil {
		return nil, err
	}
	var raw []map[string]any
	if err := DecodeJSON(out, &raw); err != nil {
		return nil, fmt.Errorf("resposta del model il·legible: %w", err)
	}
	fresh := freshQuestions(raw, adrs, time.Now())
	if len(fresh) == 0 {
		return nil, errors.New("el model no ha proposat cap pregunta")
	}
	return storeQuestions(root, fresh)
}

// questionsPrompt és el material per a les preguntes: el diff i les
// decisions més recents ("" si no n'hi ha cap).
func questionsPrompt(diff string, adrs []ADR) string {
	var b strings.Builder
	if strings.TrimSpace(diff) != "" {
		b.WriteString("DIFF:\n" + clipDiff(diff) + "\n\n")
	}
	if len(adrs) > 0 {
		b.WriteString("RECORDED DECISIONS:\n")
		// Les més recents primer, com a molt 15.
		for i := len(adrs) - 1; i >= 0 && i >= len(adrs)-15; i-- {
			a := adrs[i]
			fmt.Fprintf(&b, "- %s: %s → %s (reason: %s; files: %s)\n", filepath.Base(a.Path), a.Title, a.Chosen, a.Reason, strings.Join(a.Files, ", "))
		}
	}
	return b.String()
}

// freshQuestions converteix la resposta del model en com a molt 5
// preguntes noves a la capsa 1.
func freshQuestions(raw []map[string]any, adrs []ADR, now time.Time) []Question {
	var fresh []Question
	for _, m := range raw {
		text := clip(oneLine(firstStr(m, "text", "question")), 400)
		if text == "" {
			continue
		}
		q := Question{
			ID: newQID(), Text: text, Kind: kindOf(firstStr(m, "kind")),
			File:     strings.TrimSpace(filepath.ToSlash(firstStr(m, "file"))),
			ADR:      strings.TrimSpace(firstStr(m, "adr")),
			Expected: clip(oneLine(firstStr(m, "expected", "answer")), 600),
			Box:      1, Due: now, Created: now,
		}
		q.Module = ModuleOf(q.File)
		if q.Module == "" && q.ADR != "" {
			q.Module = adrModule(adrs, q.ADR)
		}
		fresh = append(fresh, q)
		if len(fresh) == 5 {
			break
		}
	}
	return fresh
}

// adrModule és el mòdul del primer fitxer de l'ADR anomenat name (l'últim
// que casa), o "".
func adrModule(adrs []ADR, name string) string {
	mod := ""
	for _, a := range adrs {
		if filepath.Base(a.Path) == name && len(a.Files) > 0 {
			mod = ModuleOf(a.Files[0])
		}
	}
	return mod
}

// storeQuestions desa les preguntes que encara no hi són (pel text) i torna
// les afegides.
func storeQuestions(root string, fresh []Question) ([]Question, error) {
	qMu.Lock()
	defer qMu.Unlock()
	qs, err := LoadQuestions(root)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, q := range qs {
		seen[strings.ToLower(q.Text)] = true
	}
	var added []Question
	for _, q := range fresh {
		if !seen[strings.ToLower(q.Text)] {
			added = append(added, q)
		}
	}
	if err := saveQuestions(root, append(qs, added...)); err != nil {
		return nil, err
	}
	return added, nil
}

func kindOf(k string) string {
	switch k = strings.ToLower(strings.TrimSpace(k)); k {
	case "why", "break", "predict":
		return k
	}
	return "why"
}

func newQID() string {
	var b [5]byte
	_, _ = rand.Read(b[:])
	return "q-" + hex.EncodeToString(b[:])
}

// ModuleOf és el directori de primer nivell d'un camí ("" per als fitxers
// de l'arrel, que són el mòdul ".").
func ModuleOf(path string) string {
	p := strings.Trim(filepath.ToSlash(strings.TrimSpace(path)), "/")
	if p == "" {
		return ""
	}
	if i := strings.Index(p, "/"); i > 0 {
		return p[:i]
	}
	return "."
}

const gradeSystem = `You grade a developer's answer to a defence question about their own project.
Judge only whether the answer shows they understand the reason or the behaviour; wording, spelling and brevity do not matter. Partial but correct in the essential = correct.
Answer ONLY with JSON: {"correct": true|false, "feedback": "1-3 sentences: what was right, what was missing, and where in the code or decision to look"}.
Write the feedback in the language of the developer's answer.`

// AnswerQuestion corregeix la resposta amb el model contra el codi o l'ADR
// que la pregunta cita i mou la pregunta de capsa.
func AnswerQuestion(ctx context.Context, chat Chat, root, id, answer string, now time.Time) (Grade, error) {
	answer = strings.TrimSpace(answer)
	if answer == "" {
		return Grade{}, errors.New("cal una resposta")
	}
	if chat == nil {
		return Grade{}, errors.New("cap model configurat")
	}
	qs, err := LoadQuestions(root)
	if err != nil {
		return Grade{}, err
	}
	idx := -1
	for i, q := range qs {
		if q.ID == id {
			idx = i
		}
	}
	if idx < 0 {
		return Grade{}, ErrNoQuestion
	}
	out, err := chat(ctx, gradeSystem, gradePrompt(root, qs[idx], answer))
	if err != nil {
		return Grade{}, err
	}
	var g struct {
		Correct  any    `json:"correct"`
		Feedback string `json:"feedback"`
	}
	if err := DecodeJSON(out, &g); err != nil {
		return Grade{}, fmt.Errorf("resposta del model il·legible: %w", err)
	}
	correct := truthy(g.Correct)

	qMu.Lock()
	defer qMu.Unlock()
	// Es torna a llegir: una generació pot haver escrit mentrestant.
	qs, err = LoadQuestions(root)
	if err != nil {
		return Grade{}, err
	}
	for i := range qs {
		if qs[i].ID != id {
			continue
		}
		Schedule(&qs[i], correct, now)
		qs[i].LastAnswer, qs[i].LastFeedback = clip(answer, 2000), clip(oneLine(g.Feedback), 800)
		if err := saveQuestions(root, qs); err != nil {
			return Grade{}, err
		}
		return Grade{Correct: correct, Feedback: qs[i].LastFeedback, Expected: qs[i].Expected, Box: qs[i].Box, Due: qs[i].Due}, nil
	}
	return Grade{}, ErrNoQuestion
}

// gradePrompt és el material per corregir: la pregunta, els punts clau,
// l'evidència del projecte i la resposta.
func gradePrompt(root string, q Question, answer string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "QUESTION: %s\n", q.Text)
	if q.Expected != "" {
		fmt.Fprintf(&b, "KEY POINTS OF A GOOD ANSWER: %s\n", q.Expected)
	}
	if src := evidence(root, q); src != "" {
		b.WriteString("\nEVIDENCE FROM THE PROJECT:\n" + src + "\n")
	}
	fmt.Fprintf(&b, "\nDEVELOPER'S ANSWER: %s\n", clip(answer, 2000))
	return b.String()
}

// truthy llegeix el «correct» del model, booleà o text («true», «yes»).
func truthy(v any) bool {
	switch v := v.(type) {
	case bool:
		return v
	case string:
		return strings.EqualFold(strings.TrimSpace(v), "true") || strings.EqualFold(strings.TrimSpace(v), "yes")
	}
	return false
}

// ErrNoQuestion: la pregunta no existeix.
var ErrNoQuestion = errors.New("pregunta no trobada")

// Schedule aplica Leitner: encert → capsa següent; error → capsa 1.
func Schedule(q *Question, correct bool, now time.Time) {
	if q.Box < 1 {
		q.Box = 1
	}
	if correct {
		q.Right++
		q.LastRight = now
		if q.Box < len(boxDays) {
			q.Box++
		}
	} else {
		q.Wrong++
		q.Box = 1
	}
	q.LastAt = now
	q.Due = now.Add(time.Duration(boxDays[q.Box-1]) * 24 * time.Hour)
}

// evidence és el tros de codi o la decisió on es pot comprovar la resposta.
func evidence(root string, q Question) string {
	var b strings.Builder
	if q.ADR != "" {
		if raw, err := os.ReadFile(filepath.Join(DecisionsDir(root), filepath.Base(q.ADR))); err == nil {
			b.WriteString("Decision " + filepath.Base(q.ADR) + ":\n" + clip(string(raw), 4000) + "\n")
		}
	}
	if f := insideRoot(root, q.File); f != "" {
		if raw, err := os.ReadFile(f); err == nil {
			b.WriteString("File " + q.File + ":\n" + clip(string(raw), 12000) + "\n")
		}
	}
	return b.String()
}

// insideRoot torna el camí absolut si rel és dins de root ("" si no).
func insideRoot(root, rel string) string {
	rel = strings.TrimSpace(rel)
	if rel == "" || filepath.IsAbs(rel) {
		return ""
	}
	abs := filepath.Join(root, filepath.FromSlash(rel))
	r, err := filepath.Rel(root, abs)
	if err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
		return ""
	}
	return abs
}
