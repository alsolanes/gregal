package config

import (
	"strings"
	"time"
)

// MemoryCfg governa la higiene de la memòria persistent (memory.md de
// l'usuari i .gregal/memory.md del projecte). Sense secció `memory:` tot
// queda encès amb els valors per defecte.
//
//	memory:
//	  review:
//	    enabled: on        # off = mai no es revisa sola
//	    every_new: 10      # revisa quan hi ha 10 records nous o canviats…
//	    every_days: 30     # …o quan l'última revisió té 30 dies i hi ha canvis
//	  conflict_check: on   # off = les notes automàtiques no es comparen amb el model
type MemoryCfg struct {
	Review        MemoryReviewCfg `yaml:"review,omitempty"`
	ConflictCheck string          `yaml:"conflict_check,omitempty"`
}

// MemoryReviewCfg és la revisió periòdica.
type MemoryReviewCfg struct {
	Enabled   string `yaml:"enabled,omitempty"`
	EveryNew  int    `yaml:"every_new,omitempty"`
	EveryDays int    `yaml:"every_days,omitempty"`
}

// Valors per defecte de la revisió.
const (
	DefaultMemoryReviewEveryNew  = 10
	DefaultMemoryReviewEveryDays = 30
	// minRecordsToReview: amb menys records no hi ha res a fusionar.
	minRecordsToReview = 3
)

func memoryFlagOff(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "off", "false", "no", "0", "disabled":
		return true
	}
	return false
}

// ReviewEnabled diu si la revisió periòdica és activa.
func (m MemoryCfg) ReviewEnabled() bool { return !memoryFlagOff(m.Review.Enabled) }

// ConflictCheckEnabled diu si les notes automàtiques es comparen amb el
// model abans de desar-les.
func (m MemoryCfg) ConflictCheckEnabled() bool { return !memoryFlagOff(m.ConflictCheck) }

// ReviewEveryNew és el nombre de records nous que dispara una revisió.
func (m MemoryCfg) ReviewEveryNew() int {
	if m.Review.EveryNew > 0 {
		return m.Review.EveryNew
	}
	return DefaultMemoryReviewEveryNew
}

// ReviewEveryDays és l'edat màxima de l'última revisió (si hi ha canvis).
func (m MemoryCfg) ReviewEveryDays() int {
	if m.Review.EveryDays > 0 {
		return m.Review.EveryDays
	}
	return DefaultMemoryReviewEveryDays
}

// MemoryReviewDue diu si toca revisar el document:
//   - mai revisat (un fitxer vell o nou) i ja té prou records, per
//     classificar-los i fer-ne l'índex;
//   - EveryNew records nous o canviats des de l'última revisió;
//   - l'última revisió té EveryDays dies o més i hi ha hagut algun canvi.
func MemoryReviewDue(d MemoryDoc, c MemoryCfg, now time.Time) bool {
	if !c.ReviewEnabled() {
		return false
	}
	active := 0
	for _, r := range d.Records {
		if r.Conflict == "" {
			active++
		}
	}
	if active < minRecordsToReview {
		return false
	}
	if d.LastReview == "" {
		return true
	}
	if d.NewSince >= c.ReviewEveryNew() {
		return true
	}
	last, err := time.ParseInLocation(memoryDateLayout, d.LastReview, now.Location())
	if err != nil {
		return true
	}
	return d.NewSince > 0 && now.Sub(last) >= time.Duration(c.ReviewEveryDays())*24*time.Hour
}
