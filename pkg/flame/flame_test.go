package flame

import (
	"bytes"
	"math"
	"testing"
)

// triangle is Sierpinski's: three maps, each half way to a corner (section 2).
var triangle = Form{Name: "triangle", Size: 1, Maps: []Map{
	{Pose{Wide: 0.5, High: 0.5, X: -0.5, Y: -0.5}, 1, 0, one(Linear)},
	{Pose{Wide: 0.5, High: 0.5, X: 0.5, Y: -0.5}, 1, 0.5, one(Linear)},
	{Pose{Wide: 0.5, High: 0.5, X: -0.5, Y: 0.5}, 1, 1, one(Linear)},
}}

// white is a light that leaves the colors out.
func white() *Light {
	l := &Light{Gamma: 2, Vibrancy: 1}
	for i := range l.Palette {
		l.Palette[i] = [3]float32{1, 1, 1}
	}
	return l
}

// played is n steps of g counted in cells of w by h.
func played(g game, w, h, n int) *histogram {
	c, at := &histogram{half: [2]float64{HalfWide, HalfHigh}}, newWalker()
	c.fine.sized(w, h)
	c.play(&at, &g, &white().Palette, n)
	return c
}

// A place in Sierpinski's triangle on the corners (-1,-1), (1,-1) and (-1,1) has no
// binary digit set in both its coordinates, counted from the corner.
func TestSierpinski(t *testing.T) {
	g, w := gameBetween(triangle, triangle, ShapeDefault()), newWalker()
	const digits = 6
	seen := map[[2]int]int{}
	for range 200_000 {
		w.next(&g)
		if w.dropped > 0 {
			w.dropped--
			continue
		}
		x, y := int((w.x+1)/2*(1<<digits)), int((w.y+1)/2*(1<<digits))
		if x&y != 0 {
			t.Fatalf("%v, %v is in a hole of the triangle", w.x, w.y)
		}
		seen[[2]int{x, y}]++
	}
	if want := int(math.Pow(3, digits)); len(seen) != want {
		t.Errorf("%d cells are hit, not the triangle's %d", len(seen), want)
	}
	for at, n := range seen {
		if mean := 200_000 / math.Pow(3, digits); float64(n) < mean/2 || float64(n) > mean*2 {
			t.Errorf("cell %v is hit %d times, the mean is %.0f", at, n, mean)
		}
	}
}

// The knob's repeats and a form's own both leave the counts as they are when the
// picture is turned by a part of the whole.
func TestSymmetry(t *testing.T) {
	own := triangle
	own.Round = 4
	by := ShapeDefault()
	by.Symmetry = 4
	for name, g := range map[string]game{
		"the knob's": gameBetween(triangle, triangle, by),
		"a form's":   gameBetween(own, own, ShapeDefault()),
	} {
		w := newWalker()
		const n = 24
		var cells [n][n]float64
		for range 4_000_000 {
			w.next(&g)
			x, y := int((w.x/1.5+1)/2*n), int((w.y/1.5+1)/2*n)
			if x >= 0 && y >= 0 && x < n && y < n {
				cells[y][x]++
			}
		}
		for y := range n {
			for x := range n {
				a, b := cells[y][x], cells[x][n-1-y]
				if math.Abs(a-b) > 8*math.Sqrt(a+b+1)+0.03*(a+b) {
					t.Errorf("%s symmetry: %d,%d is hit %.0f times, a quarter turn on %.0f", name, x, y, a, b)
				}
			}
		}
	}
}

// The same knobs make the same picture, whatever was in it before.
func TestSamePicture(t *testing.T) {
	s := ShapeDefault()
	s.Form, s.Bend, s.Variation = 2, 0.3, Julia
	a, b := NewPicture(240, 160), NewPicture(240, 160)
	a.Set(s, white())
	a.Play(400_000)
	b.Set(ShapeDefault(), white())
	b.Play(300_000)
	b.Set(s, white())
	b.Play(400_000)
	p, _ := a.Image()
	q, _ := b.Image()
	if !bytes.Equal(p.Pix, q.Pix) {
		t.Error("the same flame came out as two pictures")
	}
}

// A map that throws the point away for good has it start again, and a point that
// starts again is not drawn for its first steps.
func TestRunaway(t *testing.T) {
	away := triangle
	away.Maps = []Map{{Pose{Wide: 3, High: 3, X: 1, Y: 1}, 1, 0, one(Linear)}}
	g, w := gameBetween(away, away, ShapeDefault()), newWalker()
	again := 0
	for range 10_000 {
		w.next(&g)
		if w.dropped == walkerDropped {
			again++
		} else if w.dropped > 0 {
			w.dropped--
		}
		if !(math.Abs(w.x) < farAway && math.Abs(w.y) < farAway) {
			t.Fatalf("the point is at %v, %v", w.x, w.y)
		}
	}
	if again < 100 {
		t.Errorf("the point started again %d times", again)
	}
	w = newWalker()
	h := &histogram{half: [2]float64{HalfWide, HalfHigh}}
	h.fine.sized(48, 32)
	still := gameBetween(triangle, triangle, ShapeDefault())
	h.play(&w, &still, &white().Palette, walkerDropped)
	for _, c := range h.fine.cell {
		if c[3] != 0 {
			t.Fatal("one of the first steps was drawn")
		}
	}
	h.play(&w, &still, &white().Palette, 100)
	n := float32(0)
	for _, c := range h.fine.cell {
		n += c[3]
	}
	if n != 100 {
		t.Errorf("%v of 100 steps were drawn", n)
	}
}

// Every knob at its ends, on every form, leaves a point that is a number and a
// picture with something in it.
func TestEveryKnob(t *testing.T) {
	for form := range Forms {
		for _, turned := range []func(*Shape){
			func(*Shape) {},
			func(s *Shape) { s.Morph = 1 },
			func(s *Shape) { s.Morph = 0.5 },
			func(s *Shape) { s.Apart = ApartMin },
			func(s *Shape) { s.Apart = ApartMax },
			func(s *Shape) { s.Turn = -180 },
			func(s *Shape) { s.Turn = 90 },
			func(s *Shape) { s.Symmetry = SymmetryMax },
		} {
			s := ShapeDefault()
			s.Form = form
			turned(&s)
			checkShape(t, s)
		}
		for v := range Variation(len(VariationNames)) {
			for _, bend := range []float64{0.5, 1} {
				s := ShapeDefault()
				s.Form, s.Variation, s.Bend = form, v, bend
				checkShape(t, s)
			}
		}
	}
}

func checkShape(t *testing.T, s Shape) {
	t.Helper()
	h := played(gameOf(s), 96, 64, 40_000)
	hits, cells := float32(0), 0
	for _, c := range h.fine.cell {
		if c[3] > 0 {
			hits, cells = hits+c[3], cells+1
		}
	}
	if hits < 4000 || cells < 3 {
		t.Errorf("%s %+v: %v hits in %d cells", Forms[s.Form].Name, s, hits, cells)
	}
	for _, p := range CycleOf(s).Places {
		if math.IsNaN(p[0]) || math.IsNaN(p[1]) || math.Abs(p[0]) > 1 || math.Abs(p[1]) > 1 {
			t.Fatalf("%+v: a place at %v", s, p)
		}
	}
}

// The end of one form's morph is the next form.
func TestMorphArrives(t *testing.T) {
	for form := range Forms {
		there, next := ShapeDefault(), ShapeDefault()
		there.Form, there.Morph = form, 1
		next.Form = (form + 1) % len(Forms)
		a, b := gameOf(there), gameOf(next)
		if len(a.steps) != len(b.steps) || a.x != b.x || a.y != b.y || a.scale != b.scale {
			t.Fatalf("%s ends as %+v, not %+v", Forms[form].Name, a, b)
		}
		for i := range a.steps {
			p, q := a.steps[i], b.steps[i]
			for _, d := range []float64{p.a - q.a, p.b - q.b, p.c - q.c, p.d - q.d, p.e - q.e, p.f - q.f, p.color - q.color} {
				if math.Abs(d) > 1e-9 {
					t.Errorf("%s: map %d ends as %+v, not %+v", Forms[form].Name, i, p, q)
					break
				}
			}
		}
	}
}

// A count is brighter the higher it is, and a picture filling in stays as bright.
func TestLogDensity(t *testing.T) {
	p := painter{mean: 10}
	last := 0.0
	for _, n := range []float64{1, 10, 100, 1000} {
		if b := p.bright(n); b <= last {
			t.Errorf("a count of %v is no brighter than a lower one: %v", n, b)
		} else {
			last = b
		}
	}
	q := painter{mean: 100}
	if a, b := p.bright(30), q.bright(300); math.Abs(a-b) > 1e-12 {
		t.Errorf("three times the mean is %v bright, and later %v", a, b)
	}
}

// The quick sine, cosine and angle are near enough the real ones.
func TestQuickCircle(t *testing.T) {
	for x := -50.0; x < 50; x += 0.0137 {
		s, c := sinCos(x)
		if math.Abs(s-math.Sin(x)) > 1e-6 || math.Abs(c-math.Cos(x)) > 1e-6 {
			t.Fatalf("sinCos(%v) = %v, %v", x, s, c)
		}
		if a := arcTan(s, c); math.Abs(a-math.Atan2(s, c)) > 1e-5 {
			t.Fatalf("arcTan(%v, %v) = %v", s, c, a)
		}
	}
}
