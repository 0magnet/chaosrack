package kleinian

import (
	"math"
	"math/cmplx"
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

const whole = time.Duration(math.MaxInt64)

func lineOf(group, fine int, sphere bool) *Line {
	l := &Line{}
	l.Begin(Settings{Group: group, Traces: Groups[group].Traces, Fine: fine, Sphere: sphere})
	l.Work(whole)
	return l
}

func (t Traces) wordTrace(w string) complex128 {
	a, b := t.maps()
	return wordMap(word(w), &[4]moebius{a, b, a.inverse(), b.inverse()}).trace()
}

// The maps have the traces that were asked for, and the commutator Fricke's.
func TestMapsHaveTheirTraces(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // a test's numbers
	number := func() complex128 { return complex(8*r.Float64()-4, 8*r.Float64()-4) }
	for range 2000 {
		of := Traces{number(), number(), number()}
		for w, want := range map[string]complex128{"a": of.A, "b": of.B, "ab": of.AB, "abAB": of.commutator()} {
			if got := of.wordTrace(w); cmplx.Abs(got-want) > 1e-5 {
				t.Fatalf("%v: the trace of %s is %v, not %v", of, w, got, want)
			}
		}
	}
}

// What is known of the groups: that their commutator leaves one place, or in the
// Riley slice a and b do, and that the word of a cusp does.
func TestGroupsAreWhatTheySay(t *testing.T) {
	const near = 1e-7
	for _, g := range Groups {
		if g.Trousers {
			if g.Traces.A != 2 || g.Traces.B != 2 {
				t.Errorf("%s is not of the Riley slice", g.Name)
			}
		} else if c := g.Traces.commutator(); cmplx.Abs(c+2) > near {
			t.Errorf("the trace of the commutator of %s is %v, not -2", g.Name, c)
		}
		if g.Word == "" {
			continue
		}
		if c := g.Traces.wordTrace(g.Word); min(cmplx.Abs(c-2), cmplx.Abs(c+2)) > near {
			t.Errorf("the trace of %s in %s is %v, and neither 2 nor -2", g.Word, g.Name, c)
		}
	}
}

// The golden mean's group is where the cusps of 3/8, 5/13, 8/21 and so on go.
func TestGoldenMeanIsWhereItsCuspsGo(t *testing.T) {
	names, _ := GroupNames()
	golden := Groups[slices.Index(names, "golden mean")].Traces.A
	was := 1.0
	for p, q := 3, 8; q < 100; p, q = q-p, 2*q-p {
		w := FareyWord(p, q)
		off := func(a complex128, to complex128) complex128 { return once(a, 2).wordTrace(w) - to }
		least := math.Inf(1)
		for _, to := range []complex128{2, -2} {
			x := golden
			for range 60 {
				const h = 1e-7
				slope := (off(x+h, to) - off(x-h, to)) / (2 * h)
				x -= off(x, to) / slope
			}
			if cmplx.Abs(off(x, to)) < 1e-4 {
				least = min(least, cmplx.Abs(x-golden))
			}
		}
		if least >= was {
			t.Errorf("the cusp of %d/%d is %.4f from it, and the one before %.4f", p, q, least, was)
		}
		was = least
	}
	if was > 0.01 {
		t.Errorf("they come no nearer than %.4f", was)
	}
}

// The set of 2 and 2 is the Apollonian gasket in a circle of 1, whose next circles
// have the curvatures 2, 2, 3, 3, 6, 6, 6 and 6.
func TestGasket(t *testing.T) {
	l := lineOf(0, FineMax, false)
	type circle struct{ x, y, r float64 }
	circles := []circle{{0, 0, -1}, {0.5, 0, 0.5}, {-0.5, 0, 0.5}, {0, 2.0 / 3, 1.0 / 3}, {0, -2.0 / 3, 1.0 / 3}}
	for _, x := range []float64{-0.5, 0.5} {
		for _, y := range []float64{-2.0 / 3, 2.0 / 3} {
			circles = append(circles, circle{x, y, 1.0 / 6})
		}
	}
	for _, c := range circles {
		var round [24]bool
		for _, p := range l.shown.places {
			x, y := float64(p[0])/l.size-c.x, float64(p[1])/l.size-c.y
			out := math.Hypot(x, y) - math.Abs(c.r)
			if c.r < 0 {
				out = -out
			}
			if out < -1e-5 {
				t.Fatalf("%v is %g inside the circle %v", p, -out, c)
			}
			if out < 1e-5 {
				round[int((math.Atan2(y, x)/(2*math.Pi)+0.5)*24)%24] = true
			}
		}
		if slices.Contains(round[:], false) {
			t.Errorf("there is a part of the circle %v without a place", c)
		}
	}
	if d := l.Dimension(); math.Abs(d-1.30568) > 0.03 {
		t.Errorf("its dimension is %.3f, not 1.306 (McMullen 1998)", d)
	}
}

// The line is one and closed where the commutator leaves one place: no two places
// next to each other are far apart, but where the picture ends.
func TestTheLineHangsTogether(t *testing.T) {
	for i, g := range Groups {
		for _, sphere := range []bool{false, true} {
			l := lineOf(i, FineMax, sphere)
			p := &l.shown
			apart, last := 0, float32(0)
			for k := range p.places {
				if k > 0 && !p.joined[k] {
					apart++
				}
				if p.shares[k] < last-1e-6 {
					t.Fatalf("%s goes back at place %d", g.Name, k)
				}
				last = p.shares[k]
			}
			if !g.Trousers && apart > len(p.places)/200 {
				t.Errorf("%s (sphere %v) has %d gaps in %d places", g.Name, sphere, apart, len(p.places))
			}
			if n := len(p.places); n < 8000 || n > placesMost+64 {
				t.Errorf("%s (sphere %v) has %d places", g.Name, sphere, n)
			}
		}
	}
}

// A line comes out the same however it is cut in pieces.
func TestWorkInPieces(t *testing.T) {
	whole := lineOf(5, FineMax, false)
	l := &Line{}
	l.Begin(whole.of)
	for !l.Work(0) {
	}
	if !slices.Equal(l.shown.places, whole.shown.places) {
		t.Error("the line is another when made in pieces")
	}
}

// Knobs turned six times round give a set as well, soon, and nowhere outside.
func TestFarKnobs(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4)) //nolint:gosec // a test's numbers
	s := NewLimitSet()
	s.Settle()
	var path beampath.Path
	for try := range 150 {
		wide := []float64{0.05, 0.5, 6.5}[try%3]
		number := func() complex128 { return complex(wide*(2*r.Float64()-1), wide*(2*r.Float64()-1)) }
		s.Group, s.Off, s.Sphere = r.IntN(len(Groups)), Traces{number(), number(), number()}, try%2 == 0
		if try%5 == 0 {
			s.Off.AB = 0
		}
		path.Reset()
		began := time.Now()
		s.Beam(&path)
		if took := time.Since(began); took > 5*time.Second {
			t.Errorf("%v in %d took %v", s.Off, s.Group, took)
		}
		for i, v := range path.Vertices {
			if !(math.Abs(float64(v)) <= 1.25*Extent) {
				t.Fatalf("%v in %d has %v at %d", s.Off, s.Group, v, i)
			}
		}
		for _, p := range s.Cycle().Places {
			if !(p[0]*p[0]+p[1]*p[1]+p[2]*p[2] < 100) {
				t.Fatalf("%v in %d sounds as %v", s.Off, s.Group, p)
			}
		}
	}
}

func BenchmarkLine(b *testing.B) {
	for _, i := range []int{0, 1, 5, 7, 11} {
		b.Run(Groups[i].Ring, func(b *testing.B) {
			for range b.N {
				lineOf(i, FineMax, false)
			}
		})
	}
}

func BenchmarkSound(b *testing.B) {
	for i := range Groups {
		b.Run(Groups[i].Ring, func(b *testing.B) {
			for range b.N {
				s := NewLimitSet()
				s.Group = i
				s.Cycle()
			}
		})
	}
}
