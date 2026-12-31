package attractor

import (
	"math"
	"testing"
)

func TestATurnsAngles(t *testing.T) {
	for _, a := range [][3]float64{{0.3, -0.7, 2.1}, {-2.8, 1.2, -0.4}, {0.6, math.Pi / 2, 0.5}, {0.6, -math.Pi / 2, 0.5}} {
		want := TurnOf(a)
		got := TurnOf(want.angles())
		for i := range 3 {
			if p := ([3]float64{0.2, -0.5, 0.8}); math.Abs(got.Of(p)[i]-want.Of(p)[i]) > 1e-6 {
				t.Errorf("%v came back as %v", a, want.angles())
			}
		}
	}
}

// A drag turns the model inside about the screen's axes in either FRAME, however it and
// what shows it stand.
func TestAHandTurnsTheModelInsideAsSeen(t *testing.T) {
	outer := TurnOf([3]float64{0.4, 2.5, -0.3})
	for _, racked := range []bool{true, false} {
		v := InsideView{Angles: [3]float64{20, 150, -40}, Size: 100, ByRack: racked}
		seen := func(v InsideView) Turn { return outer.After(v.Turn("globe", outer)) }
		was := seen(v)
		var d InsideHand
		d.Begin(v, 200, 150, 400, 300)
		for x := 201.; x <= 230; x++ {
			v.Angles = d.Turned(v, "globe", outer, x, 150)
		}
		p := [3]float64{0.1, 0.6, -0.2}
		if want := TurnOf([3]float64{0, 0.3, 0}).Of(was.Of(p)); !insideNear(seen(v).Of(p), want) {
			t.Errorf("by the rack %v: it is at %v, want %v", racked, seen(v).Of(p), want)
		}
	}
}

// POS moves the picture of the model right and up by that part of half its height.
func TestTheModelInsideMoves(t *testing.T) {
	outer := TurnOf([3]float64{0.4, 0.5, -0.3})
	fit := GridModelFit{Reach: 2, Mid: [3]float64{1, 2, 3}}
	for _, racked := range []bool{true, false} {
		v := InsideView{Angles: [3]float64{20, 50, -40}, Size: 150, ByRack: racked}
		at := func() [3]float64 {
			turn := v.Turn("globe", outer)
			s, p := InsideSightOf(turn, v.Fit("globe", fit), 0), [3]float64{1.5, 2, 2.5}
			out := s.off
			for i, row := range s.rows {
				out[i] += row[0]*p[0] + row[1]*p[1] + row[2]*p[2]
			}
			return outer.Of(out)
		}
		was := at()
		var d InsideHand
		d.Begin(v, 100, 100, 400, 300)
		v.Place = d.Moved(v, "globe", outer, 110, 70, 300)
		now := at()
		if racked && !insideNear([3]float64{now[0] - was[0], now[1] - was[1], now[2] - was[2]}, [3]float64{0.1, 0.3, 0}) {
			t.Errorf("it went from %v to %v", was, now)
		}
		if !racked && v.Place == [2]float64{} {
			t.Error("on the picture it does not move")
		}
	}
}

// Small zooms add up though the knob has whole steps, and its ends hold.
func TestAHandZoomsTheModelInside(t *testing.T) {
	var d InsideHand
	size := 100.
	for range 100 {
		size = d.Zoomed(size, -0.05)
	}
	if want := math.Round(100 * math.Exp(5*insidePerNotch)); size != want {
		t.Errorf("a hundred small ones come to %v, want %v", size, want)
	}
	if size = d.Zoomed(size, -1000); size != 400 {
		t.Errorf("in as far as it goes is %v", size)
	}
	if size = d.Zoomed(50, 2); size != math.Round(50*math.Exp(-2*insidePerNotch)) {
		t.Errorf("a notch out from a knob turned to 50 is %v", size)
	}
	if !InsideHanded("videocube", true, "inner") || InsideHanded("globe", true, "inner") || InsideHanded("video", false, "inner") || InsideHanded("video", true, "outer") {
		t.Error("the hand has the wrong model")
	}
}
