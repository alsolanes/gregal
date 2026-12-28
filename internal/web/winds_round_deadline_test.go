package web

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"gregal/internal/agent"
	"gregal/internal/llm"
)

// A tool can settle after the live round has also exceeded its hard stop.
// Nothing should summarize it only to ask the same question in the next leg.
func TestWindHandoffAfterHardDeadline(t *testing.T) {
	for _, tc := range []struct {
		name, result string
		effect       bool
	}{
		{"completed", "saved", false},
		{"unknown", windInterruptedResult, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				withFastWindClock(t, time.Second)
				ctx, cancel := withWindTurnClock(t.Context())
				defer cancel()
				ctx.Value(windClockKey{}).(*windTurnClock).yieldBetweenSteps()
				executed, proposals, summaries := 0, 0, 0
				call := encTC("once", "write", `{"path":"report.txt","content":"new"}`)
				loop := agent.Loop{SenseTancarPassos: true, MaxSteps: 4, Lang: "ca"}
				loop.Step = func(ctx context.Context, h []llm.Message) (string, []llm.ToolCall, error) {
					if ctx.Err() != nil {
						return "", nil, ctx.Err()
					}
					proposals++
					if proposals == 1 {
						return "", []llm.ToolCall{call}, nil
					}
					if h[len(h)-1].Content != tc.result {
						t.Errorf("wrong continuation: %+v", h)
					}
					return "He revisat el resultat.", nil, nil
				}
				loop.Decide = func(string, string) (string, string) { return "allow", "" }
				loop.RunTool = func(c context.Context, _, _ string) (string, []string, error) {
					executed++
					time.Sleep(3 * time.Second)
					if tc.effect {
						return "", nil, c.Err()
					}
					return "saved", nil, nil
				}
				loop.Finalize = func(context.Context, []llm.Message) (string, error) { summaries++; return "Extra synthesis", nil }
				_, h, err := loop.Run(ctx, "Desa l’informe")
				if err != nil || !loop.Esgotat || loop.Parcial || summaries != 0 {
					t.Fatalf("err %v, exhausted %v, partial %v, summaries %d", err, loop.Esgotat, loop.Parcial, summaries)
				}
				if (len(interruptedWindCalls(h)) == 1) != tc.effect {
					t.Fatalf("wrong interruption status: %+v", h)
				}
				out, _, err := loop.Segueix(t.Context())
				if err != nil || out != "He revisat el resultat." || executed != 1 || proposals != 2 {
					t.Errorf("%v output %q, executed %d, proposals %d", err, out, executed, proposals)
				}
			})
		})
	}
}

func TestWindHandoffPreservesCompleteAnswer(t *testing.T) {
	ctx, cancel := context.WithDeadline(t.Context(), time.Unix(1, 0))
	defer cancel()
	for _, tc := range []struct {
		out    encarrecLegOut
		resume bool
	}{
		{encarrecLegOut{res: exploracio{text: "Aquest és el resultat."}}, false},
		{encarrecLegOut{res: exploracio{text: "partial", parcial: true}}, true},
		{encarrecLegOut{res: exploracio{esgotat: true}}, true},
		{encarrecLegOut{err: context.DeadlineExceeded}, true},
		{encarrecLegOut{}, true},
	} {
		if tc.out.expired(ctx) != tc.resume || tc.out.expired(t.Context()) {
			t.Errorf("unexpected leg decision: %+v", tc.out.res)
		}
	}
}

func TestWindHandoffDoesNotFinalizeExpiredRequest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		calls, summaries := 0, 0
		l := agent.Loop{SenseTancarPassos: true, MaxSteps: 5}
		l.Step = func(ctx context.Context, h []llm.Message) (string, []llm.ToolCall, error) {
			calls++
			if calls == 1 {
				return "", []llm.ToolCall{encTC("check", "read", `{"path":"file.txt"}`)}, nil
			}
			<-ctx.Done()
			return "", nil, ctx.Err()
		}
		l.Decide = func(string, string) (string, string) { return "allow", "" }
		l.RunTool = func(context.Context, string, string) (string, []string, error) { return "evidence", nil, nil }
		l.Finalize = func(context.Context, []llm.Message) (string, error) { summaries++; return "Extra", nil }
		_, h, err := l.Run(ctx, "Consulta")
		if err != nil || !l.Esgotat || calls != 2 || summaries != 0 || h[len(h)-1].Content != "evidence" {
			t.Fatalf("err %v exhausted %t calls %d summaries %d", err, l.Esgotat, calls, summaries)
		}
	})
}
