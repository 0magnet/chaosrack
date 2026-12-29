package dynamics

import (
	"math"
	"math/cmplx"
	"testing"
)

// The icons' map commutes with a turn by one nth, and with the mirror when
// there is no ω.
func TestSymmetricIconsCommute(t *testing.T) {
	for _, s := range SymmetricIcons {
		turn := cmplx.Rect(1, 2*math.Pi/float64(s.N))
		for i := range 50 {
			z := cmplx.Rect(0.02*float64(i), 1.3*float64(i))
			if d := cmplx.Abs(s.Next(turn*z) - turn*s.Next(z)); d > 1e-9 {
				t.Fatalf("%s: a turn changes the step by %g", s.Name, d)
			}
			mirrored := cmplx.Abs(s.Next(cmplx.Conj(z))-cmplx.Conj(s.Next(z))) < 1e-9
			if i > 0 && mirrored != (s.Omega == 0) {
				t.Fatalf("%s: mirror kept %v, ω %g", s.Name, mirrored, s.Omega)
			}
		}
	}
}

// One step worked by hand: n = 3, p = 1 at z = i/2, where z³ = -i/8 and
// cos(3 arg z) = 0, and at z = 1/2, where all of them are real.
func TestSymmetricIconStepByHand(t *testing.T) {
	s := SymmetricIcon{Lambda: 1, Alpha: 2, Beta: 4, Gamma: 3, Delta: 6, Omega: 5, N: 3, P: 1}
	for _, c := range []struct{ z, want complex128 }{
		{0.5i, complex(-2.5-0.75, 0.75)},
		{0.5, complex(0.5*(1+0.5+0.5+3)+0.75, 2.5)},
	} {
		if got := s.Next(c.z); cmplx.Abs(got-c.want) > 1e-12 {
			t.Errorf("%v goes to %v, not %v", c.z, got, c.want)
		}
	}
}

// Every setting stays in the picture, is chaotic, and draws a figure with the
// symmetry of its map, or with less where the book says so.
func TestSymmetricIconsAreSymmetricChaos(t *testing.T) {
	const steps, side = 600000, 41
	for _, s := range SymmetricIcons {
		z, far := symmetricIconStart, 0.0
		for range 5000 {
			z = s.Next(z)
		}
		b := z + 1e-9
		grown := 0.0
		turn := cmplx.Rect(1, 2*math.Pi/float64(s.N))
		var here, turned [side * side]float64
		cell := func(z complex128) int {
			at := func(v float64) int { return min(max(int((v/2+1)*side/2), 0), side-1) }
			return at(real(z)) + side*at(imag(z))
		}
		for range steps {
			z, b = s.Next(z), s.Next(b)
			apart := cmplx.Abs(b - z)
			if apart == 0 {
				apart, b = 1e-9, z+1e-9
			}
			grown += math.Log(apart / 1e-9)
			b = z + (b-z)*complex(1e-9/apart, 0)
			far = max(far, cmplx.Abs(z))
			here[cell(z)]++
			turned[cell(turn*z)]++
		}
		off := 0.0
		for i := range here {
			off += math.Abs(here[i]-turned[i]) / (2 * steps)
		}
		exponent := grown / steps
		t.Logf("%-20s far %.2f exponent %.3f off its symmetry %.3f", s.Name, far, exponent, off)
		if math.Abs(far/s.Size-1) > 0.02 || exponent < 0.05 || (off > 0.5) != s.Part {
			t.Errorf("%s: far %g, exponent %g, off its symmetry %g", s.Name, far, exponent, off)
		}
	}
}

// Knobs turned far send an orbit away, and it comes back.
func TestSymmetricIconComesBack(t *testing.T) {
	was := symmetricIconKnobs
	defer func() { symmetricIconKnobs = was }()
	for i := range SymmetricIcons {
		for _, by := range []float32{-0.5, 0.5} {
			symmetricIconKnobs = [9]float32{float32(i), by, by, -by, by, by, by, 40 * by, 2}
			x, y, z := 0.01, 0.02, 0.0
			for range 20000 {
				x, y, z = symmetricIconStep(x, y, z)
				if limit := symmetricIconFar / 0.4; !(math.Hypot(x, y) <= limit && z <= limit) {
					t.Fatalf("%s at %g is at %g %g %g", SymmetricIcons[i].Name, by, x, y, z)
				}
			}
		}
	}
}

// The quilts' map commutes with a quarter turn about the tile's corner, with
// the mirror when there is no ω, and with a move by a whole tile.
func TestSymmetricQuiltsCommute(t *testing.T) {
	near := func(a, b float64) bool { return math.Abs(math.Remainder(a-b, 1)) < 1e-9 }
	for _, q := range SymmetricQuilts {
		for i := 1; i < 50; i++ {
			x, y := tilePlace(0.137*float64(i)), tilePlace(0.291*float64(i))
			nx, ny := q.Next(x, y)
			if tx, ty := q.Next(-y, x); !near(tx, -ny) || !near(ty, nx) {
				t.Fatalf("%s: a quarter turn changes the step", q.Name)
			}
			if mx, my := q.Next(x+1, y-2); !near(mx, nx) || !near(my, ny) {
				t.Fatalf("%s: a move by whole tiles changes the step", q.Name)
			}
			mx, my := q.Next(-x, y)
			if kept := near(mx, -nx) && near(my, ny); kept != (q.Omega == 0) {
				t.Fatalf("%s: mirror kept %v, ω %g", q.Name, kept, q.Omega)
			}
		}
	}
	// By hand, at a quarter along: sines of 2πx, 4πx, 6πx are 1, 0 and -1.
	x, y := SymmetricQuilt{Lambda: 0.1, Alpha: 0.2, Beta: 0.7, Gamma: 0.05, Omega: 0.3, Shift: 0.01, M: 1}.Next(0.25, 0)
	if !near(x, 0.25+0.01+0.1+0.2-0.05) || !near(y, 0.01+0.3) {
		t.Errorf("a quarter along goes to %g %g", x, y)
	}
}

// Every quilt fills some of its tile without end, and the tiles are alike.
func TestSymmetricQuiltsAreChaos(t *testing.T) {
	was := symmetricQuiltKnobs
	defer func() { symmetricQuiltKnobs = was }()
	m := mustMap(t, SymmetricQuiltKey)
	for i, q := range SymmetricQuilts {
		symmetricQuiltKnobs = [8]float32{float32(i)}
		seen := [9]map[[2]int]bool{}
		for orbit := range 9 {
			seen[orbit] = map[[2]int]bool{}
			p := m.Start(orbit, 9)
			for n := range 200000 {
				x, y, z := m.Step(p[0], p[1], p[2])
				p = [3]float64{x, y, z}
				x, y = 1.5*x+1.5, 1.5*y+1.5
				if tile := int(x) + 3*int(y); tile != orbit {
					t.Fatalf("%s: tile %d's orbit is on %d", q.Name, orbit, tile)
				}
				if n > 1000 {
					seen[orbit][[2]int{int(100*(x+1.5)) % 100, int(100*(y+1.5)) % 100}] = true
				}
			}
		}
		x, y := 0.173, 0.419
		grown := 0.0
		for range 5000 {
			x, y = q.Next(x, y)
		}
		for range 100000 {
			bx, by := q.Next(x+1e-9, y)
			x, y = q.Next(x, y)
			grown += math.Log(max(math.Hypot(math.Remainder(bx-x, 1), math.Remainder(by-y, 1)), 1e-15) / 1e-9)
		}
		t.Logf("%-22s cells %d and %d, stretch along x %.3f", q.Name, len(seen[0]), len(seen[8]), grown/100000)
		if len(seen[0]) < 1000 || math.Abs(float64(len(seen[0])-len(seen[8]))) > 0.05*float64(len(seen[0])) {
			t.Errorf("%s: %d cells of a tile and %d of another", q.Name, len(seen[0]), len(seen[8]))
		}
	}
}

// Each knob changes the way of the point in the figure the model opens with.
func TestSymmetricChaosKnobsAreFelt(t *testing.T) {
	for _, key := range []string{SymmetricIconKey, SymmetricQuiltKey} {
		m := mustMap(t, key)
		walk := func() (out [100][3]float64) {
			p := m.IC
			for i := range out {
				x, y, z := m.Step(p[0], p[1], p[2])
				p = [3]float64{x, y, z}
				out[i] = p
			}
			return out
		}
		as := walk()
		for _, k := range params[key] {
			was := *k.Value
			*k.Value = was + k.Step
			if walk() == as {
				t.Errorf("%s: one step of it changes nothing", k.ID)
			}
			*k.Value = was
		}
	}
}
