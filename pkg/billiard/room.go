package billiard

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

// Spot is a place in a room, or a direction there: across, up and toward the
// viewer.
type Spot = beampath.Point

// Room is a shape of room, closed all round. Its middle is at 0, and it keeps
// its longest side at every Bend.
type Room int

// The rooms. Each has a Bend from 0 to 1, which changes its shape.
const (
	// RoomEllipsoid is a ball at 0, a round cake at a half and a long egg, round
	// about its length, at 1. Between those all three of its widths differ.
	RoomEllipsoid Room = iota
	// RoomBox is a cube at a half, flat below and a tower above.
	RoomBox
	// RoomTetrahedron has four faces, all alike at every Bend, and all its edges
	// are as long as one another at a half.
	RoomTetrahedron
	// RoomCapsule is a ball cut in two halves with a pipe between, thinner with
	// Bend.
	RoomCapsule
	RoomCount
)

// RoomNames are the rooms' names.
var RoomNames = []string{"ellipsoid", "box", "tetrahedron", "capsule"}

func dot3(a, b Spot) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

func along3(p, d Spot, t float64) Spot {
	return Spot{p[0] + t*d[0], p[1] + t*d[1], p[2] + t*d[2]}
}

func unit3(d Spot) Spot {
	l := math.Sqrt(dot3(d, d))
	return Spot{d[0] / l, d[1] / l, d[2] / l}
}

// EllipsoidHalves are half the ellipsoid's widths.
func EllipsoidHalves(bend float64) Spot {
	const thin = 0.45
	return Spot{1, 1 - thin*min(2*bend, 1), 1 - thin*max(2*bend-1, 0)}
}

// BoxHalves are half the box's sides, and half those of the box whose corners,
// every other one, are the tetrahedron's.
func BoxHalves(bend float64) Spot {
	wide, high := 1-0.6*max(2*bend-1, 0), 1-0.6*max(1-2*bend, 0)
	return Spot{wide, high, wide}
}

// tetrahedronCorners are which corners of its box the tetrahedron has.
var tetrahedronCorners = [4]Spot{{1, 1, 1}, {1, -1, -1}, {-1, 1, -1}, {-1, -1, 1}}

// capsuleRadius is the radius of the capsule's pipe and ends.
func capsuleRadius(bend float64) float64 { return 1 - 0.65*bend }

// Hit is where a ball at p going the way d, 1 long, next meets a wall, and the
// way out of the room there. It reports false where a curved wall is only
// grazed.
func (r Room) Hit(bend float64, p, d Spot) (at, out Spot, ok bool) {
	switch r {
	case RoomBox:
		return hitBox(BoxHalves(bend), p, d)
	case RoomTetrahedron:
		return hitTetrahedron(BoxHalves(bend), p, d)
	case RoomCapsule:
		return hitCapsule(capsuleRadius(bend), p, d)
	}
	return hitEllipsoid(EllipsoidHalves(bend), p, d)
}

func hitEllipsoid(halves, p, d Spot) (at, out Spot, ok bool) {
	var a, b, c float64
	for k, h := range halves {
		a += d[k] * d[k] / (h * h)
		b += p[k] * d[k] / (h * h)
		c += p[k] * p[k] / (h * h)
	}
	t, ok := farther(a, b, c-1)
	at = along3(p, d, t)
	for k, h := range halves {
		out[k] = at[k] / (h * h)
	}
	return at, unit3(out), ok && t > wallRoom
}

// hitBox takes an edge as one wall and then the other, which sends the ball
// back the way it came whichever is first.
func hitBox(halves, p, d Spot) (at, out Spot, ok bool) {
	near := math.Inf(1)
	for k, h := range halves {
		if d[k] == 0 {
			continue
		}
		side := math.Copysign(1, d[k])
		if t := max((side*h-p[k])/d[k], 0); t < near {
			near, out = t, Spot{}
			out[k] = side
		}
	}
	return along3(p, d, near), out, true
}

func hitTetrahedron(halves, p, d Spot) (at, out Spot, ok bool) {
	near := math.Inf(1)
	for _, corner := range tetrahedronCorners { // the wall is across from it
		normal := Spot{-corner[0] / halves[0], -corner[1] / halves[1], -corner[2] / halves[2]}
		if toward := dot3(d, normal); toward > 1e-12 {
			if t := max((1-dot3(p, normal))/toward, 0); t < near {
				near, out = t, normal
			}
		}
	}
	return along3(p, d, near), unit3(out), true
}

func hitCapsule(radius float64, p, d Spot) (at, out Spot, ok bool) {
	half := 1 - radius
	if t, meets := farther(d[1]*d[1]+d[2]*d[2], p[1]*d[1]+p[2]*d[2], p[1]*p[1]+p[2]*p[2]-radius*radius); meets && t > wallRoom {
		if at = along3(p, d, t); math.Abs(at[0]) <= half {
			return at, unit3(Spot{0, at[1], at[2]}), true
		}
	}
	for _, end := range [2]float64{math.Copysign(half, d[0]), -math.Copysign(half, d[0])} {
		from := Spot{p[0] - end, p[1], p[2]}
		t, meets := farther(1, dot3(from, d), dot3(from, from)-radius*radius)
		if !meets || t <= wallRoom {
			continue
		}
		if at = along3(p, d, t); (at[0]-end)*end >= 0 {
			return at, unit3(Spot{at[0] - end, at[1], at[2]}), true
		}
	}
	return p, out, false
}

// Bounced3 is the way a ball going the way d leaves a wall whose way out is
// out.
func Bounced3(d, out Spot) Spot { return unit3(along3(d, out, -2*dot3(d, out))) }

// Flight is a ball's path in a room: where it starts and each place it meets a
// wall, with the ways it goes from each.
type Flight struct {
	Spots []Spot
	Ways  []Spot
	// Home is after how many bounces it is back on the first stretch going the
	// same way, or 0 if it is not back in the bounces made.
	Home int
}

// FlightOf is the path of a ball from p in the direction d, bounces bounces
// long, or until it is home.
func FlightOf(r Room, bend float64, p, d Spot, bounces int) Flight {
	d = unit3(d)
	flight := Flight{Spots: []Spot{p}, Ways: []Spot{d}}
	start, way := p, d
	for n := 1; n <= bounces; n++ {
		at, out, ok := r.Hit(bend, p, d)
		if !ok {
			break
		}
		p, d = at, Bounced3(d, out)
		flight.Spots, flight.Ways = append(flight.Spots, p), append(flight.Ways, d)
		if flight.Home == 0 && apart3(d, way) < homeNear {
			// The start is on the line it leaves on.
			if ahead := dot3(along3(start, p, -1), d); apart3(along3(p, d, ahead), start) < homeNear {
				flight.Home = n
				break
			}
		}
	}
	return flight
}

func apart3(a, b Spot) float64 {
	c := along3(a, b, -1)
	return math.Sqrt(dot3(c, c))
}

// opening is where a room's START is at a half, the line START moves it along,
// and the way it goes with no turn and no tilt. In the box and the tetrahedron
// that is a path that comes home and meets each wall once.
func (r Room) opening(bend float64) (mid, line, way Spot) {
	switch r {
	case RoomBox:
		h := BoxHalves(bend)
		return Spot{0, 2 * h[1] / 3, -2 * h[2] / 3}, Spot{1}, Spot{h[0], -h[1], -h[2]}
	case RoomTetrahedron:
		// The path goes onto itself in a quarter turn about the upright with up and
		// down changed over. It meets the wall across from the corner 1, 1, 1 at
		// side, low, side.
		h := BoxHalves(bend)
		low := -1 / (4*h[1]/(h[0]*h[0]) + 1/h[1])
		side := 2 * low * h[1] / h[0]
		return Spot{side, 0, 0}, Spot{0, side, -low}, Spot{0, -low, -side}
	case RoomCapsule:
		radius := capsuleRadius(bend)
		return Spot{0, -0.4 * radius, 0.4 * radius}, Spot{1}, Spot{1}
	}
	h := EllipsoidHalves(bend)
	return Spot{0, -0.35 * h[1], 0.35 * h[2]}, Spot{1}, Spot{1}
}

// Launch is where a ball starts and the way it goes. Part is how far along the
// room's own line it is, 0 and 1 being near the walls. Turn is about the
// upright, and tilt up, both in degrees from the room's own way.
func (r Room) Launch(bend, part, turn, tilt float64) (p, d Spot) {
	mid, line, way := r.opening(bend)
	part = 2*min(max(part, 0), 1) - 1
	if part != 0 {
		if part < 0 {
			line = Spot{-line[0], -line[1], -line[2]}
		}
		wall, _, _ := r.Hit(bend, mid, unit3(line))
		mid = along3(mid, along3(wall, mid, -1), 0.96*math.Abs(part))
	}
	if turn == 0 && tilt == 0 {
		return mid, unit3(way)
	}
	around := math.Atan2(way[2], way[0]) + turn*math.Pi/180
	up := math.Atan2(way[1], math.Hypot(way[0], way[2])) + tilt*math.Pi/180
	return mid, Spot{math.Cos(up) * math.Cos(around), math.Sin(up), math.Cos(up) * math.Sin(around)}
}
