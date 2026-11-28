package telegram

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"gregal/internal/agent"

	"gregal/internal/tools"
)

// A checklist created by this request must still enforce completion. It must
// never overwrite another owner's pending work in the process-global store.
func TestTelegramCurrentChecklistStillNudges(t *testing.T) {
	tools.TodoSet([]tools.TodoItem{{Title: "altre xat", Status: "pending"}})
	t.Cleanup(tools.TodoClear)
	previous := tools.TodoList()
	tg := newFakeTG(t)
	model := newFakeLLM(t,
		replyToolCall("todowrite", `{"items":[{"title":"pas actual","status":"pending"}]}`),
		replyText("Fet."),
		replyToolCall("todowrite", `{"items":[{"title":"pas actual","status":"done"}]}`),
		replyText("Feina actual acabada."),
	)
	bot, _, _ := testBot(t, tg, model, nil)
	bot.handleMessage(context.Background(), msg(1234567, "Fes la tasca actual amb checklist"))
	model.mu.Lock()
	calls := model.calls
	bodies := append([]string(nil), model.bodies...)
	model.mu.Unlock()
	if calls != 4 || len(bodies) < 3 || !strings.Contains(bodies[2], agent.GuiaTodosPendents) {
		t.Fatalf("current request must get one completion nudge then finish; calls=%d", calls)
	}
	if !reflect.DeepEqual(previous, tools.TodoList()) {
		t.Fatal("todowrite modified another owner's checklist")
	}
	if _, ok := tg.find("Feina actual acabada"); !ok {
		t.Fatal("current task did not finish")
	}
}
