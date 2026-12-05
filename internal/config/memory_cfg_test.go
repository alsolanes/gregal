package config

import (
	"testing"
	"time"
)

func TestMemoryReviewDue(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.Local)
	three := []Record{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	var c MemoryCfg
	if MemoryReviewDue(MemoryDoc{Records: three[:2]}, c, now) {
		t.Fatal("two records are not worth a review")
	}
	if !MemoryReviewDue(MemoryDoc{Records: three}, c, now) {
		t.Fatal("never reviewed: due")
	}
	if MemoryReviewDue(MemoryDoc{Records: three, LastReview: "2026-11-29", NewSince: 3}, c, now) {
		t.Fatal("recent review with few changes: not due")
	}
	if !MemoryReviewDue(MemoryDoc{Records: three, LastReview: "2026-11-29", NewSince: 10}, c, now) {
		t.Fatal("10 new records: due")
	}
	if !MemoryReviewDue(MemoryDoc{Records: three, LastReview: "2026-10-01", NewSince: 1}, c, now) {
		t.Fatal("old review with changes: due")
	}
	if MemoryReviewDue(MemoryDoc{Records: three, LastReview: "2026-10-01", NewSince: 0}, c, now) {
		t.Fatal("old review without changes: nothing to do")
	}
	custom := MemoryCfg{Review: MemoryReviewCfg{EveryNew: 2}}
	if !MemoryReviewDue(MemoryDoc{Records: three, LastReview: "2026-11-29", NewSince: 2}, custom, now) {
		t.Fatal("every_new from config")
	}
	off := MemoryCfg{Review: MemoryReviewCfg{Enabled: "off"}}
	if MemoryReviewDue(MemoryDoc{Records: three}, off, now) {
		t.Fatal("disabled")
	}
}
