package hullcost

import (
	"math"
	"testing"
)

// The beads at rest are a unit from their nearest neighbors, and the bands
// cost what they do by hand.
func TestAtRest(t *testing.T) {
	for _, solid := range []bool{false, true} {
		for n := BeadsMin; n <= BeadsMax; n++ {
			at := rest(n, solid)
			for i := range n {
				near := math.Inf(1)
				for j := range n {
					if i != j {
						near = min(near, length(sub(at[i], at[j])))
					}
				}
				if math.Abs(near-1) > 1e-9 && !(!solid && n == 8 && i == 7) {
					t.Errorf("%d beads, solid %v: bead %d is %v from its nearest", n, solid, i, near)
				}
			}
		}
	}
	cost := func(beads, values int, share Sharing, solid bool) float64 {
		b := NewBands()
		b.Beads, b.Values, b.Share, b.Solid, b.Drift = beads, values, share, solid, 0
		b.Advance(0)
		_, total := b.BandsNow()
		return total
	}
	near(t, "two beads", cost(2, 2, ShareAll, false), 1, 1e-9)
	near(t, "three", cost(3, 2, ShareAll, false), 1.5, 1e-9)
	near(t, "three in pairs", cost(3, 2, SharePairs, false), 3, 1e-9)
	near(t, "three, of 16 values", cost(3, 16, ShareAll, false), 6, 1e-9)
	near(t, "four in space", cost(4, 2, ShareAll, true), 6*(math.Pi-math.Acos(1.0/3))/(2*math.Pi), 1e-9)
	near(t, "a hexagon", cost(6, 2, ShareAll, false), 3, 1e-9)
}

// A fifth is a unit, in the plane and in space, and in space two major thirds
// are as far as two others.
func TestNotePlaces(t *testing.T) {
	for _, solid := range []bool{false, true} {
		for c := range 12 {
			if c == 6 && solid {
				continue // the spiral's end
			}
			if d := length(sub(noteAt(c, solid), noteAt((c+7)%12, solid))); math.Abs(d-1) > 1e-3 {
				t.Errorf("solid %v: note %d and the fifth over it are %v apart", solid, c, d)
			}
		}
	}
}

func tones(from, n int, keys ...int) []float32 {
	x := make([]float32, n)
	for _, k := range keys {
		hz := 440 * math.Pow(2, float64(k-69)/12)
		for i := range x {
			x[i] += float32(0.15 * math.Sin(2*math.Pi*hz*float64(from+i)/48000))
		}
	}
	return x
}

// A chord is one band round its notes' places, and when it ends the beads
// come back.
func TestChordTakesTheBeads(t *testing.T) {
	b := NewBands()
	for f := range 150 {
		b.Hear(tones(f*800, 800, 60, 64, 67), 48000)
		b.Advance(1.0 / 60)
	}
	bands, total := b.BandsNow()
	if len(bands) != 1 || len(bands[0].Places) != 3 || b.BeadsShown() != nil {
		t.Fatalf("a chord of three makes %d bands: %+v", len(bands), bands)
	}
	near(t, "C major", total, Cost([]Point{noteAt(0, false), noteAt(4, false), noteAt(7, false)}, 2), 0.01)
	for range 240 {
		b.Hear(make([]float32, 800), 48000)
		b.Advance(1.0 / 60)
	}
	if bands, _ := b.BandsNow(); len(bands) != 5 || len(b.BeadsShown()) != 7 {
		t.Errorf("after the chord there are %d bands", len(bands))
	}
}

// A bead dragged is where it was dragged to, whichever bead and whichever way,
// and stays there when let go.
func TestDrag(t *testing.T) {
	for _, solid := range []bool{false, true} {
		for i := range 7 {
			for way := range 16 {
				b := NewBands()
				b.Solid = solid
				for range 60 {
					b.Advance(1.0 / 60)
				}
				sin, cos := math.Sincos(2 * math.Pi * float64(way) / 16)
				from := b.BeadsShown()[i]
				to := from
				for step := range 10 {
					far := Extent * 0.04 * float64(step+1)
					to[0], to[1] = from[0]+far*cos, from[1]+far*sin
					b.Drag(i, to)
					b.Advance(1.0 / 60)
					if d := length(sub(b.BeadsShown()[i], to)); d > 1e-6 {
						t.Fatalf("solid %v: bead %d dragged way %d by %v is %v off", solid, i, way, far, d)
					}
				}
				b.Drop()
				b.Advance(1.0 / 60)
				if d := length(sub(b.BeadsShown()[i], to)); d > 0.05 {
					t.Errorf("solid %v: let go, bead %d jumps by %v", solid, i, d)
				}
			}
		}
	}
}

func BenchmarkBands(b *testing.B) {
	x := NewBands()
	x.Solid = true
	for b.Loop() {
		x.Advance(1e-3)
		x.Surface()
	}
}

// Wherever a net's cost is written, it is on the net: in its middle or on a
// line between two of its beads.
func TestNetSpotsLieOnTheNet(t *testing.T) {
	places := []Point{{0, 0, 0}, {3, 0, 1}, {0, 3, -1}, {1, 1, 3}}
	for i, s := range netSpots(places)[1:] {
		on := false
		for a := range places {
			for b := range a {
				on = on || math.Abs(length(sub(s, places[a]))+length(sub(s, places[b]))-length(sub(places[a], places[b]))) < 1e-9
			}
		}
		if !on {
			t.Errorf("place %d, %v, is on no line of the net", i, s)
		}
	}
}

// As the beads drift no cost lies over another.
func TestCostsStandApart(t *testing.T) {
	for _, share := range []Sharing{ShareMixed, SharePairs, ShareThrees} {
		b := NewBands()
		b.Solid, b.Share, b.Eye, b.Drift, b.Names = true, share, 9, 0.5, true
		over, frames, jumps := 0, 0, 0
		var last []int
		for range 60 * 12 {
			b.Advance(1.0 / 60)
			b.Surface()
			frames++
			for i, p := range b.written {
				for _, q := range b.written[:i] {
					if math.Abs(p[0]-q[0]) < p[2] && math.Abs(p[1]-q[1]) < Extent*0.075 {
						over++
					}
				}
			}
			for i, l := range last {
				if l != b.labels[i] {
					jumps++
				}
			}
			last = append(last[:0], b.labels...)
		}
		t.Logf("%s: %d overlaps in %d frames, %d moves of a label", SharingNames[share], over, frames, jumps)
		if over > 0 {
			t.Errorf("%s: %d costs lie over another in %d frames", SharingNames[share], over, frames)
		}
	}
}
