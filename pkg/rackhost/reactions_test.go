package rackhost

import (
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/racklink"
)

// The strip is up while an agent plays, and what is pressed is there to read.
func TestTheReactionStripFollowsAnAgent(t *testing.T) {
	r := newRack(t)
	if r.ReactionsShown() {
		t.Error("the strip is up with no agent")
	}
	r.AgentCalled()
	if !r.ReactionsShown() {
		t.Error("the strip is not up after an agent's call")
	}
	r.reactions.called.Store(time.Now().Add(-racklink.ReactionsShownFor - time.Second).UnixMilli())
	if r.ReactionsShown() {
		t.Error("the strip is still up long after the last call")
	}
	r.ReactionAdd("down", "too loud")
	got, err := r.ReactionsRead(0)
	if err != nil || len(got.Reactions) != 1 || got.Reactions[0].Note != "too loud" || got.Reactions[0].At > got.Now {
		t.Errorf("read %+v, %v", got, err)
	}
}
