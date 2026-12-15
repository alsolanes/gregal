package gdocs

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"time"
)

// RevisionPart addresses a paragraph, slide or worksheet cell.
// Only identifiers come from the client. Copy the original content from
// the stored, document-scoped revision after checking the current version.
type RevisionPart struct {
	Block    string `json:"block"`
	Cell     string `json:"cell,omitempty"`
	Reinsert bool   `json:"reinsert,omitempty"`
}

func (s *Store) RecoverParts(id, revision string, base int, parts []RevisionPart) (Doc, error) {
	if len(parts) == 0 || len(parts) > 256 {
		return Doc{}, invalid{errors.New("select 1 to 256 changes")}
	}
	from, err := s.RevisionDoc(id, revision)
	if err != nil {
		return Doc{}, err
	}
	old := make(map[string]Block, len(from.Blocks))
	for _, b := range from.Blocks {
		old[b.ID] = b
	}
	return s.change(id, func(d *Doc, v int, at time.Time) error {
		if d.Version != base || d.Kind != from.Kind || !d.Created.Equal(from.Created) {
			return ErrNewerVersion
		}
		current := make(map[string]int, len(d.Blocks))
		sameNames := len(from.Blocks) == len(d.Blocks)
		for i, b := range d.Blocks {
			current[b.ID] = i
			if from.Kind == KindSheet && old[b.ID].Name != b.Name {
				sameNames = false
			}
		}
		seen := make(map[RevisionPart]bool, len(parts))
		removed := map[string]bool{}
		patches := map[string]SheetPatch{}
		changed := false
		for _, p := range parts {
			i, ok := current[p.Block]
			b, exists := old[p.Block]
			if !exists || (!ok && !p.Reinsert) {
				return ErrBlockNotFound
			}
			if seen[p] || p.Block == "" || d.Kind != KindSheet && p.Cell != "" {
				return invalid{errors.New("duplicate or invalid selection")}
			}
			seen[p] = true
			if p.Reinsert {
				if ok || (d.Kind != KindDoc && d.Kind != KindDeck) {
					return invalid{errors.New("only a missing text block or slide can be reinserted")}
				}
				removed[p.Block] = true
				changed = true
				continue
			}
			now := &d.Blocks[i]
			switch d.Kind {
			case KindSheet:
				cell, e := cellAddress(p.Cell)
				if e != nil || cell != p.Cell || cell == "" {
					return invalid{errors.New("use a canonical cell address")}
				}
				raw, style := b.Cells[cell], b.Formats[cell]
				if raw == now.Cells[cell] && style == now.Formats[cell] {
					continue
				}
				// Old expressions must not bind to a different worksheet
				// that was created or renamed since the saved revision.
				if !sameNames && strings.HasPrefix(strings.TrimSpace(raw), "=") && strings.Contains(raw, "!") {
					return invalid{errors.New("sheet names changed since the saved formula")}
				}
				patch := patches[b.ID]
				if patch.Cells == nil {
					patch.Cells = map[string]string{}
					patch.Formats = map[string]CellFormat{}
				}
				patch.Cells[cell] = raw
				patch.Formats[cell] = style
				patches[b.ID] = patch
			case KindDoc, KindDeck:
				if now.MD == b.MD && reflect.DeepEqual(now.Slide, b.Slide) {
					continue
				}
				now.MD, now.Slide = b.MD, b.Slide
				now.Author, now.Version, now.Updated = AuthorUser, v, at
			default:
				return ErrNewerVersion
			}
			changed = true
		}
		if len(removed) > 0 {
			reinsertParts(d, from.Blocks, removed, current, v, at)
		}
		if !changed {
			return errNoDocChange
		}
		// Apply and validate only the affected inputs. Store.change then
		// recalculates dependent values once and notifies all open windows.
		for block, p := range patches {
			if e := applySheetPatch(d, block, p, AuthorUser, base, v, at); e != nil {
				return e
			}
		}
		return nil
	})
}

// Stay next to the closest surviving predecessor, or before the first
// surviving successor at the start. Never reorder current content. Traverse
// the old order once so selecting items in reverse order gives the same file.
func reinsertParts(d *Doc, before []Block, chosen map[string]bool, current map[string]int, v int, at time.Time) {
	gaps := map[int][]Block{}
	place := -1
	for _, b := range before {
		if i, exists := current[b.ID]; exists {
			if place == -1 && len(gaps[-1]) != 0 {
				gaps[i] = gaps[-1]
				delete(gaps, -1)
			}
			place = i + 1
			continue
		}
		if chosen[b.ID] {
			b.Author, b.Version, b.Since, b.Updated = AuthorUser, v, v, at
			gaps[place] = append(gaps[place], b)
		}
	}
	blocks := make([]Block, 0, len(d.Blocks)+len(chosen))
	for i, b := range d.Blocks {
		blocks = append(blocks, gaps[i]...)
		blocks = append(blocks, b)
	}
	blocks = append(blocks, gaps[len(d.Blocks)]...)
	d.Blocks = append(blocks, gaps[-1]...)
	d.Deleted = slices.DeleteFunc(d.Deleted, func(b Block) bool { return chosen[b.ID] })
}
