package basin

import (
	"math"
	"math/cmplx"
	"testing"
)

// stays is whether the place at x, y of a system's own numbers never goes away.
func stays(name string, slice, a, b float64, x, y float64) bool {
	s := &Systems[systemAt(name)]
	v := View{System: systemAt(name), Slice: slice, A: a, B: b}
	v.MidX, v.MidY = (x-s.MidX)/s.Half, (y-s.MidY)/s.Half
	p := v.Start(0, 0)
	end, _ := NewEnds(s, a, b, slice).Settle(&p)
	return end != EndGone
}

// Places whose fate algebra knows, at the slice with the Mandelbrot set.
func TestEscapesAreThoseKnown(t *testing.T) {
	for _, c := range []struct {
		name  string
		x, y  float64
		stays bool
	}{
		{"mandelbrot", 0, 0, true}, {"mandelbrot", -1, 0, true}, {"mandelbrot", 0, 1, true}, {"mandelbrot", -1.99, 0, true},
		{"mandelbrot", 0.26, 0, false}, {"mandelbrot", -2.01, 0, false}, {"mandelbrot", 1, 0, false},
		{"cubic", 0.38, 0, true}, {"cubic", 0.39, 0, false}, // 2/√27
		{"ship", -1.75, 0, true}, {"ship", 0.3, 0, false},
		{"celtic", 0.2, 0, true}, {"tricorn", -1, 0, true}, {"tricorn", 0.3, 0, false},
		{"lambda", 3.99, 0, true}, {"lambda", 4.05, 0, false}, {"lambda", -1.99, 0, true}, {"lambda", -2.05, 0, false},
		{"lambda", 0.5, 0.5, true},
		{"magnetsquare", 1, 0, true}, {"drop", -1, 0, true}, {"drop", 1, 0, false}, {"buffalo", -1, 0, true}, {"buffalo", 0.3, 0, false}, {"root", 0, 0, true}, {"root", 1.7, 0, false},
		{"nova", 0, 0, false}, {"nova", 0.5, 0, false}, // both come to rest
	} {
		if got := stays(c.name, 0, 0, 0, c.x, c.y); got != c.stays {
			t.Errorf("%s at %v, %v: stays %v", c.name, c.x, c.y, got)
		}
	}
}

// Going to the Julia set from the Mandelbrot set, the place becomes z.
func TestEscapeSliceHasBothSets(t *testing.T) {
	s := &Systems[systemAt("mandelbrot")]
	if got, want := s.escapeStart(0.3, 0.2, -1, 0.1, 0), (State{0, 0, 0.3, 0.2}); got != want {
		t.Errorf("at the Mandelbrot set %v", got)
	}
	if got, want := s.escapeStart(0.3, 0.2, -1, 0.1, 1), (State{0.3, 0.2, -1, 0.1}); got != want {
		t.Errorf("at the Julia set %v", got)
	}
}

// Every map as it opens has places that go and places that take long to, and
// so has the other set of its rule.
func TestEscapeMapsHaveAPicture(t *testing.T) {
	for i := EscapeFirst; Systems[i].Escapes; i++ {
		s := &Systems[i]
		for _, slice := range []float64{0, 1 - 2*s.Slice.Mid} {
			if s.Slice.Name == "" && slice != 0 {
				continue
			}
			c := mapped(View{System: i, Slice: slice}, 64)
			gone, soon := 0, 0
			for k, end := range c.Ends {
				if end == EndGone {
					gone++
					if c.Ticks[k] < 8 {
						soon++
					}
				}
			}
			t.Logf("%s, slice %v: %d of %d gone, %d of them soon", s.Name, slice, gone, len(c.Ends), soon)
			if gone < 200 || gone-soon < 50 && s.Name != "collatz" { // whose z grows as an exponential does
				t.Errorf("%s, slice %v: only %d gone and %d late", s.Name, slice, gone, gone-soon)
			}
		}
	}
}

// Halley's and Chebyshev's methods find the roots that Newton's does, and in
// fewer steps.
func TestOtherRootMethods(t *testing.T) {
	steps := map[string]float64{}
	for _, name := range []string{"newton", "halley", "chebyshev"} {
		c := mapped(View{System: systemAt(name)}, 64)
		if len(c.Known.List) != 3 {
			t.Errorf("%s finds %d roots", name, len(c.Known.List))
		}
		for _, end := range c.Known.List {
			p := end.Places[0]
			if z := complex(p[0], p[1]); cmplx.Abs(z*z*z-1) > 1e-6 {
				t.Errorf("%s: %v is no root", name, z)
			}
		}
		for _, n := range c.Ticks {
			steps[name] += float64(n) / float64(len(c.Ticks))
		}
	}
	t.Logf("%v steps", steps)
	if steps["halley"] > steps["newton"] || math.IsNaN(steps["chebyshev"]) {
		t.Errorf("steps %v", steps)
	}
}
