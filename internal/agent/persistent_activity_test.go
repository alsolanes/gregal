package agent

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestPersistentProgressDescribesOnlyAuthorizedOperations(t *testing.T) {
	var got []PersistentActivity
	o := PersistentOptions{Activity: func(event PersistentActivity) { got = append(got, event) }}
	b := persistentTools{opts: o, round: 3}
	b.toolActivity(1, "read", "src/index.go")(true)
	b.toolActivity(2, "bash", "PRIVATE COMMAND")(false)
	b.toolActivity(3, "read", "../outside.txt")(false)
	b.toolActivity(4, "read", "bad\nname")(false)
	b.toolActivity(5, "write", "file\u202e.txt")(true)
	o.retryActivity(3)(1, 6, 1234*time.Millisecond)
	if len(got) != 11 || got[0].Kind != "read" || got[0].File != "src/index.go" || got[1].State != "ok" || got[1].ElapsedMS < 1 || got[3].State != "failed" || got[10].WaitMS != 1234 || got[10].Attempt != 2 || got[10].Round != 3 {
		t.Fatalf("events: %+v", got)
	}
	raw, _ := json.Marshal(got)
	for _, s := range []string{"PRIVATE", "outside", "bad", "file\u202e"} {
		if strings.Contains(string(raw), s) {
			t.Errorf("unexpected detail %s", s)
		}
	}
}
