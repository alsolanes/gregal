package equip

import (
	"encoding/json"
	"os"
	"path/filepath"

	"gregal/internal/llm"
)

// Memòria d'un cap de rol entre voltes: la conversa de la volta anterior
// continua a la següent (RunOpts.Prior), així sap què va provar i per què.
// Viu fora del worktree (no entra mai als commits del lot).

// maxPriorMsgs és quants missatges es guarden com a molt; el motor ja
// compacta si no hi caben.
const maxPriorMsgs = 60

func convoPath(dir string) (string, error) {
	root, err := RepoRoot(dir)
	if err != nil {
		return "", err
	}
	return filepath.Join(root, ".gregal", "equip", "convo", Slug(filepath.Base(dir))+".json"), nil
}

// loadConvo torna la conversa desada del worktree (nil si no n'hi ha).
func loadConvo(dir string) []llm.Message {
	p, err := convoPath(dir)
	if err != nil {
		return nil
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return nil
	}
	var msgs []llm.Message
	if json.Unmarshal(raw, &msgs) != nil {
		return nil
	}
	return msgs
}

// saveConvo desa la conversa retallada.
func saveConvo(dir string, msgs []llm.Message) {
	p, err := convoPath(dir)
	if err != nil || len(msgs) == 0 {
		return
	}
	msgs = trimConvo(msgs, maxPriorMsgs)
	raw, err := json.Marshal(msgs)
	if err != nil {
		return
	}
	if os.MkdirAll(filepath.Dir(p), 0o755) == nil {
		_ = os.WriteFile(p, raw, 0o644)
	}
}

// trimConvo deixa els darrers max missatges començant per un missatge de
// l'usuari, perquè cap resultat d'eina quedi sense la crida que el demana.
func trimConvo(msgs []llm.Message, max int) []llm.Message {
	if len(msgs) <= max {
		return msgs
	}
	for i := len(msgs) - max; i < len(msgs); i++ {
		if msgs[i].Role == "user" && msgs[i].ToolCallID == "" {
			return append([]llm.Message(nil), msgs[i:]...)
		}
	}
	return nil
}
