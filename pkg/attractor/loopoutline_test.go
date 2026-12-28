package attractor

import (
	"math"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/outline"
)

// flowKnobsSet turns flow mode's knobs, by the end of their ids, and puts them
// back when the test is over.
func flowKnobsSet(t *testing.T, mode string, set map[string]float32) {
	t.Helper()
	for _, p := range dynamics.Params(mode) {
		if v, ok := set[strings.TrimPrefix(p.ID, mode)]; ok {
			was := *p.Value
			t.Cleanup(func() { *p.Value = was })
			*p.Value = v
		}
	}
}

// loopAway is how far c is from loop l at worst, as a share of the farthest the
// loop goes from its middle, c being of any size.
func loopAway(l *dynamics.Loop, c *outline.Cycle) float64 {
	const places = 1024
	at, middle := make([]outline.Point, places), outline.Point{}
	for i := range at {
		p := l.At(l.Period * float64(i) / places)
		at[i] = outline.Point{p[0], p[1], p[2]}
		for a := range middle {
			middle[a] += at[i][a] / places
		}
	}
	drawn := c.Points(places)
	xy, xx, reach := 0.0, 0.0, 0.0
	for i := range at {
		far := 0.0
		for a := range middle {
			at[i][a] -= middle[a]
			far += at[i][a] * at[i][a]
			xy += at[i][a] * drawn[i][a]
			xx += drawn[i][a] * drawn[i][a]
		}
		reach = max(reach, math.Sqrt(far))
	}
	worst := 0.0
	for i := range at {
		off := 0.0
		for a := range middle {
			d := at[i][a] - drawn[i][a]*xy/xx
			off += d * d
		}
		worst = max(worst, math.Sqrt(off))
	}
	return worst / reach
}

// Every loop that a flow can be held on is played as it is. Frozen it keeps 24
// harmonics, which is enough for the simplest of nearly every flow.
func TestEveryFlowHeldPlaysItsLoop(t *testing.T) {
	flows, loops, near := 0, 0, 0
	for _, mode := range dynamics.ParamModes() {
		most := dynamics.HoldLoops(mode)
		if most == 0 {
			continue
		}
		flows++
		var frozen []float64
		for loop := 1; loop <= most; loop++ {
			loops++
			flowKnobsSet(t, mode, map[string]float32{dynamics.HoldSuffix: 1, dynamics.HoldLoopSuffix: float32(loop)})
			c, err := ModelOutline(mode, nil, "")
			if err != nil {
				t.Errorf("%s loop %d: %v", mode, loop, err)
				continue
			}
			held := HeldOutlineOf(mode)
			if away := loopAway(held.loop, c); away > 0.04 {
				t.Errorf("%s loop %d is played %.3f off its path", mode, loop, away)
			}
			back, err := outline.Decode(c.Encode())
			if err != nil || c.Note != 1 || back.Note != 1 {
				t.Fatalf("%s loop %d: %v, the key on %d", mode, loop, err, c.Note)
			}
			away := loopAway(held.loop, back)
			frozen = append(frozen, math.Round(1000*away)/1000)
			if away <= 0.05 {
				near++
			}
			peak, loud := 0.0, c.Loudness()
			mix := loud.Mix(outline.Facing)
			for _, p := range c.Points(1024) {
				l, r := mix.Of(p)
				peak = max(peak, math.Abs(l), math.Abs(r))
			}
			if peak > 3.5 { // one key of ES8 on loop 5, the worst, is .56 of full scale
				t.Errorf("%s loop %d peaks at %.2f times a circle", mode, loop, peak)
			}
		}
		t.Logf("%s frozen: %v", mode, frozen)
	}
	t.Logf("%d flows, %d loops, %d within a twentieth when frozen", flows, loops, near)
	if near < 200 {
		t.Errorf("only %d of %d loops keep their shape when frozen", near, loops)
	}
}

func TestAFlowWithNoLoopSaysWhy(t *testing.T) {
	for _, k := range []struct {
		mode string
		hold float32
		why  string
	}{
		{"lorenz", 0, "Turn HOLD up"},
		{"threescroll", 0, "no path that closes"},
		{"threescroll", 1, "no path that closes"},
		{"bouali", 1, "thrown off its loops"},
	} {
		flowKnobsSet(t, k.mode, map[string]float32{dynamics.HoldSuffix: k.hold})
		if _, err := ModelOutline(k.mode, nil, ""); err == nil || !strings.Contains(err.Error(), k.why) {
			t.Errorf("%s at %v says %v, want %q", k.mode, k.hold, err, k.why)
		}
	}
}

// The Keys go along with HOLD, LOOP and the flow's own constants, and FREEZE
// keeps the loop there is.
func TestTheOutlineFollowsTheHeldLoop(t *testing.T) {
	var o OutlineSource
	s := outlineSceneOf("lorenz", "", true)
	o.Look(s, 0)
	if o.Cycle != nil {
		t.Fatal("the Lorenz has an outline while it runs free")
	}
	now, was := 0.0, ""
	for _, turned := range []map[string]float32{
		{dynamics.HoldSuffix: 0.2}, {dynamics.HoldLoopSuffix: 3}, {"-r": 30},
	} {
		flowKnobsSet(t, "lorenz", turned)
		changed := false
		for looks := 0; looks < 100 && !changed; looks++ {
			now += 100
			if changed, _ = o.Look(s, now); o.Cycle == nil {
				t.Fatalf("%v: silent while the loop is looked for", turned)
			}
		}
		if !changed || o.Cycle.Encode() == was {
			t.Fatalf("%v changes nothing: %v", turned, o.Err)
		}
		was = o.Cycle.Encode()
		if changed, _ := o.Look(s, now+500); changed {
			t.Errorf("%v: changed with nothing turned", turned)
		}
	}
	p := o.Press(OutlineFreezeID, s, nil, false)
	if p.Err != nil || p.Set[0] != [2]string{OutlineFrozenID, was} {
		t.Errorf("FREEZE sets %v, %v", p.Set, p.Err)
	}
	flowKnobsSet(t, "lorenz", map[string]float32{dynamics.HoldSuffix: 0})
	o.Look(s, now+1000)
	if o.Cycle != nil || o.Err == nil {
		t.Error("let go, the loop is still played")
	}
}
