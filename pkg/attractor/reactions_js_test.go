//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"
	"testing"

	"github.com/0magnet/chaosrack/pkg/racklink"
)

// A reaction is kept with the audio clock's time, and read back from a
// time on.
func TestReactionsAreKeptOnTheAudioClock(t *testing.T) {
	oldCtx, oldKept := sharedAudioCtx, reactionStrip.kept
	defer func() { sharedAudioCtx, reactionStrip.kept = oldCtx, oldKept }()
	reactionStrip.kept = nil
	sharedAudioCtx = js.ValueOf(map[string]any{"currentTime": 3.5})
	reactionAdd("up")
	reactionAdd("note") // no note written: nothing to keep
	sharedAudioCtx = js.ValueOf(map[string]any{"currentTime": 7.25})
	reactionAdd("more")
	all, err := inPageRack{}.Reactions(-1)
	if err != nil {
		t.Fatal(err)
	}
	if len(all.Reactions) != 2 || all.Reactions[0].Kind != "up" || all.Reactions[0].At != 3.5 || all.Reactions[1].At != 7.25 || all.Now != 7.25 {
		t.Fatalf("reactions %+v", all)
	}
	if later, err := (inPageRack{}).Reactions(5); err != nil || len(later.Reactions) != 1 || later.Reactions[0].Kind != "more" {
		t.Errorf("since 5: %+v", later)
	}
	if all.Reactions[0].Wall <= 0 {
		t.Errorf("no wall clock time: %+v", all.Reactions[0])
	}
}

func TestAnAgentsCallsAreTold(t *testing.T) {
	for req, want := range map[string]bool{
		`{"id":1,"op":"observestart"}`: true,
		`{"id":2,"op":"reactions"}`:    true,
		`{"id":3,"op":"controls"}`:     false,
		`not json`:                     false,
	} {
		if got := racklink.AgentCall([]byte(req)); got != want {
			t.Errorf("%s is an agent's: %v", req, got)
		}
	}
}
