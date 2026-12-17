package rackhost

import (
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/frametrace"
)

// A probe keeps the frames drawn and a control set between them, and not a
// control set to the value it has.
func TestAProbeKeepsFramesAndChanges(t *testing.T) {
	r := newRack(t)
	if err := r.FrameProbeStart(); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	for i := range 10 {
		r.frames.drawn(now.Add(time.Duration(i) * 16 * time.Millisecond))
	}
	set(t, r, "gen-x-lvl", "40")
	set(t, r, "gen-x-lvl", "40")
	tl, err := r.FrameProbeStop()
	if err != nil {
		t.Fatal(err)
	}
	if len(tl.Frames) != 9 || tl.Frames[0].MS != 16 {
		t.Errorf("frames %+v", tl.Frames)
	}
	if len(tl.Events) != 1 || tl.Events[0].Kind != frametrace.KindControl || tl.Events[0].What != "gen-x-lvl" {
		t.Errorf("events %+v", tl.Events)
	}
	if r.frames.probing() {
		t.Error("the probe runs after its stop")
	}
}
