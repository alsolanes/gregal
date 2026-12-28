package agent

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"io"
	"strings"

	"gregal/internal/llm"
)

// Keep only fingerprints, never copies of command output. An alternating
// sequence is evidence of a stall only if *both* the actual calls and all
// their results repeat in the same order. IDs change on every request.
const maxStepPeriod = 6

const GuiaCicleRepetit = "REPEATED SEQUENCE: you completed the same sequence of tool calls three times with identical results. Stop this sequence. Use the evidence you have, try a genuinely different approach, or explain what is blocking you. If a job is still running, use bash_output with a bounded wait on its job ID."

type stepSequence struct {
	recent    [maxStepPeriod][sha256.Size]byte
	matches   [maxStepPeriod]int
	filled    int
	repeating bool
}

// observe sees a completed step, before reminders or other model-only text
// are added. The callback supplies the call, raw output and presence of images.
func (s *stepSequence) observe(n int, at func(int) (llm.ToolCall, string, bool)) (guide string, stuck bool) {
	if n == 0 {
		return "", false
	}
	h := sha256.New()
	add := func(v string) {
		var length [8]byte
		binary.LittleEndian.PutUint64(length[:], uint64(len(v)))
		h.Write(length[:])
		_, _ = io.WriteString(h, v)
	}
	poll := false
	for i := 0; i < n; i++ {
		call, out, images := at(i)
		name, args := call.Function.Name, call.Function.Arguments
		// Screenshots can change without changes to the caption.
		if images {
			*s = stepSequence{}
			return "", false
		}
		// The process header carries job id, state and total lines. Neither
		// a different wait duration nor a longer tail proves new progress.
		if name == "bash_output" && procesEnMarxa(out) {
			if strings.HasPrefix(out, "(") {
				_, out, _ = strings.Cut(out, "\n")
			}
			out, _, _ = strings.Cut(out, "\n")
			args = ""
		}
		poll = poll || name == "bash_output"
		add(name)
		add(cycleArguments(name, args))
		add(out)
	}
	var sum [sha256.Size]byte
	h.Sum(sum[:0])
	return s.record(sum, n > 1 || poll)
}

func cycleArguments(name, args string) string {
	if name == "bash" {
		// A model may change the description of the same command.
		args = DoomSig(name, args)
	} else if fields := loopFields(args); fields != nil {
		// Ordering and whitespace between JSON fields are immaterial.
		ordered, _ := json.Marshal(fields)
		args = string(ordered)
	}
	return strings.TrimSpace(args)
}

func (s *stepSequence) record(sum [sha256.Size]byte, checkSingle bool) (guide string, stuck bool) {
	s.repeating = false
	for i := 0; i < s.filled; i++ {
		if s.recent[i] == sum {
			s.matches[i]++
			s.repeating = s.repeating || s.matches[i] > i
		} else {
			s.matches[i] = 0
		}
	}
	copy(s.recent[1:], s.recent[:])
	s.recent[0] = sum
	s.filled = min(s.filled+1, len(s.recent))
	// At period p, 2p successive matches mean three whole copies. Use the
	// shortest period so rotations and multiples don't each emit a warning.
	for i, matches := range s.matches {
		p := i + 1
		if matches < 2*p {
			continue
		}
		if p == 1 {
			// Single ordinary calls are handled before execution by Note.
			if checkSingle && (matches+1)%3 == 0 {
				return GuiaLotRepetit, matches+1 >= 6
			}
			return "", false
		}
		if matches == 2*p {
			return GuiaCicleRepetit, false
		}
		return "", matches >= 4*p
	}
	return "", false
}

func (s *stepSequence) messages(calls []llm.ToolCall, h []llm.Message) (string, bool) {
	results := h[len(h)-len(calls):]
	return s.observe(len(calls), func(i int) (llm.ToolCall, string, bool) {
		return calls[i], results[i].Content, len(results[i].Images) > 0
	})
}
