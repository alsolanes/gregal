package gdocs

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"
)

// TextEdit describes one top-level editor node. Inserts sharing an anchor
// follow request order. They do not refer to a temporary id on the server.
type TextEdit struct {
	Op    string `json:"op"`
	Block string `json:"block,omitempty"`
	After string `json:"after,omitempty"`
	Key   string `json:"key,omitempty"`
	MD    string `json:"md,omitempty"`
	Base  int    `json:"base_version,omitempty"`
}

type TextAck struct {
	Key string `json:"key,omitempty"`
	ID  string `json:"id"`
}

// A bounded replay log lets a reconnecting editor distinguish a lost
// response from a failed write, including after a server restart. Block IDs
// are derived from the request and ordinal, so they never need to be logged.
type textReceipt struct {
	ID      string `json:"id"`
	Digest  string `json:"digest"`
	Version int    `json:"version"`
}

func textInsertID(id, request string, ordinal int) string {
	sum := sha256.Sum256([]byte(id + "\x00" + request + "\x00" + strconv.Itoa(ordinal)))
	return hex.EncodeToString(sum[:8])
}

// EditText commits a paste, multi-paragraph edit or replace-all once.
// Each touched existing block must still have its expected version.
// Simultaneous changes to untouched blocks remain intact.
func (s *Store) EditText(id string, ops []TextEdit) (int, []TextAck, error) {
	return s.EditTextOnce(id, "", ops)
}

// EditTextOnce is EditText with an optional 128-bit client operation ID.
func (s *Store) EditTextOnce(id, request string, ops []TextEdit) (int, []TextAck, error) {
	if len(ops) == 0 || len(ops) > 5000 {
		return 0, nil, invalid{errors.New("expected between 1 and 5000 text edits")}
	}
	digest := ""
	if request != "" {
		if len(request) != 32 {
			return 0, nil, invalid{errors.New("invalid request_id")}
		}
		if b, e := hex.DecodeString(request); e != nil || hex.EncodeToString(b) != request {
			return 0, nil, invalid{errors.New("invalid request_id")}
		}
		hash := sha256.New()
		if err := json.NewEncoder(hash).Encode(ops); err != nil {
			return 0, nil, err
		}
		digest = hex.EncodeToString(hash.Sum(nil))
	}
	var replay int
	ack := make([]TextAck, 0, len(ops))
	d, e := s.change(id, func(d *Doc, version int, at time.Time) error {
		if e := sameKind(d, KindDoc); e != nil {
			return e
		}
		if request != "" {
			for _, prior := range d.receipts {
				if prior.ID != request {
					continue
				}
				if prior.Digest != digest {
					return invalid{errors.New("request_id was used with different edits")}
				}
				for _, op := range ops {
					if op.Op == "insert" {
						ack = append(ack, TextAck{Key: op.Key, ID: textInsertID(id, request, len(ack))})
					}
				}
				replay = prior.Version
				return errNoDocChange
			}
			d.receipts = append(d.receipts, textReceipt{ID: request, Digest: digest, Version: version})
			if len(d.receipts) > 64 {
				d.receipts = d.receipts[len(d.receipts)-64:]
			}
		}
		ids := make(map[string]int, len(d.Blocks))
		for i, b := range d.Blocks {
			ids[b.ID] = i
		}
		// A replay beyond the receipt window cannot insert the same block twice.
		var previous map[string]bool
		if request != "" && len(d.receipts) >= 64 {
			previous = make(map[string]bool, len(d.Deleted))
			for _, b := range d.Deleted {
				previous[b.ID] = true
			}
		}
		seen := map[string]bool{}
		keys := map[string]bool{}
		deleted := map[string]bool{}
		after := map[string][]Block{}
		for _, op := range ops {
			md := strings.TrimSpace(op.MD)
			if op.Op == "insert" {
				if op.Block != "" || op.Key == "" || keys[op.Key] || len(op.Key) > 100 || md == "" {
					return invalid{errors.New("each insert needs new text and a unique key")}
				}
				if _, ok := ids[op.After]; op.After != "" && !ok {
					return ErrBlockNotFound
				}
				keys[op.Key] = true
				var blockID string
				if request == "" {
					blockID = newID(8)
				} else {
					blockID = textInsertID(id, request, len(ack))
					if _, ok := ids[blockID]; ok || previous[blockID] {
						return ErrNewerVersion
					}
				}
				b := Block{ID: blockID, MD: md, Version: version, Since: version, Updated: at, Author: AuthorUser}
				after[op.After] = append(after[op.After], b)
				ack = append(ack, TextAck{Key: op.Key, ID: b.ID})
				continue
			}
			if seen[op.Block] || op.Base <= 0 {
				return invalid{errors.New("provide a base version and edit each block only once")}
			}
			seen[op.Block] = true
			i, ok := ids[op.Block]
			if !ok {
				for j := len(d.Deleted) - 1; j >= 0; j-- {
					if b := d.Deleted[j]; b.ID == op.Block {
						return &ConflictError{Block: Block{ID: b.ID, Version: b.Version, Updated: b.Updated, Author: b.Author}}
					}
				}
				return ErrBlockNotFound
			}
			b := d.Blocks[i]
			if b.Version != op.Base {
				return &ConflictError{Block: b}
			}
			b.Version, b.Updated, b.Author = version, at, AuthorUser
			switch op.Op {
			case "delete":
				deleted[b.ID] = true
				d.Deleted = append(d.Deleted, b)
			case "replace":
				if md == "" {
					return invalid{errors.New("replacement text required")}
				}
				b.MD = md
				d.Blocks[i] = b
			default:
				return invalid{errors.New("unknown text edit")}
			}
		}
		next := make([]Block, 0, len(d.Blocks)+len(ack)-len(deleted))
		next = append(next, after[""]...)
		for _, b := range d.Blocks {
			if !deleted[b.ID] {
				next = append(next, b)
			}
			next = append(next, after[b.ID]...)
		}
		d.Blocks = next
		return nil
	})
	if e == nil && replay > 0 {
		return replay, ack, nil
	}
	if e != nil {
		return 0, nil, e
	}
	return d.Version, ack, nil
}
