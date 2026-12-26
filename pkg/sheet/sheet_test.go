package sheet

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/geom"
)

func TestTheLinesAreWhole(t *testing.T) {
	plane := func(u, v float64) Point { return Point{4*u - 2, 4*v - 2, 0} }
	var whole geom.Lines
	Sheet{At: plane, Along: 4, Across: 3, Fine: 1}.Draw(&whole)
	if got := len(whole.Vertices) / 3; got != 20 {
		t.Errorf("%d vertices, want the 20 crossings", got)
	}
	if got := len(whole.Indices) / 2; got != 5*3+4*4 {
		t.Errorf("%d lines, want %d", got, 5*3+4*4)
	}
	var closed geom.Lines
	Sheet{At: plane, Along: 4, Across: 3, ClosedU: true, ClosedV: true}.Draw(&closed)
	if got := len(closed.Indices) / 2; got != 4*3+3*4 {
		t.Errorf("closed, %d lines, want %d", got, 4*3+3*4)
	}

	var trimmed geom.Lines
	Sheet{At: plane, Along: 40, Across: 40, Trim: 1.5}.Draw(&trimmed)
	round := 0.0
	for i := 0; i < len(trimmed.Indices); i += 2 {
		var r, long float64
		a, b := trimmed.Indices[i], trimmed.Indices[i+1]
		for k := range 3 {
			p, q := float64(trimmed.Vertices[3*int(a)+k]), float64(trimmed.Vertices[3*int(b)+k])
			r += p * p
			long += (q - p) * (q - p)
		}
		if math.Sqrt(r) > 1.5+1e-6 {
			t.Fatalf("a line begins %.3f out", math.Sqrt(r))
		}
		if onRim := math.Abs(math.Sqrt(r)-1.5) < 1e-6; onRim {
			round += math.Sqrt(long)
		}
	}
	if round < 0.98*3*math.Pi {
		t.Errorf("the rim is %.2f long, want %.2f", round, 3*math.Pi)
	}
}
