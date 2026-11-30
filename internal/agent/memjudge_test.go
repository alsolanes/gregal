package agent

import (
	"context"
	"errors"
	"strings"
	"testing"

	"gregal/internal/config"
)

func judgeSays(v MemoryVerdict) MemoryJudge {
	return func(context.Context, string, []config.Record) (MemoryVerdict, error) { return v, nil }
}

// savedBase desa el record de partida i en torna el camí i l'id.
func savedBase(t *testing.T) (string, string) {
	t.Helper()
	path := t.TempDir() + "/memory.md"
	base, err := SaveMemoryRecord(context.Background(), nil, path, "ordre", "Run the tests with go test ./internal/<pkg>")
	if err != nil || base.Action != config.SaveAdded {
		t.Fatalf("base=%+v err=%v", base, err)
	}
	return path, base.Record.ID
}

func TestSaveMemoryRecordSameAndUpdate(t *testing.T) {
	ctx := context.Background()
	path, id := savedBase(t)
	// El mateix dit gairebé igual: no cal ni el jutge, es renova.
	called := false
	spy := func(context.Context, string, []config.Record) (MemoryVerdict, error) {
		called = true
		return MemoryVerdict{}, nil
	}
	res, _ := SaveMemoryRecord(ctx, spy, path, "ordre", "run the tests with go test ./internal/<pkg>.")
	if res.Action != config.SaveRefreshed || called {
		t.Fatalf("near duplicate: res=%+v judge called=%v", res, called)
	}
	// Actualització: es reescriu l'existent, no se'n crea cap altre.
	res, _ = SaveMemoryRecord(ctx, judgeSays(MemoryVerdict{Verdict: VerdictUpdate, ID: id, Text: "Run the tests with go test ./internal/<pkg>; ./... takes 8 minutes"}), path, "ordre", "go test ./... takes about 8 minutes, run the tests per package")
	if res.Action != config.SaveUpdated || res.Record.ID != id {
		t.Fatalf("update: %+v", res)
	}
	if n := len(config.LoadMemoryDoc(path).Records); n != 1 {
		t.Fatalf("update created a record: %d", n)
	}
}

func TestSaveMemoryRecordContradictionWaitsForTheUser(t *testing.T) {
	path, id := savedBase(t)
	// L'id inventat pel model es corregeix al candidat més semblant.
	res, _ := SaveMemoryRecord(context.Background(), judgeSays(MemoryVerdict{Verdict: VerdictContradiction, ID: "made-up"}), path, "ordre", "Never run the tests per package, always go test ./...")
	if res.Action != config.SavePending || res.Record.Conflict != id {
		t.Fatalf("contradiction: %+v", res)
	}
	d := config.LoadMemoryDoc(path)
	if old, _ := d.Find(id); old.Text != "Run the tests with go test ./internal/<pkg>" {
		t.Fatalf("the old record must stay as it was: %+v", old)
	}
	if p := d.PromptText(); !strings.Contains(p, "Pending") || !strings.Contains(p, "Never run the tests") {
		t.Fatalf("pending conflict not in prompt: %s", p)
	}
	// L'agent ho pregunta i la persona tria el nou.
	err := config.UpdateMemoryFile(path, func(d *config.MemoryDoc) error {
		if _, ok := d.ResolveConflict(res.Record.ID, config.KeepNew); !ok {
			return errors.New("not resolved")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	d = config.LoadMemoryDoc(path)
	if len(d.Records) != 1 || d.Records[0].ID != id || !strings.HasPrefix(d.Records[0].Text, "Never run") {
		t.Fatalf("after resolve: %+v", d.Records)
	}
}
