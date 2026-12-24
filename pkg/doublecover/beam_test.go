package doublecover

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

func TestBeamStaysInThePicture(t *testing.T) {
	var path beampath.Path
	for i := range Networks {
		for _, solid := range []bool{false, true} {
			for _, gap := range []float64{0, 0.5, 1} {
				for loop := range LoopsMax + 1 {
					c := NewCover()
					c.Network, c.Solid, c.Gap, c.Loop = i, solid, gap, loop
					c.Advance(1e-3)
					c.Beam(&path)
					if n := path.Len(); n < 100 || n > 65535 {
						t.Errorf("%d places", n)
					}
					for k := range path.Len() {
						v := path.Vertices[4*k:]
						if r := max(math.Abs(float64(v[0])), math.Abs(float64(v[1]))); !(r < 1.05*Extent) || !(v[3] >= 0 && v[3] <= 1) {
							t.Fatalf("%s: a place %v out, colored %v", Networks[i].Name, r, v[3])
						}
					}
				}
			}
		}
	}
}

// The two loops of a line run on its two sides, never on one.
func TestLoopsRunOnBothSides(t *testing.T) {
	for i := range Networks {
		n := &Networks[i]
		sides := map[[2]int]float64{}
		for l, ways := range n.lanesAt(0.1) {
			for k, w := range ways {
				line := lineOf(n.Loops[l], k)
				a, b := n.at(line[0]), n.at(line[1])
				mid := between(w.from, w.to, 0.5)
				aside := ((b[0]-a[0])*(mid[1]-a[1]) - (b[1]-a[1])*(mid[0]-a[0])) / math.Hypot(b[0]-a[0], b[1]-a[1])
				if math.Abs(math.Abs(aside)-0.1) > 1e-9 {
					t.Errorf("%s: a loop runs %v aside", n.Name, aside)
				}
				sides[line] += aside
			}
		}
		for line, sum := range sides {
			if math.Abs(sum) > 1e-9 {
				t.Errorf("%s: both loops of line %v are on one side", n.Name, line)
			}
		}
	}
}

// The sound goes round without a jump, for one loop and for all.
func TestCycleHasNoJump(t *testing.T) {
	for i := range Networks {
		for loop := range len(Networks[i].Loops) + 1 {
			c := NewCover()
			c.Network, c.Loop = i, loop
			places := c.Cycle().Places
			for k, p := range places {
				q := places[(k+1)%len(places)]
				if d := math.Hypot(p[0]-q[0], p[1]-q[1]); d > 0.08 {
					t.Fatalf("%s, loop %d: a jump of %v at %d of %d", Networks[i].Name, loop, d, k, len(places))
				}
			}
		}
	}
}

// A note lights a loop, and the next semitone another.
func TestNotesLightLoops(t *testing.T) {
	lit := func(key int) float32 {
		c := NewCover()
		for range 30 {
			c.Press([]int{key}, nil)
			c.Advance(1.0 / 60)
		}
		var path beampath.Path
		c.Beam(&path)
		best, hue := float32(0), float32(0)
		for i, l := range path.Lights {
			if h := path.Vertices[4*i+3]; h < cornerHue-0.01 && l > best {
				best, hue = l, h
			}
		}
		return hue
	}
	if a, b := lit(60), lit(61); a == b {
		t.Errorf("C and C sharp both light %v", a)
	}
}
