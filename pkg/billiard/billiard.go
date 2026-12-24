// Package billiard is a ball on a table without friction or pockets: it goes
// straight and leaves a wall at the angle it came at, for ever.
package billiard

import "math"

// Place is a place on the table, or a direction.
type Place = [2]float64

// Table is a shape of table.
type Table int

// The tables. Each has a Bend from 0 to 1, which changes its shape.
const (
	// TableTriangle leans its top corner over, from the right to the left.
	TableTriangle Table = iota
	// TableEllipse is a circle at 0 and flat at 1.
	TableEllipse
	// TableStadium is a circle cut in two halves with straight walls between,
	// longer with Bend.
	TableStadium
	// TableEgg is smooth and bulges out in three places.
	TableEgg
	TableCount
)

// TableNames are the tables' names.
var TableNames = []string{"triangle", "ellipse", "stadium", "smooth"}

// Corners are the triangle's corners. At a Bend of a half all its sides are
// alike.
func Corners(bend float64) [3]Place {
	const high = 0.8660254037844386
	return [3]Place{{-1, -high}, {1, -high}, {1 - 2*bend, high}}
}

// halves are half an ellipse's width and half its height.
func halves(bend float64) (a, b float64) { return 1, 1 - 0.7*bend }

// straight is half the length of a stadium's straight walls, whose halves of a
// circle have the radius 1.
func straight(bend float64) float64 { return 2 * bend }

// eggDepth is how far the smooth table goes in and out: under a tenth, for it
// to have no wall that is hollow.
func eggDepth(bend float64) float64 { return 0.095 * bend }

func dot(a, b Place) float64 { return a[0]*b[0] + a[1]*b[1] }

func along(p, d Place, t float64) Place { return Place{p[0] + t*d[0], p[1] + t*d[1]} }

func unit(d Place) Place {
	l := math.Hypot(d[0], d[1])
	return Place{d[0] / l, d[1] / l}
}

// wallRoom is how far a ball goes at least before it can meet a wall, so that
// the wall it has just left does not count.
const wallRoom = 1e-9

// Hit is where a ball at p going the way d, 1 long, next meets the wall, and
// the way out of the table there. It reports false where there is no way out of
// a corner.
func (t Table) Hit(bend float64, p, d Place) (at, out Place, ok bool) {
	switch t {
	case TableTriangle:
		return hitTriangle(Corners(bend), p, d)
	case TableEllipse:
		a, b := halves(bend)
		return hitEllipse(a, b, p, d)
	case TableStadium:
		return hitStadium(straight(bend), p, d)
	}
	return hitEgg(eggDepth(bend), p, d)
}

func hitTriangle(corners [3]Place, p, d Place) (at, out Place, ok bool) {
	near := math.Inf(1)
	for i, a := range corners {
		b := corners[(i+1)%3]
		side := unit(Place{b[0] - a[0], b[1] - a[1]})
		normal := Place{side[1], -side[0]} // the corners go round to the left
		if toward := dot(d, normal); toward > 1e-12 {
			if far := (dot(a, normal) - dot(p, normal)) / toward; far < near {
				near, out = far, normal
			}
		}
	}
	return along(p, d, near), out, near > wallRoom && !math.IsInf(near, 1)
}

// farther is the greater root of a·t² + 2·b·t + c.
func farther(a, b, c float64) (t float64, ok bool) {
	root := b*b - a*c
	if root < 0 || a <= 0 {
		return 0, false
	}
	return (-b + math.Sqrt(root)) / a, true
}

func hitEllipse(a, b float64, p, d Place) (at, out Place, ok bool) {
	t, ok := farther(d[0]*d[0]/(a*a)+d[1]*d[1]/(b*b), p[0]*d[0]/(a*a)+p[1]*d[1]/(b*b), p[0]*p[0]/(a*a)+p[1]*p[1]/(b*b)-1)
	at = along(p, d, t)
	return at, unit(Place{at[0] / (a * a), at[1] / (b * b)}), ok && t > wallRoom
}

func hitStadium(half float64, p, d Place) (at, out Place, ok bool) {
	if d[1] != 0 {
		side := math.Copysign(1, d[1])
		if t := (side - p[1]) / d[1]; t > wallRoom {
			if at = along(p, d, t); math.Abs(at[0]) <= half {
				return at, Place{0, side}, true
			}
		}
	}
	for _, end := range [2]float64{math.Copysign(half, d[0]), -math.Copysign(half, d[0])} {
		from := Place{p[0] - end, p[1]}
		t, meets := farther(1, dot(from, d), dot(from, from)-1)
		if !meets || t <= wallRoom {
			continue
		}
		if at = along(p, d, t); (at[0]-end)*end >= 0 {
			return at, unit(Place{at[0] - end, at[1]}), true
		}
	}
	return p, out, false
}

// EggWall is the smooth table's wall in the direction at the angle.
func EggWall(depth, angle float64) float64 { return 1 + depth*math.Cos(3*angle) }

func hitEgg(depth float64, p, d Place) (at, out Place, ok bool) {
	outside := func(q Place) float64 { return math.Hypot(q[0], q[1]) - EggWall(depth, math.Atan2(q[1], q[0])) }
	// The table has no hollow wall, so the way across it is one stretch. It ends
	// before the circle round the whole of it and after where that is halved.
	t, _ := farther(1, dot(p, d), dot(p, p)-1.21)
	low, high := 1e-4, t
	if outside(along(p, d, 1e-4)) > 0 {
		return p, out, false // it grazes the wall
	}
	for range 60 {
		if mid := (low + high) / 2; outside(along(p, d, mid)) > 0 {
			high = mid
		} else {
			low = mid
		}
	}
	at = along(p, d, low)
	angle, r := math.Atan2(at[1], at[0]), math.Hypot(at[0], at[1])
	turn := 3 * depth * math.Sin(3*angle) / r // the slope of the wall there
	radial, round := Place{at[0] / r, at[1] / r}, Place{-at[1] / r, at[0] / r}
	return at, unit(Place{radial[0] + turn*round[0], radial[1] + turn*round[1]}), true
}

// Bounced is the way a ball going the way d leaves a wall whose way out is out.
func Bounced(d, out Place) Place {
	k := 2 * dot(d, out)
	return unit(Place{d[0] - k*out[0], d[1] - k*out[1]})
}

// Run is a ball's path: where it starts and each place it meets the wall. Ways
// are the directions it goes from each.
type Run struct {
	Places []Place
	Ways   []Place
	// Home is after how many bounces it is back on the first stretch going the
	// same way, or 0 if it is not back in the bounces made.
	Home int
}

// homeNear is how near the start is back.
const homeNear = 1e-6

// RunOf is the path of a ball from p in the direction d, bounces bounces long.
// It ends early where the ball goes into a corner.
func RunOf(t Table, bend float64, p, d Place, bounces int) Run {
	d = unit(d)
	run := Run{Places: []Place{p}, Ways: []Place{d}}
	start, way := p, d
	for n := 1; n <= bounces; n++ {
		at, out, ok := t.Hit(bend, p, d)
		if !ok {
			break
		}
		p, d = at, Bounced(d, out)
		run.Places, run.Ways = append(run.Places, p), append(run.Ways, d)
		// Back on the line it began on, going the same way.
		aside := (start[0]-p[0])*d[1] - (start[1]-p[1])*d[0]
		if run.Home == 0 && math.Hypot(d[0]-way[0], d[1]-way[1]) < homeNear && math.Abs(aside) < homeNear {
			run.Home = n
		}
	}
	return run
}

// Inside is a start: part of the way across the table from left to right, a
// little under its middle, 0 and 1 being near the walls.
func (t Table) Inside(bend, part float64) Place {
	part = 0.02 + 0.96*min(max(part, 0), 1)
	switch t {
	case TableTriangle:
		c := Corners(bend)
		const up = 0.3
		left := Place{c[0][0] + up*(c[2][0]-c[0][0]), c[0][1] + up*(c[2][1]-c[0][1])}
		right := Place{c[1][0] + up*(c[2][0]-c[1][0]), left[1]}
		return Place{left[0] + part*(right[0]-left[0]), left[1]}
	case TableStadium:
		wide := 1 + straight(bend)
		return Place{wide * (2*part - 1), 0}
	case TableEgg:
		depth := eggDepth(bend)
		left, right := -EggWall(depth, math.Pi), EggWall(depth, 0)
		return Place{left + part*(right-left), 0}
	}
	return Place{2*part - 1, 0}
}
