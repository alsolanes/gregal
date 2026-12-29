package web

import (
	"gregal/internal/jobs"
	"gregal/internal/llm"
	"testing"
)

func TestAutomaticOrigin(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := remindTestServer(t)
	w, _ := s.winds.ByID("xaloc")
	job := jobs.Job{ID: "test-alert", Wind: w.ID}
	text := "El tren surt a les 18 h."
	postWindMessageJob(s, w, "job", job.ID, text)
	postWindMessageJob(s, w, "prep", "prep", "**NONE**")
	h := windHistory(s, w.ID)
	rows := petHistoryJSON(h.messages)
	if len(rows) != 1 || rows[0]["kind"] != "auto-job" || rows[0]["text"] != text {
		t.Fatal(rows)
	}
	if !s.repeatedWindAlert(job, text) || s.repeatedWindAlert(job, text+" Moll 2.") {
		t.Fatal("wrong change detection")
	}
	job.ID = "another"
	if s.repeatedWindAlert(job, text) {
		t.Fatal("unrelated alert")
	}
}

func TestOldNoticeOrigin(t *testing.T) {
	thread := "company-gregal"
	messages := []llm.Message{{ID: "a", Role: "assistant"}, {ID: "b", Role: "assistant"}, {ID: "c", Role: "assistant"}, {ID: "d", Role: "user"}, {ID: "e", Role: "assistant", Kind: "memory", Content: "NONE"}}
	var notices []windNovetat
	for _, m := range messages {
		n := windNovetat{Session: thread, Wind: "gregal", MessageID: m.ID, Source: "prep"}
		if m.ID == "b" {
			n.Source = "resposta"
		}
		if m.ID == "c" {
			n.Session = "company-gregal-s123"
		}
		notices = append(notices, n)
	}
	restoreAutomaticKinds(thread, messages, notices)
	rows := petHistoryJSON(messages)
	if len(rows) != 4 || rows[0]["kind"] != "auto-prep" || rows[1]["kind"] != nil || rows[2]["kind"] != nil || rows[3]["kind"] != nil {
		t.Fatal(rows)
	}
}

func TestConciseNotice(t *testing.T) {
	for _, s := range []string{"- NONE", "**None**", "(res)", "null"} {
		if conciseNotice(s) != "" {
			t.Error(s)
		}
	}
	line := "A les 17 h tens una reunió."
	if conciseNotice(line+"\n"+line) != line {
		t.Fatal("repeated line")
	}
	if conciseNotice("El gat es diu None.") == "" {
		t.Fatal("ordinary content")
	}
}
