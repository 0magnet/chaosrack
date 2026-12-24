package billiard

import (
	"math"
	"testing"
)

// outside is how far a place is over the wall, 0 on it.
func outside(t Table, bend float64, p Place) float64 {
	switch t {
	case TableTriangle:
		over := math.Inf(-1)
		c := Corners(bend)
		for i, a := range c {
			b := c[(i+1)%3]
			side := unit(Place{b[0] - a[0], b[1] - a[1]})
			over = max(over, (p[0]-a[0])*side[1]-(p[1]-a[1])*side[0])
		}
		return over
	case TableEllipse:
		a, b := halves(bend)
		return math.Hypot(p[0]/a, p[1]/b) - 1
	case TableStadium:
		x := max(math.Abs(p[0])-straight(bend), 0)
		return math.Hypot(x, p[1]) - 1
	}
	return math.Hypot(p[0], p[1]) - EggWall(eggDepth(bend), math.Atan2(p[1], p[0]))
}

// On every table each bounce is on the wall, the way between is inside, and the
// ball leaves at the angle it came at, by the wall as it is measured there.
func TestBallKeepsToTheTable(t *testing.T) {
	for table := range TableCount {
		for _, bend := range []float64{0, 0.3, 0.5, 1} {
			for aim := 7.0; aim < 360; aim += 31 {
				sin, cos := math.Sincos(aim * math.Pi / 180)
				run := RunOf(table, bend, table.Inside(bend, 0.37), Place{cos, sin}, 120)
				if len(run.Places) < 100 && table != TableTriangle {
					t.Fatalf("%s %v %v: it ends after %d", TableNames[table], bend, aim, len(run.Places))
				}
				for i := 1; i < len(run.Places); i++ {
					p, q := run.Places[i-1], run.Places[i]
					if off := outside(table, bend, q); math.Abs(off) > 1e-7 {
						t.Fatalf("%s %v %v: bounce %d is %v off the wall", TableNames[table], bend, aim, i, off)
					}
					mid := Place{(p[0] + q[0]) / 2, (p[1] + q[1]) / 2}
					if off := outside(table, bend, mid); off > 1e-9 {
						t.Fatalf("%s %v %v: it is %v over the wall before bounce %d", TableNames[table], bend, aim, off, i)
					}
					// The wall's direction, from how outside changes beside the bounce.
					const h = 1e-5
					slope := unit(Place{
						outside(table, bend, Place{q[0] + h, q[1]}) - outside(table, bend, Place{q[0] - h, q[1]}),
						outside(table, bend, Place{q[0], q[1] + h}) - outside(table, bend, Place{q[0], q[1] - h}),
					})
					in, out := run.Ways[i-1], run.Ways[i]
					corner := table == TableTriangle && cornerNear(bend, q) < 1e-3
					if !corner && (math.Abs(dot(in, slope)+dot(out, slope)) > 1e-3 || dot(in, slope) < 0) {
						t.Fatalf("%s %v %v: bounce %d comes at %v and leaves at %v", TableNames[table], bend, aim, i, dot(in, slope), dot(out, slope))
					}
				}
			}
		}
	}
}

func cornerNear(bend float64, p Place) float64 {
	near := math.Inf(1)
	for _, c := range Corners(bend) {
		near = min(near, math.Hypot(c[0]-p[0], c[1]-p[1]))
	}
	return near
}

// In an ellipse the turning about one focus times that about the other is the
// same on every stretch: the paths keep to one curve inside. In a stadium the
// like of it does not hold.
func TestEllipseKeepsItsCaustic(t *testing.T) {
	keeps := func(table Table, focus float64) float64 {
		run := RunOf(table, 0.5, Place{0.3, 0}, Place{0.6, 0.8}, 200)
		low, high := math.Inf(1), math.Inf(-1)
		for i, p := range run.Places {
			d := run.Ways[i]
			product := ((p[0]-focus)*d[1] - p[1]*d[0]) * ((p[0]+focus)*d[1] - p[1]*d[0])
			low, high = min(low, product), max(high, product)
		}
		return high - low
	}
	a, b := halves(0.5)
	if wander := keeps(TableEllipse, math.Sqrt(a*a-b*b)); wander > 1e-9 {
		t.Errorf("in the ellipse it wanders by %v", wander)
	}
	if wander := keeps(TableStadium, 1); wander < 0.5 {
		t.Errorf("in the stadium it wanders by only %v", wander)
	}
}

// The short paths that come home: across a circle and back, and in the triangle
// with all sides alike the one that joins the middles of the sides.
func TestPathsComeHome(t *testing.T) {
	if run := RunOf(TableEllipse, 0, Place{0.4, 0}, Place{1, 0}, 40); run.Home != 2 {
		t.Errorf("across the circle it is home after %d", run.Home)
	}
	// Fagnano's: from the middle of the lower side at 60 degrees.
	c := Corners(0.5)
	sin, cos := math.Sincos(math.Pi / 3)
	if run := RunOf(TableTriangle, 0.5, Place{0, c[0][1] + 1e-3}, Place{cos, sin}, 40); run.Home != 6 {
		t.Errorf("round the triangle it is home after %d", run.Home)
	}
	if run := RunOf(TableStadium, 0.5, Place{0.1, 0}, Place{0.6, 0.8}, 200); run.Home != 0 {
		t.Errorf("in the stadium it is home after %d", run.Home)
	}
}

// The smooth table has no hollow wall at any Bend.
func TestSmoothTableHasNoHollow(t *testing.T) {
	depth := eggDepth(1)
	for i := range 3600 {
		sin, cos := math.Sincos(3 * 2 * math.Pi * float64(i) / 3600)
		r, slope, turn := 1+depth*cos, -3*depth*sin, -9*depth*cos
		if r*r+2*slope*slope-r*turn <= 0 {
			t.Fatalf("it is hollow at step %d", i)
		}
	}
}
