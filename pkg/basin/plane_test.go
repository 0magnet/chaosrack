package basin

import (
	"math"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/fieldcode"
)

// planeOf is a Plane of equations at values, over its first two parameters.
func planeOf(t *testing.T, equations [4]string, names []string, values []float64, x, y [2]float64, step float64, rest, count int) *Plane {
	t.Helper()
	code, err := fieldcode.Compile(equations, names, true)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := fieldcode.Compile(equations, names, false)
	if err != nil {
		t.Fatal(err)
	}
	return &Plane{
		Code: code, Plain: plain, Start: State{0.1, 0.1}, Params: values, Step: step, Rest: rest, Count: count,
		Axes: [2]PlaneAxis{{0, names[0], x[0], x[1]}, {1, names[1], y[0], y[1]}},
	}
}

// lorenzPlane is the Lorenz system at beta 8/3, its rho across and its sigma up,
// followed for so many of its time units after 40.
func lorenzPlane(t *testing.T, long float64) *Plane {
	const step = 0.01
	return planeOf(t, [4]string{"sigma*(y - x)", "x*(rho - z) - y", "x*y - beta*z"}, []string{"rho", "sigma", "beta"}, []float64{28, 10, 8.0 / 3},
		[2]float64{0, 400}, [2]float64{0, 30}, step, 40/step, int(long/step))
}

// henonPlane is the Hénon map, its a across and its b up.
func henonPlane(t *testing.T, count int) *Plane {
	return planeOf(t, [4]string{"1 - a*x^2 + y", "b*x"}, []string{"a", "b"}, []float64{1.4, 0.3}, [2]float64{0, 2}, [2]float64{0, 1}, 0, 1000, count)
}

// planeSettings are what p does at settings, and its exponents.
func planeSettings(p *Plane, x []float64, y float64) (ends []uint8, exponents []float32) {
	up := make([]float64, len(x))
	across := make([]float64, len(x))
	for i := range x {
		across[i], up[i] = p.Axes[0].Place(x[i]), p.Axes[1].Place(y)
	}
	r := p.run(across, up)
	for done := false; !done; {
		done = r.on()
	}
	return r.told()
}

// What is known of the Lorenz system at sigma 10 and beta 8/3 (Sparrow, The Lorenz
// Equations, 1982): it rests on one of two points until chaos begins, for good at rho
// 24.74, is periodic from 99.5 to 100.8, from 145 to 166 and from 313 on, and its
// exponent at rho 28 is 0.906.
func TestPlaneOfLorenz(t *testing.T) {
	p := lorenzPlane(t, 200)
	for _, want := range []struct {
		end uint8
		rho []float64
	}{
		{EndSettles, []float64{0.5, 5, 10, 13, 15, 20, 23}},
		{EndChaos, []float64{24.8, 25, 26, 28, 35, 40, 60, 95, 99, 101, 145, 167, 200, 210}},
		{EndRound, []float64{99.6, 100, 100.5, 100.7, 150, 160, 166, 220, 300, 314, 320, 350, 400}},
	} {
		ends, exponents := planeSettings(p, want.rho, 10)
		for i, end := range ends {
			if end != want.end {
				t.Errorf("at rho %v it does %d and not %d, by an exponent of %v", want.rho[i], end, want.end, exponents[i])
			}
		}
	}
	if _, l := planeSettings(p, []float64{28}, 10); math.Abs(float64(l[0])-0.906) > 0.05 {
		t.Errorf("the exponent at rho 28 is %v after 200, about 0.906 is known", l[0])
	}
	if _, l := planeSettings(lorenzPlane(t, 10000), []float64{28}, 10); math.Abs(float64(l[0])-0.906) > 0.006 {
		t.Errorf("the exponent at rho 28 is %v after 10000, 0.906 is known", l[0])
	}
	// At rest on the point at 0 the exponent is the matrix's own, the slowest of
	// -beta and those of x and y.
	if _, l := planeSettings(p, []float64{0.5}, 10); math.Abs(float64(l[0])-(-11+math.Sqrt(101))/2) > 1e-3 {
		t.Errorf("the exponent at rho 0.5 is %v", l[0])
	}
}

// What is known of the Hénon map at b 0.3: a fixed point until a is 0.3675, cycles
// until 1.06, one of 7 at 1.25, and an exponent of 0.419 at 1.4. From 1.43 on it runs away.
func TestPlaneOfHenon(t *testing.T) {
	p := henonPlane(t, 4000)
	for _, want := range []struct {
		end uint8
		a   []float64
	}{
		{EndSettles, []float64{0.05, 0.1, 0.3, 0.35}},
		{EndRound, []float64{0.4, 0.5, 0.8, 1, 1.04, 1.25}},
		{EndChaos, []float64{1.08, 1.2, 1.4}},
		{EndGone, []float64{1.5, 1.8, 2}},
	} {
		ends, exponents := planeSettings(p, want.a, 0.3)
		for i, end := range ends {
			if end != want.end {
				t.Errorf("at a %v it does %d and not %d, by an exponent of %v", want.a[i], end, want.end, exponents[i])
			}
		}
	}
	if _, l := planeSettings(henonPlane(t, 400000), []float64{1.4}, 0.3); math.Abs(float64(l[0])-0.419) > 0.004 {
		t.Errorf("the exponent at a 1.4 is %v, 0.419 is known", l[0])
	}
}

// The whole map is what its places are alone, however it is cut into runs, and the
// setting, the hand and the heights are where they should be.
func TestPlaneMap(t *testing.T) {
	p := henonPlane(t, 400)
	e := NewExplorer()
	e.View = p.View()
	e.View.MidX, e.View.MidY, e.View.Zoom, e.View.ZoomUp = 0.5, -0.5, 1, 0.5
	e.Atlas = Atlas{Side: 64, First: 16}
	e.X, e.Y = e.View.Spot(p.Axes[0].Place(1.4), p.Axes[1].Place(0.3))
	for range 100000 {
		e.Advance(1.0 / 60)
		if e.Chart().Finished() && e.Chart().Side == 64 {
			break
		}
	}
	if end, exponent := p.Does(e.View.Place(e.X, e.Y)); e.way.end != end || e.way.settled != exponent {
		t.Errorf("the setting does %d by %v, and %d by %v alone", e.way.end, e.way.settled, end, exponent)
	}
	c := e.Chart()
	if !c.Finished() || c.Side != 64 {
		t.Fatal("the map is not made")
	}
	for _, i := range []int{0, 700, 2047, 3000, 4095} {
		at := c.startAt(i)
		ends, exponents := planeSettings(p, []float64{p.Axes[0].At(at[0])}, p.Axes[1].At(at[1]))
		if ends[0] != c.Ends[i] || math.Abs(float64(exponents[0]-c.Ticks[i])) > 1e-5 {
			t.Errorf("place %d is %d by %v in the map, and %d by %v alone", i, c.Ends[i], c.Ticks[i], ends[0], exponents[0])
		}
	}
	if end, l := e.End(); end != EndChaos || math.Abs(l-0.42) > 0.1 {
		t.Errorf("the setting does %d by %v", end, l)
	}
	for _, solid := range []bool{false, true} {
		e.Solid, e.Height = solid, 0.5
		see := func(p [3]float64) (x, y, near float64) { return 100 * p[0], -100*p[1] + 30*p[2], p[2] }
		for _, want := range [][2]float64{{0, 0}, {-0.7, 0.4}, {0.9, -0.9}} {
			sx, sy, _ := see(e.lift(want[0], want[1], e.level(want[0], want[1], 0)))
			x, y, found := e.Under(see, sx, sy)
			hx, hy, _ := see(e.lift(x, y, e.level(x, y, 0))) // or a hill before it is there
			if !found || !solid && math.Hypot(x-want[0], y-want[1]) > 1e-3 || math.Hypot(hx-sx, hy-sy) > 30 {
				t.Errorf("solid %v: under %v is %v, %v", solid, want, x, y)
			}
		}
		var path beampath.Path
		e.Beam(&path)
		if path.Len() < planeDots {
			t.Errorf("solid %v: %d places in the path", solid, path.Len())
		}
	}
	// Past the end of a knob there is nothing.
	e.View.MidX = 1
	e.Finish()
	if c := e.Chart(); c.Ends[c.Side-1] != EndNone || c.Ends[0] == EndNone {
		t.Errorf("past the knob's end it does %d, before it %d", c.Ends[c.Side-1], c.Ends[0])
	}
}

// A place that takes long does not hold the page up.
func TestPlaneWorksInParts(t *testing.T) {
	e := NewExplorer()
	e.View = lorenzPlane(t, 1000).View()
	e.Budget = 5 * time.Millisecond
	for range 3 {
		begin := time.Now()
		e.Advance(1.0 / 60)
		if took := time.Since(begin); took > 200*time.Millisecond {
			t.Errorf("a frame's work took %v", took)
		}
	}
}
