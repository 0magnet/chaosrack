package solidfractal

import (
	"math"
	"math/rand/v2"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// stays reports whether the number of the place p, in the fractal's own numbers, is
// still there after so many steps.
func stays(l *Law, p beampath.Point, steps int) bool {
	v, c := l.Start(p)
	for range steps {
		if l.Gone(v) {
			return false
		}
		v = l.Step(v, c)
	}
	return true
}

func bulb(power float64) Law {
	return Shape{Kind: Mandelbulb, Power: power, Detail: 12, Cut: 1}.Law()
}

func box(scale float64) Law {
	return Shape{Kind: Mandelbox, Scale: scale, Inner: 0.5, Fold: 1, Detail: 20, Cut: 1}.Law()
}

func julia(c [4]float64) Law {
	return Shape{Kind: QuaternionJulia, C: c, Detail: 20, Cut: 1}.Law()
}

// On its axis the Mandelbulb is r -> r^n + c in real numbers, whose ends are known.
func TestMandelbulbAxis(t *testing.T) {
	for _, n := range []float64{2, 4, 8, 12} {
		l := bulb(n)
		top := (n - 1) / math.Pow(n, n/(n-1))
		low := -math.Pow(2, 1/(n-1))
		for _, c := range []struct {
			at   float64
			want bool
		}{{top - 1e-3, true}, {top + 1e-2, false}, {low + 1e-9, true}, {low - 1e-3, false}, {0, true}} {
			if got := stays(&l, beampath.Point{0, c.at, 0}, 1000); got != c.want {
				t.Errorf("power %v: %v up the axis stays: %v", n, c.at, got)
			}
		}
	}
}

// The bulb of a whole power looks the same after a turn about its axis by one of
// n - 1 parts, and by one of n + 1 with the angles the other way. And a power that
// is not whole goes on from those that are.
func TestMandelbulbTurns(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // the same places every time
	for _, power := range []float64{8, 5, -8, 3} {
		l := bulb(power)
		turn := 2 * math.Pi / math.Abs(power-1)
		s, c := math.Sincos(turn)
		beside := bulb(power + 1e-9)
		if beside.whole != 0 || l.whole == 0 {
			t.Fatalf("power %v: %d and %d", power, l.whole, beside.whole)
		}
		for range 2000 {
			p := beampath.Point{2.2*random.Float64() - 1.1, 2.2*random.Float64() - 1.1, 2.2*random.Float64() - 1.1}
			q := beampath.Point{c*p[0] - s*p[2], p[1], s*p[0] + c*p[2]}
			here, place := l.Estimate(p)
			there, _ := l.Estimate(q)
			if math.Abs(here-there) > 1e-6+1e-3*here {
				t.Fatalf("power %v at %v: %v, and turned %v", power, p, here, there)
			}
			if near, other := beside.Estimate(p); math.Abs(near-here) > 1e-3 && math.Abs(place-other) > 1e-2 {
				t.Fatalf("power %v at %v: %v, and just beside %v", power, p, here, near)
			}
		}
	}
}

// The box's corner is on the set and nothing past it is: 2 (s + 1) / (s - 1) out for
// a scale over 1 and 2 for one under -1.
func TestMandelboxCorner(t *testing.T) {
	for _, c := range []struct{ scale, corner float64 }{{2, 6}, {3, 4}, {-1.5, 2}, {-2, 2}} {
		l := box(c.scale)
		if want := c.corner * math.Sqrt(3); math.Abs(l.Ball-want) > 1e-9 {
			t.Errorf("scale %v: the ball is %v, not %v", c.scale, l.Ball, want)
		}
		at := c.corner
		if !stays(&l, beampath.Point{at, at, at}, 30) {
			t.Errorf("scale %v: the corner is not in it", c.scale)
		}
		for _, past := range []beampath.Point{{c.corner * 1.01, 0, 0}, {0.3, c.corner * 1.01, 1}} {
			if stays(&l, past, 500) {
				t.Errorf("scale %v: %v is in it", c.scale, past)
			}
		}
	}
}

// Cut through the middle, the solid of a constant with no j and k is that complex
// number's own Julia set, and it is round about the real axis if there is no i.
func TestQuaternionJuliaSlice(t *testing.T) {
	c := complex(-0.8, 0.156)
	l := julia([4]float64{real(c), imag(c)})
	in := 0
	for i := range 80 {
		for k := range 80 {
			z := complex(float64(i)/80*3.2-1.6, float64(k)/80*3.2-1.6)
			p := beampath.Point{real(z), imag(z), 0}
			want := true
			for range 300 {
				if real(z)*real(z)+imag(z)*imag(z) > l.Ball*l.Ball {
					want = false
					break
				}
				z = z*z + c
			}
			if stays(&l, p, 300) != want {
				t.Fatalf("%v is not as in the Julia set", p)
			}
			if want {
				in++
			}
		}
	}
	whole := julia([4]float64{-1})
	for i := range 200 {
		a := float64(i) / 200 * 6
		p := beampath.Point{0.4, 0.5 * math.Cos(a), 0.5 * math.Sin(a)}
		far, _ := whole.Estimate(p)
		if first, _ := whole.Estimate(beampath.Point{0.4, 0.5, 0}); math.Abs(far-first) > 1e-9 {
			t.Fatalf("not round: %v and %v", far, first)
		}
	}
	if !stays(&whole, beampath.Point{-1, 0, 0}, 300) || stays(&whole, beampath.Point{1.7, 0, 0}, 300) {
		t.Error("of c = -1, -1 is in the set and 1.7 is not")
	}
	t.Logf("%d of 6400 in the slice", in)
}

// Where the estimate says that nothing is within so far, nothing is, but for few
// places: what is gone at a time is marchShare of it.
func TestEstimateReachesNothing(t *testing.T) {
	random := rand.New(rand.NewPCG(3, 4)) //nolint:gosec // the same places every time
	laws := map[string]Law{"bulb 8": bulb(8), "bulb 2": bulb(2), "bulb -8": bulb(-8), "bulb 5.5": bulb(5.5), "box 2": box(2), "box -1.5": box(-1.5), "box 3": box(3)}
	for i, c := range JuliaConstants {
		laws["julia "+JuliaNames[i]] = julia(c)
	}
	for name, l := range laws {
		over, tried := 0, 0
		for tried < 3000 {
			p := beampath.Point{}
			for i := range p {
				p[i] = l.Ball * (2*random.Float64() - 1)
			}
			far, _ := l.Estimate(p)
			if far < 1e-4*l.Ball {
				continue
			}
			tried++
			for range 60 {
				way := unit(beampath.Point{random.NormFloat64(), random.NormFloat64(), random.NormFloat64()})
				if stays(&l, moved(p, way, marchShare*far*math.Cbrt(random.Float64())), 60) {
					over++
					break
				}
			}
		}
		part := float64(over) / float64(tried)
		t.Logf("%s: %.2f%% go too far", name, 100*part)
		if part > 0.01 {
			t.Errorf("%s: from %.2f%% of the places it is not so far", name, 100*part)
		}
	}
}

// What a line of sight comes to is on the solid and in front of the cut, and the
// picture tells its place.
func TestPictureShowsPlacesOnTheSolid(t *testing.T) {
	for _, eye := range []float64{0, 3} {
		of := Sighting{Shape{Kind: Mandelbulb, Power: 8, Detail: 10, Cut: 0.3}, ViewOf(beampath.Point{1, 0, -0.5}, beampath.Point{0.5, 0.4, 1}, eye)}
		p := NewPicture(of, 64, 16)
		p.Work(time.Hour)
		l := of.Shape.Law()
		seen := 0
		for i := range p.Texels {
			x, y := (float64(i%64)+0.5)/32-1, 1-(float64(i/64)+0.5)/32
			at, found := p.Spot(x, y)
			if !found {
				continue
			}
			seen++
			far, _ := l.estimate(at)
			if far > 0.05 || at[2] > 0.3+0.02 {
				t.Fatalf("%v is seen, %v away from the solid", at, far)
			}
			if sx, sy, _ := of.View.Seen(at); math.Abs(sx-x) > 1e-6 || math.Abs(sy-y) > 1e-6 {
				t.Fatalf("%v, %v shows a place seen at %v, %v", x, y, sx, sy)
			}
		}
		if seen < 1200 || seen > 3400 {
			t.Errorf("%d of 4096 pixels show the solid", seen)
		}
	}
}

// A picture turned is nearly the one that is made anew from that side.
func TestPictureTurned(t *testing.T) {
	view := func(a float64) View {
		s, c := math.Sincos(a)
		return ViewOf(beampath.Point{c, 0, -s}, beampath.Point{s, 0.3, c}, 0)
	}
	shape := Shape{Kind: QuaternionJulia, C: JuliaConstants[0], Detail: 12, Cut: 1}
	const side = 160
	p := NewPicture(Sighting{shape, view(0)}, side, side)
	for !p.begun {
		p.Work(0)
	}
	for i := range 20 {
		p = p.Turned(view(0.02 * float64(i+1)))
		p.Work(time.Millisecond)
	}
	anew := NewPicture(Sighting{shape, view(0.4)}, p.Side, p.Side)
	for !anew.begun {
		anew.Work(0)
	}
	holes, off := 0, 0
	for i, want := range anew.Texels {
		got := p.Texels[i]
		if (under(got) == 0) != (under(want) == 0) {
			holes++
		} else if d := under(got) - under(want); max(d, -d) > deep/16 {
			off++
		}
	}
	t.Logf("%d of %d pixels are holes or too much, %d at another height", holes, len(anew.Texels), off)
	if holes+off > len(anew.Texels)/25 {
		t.Errorf("%d and %d of %d pixels are not as from there", holes, off, len(anew.Texels))
	}
}

// Knobs past their ranges make a picture in time.
func TestShapesFarOut(t *testing.T) {
	for _, s := range []Shape{
		{Kind: Mandelbulb, Power: 150, Detail: 30, Cut: 1}, {Kind: Mandelbulb, Power: -150, Detail: 30, Cut: 9}, {Kind: Mandelbulb, Detail: -4, Cut: 1},
		{Kind: Mandelbox, Scale: 39, Inner: 6, Fold: 7, Detail: 30, Cut: 1}, {Kind: Mandelbox, Scale: 0, Inner: -5, Fold: -5, Detail: 30, Cut: -9}, {Kind: Mandelbox, Scale: math.NaN()},
		{Kind: QuaternionJulia, C: [4]float64{13, 13, -13, 13}, Slice: 13, Detail: 30, Cut: 1},
	} {
		p := NewPicture(Sighting{s, ViewOf(beampath.Point{1}, beampath.Point{0, 0, 1}, 0)}, 32, 32)
		began := time.Now()
		p.Work(0)
		for !p.begun {
			p.Work(0)
		}
		if took := time.Since(began); took > 3*time.Second {
			t.Errorf("%+v takes %v", s, took)
		}
		f := NewSolid(s)
		f.Point = beampath.Point{5, -5, 5}
		path := &beampath.Path{}
		f.Beam(path)
		for _, v := range path.Vertices {
			if !(math.Abs(float64(v)) < 10) {
				t.Errorf("%+v: the beam goes to %v", s, v)
				break
			}
		}
	}
}

func BenchmarkPicture(b *testing.B) {
	for name, s := range map[string]Shape{
		"bulb": {Kind: Mandelbulb, Power: 8, Detail: 10, Cut: 1}, "bulb5.5": {Kind: Mandelbulb, Power: 5.5, Detail: 10, Cut: 1},
		"box": {Kind: Mandelbox, Scale: -1.5, Inner: 0.5, Fold: 1, Detail: 12, Cut: 1}, "julia": {Kind: QuaternionJulia, C: JuliaConstants[0], Detail: 12, Cut: 1},
	} {
		v := ViewOf(beampath.Point{1, 0, -0.4}, beampath.Point{0.4, 0.5, 1}, 0)
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				p := NewPicture(Sighting{s, v}, 128, 128)
				for !p.begun {
					p.Work(0)
				}
			}
			b.ReportMetric(float64(b.Elapsed().Microseconds())/float64(b.N)/128/128, "µs/pixel")
		})
		p := NewPicture(Sighting{s, v}, 512, 512)
		for !p.begun {
			p.Work(time.Hour / 3600)
		}
		b.Run(name+"/turned", func(b *testing.B) {
			for i := 0; b.Loop(); i++ {
				p.Turned(ViewOf(beampath.Point{1, 0, -0.4}, beampath.Point{0.4 + 0.02*float64(i%2+1), 0.5, 1}, 0))
			}
		})
	}
}

// Of many cells that all turn, each gets new pictures, and no frame is long.
func TestSolidCellsShareTheFrame(t *testing.T) {
	s := NewSolid(Shape{Kind: Mandelbulb, Power: 8, Detail: 8, Cut: 1})
	const cells = 16
	made := map[int]map[*Picture]bool{}
	for frame := range 200 {
		s.Advance(1.0 / 60)
		a := 0.01 * float64(frame)
		for cell := range cells {
			s.Look(ViewOf(beampath.Point{math.Cos(a), 0, -math.Sin(a)}, beampath.Point{math.Sin(a), 0, math.Cos(a)}, 0))
			s.CellAt(cell + 1)
			s.Surface()
			if made[cell] == nil {
				made[cell] = map[*Picture]bool{}
			}
			made[cell][s.places[cell+1].shown] = true
		}
	}
	for cell := range cells {
		if len(made[cell]) < 5 {
			t.Errorf("cell %d had %d pictures in 200 frames", cell, len(made[cell]))
		}
	}
}

// Pictures of two places are never taken for one another by their numbers.
func TestSolidCellsHaveOwnNumbers(t *testing.T) {
	s := NewSolid(Shape{Kind: Mandelbox, Scale: 2, Inner: 0.5, Fold: 1, Detail: 8, Cut: 1})
	s.Budget, s.Side, s.SideCell = time.Hour, 32, 32
	seen := map[int]int{}
	for cell := range 4 {
		s.Shape.Scale = 2 + float64(cell)/4
		s.CellAt(cell + 1)
		surface := s.Surface()
		_, change := surface.Paint(rasterview.Gradient{Colors: 8, Freq: 1})
		if other, taken := seen[change]; taken || surface.Place != cell+1 {
			t.Errorf("cell %d is number %d, which cell %d has", cell+1, change, other)
		}
		seen[change] = cell + 1
	}
}

// A solid drawn whole for a small frame is drawn anew for a larger one, and not for a
// smaller one.
func TestWholePictureIsAsFineAsItsFrame(t *testing.T) {
	s := NewSolid(Shape{Kind: Mandelbulb, Power: 8, Detail: 4})
	s.Budget = math.MaxInt64
	for _, c := range []struct{ frame, side int }{{2, 64}, {60, 120}, {2, 120}} {
		s.Frame = c.frame
		s.Surface()
		if got := s.places[0].shown.Side; got != c.side {
			t.Errorf("for a frame %d across the picture is %d, want %d", c.frame, got, c.side)
		}
	}
}
