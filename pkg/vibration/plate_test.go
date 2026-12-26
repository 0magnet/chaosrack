package vibration

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

func farthest(p *beampath.Path) (far float64) {
	for v := p.Vertices; len(v) >= 4; v = v[4:] {
		far = max(far, math.Sqrt(float64(v[0]*v[0]+v[1]*v[1]+v[2]*v[2])))
	}
	return far
}

func TestTheShapesAreDrawn(t *testing.T) {
	for b := range NumBodies {
		for _, m := range []Mode{{0, 0}, {2, 1}, {5, 3}, {LinesMax, CirclesMax}} {
			for _, twin := range []float64{-1, 0, 0.5} {
				s := NewShape()
				s.Body, s.Mode, s.Twin, s.Show, s.Depth = b, m, twin, ShowBoth, 1
				var path beampath.Path
				s.Beam(&path)
				if far := farthest(&path); !(far > 0.5*Extent && far < 1.02*Extent) {
					t.Errorf("%s %v reaches %.2f", BodyNames[b], m, far)
				}
				if path.Len() > 40000 {
					t.Errorf("%s %v is %d vertices", BodyNames[b], m, path.Len())
				}
				// Sand lies where nothing moves.
				f := s.face()
				path.Reset()
				f.still(&path)
				for v := path.Vertices; len(v) >= 4; v = v[4:] {
					if w := math.Abs(f.bend(f.back(b, v))); w > 0.08 {
						t.Fatalf("%s %v, twin %.1f: sand where it bends %.3f", BodyNames[b], m, twin, w)
					}
				}
			}
		}
	}
}

// back is which u and v a vertex at rest is of.
func (f *face) back(b Body, v []float32) (u, w float64) {
	x, y, z := float64(v[0]), float64(v[1]), float64(v[2])
	turn := math.Atan2(z, x) / (2 * math.Pi)
	switch b {
	case RoundPlate:
		return turn, math.Hypot(x, z) / plateRound
	case Ball:
		return turn, math.Atan2(math.Hypot(x, z), y) / math.Pi
	}
	return (x/plateSide + 1) / 2, (z/plateSide + 1) / 2
}

// The phase takes it from bent one way through flat to the other.
func TestThePhase(t *testing.T) {
	top := func(phase float64) float64 {
		s := NewShape()
		s.Phase = phase
		var path beampath.Path
		s.Beam(&path)
		return float64(path.Vertices[1])
	}
	if a, b, c := top(0), top(90), top(180); a <= 0 || math.Abs(b) > 1e-6 || math.Abs(a+c) > 1e-6 {
		t.Errorf("a corner is at %.3f, %.3f and %.3f", a, b, c)
	}
}

func TestANoteChoosesTheMode(t *testing.T) {
	s := NewShape()
	s.Follow = true
	s.Body = RoundPlate
	play := func(key int) Mode {
		s.Press([]int{key}, []int{key})
		for range 30 {
			s.Advance(0.02)
		}
		if s.swing() < 0.9*s.Depth {
			t.Errorf("key %d bends it %.2f", key, s.swing())
		}
		return s.ModeNow()
	}
	if got := play(LowestKey); got != (Mode{2, 0}) {
		t.Errorf("the lowest key rings %v", got)
	}
	high := play(LowestKey + 36)
	if want := RoundPlate.ModeNear(36); high != want || high == (Mode{2, 0}) {
		t.Errorf("three octaves up rings %v, want %v", high, want)
	}
	s.Press(nil, nil)
	for range 200 {
		s.Advance(0.05)
	}
	if s.swing() != 0 || s.ModeNow() != high {
		t.Errorf("in silence it bends %.2f in %v", s.swing(), s.ModeNow())
	}
}

func BenchmarkBeam(b *testing.B) {
	for body := range NumBodies {
		for show, name := range ShowNames {
			b.Run(BodyNames[body]+"/"+name, func(b *testing.B) {
				s := NewShape()
				s.Body, s.Show = body, Show(show)
				var path beampath.Path
				for b.Loop() {
					s.Beam(&path)
				}
			})
		}
	}
}
