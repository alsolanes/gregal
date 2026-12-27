package agent

import (
	"gregal/internal/llm"
	"strings"
	"testing"
)

func BenchmarkHistoryPreparation(b *testing.B) {
	h := make([]llm.Message, 600)
	for i := range h {
		h[i] = llm.Message{Role: []string{"user", "assistant", "tool"}[i%3], SpeakerName: "Xaloc", Content: strings.Repeat("Línia de context 日本語. ", 60)}
	}
	b.Run("Gabinet", func(b *testing.B) {
		for b.Loop() {
			TranscriptDigestSpeakers(h, 6000)
		}
	})
	b.Run("Recap", func(b *testing.B) {
		for b.Loop() {
			TranscriptDigest(h, 24000)
		}
	})
	b.Run("Compact", func(b *testing.B) {
		for b.Loop() {
			splitText(convoText(h), 24000)
		}
	})
}

func TestDigestSuffixWithCalls(t *testing.T) {
	h := []llm.Message{{Role: "system", Content: "ignore"}, {Role: "user", Content: "hola 🌍"}, {Role: "assistant", SpeakerName: "Xaloc", Content: "d'acord", ToolCalls: []llm.ToolCall{crida("read", "a   b"), crida("grep", "龍")}}, {Role: "tool", Name: "grep", Content: "útil"}}
	all := []rune("USER: hola 🌍\nASSISTANT Xaloc: d'acord\nTOOL CALL read a b\nTOOL CALL grep 龍\nTOOL RESULT grep: útil")
	for n := 1; n <= len(all)+1; n++ {
		want := string(all)
		if n < len(all) {
			want = "…(earlier part omitted)\n" + string(all[len(all)-n:])
		}
		if got := TranscriptDigestSpeakers(h, n); got != want {
			t.Fatalf("budget %d: %q, want %q", n, got, want)
		}
	}
}

func TestSplitTextRuneParity(t *testing.T) {
	for _, s := range []string{"", "no newline", "🐈\n世界\n\n\naeiouàèí", "\n\n\n\n", strings.Repeat("escrit\n動作\n", 23)} {
		for size := 1; size <= 32; size++ {
			r := []rune(s)
			var want []string
			for len(r) > size {
				cut := size
				for i := size; i > size/2; i-- {
					if r[i] == '\n' {
						cut = i
						break
					}
				}
				want = append(want, string(r[:cut]))
				r = r[cut:]
			}
			want = append(want, string(r))
			got := splitText(s, size)
			if len(got) != len(want) || strings.Join(got, "|") != strings.Join(want, "|") {
				t.Fatalf("size=%d got %q want %q", size, got, want)
			}
		}
	}
}
