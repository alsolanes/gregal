package gdocs

import (
	"os"
	"testing"
)

// A project's location only supplies the hash for Store.Dir. A temporary
// project alone is not enough to isolate test and benchmark documents.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "gregal-docs-test-")
	if err != nil {
		panic(err)
	}
	if err = os.Setenv("GREGAL_DATA_DIR", dir); err != nil {
		panic(err)
	}
	status := m.Run()
	if err = os.RemoveAll(dir); err != nil {
		panic(err)
	}
	os.Exit(status)
}
