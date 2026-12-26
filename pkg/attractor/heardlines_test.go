package attractor

import (
	"math"
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/geom"
)

// periodicOpening are the Minimal Surfaces' knobs as the rack opens.
func periodicOpening() []float64 {
	var k []float64
	for _, of := range ModelOf("gyroid").Knobs {
		k = append(k, float64(of.Def))
	}
	return k
}

func linesEqual(a, b geom.Lines) bool {
	return slices.Equal(a.Vertices, b.Vertices) && slices.Equal(a.Indices, b.Indices)
}

// The knobs keep the places periodicHeard reads them at, and are off as the
// rack opens.
func TestPeriodicHeardKnobs(t *testing.T) {
	knobs := ModelOf("gyroid").Knobs
	for at, id := range map[int]string{periodicRipple: "gyroid-ripple", periodicSpeed: "gyroid-speed", periodicChord: "gyroid-chord"} {
		if knobs[at].ID != id {
			t.Errorf("knob %d is %s, want %s", at, knobs[at].ID, id)
		}
	}
	h := NewHeardLines("gyroid")
	if h.Listens(periodicOpening()) {
		t.Error("the surface follows the sound as the rack opens")
	}
	if NewHeardLines("algebraic") != nil {
		t.Error("the Algebraic Surface hears")
	}
}

// RIPPLE leaves the surface alone in silence, moves it under a sound and lets
// it come to rest after.
func TestRippleMovesTheSurface(t *testing.T) {
	const rate = 48000
	h := NewHeardLines("gyroid")
	k := periodicOpening()
	still := ModelOf("gyroid").Lines(k, false)
	k[periodicRipple] = 0.8
	if !h.Listens(k) || h.Moves(k) || !linesEqual(h.Still(k, false), still) {
		t.Fatal("in silence RIPPLE has changed the surface")
	}
	for _, hz := range []float64{55, 700} { // a bass and a voice
		at := 0
		frame := func(level float64) {
			x := make([]float32, rate/60)
			for i := range x {
				x[i] = float32(level * math.Sin(2*math.Pi*hz*float64(at)/rate))
				at++
			}
			h.Hear(x, rate, 1.0/60)
		}
		for range 20 {
			frame(0.3)
		}
		if !h.Moves(k) || linesEqual(h.Lines(k), still) {
			t.Errorf("%.0f Hz does not reach the surface", hz)
		}
		for range 60 * 8 {
			frame(0)
		}
		if h.Moves(k) {
			t.Errorf("8 seconds after %.0f Hz the surface still moves", hz)
		}
	}
}

// CHORD fits the waves along X, Y and Z as the held notes' ratio, and keeps
// the last chord.
func TestChordStretchesTheSurface(t *testing.T) {
	h := NewHeardLines("gyroid").(*periodicHeard)
	k := periodicOpening()
	still := ModelOf("gyroid").Lines(k, false)
	h.Keys([]int{60, 64, 67})
	if h.Held(k) != "" || !linesEqual(h.Still(k, false), still) {
		t.Error("notes reach the surface with CHORD off")
	}
	k[periodicChord] = 1
	for _, c := range []struct {
		notes []int
		held  string
	}{{[]int{60, 64, 67}, "4:5:6"}, {nil, "4:5:6"}, {[]int{60}, "1:1:2"}, {[]int{60, 67}, "2:3:4"}} {
		h.Keys(c.notes)
		if h.Held(k) != c.held {
			t.Errorf("%v is %q, want %q", c.notes, h.Held(k), c.held)
		}
		s := h.shape(k, false)
		a, b, d := s.Across[0], s.Across[1], s.Across[2]
		if want, _, _, ok := LissajousChord(c.notes); ok && a != float64(want) || b < a || d < b {
			t.Errorf("%v waves %v", c.notes, s.Across)
		}
		if linesEqual(h.Still(k, false), still) {
			t.Errorf("%v leaves the surface as it was", c.notes)
		}
	}
	k[2] = 0.4 // LEVEL is still under the hand
	if at := h.Still(k, false); linesEqual(at, func() geom.Lines { k[2] = 0; return h.Still(k, false) }()) {
		t.Error("LEVEL does nothing with CHORD on")
	}
}
