package tools

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestSessionBoundedReadsAndReceipts(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	}()
	name := "large.txt"
	path := filepath.Join(dir, name)
	body := bytes.Repeat([]byte("abcd\n"), MaxCaptureBytes/5+64)
	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatal(err)
	}
	s := nouSeguiment()
	raw, err := s.Read(path, 2, 1)
	if err != nil || !strings.Contains(raw, "only the first") || !strings.Contains(raw, "2|abcd") {
		t.Fatal(err, raw)
	}
	if err := s.GuardaEscriptura(path); err == nil {
		t.Fatal("prefix allowed a full file overwrite")
	}
	stamp, ok := s.LastRead(path)
	if !ok || !stamp.Current(root, name) {
		t.Fatal("read receipt not current")
	}
	if err := os.WriteFile(path, body[:MaxCaptureBytes], 0600); err != nil {
		t.Fatal(err)
	}
	if stamp.Current(root, name) {
		t.Fatal("truncation to same prefix not detected")
	}
	if err := s.GuardaEscriptura(path); err == nil {
		t.Fatal("truncation implicitly accepted")
	}
	if _, err = s.Read(path, 1, 1); err != nil {
		t.Fatal(err)
	}
	stamp, ok = s.LastRead(path)
	if !ok || !stamp.Current(root, name) {
		t.Fatal("wrong version")
	}
	body[10] = 'z'
	if err := os.WriteFile(path, body[:MaxCaptureBytes], 0600); err != nil {
		t.Fatal(err)
	}
	if stamp.Current(root, name) {
		t.Fatal("same-size edit not detected")
	}
	s.Coneix(path)
	if _, ok := s.LastRead(path); ok {
		t.Fatal("write acknowledgement is not a read")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if stamp.Current(root, name) {
		t.Fatal("removed file considered current")
	}
}

func TestNumberedReadBoundaries(t *testing.T) {
	for _, tc := range []struct {
		data         string
		start, limit int
		want         string
	}{
		{"", 0, 0, "1|\n"},
		{"a\nb\nc\n", 2, math.MaxInt, "2|b\n3|c\n4|\n"},
		{"a\nb\nc\n", 2, 2, "2|b\n3|c\n"},
		{"1\n\n4\n", 4, 1, "4|\n"},
		{"àç\r\nø", 1, 0, "1|àç\r\n2|ø\n"},
	} {
		r, err := llegeix("x", []byte(tc.data), tc.start, tc.limit)
		if err != nil || r.text != tc.want {
			t.Fatal(r, err)
		}
	}
	r, err := llegeix("x", []byte(strings.Repeat("💡", MaxOutputChars)+"\nfinal"), 1, 0)
	if err != nil || !utf8.ValidString(r.text) || !strings.HasSuffix(r.text, "(line truncated)\n2|final\n") {
		t.Fatal("long unicode line", err)
	}
	if _, err := llegeix("x", []byte("a"), math.MaxInt, 0); err == nil {
		t.Fatal("bad offset")
	}
}

func BenchmarkNumberedRead(b *testing.B) {
	for _, n := range []int{1024, MaxCaptureBytes} {
		b.Run(fmt.Sprintf("%d-bytes", n), func(b *testing.B) {
			data := bytes.Repeat([]byte("x\n"), n/2)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, err := llegeix("file", data, 1, 60); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
