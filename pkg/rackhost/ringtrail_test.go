package rackhost

import (
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// The ring trail runs on by a set share of its window a frame, and what it has
// drawn stays where it is when a constant is turned.
func TestTheRingTrailBendsFromItsHead(t *testing.T) {
	const n = 3000
	sigma, _ := dynamics.ParamByID("lorenz-s")
	tr := trail{params: dynamics.NewParamSet(), ring: true}
	tr.advance("lorenz", n, 0, 1) // started, a whole Trail
	was := slices.Clone(tr.pts)
	tr.params.ValuesSet(map[*float32]float32{sigma.Value: 14})
	tr.advance("lorenz", n, 0, 1)
	if !slices.Equal(tr.pts[:n-attractor.RingPoints], was[attractor.RingPoints:]) {
		t.Error("what the ring trail had drawn moved with the constant")
	}
	if tr.pts[n-1] == was[n-1] {
		t.Error("the ring trail's head stood")
	}
	scanned := trail{params: dynamics.NewParamSet()}
	scanned.advance("lorenz", n, 0, 1)
	scanned.params.ValuesSet(map[*float32]float32{sigma.Value: 14})
	scanned.advance("lorenz", n, 0, 1)
	if tr.pts[n-1] == scanned.pts[n-1] {
		t.Error("the ring trail ran on by a whole Trail")
	}
}
