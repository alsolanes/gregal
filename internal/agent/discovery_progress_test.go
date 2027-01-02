package agent

import (
	"fmt"
	"strings"
	"testing"
)

func TestNumberedInspectionCommands(t *testing.T) {
	for _, pattern := range []string{"cat license%d.txt", "head -n %d README", "tail -n +%d events", "rg key%d config", "grep 'id=%d' notes"} {
		var d DoomTracker
		for i := 1; i <= 8; i++ {
			sig := DoomSig("bash", fmt.Sprintf(`{"command":%q}`, fmt.Sprintf(pattern, i)))
			if d.Note(sig) || d.NoteOutCall(sig, "same content") {
				t.Errorf("%s refused or warned at %d", pattern, i)
				break
			}
		}
		same := DoomSig("bash", fmt.Sprintf(`{"command":%q}`, fmt.Sprintf(pattern, 8)))
		if d.Note(same) || !d.Note(same) {
			t.Errorf("exact repetition missed: %s", pattern)
		}
	}
	for _, pattern := range []string{"cat a > report%d", "rg --pre run%d text", "cat log && ./test%d", "build%d"} {
		var d DoomTracker
		for i := 1; i <= 4; i++ {
			sig := DoomSig("bash", fmt.Sprintf(`{"command":%q}`, fmt.Sprintf(pattern, i)))
			if d.Note(sig) != (i == 4) {
				t.Fatalf("lost counter detection %s", pattern)
			}
		}
	}
}

func TestDiscoveryTracksLatestObservationPerRequest(t *testing.T) {
	read := func(file, out string) Execucio {
		return Execucio{Call: cridaProva(file, "read", fmt.Sprintf(`{"path":%q}`, file)), Sortida: out}
	}
	d := discovery{enabled: true}
	for i := 0; i < 12; i++ {
		if guide := d.observe([]Execucio{read(fmt.Sprintf("dir%d/config", i), "default")}); guide != "" || d.stale != 0 {
			t.Fatalf("distinct file at %d: %s", i, guide)
		}
	}
	for _, out := range []string{"one", "two", "one", "two", "one"} {
		if g := d.observe([]Execucio{read("status", out)}); g != "" || d.stale != 0 {
			t.Fatalf("changed back to %q: %s", out, g)
		}
	}
	for i := 0; i < 3; i++ {
		if g := d.observe([]Execucio{read("status", "one")}); (g != "") != (i == 2) {
			t.Fatalf("unchanged status at %d: %s", i, g)
		}
	}
}

func TestDiscoveryProgressIndependentOfBatchOrder(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		d := discovery{enabled: true}
		old := Execucio{Call: cridaProva("1", "read", `{"path":"old"}`), Sortida: "a"}
		d.observe([]Execucio{old})
		for i := 0; i < 5; i++ {
			fresh := Execucio{Call: cridaProva("2", "read", `{"path":"new"}`), Sortida: fmt.Sprint(i)}
			batch := []Execucio{fresh, old}
			if reverse {
				batch[0], batch[1] = batch[1], batch[0]
			}
			if g := d.observe(batch); g != "" || d.stale != 0 {
				t.Fatalf("reverse=%v step=%d stale=%d", reverse, i, d.stale)
			}
		}
	}
}

func TestDiscoveryFailedInspectionCannotReuseEarlierSuccess(t *testing.T) {
	d := discovery{enabled: true}
	c := cridaProva("read", "bash", `{"command":"cat config"}`)
	d.observe([]Execucio{{Call: c, Sortida: "ok"}})
	if len(d.seen) != 1 {
		t.Fatal("missing initial read")
	}
	code := 1
	for i, r := range []Execucio{
		{Call: c, CommandExit: &code, Sortida: "unavailable"},
		{Call: c, Sortida: "ERROR: missing"},
		{Call: c, Sortida: "TOOL DENIED"},
	} {
		if g := d.observe([]Execucio{r}); len(d.seen) != 0 || (g != "") != (i == 2) {
			t.Fatalf("step %d: seen %d guide %q", i, len(d.seen), g)
		}
	}
}

func TestDiscoveryEmptySearchStillGuides(t *testing.T) {
	d := discovery{enabled: true}
	for i := 0; i < 10; i++ {
		c := cridaProva(fmt.Sprint(i), "grep", fmt.Sprintf(`{"pattern":"item%d"}`, i))
		if g := d.observe([]Execucio{{Call: c, Sortida: "no matches"}}); (g != "") != (i == 9) {
			t.Fatalf("distinct search %d: %s", i, g)
		}
	}
}

func TestDiscoveryDoesNotFallBackToOldResult(t *testing.T) {
	read := cridaProva("r", "read", `{"path":"file"}`)
	for _, newer := range []Execucio{
		{Call: read, Sortida: strings.Repeat("x", 8193)},
		{Call: read, Sortida: "partial" + notaRetall},
		{Call: read, Sortida: "caption", Imatges: []string{"image"}},
		{Call: cridaProva("", "read", read.Function.Arguments), Sortida: "unpaired"},
	} {
		old := Execucio{Call: cridaProva("previous", "read", read.Function.Arguments), Sortida: "old"}
		for _, together := range []bool{false, true} {
			d := discovery{enabled: true}
			if together {
				d.observe([]Execucio{old, newer})
			} else {
				d.observe([]Execucio{old})
				d.observe([]Execucio{newer})
			}
			if len(d.seen) != 0 {
				t.Fatalf("stale descriptor retained (same batch=%v): %v", together, d.seen)
			}
		}
	}
}
