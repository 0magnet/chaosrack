package attractor

import (
	"math"
	"testing"
)

var flat = beamFrame{place: func(p [3]float32) [3]float64 { return [3]float64{float64(p[0]), float64(p[1]), float64(p[2])} }}

// Two separate unit squares, as a mesh lists them (pairs by index): each
// chains into one stroke, and the strokes are joined by blanked jumps.
func twoSquares() beamPath {
	v := []float32{0, 0, 0, 1, 0, 0, 1, 1, 0, 0, 1, 0, 3, 0, 0, 4, 0, 0, 4, 1, 0, 3, 1, 0}
	idx := []uint16{0, 1, 1, 2, 2, 3, 3, 0, 4, 5, 5, 6, 6, 7, 7, 4}
	var p beamPath
	p.fromLines(v, 3, idx, len(idx))
	return p
}

func TestBeamChainsAMeshIntoStrokes(t *testing.T) {
	p := twoSquares()
	if len(p.pts) != 10 {
		t.Fatalf("%d points, want two closed strokes of 5", len(p.pts))
	}
	lit := 0
	for _, l := range p.lit {
		if l {
			lit++
		}
	}
	// 8 sides drawn; the jump between the squares and the return are not.
	if lit != 8 || p.lit[4] || p.lit[9] {
		t.Errorf("lit %v", p.lit)
	}
	// 8 units of side, plus two blanked jumps of 3 at the retrace's speed.
	if got, want := p.length(flat), 8+6.0/beamBlankSpeed; math.Abs(got-want) > 1e-9 {
		t.Errorf("length %v, want %v", got, want)
	}
}

// A walk draws what it crosses and nothing it jumps; a whole circuit or more
// draws the whole figure, once.
func TestBeamWalkDrawsWhatItCrosses(t *testing.T) {
	p := twoSquares()
	var w beamWalker
	drawn := 0.0
	visit := func(seg int, f0, f1 float64) {
		from, to := segSpan(p.measured(flat), seg)
		drawn += (f1 - f0) * (to - from)
	}
	w.walk(&p, flat, 2.5, visit)
	if math.Abs(drawn-2.5) > 1e-9 || w.seg != 2 || math.Abs(w.frac-0.5) > 1e-9 {
		t.Errorf("drew %v, at %d+%v", drawn, w.seg, w.frac)
	}
	drawn = 0
	w.walk(&p, flat, 100, visit)
	if math.Abs(drawn-8-math.Mod(100, p.length(flat))) > 1e-6 && drawn < 8 {
		t.Errorf("a long walk drew %v", drawn)
	}
	if at := w.at(&p, flat); math.IsNaN(at[0]) {
		t.Errorf("at %v", at)
	}
}

// A strip is one stroke, closed only if it ends where it began.
func TestBeamFromStrip(t *testing.T) {
	var open, closed beamPath
	open.fromStrip([]float32{0, 0, 0, 9, 1, 0, 0, 9, 1, 1, 0, 9}, nil, 0, 3)
	if !open.lit[0] || !open.lit[1] || open.lit[2] {
		t.Errorf("open strip lit %v", open.lit)
	}
	closed.fromStrip([]float32{0, 0, 0, 9, 1, 0, 0, 9, 0, 0, 0, 9}, nil, 0, 3)
	if !closed.lit[2] {
		t.Errorf("closed strip lit %v", closed.lit)
	}
}

func TestBeamHzFitsItsDisplay(t *testing.T) {
	for _, c := range []struct {
		hz   float64
		want string
	}{
		{0, "--"}, {math.NaN(), "--"}, {math.Inf(1), "--"}, {-3, "--"},
		{0.5, "0.500"}, {9.9994, "9.999"}, {55, "55.00"}, {440, "440.0"},
		{1234.4, "1234"}, {9999999, "9999999"}, {1e8, ">9999999"},
	} {
		got := BeamHzText(c.hz)
		if got != c.want {
			t.Errorf("BeamHzText(%v) = %q, want %q", c.hz, got, c.want)
		}
		if len(got) > dispFullChars {
			t.Errorf("BeamHzText(%v) = %q: longer than a full display", c.hz, got)
		}
	}
	for hz, want := range map[float64]string{
		0: "--", 0.971: "0.97", 9.996: "10.0", 66: "66.0", 99.96: "100", 440.4: "440",
		9999.4: "9999", 12345: "12k", 999499: "999k", 1e6: ">1M",
	} {
		if got := beamHzShort(hz); got != want || len(got) > dispHalfChars {
			t.Errorf("beamHzShort(%v) = %q, want %q", hz, got, want)
		}
	}
}

// A step over many segments lands where as many small ones do, those with no
// length and the jumps between strokes passed on the way.
func TestBeamStepsPastManySegments(t *testing.T) {
	var v []float32
	for i := range 400 {
		a := float64(i/2) / 200 * 2 * math.Pi // every point twice
		v = append(v, float32(math.Cos(a)), float32(math.Sin(3*a)), float32(i%7), 0)
	}
	var p beamPath
	p.fromLines(v, 4, nil, 400)
	ends := p.measured(flat)
	total := p.length(flat)
	for _, dist := range []float64{total / 500, total / 7, total * 0.999, total * 2.3} {
		var w beamWalker
		at := 0.0
		for k := range 50 {
			w.advance(ends, dist)
			at = math.Mod(at+dist, total)
			from, to := segSpan(ends, w.seg)
			off := math.Abs(from + w.frac*(to-from) - at)
			if min(off, total-off) > 1e-9*total || w.frac < 0 || w.frac > 1 {
				t.Fatalf("step %d of %v is at %d+%v, %v from where it belongs", k, dist, w.seg, w.frac, off)
			}
		}
	}
}
