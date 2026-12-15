package tools

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
)

// Same cap for direct reads and the session-aware reader used by the agent.
// A file can grow while it is being read, so checking Size alone is not enough.
func readSource(path string, allowPrefix bool) ([]byte, os.FileInfo, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return nil, nil, err
	}
	if !fi.Mode().IsRegular() {
		return nil, nil, fmt.Errorf("%s is not a regular file", path)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = f.Close() }()
	fi, err = f.Stat()
	if err != nil {
		return nil, nil, err
	}
	if !fi.Mode().IsRegular() {
		return nil, nil, fmt.Errorf("%s is not a regular file", path)
	}
	tooLarge := func() error { return fmt.Errorf("%s is too large to edit (limit %d bytes)", path, MaxCaptureBytes) }
	if !allowPrefix && fi.Size() > MaxCaptureBytes {
		return nil, nil, tooLarge()
	}
	var buf bytes.Buffer
	buf.Grow(int(min(fi.Size(), MaxCaptureBytes)) + bytes.MinRead + 1)
	if _, err = buf.ReadFrom(io.LimitReader(f, MaxCaptureBytes+1)); err != nil {
		return nil, nil, err
	}
	data := buf.Bytes()
	if len(data) > MaxCaptureBytes {
		if !allowPrefix {
			return nil, nil, tooLarge()
		}
		data = data[:MaxCaptureBytes]
	}
	return data, fi, nil
}

func readForEdit(path string) ([]byte, error) {
	data, _, err := readSource(path, false)
	return data, err
}

func prefixNotice(fi os.FileInfo) string {
	if fi.Size() > MaxCaptureBytes {
		return fmt.Sprintf("…(file of %d bytes: only the first %d)\n", fi.Size(), MaxCaptureBytes)
	}
	return ""
}

// ReadVersion is a short-lived receipt for a specific observation. It is
// never serialized in a task. Large logs are tracked by the actual observed
// prefix plus file size and modification time, not by reading the entire log.
type ReadVersion struct {
	hash           [sha256.Size]byte
	size, modified int64
}

func readVersion(raw []byte, fi os.FileInfo) ReadVersion {
	v := ReadVersion{hash: sha256.Sum256(raw), size: int64(len(raw))}
	if fi != nil && fi.Size() > MaxCaptureBytes {
		v.size = fi.Size()
		v.modified = fi.ModTime().UnixNano()
	}
	return v
}

// LastRead returns the version of the bytes actually passed to llegeix,
// without a second read between the tool call and its receipt.
func (s *Seguiment) LastRead(path string) (ReadVersion, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.fitxers[clau(path)]
	if st == nil || !st.observed {
		return ReadVersion{}, false
	}
	return st.version, true
}

// Current rechecks a project file under the workspace root without ever
// following a link outside the workspace or retaining the contents.
func (v ReadVersion) Current(root *os.Root, rel string) bool {
	fi, err := root.Stat(rel)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() != v.size {
		return false
	}
	f, err := root.Open(rel)
	if err != nil {
		return false
	}
	defer func() { _ = f.Close() }()
	fi, err = f.Stat()
	if err != nil || !fi.Mode().IsRegular() || fi.Size() != v.size || v.size > MaxCaptureBytes && fi.ModTime().UnixNano() != v.modified {
		return false
	}
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, MaxCaptureBytes))
	return err == nil && n == min(v.size, MaxCaptureBytes) && bytes.Equal(h.Sum(nil), v.hash[:])
}
