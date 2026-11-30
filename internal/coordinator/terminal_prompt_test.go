package coordinator

import (
	"context"
	"reflect"
	"testing"

	"github.com/0cv/herdr-mobile-relay/internal/herdr"
	"github.com/0cv/herdr-mobile-relay/internal/protocol"
)

func TestSubmitPromptRoutesPlainTerminalThroughPaneInput(t *testing.T) {
	client := newFakeBackend()
	state := NewState(testLogger())
	state.CommitInventory([]*AgentState{{
		PaneID: "pane-1", TerminalID: "terminal-1", WorkspaceID: "workspace-1", TabID: "tab-1",
		Terminal: true, Status: "idle",
	}}, state.RevisionCounter())
	dispatcher := newTestDispatcher(t, client, state)

	result := dispatcher.Handle(context.Background(), protocol.Inbound{
		Type: "submit_prompt", RequestID: "terminal-command", PaneID: "pane-1", Text: "ls -la",
	})
	if result == nil || !result.OK || result.Phase != "completed" {
		t.Fatalf("submit_prompt result = %+v", result)
	}
	inputs := client.callsTo("SendInput")
	want := herdr.PaneInput{Text: "ls -la", Keys: []string{"Enter"}}
	if len(inputs) != 1 || !reflect.DeepEqual(inputs[0].Args[1], want) {
		t.Fatalf("terminal input calls = %+v, want %+v", inputs, want)
	}
	if prompts := client.callsTo("Prompt"); len(prompts) != 0 {
		t.Fatalf("terminal prompt reached agent.prompt: %+v", prompts)
	}
}
