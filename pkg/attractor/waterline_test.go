package attractor

import (
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/ripple"
)

// It is the waterline's movement that makes waves and bubbles: a model that stands still
// makes none after the splash it comes in with, and one that moves on makes more.
func TestTheWaterlineMakesWavesWhereItMoves(t *testing.T) {
	tank, foam := ripple.NewTank(WaterGrid, WaterGrid), ripple.NewFoam(WaterFoamMax, 1)
	var line Waterline
	heights := func() (all []float32) {
		for i := range WaterGrid * WaterGrid {
			all = append(all, tank.Height(i%WaterGrid, i/WaterGrid))
		}
		return all
	}
	frame := func(at float32) bool {
		tank.Step()
		before := heights()
		line.Begin(WaterGrid, WaterGrid)
		for i := range 400 {
			line.Mark(at, float32(i)/400)
		}
		line.Churn(tank, foam, 100, 2)
		line.FrameEnd()
		return !slices.Equal(before, heights())
	}
	if !frame(0.5) {
		t.Error("coming into the water makes no splash")
	}
	if frame(0.5) {
		t.Error("a model standing still makes waves")
	}
	if !frame(0.6) {
		t.Error("a model moving through the water makes no waves")
	}
	if len(foam.Bubbles) == 0 {
		t.Error("no bubbles came up")
	}
}

// The crossings of a figure are where its lines go through the plane, and nowhere for a
// plane it does not reach.
func TestAFigureCrossesThePlaneItReaches(t *testing.T) {
	f := Figure{Kind: FigurePath, Points: [][3]float64{{0, 0, -1}, {0, 0, 1}, {1, 0, 1}, {1, 0, -1}}}
	o := DrawOptions{Width: 100, Height: 100}
	count := func(z float64) (n int) {
		FigureCrossings(f, o, z, 1, func(x, y float32) {
			if x < 0 || x > 1 || y < 0 || y > 1 {
				t.Errorf("a crossing at %v, %v is off the frame", x, y)
			}
			n++
		})
		return n
	}
	if n := count(0); n != 2 {
		t.Errorf("%d crossings of the middle, want 2", n)
	}
	if n := count(3); n != 0 {
		t.Errorf("%d crossings of a plane out of its reach", n)
	}
}
