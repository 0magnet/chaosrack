package billiard

import (
	"math"
	"testing"
)

// roomOutside is how far a place is over the wall, 0 on it.
func roomOutside(r Room, bend float64, p Spot) float64 {
	box := func(h Spot) float64 {
		return max(math.Abs(p[0])-h[0], math.Abs(p[1])-h[1], math.Abs(p[2])-h[2])
	}
	length := func(p Spot) float64 { return math.Sqrt(dot3(p, p)) }
	switch r {
	case RoomBox:
		return box(BoxHalves(bend))
	case RoomTetrahedron:
		h, over := BoxHalves(bend), math.Inf(-1)
		for _, c := range tetrahedronCorners {
			out := Spot{-c[0] / h[0], -c[1] / h[1], -c[2] / h[2]}
			over = max(over, (dot3(p, out)-1)/length(out))
		}
		return over
	case RoomCapsule:
		radius := capsuleRadius(bend)
		return length(Spot{max(math.Abs(p[0])-(1-radius), 0), p[1], p[2]}) - radius
	}
	h := EllipsoidHalves(bend)
	return length(Spot{p[0] / h[0], p[1] / h[1], p[2] / h[2]}) - 1
}

// In every room each bounce is on a wall and the way between is inside. The
// ball stays on one plane with the wall's way out, comes in at the angle it
// leaves at, by the wall as it is measured there, and keeps its speed.
func TestBallKeepsToTheRoom(t *testing.T) {
	for room := range RoomCount {
		for _, bend := range []float64{0, 0.3, 0.5, 0.8, 1} {
			for _, start := range []float64{0, 0.37, 0.5, 1} {
				for turn := 7.0; turn < 360; turn += 67 {
					for tilt := -83.0; tilt < 90; tilt += 41 {
						p, d := room.Launch(bend, start, turn, tilt)
						if over := roomOutside(room, bend, p); over > 0 {
							t.Fatalf("%s %v %v: it starts %v outside", RoomNames[room], bend, start, over)
						}
						f := FlightOf(room, bend, p, d, 150)
						if len(f.Spots) != 151 {
							t.Fatalf("%s %v %v %v %v: it ends after %d", RoomNames[room], bend, start, turn, tilt, len(f.Spots))
						}
						for i := 1; i < len(f.Spots); i++ {
							flightBounceCheck(t, room, bend, f, i)
						}
					}
				}
			}
		}
	}
}

func flightBounceCheck(t *testing.T, room Room, bend float64, f Flight, i int) {
	t.Helper()
	p, q, in, out := f.Spots[i-1], f.Spots[i], f.Ways[i-1], f.Ways[i]
	if off := roomOutside(room, bend, q); math.Abs(off) > 1e-9 {
		t.Fatalf("%s %v: bounce %d is %v off the wall", RoomNames[room], bend, i, off)
	}
	for part := 0.1; part < 1; part += 0.2 {
		if off := roomOutside(room, bend, along3(p, along3(q, p, -1), part)); off > 1e-9 {
			t.Fatalf("%s %v: it is %v over the wall before bounce %d", RoomNames[room], bend, off, i)
		}
	}
	if speed := math.Sqrt(dot3(out, out)); math.Abs(speed-1) > 1e-12 {
		t.Fatalf("%s %v: it goes on at the speed %v", RoomNames[room], bend, speed)
	}
	// The wall's way out, from how roomOutside changes beside the bounce, and
	// only where that is one wall's and no edge's.
	const h = 1e-5
	var slope, second Spot
	for k := range slope {
		more, less := q, q
		more[k] += h
		less[k] -= h
		slope[k] = (roomOutside(room, bend, more) - roomOutside(room, bend, less)) / (2 * h)
		second[k] = (roomOutside(room, bend, more) + roomOutside(room, bend, less) - 2*roomOutside(room, bend, q)) / h
	}
	if apart3(second, Spot{}) > 1e-3 {
		return
	}
	slope = unit3(slope)
	if apart3(out, along3(in, slope, -2*dot3(in, slope))) > 1e-4 || dot3(in, slope) < 0 {
		t.Fatalf("%s %v: bounce %d comes the way %v and leaves %v at a wall whose way out is %v", RoomNames[room], bend, i, in, out, slope)
	}
}

// caustics are the two numbers that say which two surfaces, of the family with
// the ellipsoid's own foci, the line through p the way d touches: those at
// which x²/(a²-l) + y²/(b²-l) + z²/(c²-l) = 1 has one place on the line.
func caustics(halves, p, d Spot) (low, high float64) {
	// For lines, the sum over the axes of F/(a²-l) is 0 there, where
	// F is d² + the sum over the others of (p×d)²/(a²-b²).
	var s, f Spot
	for k, h := range halves {
		s[k] = h * h
	}
	for i := range f {
		f[i] = d[i] * d[i]
		for j := range f {
			if j != i {
				m := p[i]*d[j] - p[j]*d[i]
				f[i] += m * m / (s[i] - s[j])
			}
		}
	}
	// (Σf)·l² - Σf·(sum of the other two)·l + Σf·(product of the other two)
	var b, c float64
	for i := range f {
		j, k := (i+1)%3, (i+2)%3
		b += f[i] * (s[j] + s[k])
		c += f[i] * s[j] * s[k]
	}
	root := math.Sqrt(b*b - 4*c) // Σf is 1
	return (b - root) / 2, (b + root) / 2
}

// In an ellipsoid whose widths all differ, every stretch of a path touches the
// same two surfaces with its foci. In the box the like of it does not hold.
func TestEllipsoidKeepsItsCaustics(t *testing.T) {
	for _, bend := range []float64{0.2, 0.62, 0.7, 0.9} {
		for turn := 5.0; turn < 180; turn += 25 {
			for tilt := -70.0; tilt < 90; tilt += 30 {
				halves := EllipsoidHalves(bend)
				p, d := RoomEllipsoid.Launch(bend, 0.4, turn, tilt)
				f := FlightOf(RoomEllipsoid, bend, p, d, RoomBouncesMax)
				if bend == 0.2 { // its length and depth are alike, and these two numbers say which round surfaces it touches
					turning := func(p, d Spot) float64 { return p[2]*d[0] - p[0]*d[2] }
					about := func(p, d Spot) float64 {
						x, z := p[1]*d[0]-p[0]*d[1], p[1]*d[2]-p[2]*d[1]
						return d[1]*d[1] + (x*x+z*z)/(halves[1]*halves[1]-1)
					}
					for i, q := range f.Spots {
						if way := f.Ways[i]; math.Abs(turning(q, way)-turning(p, d)) > 1e-9 || math.Abs(about(q, way)-about(p, d)) > 1e-9 {
							t.Fatalf("%v %v: stretch %d touches other surfaces", turn, tilt, i)
						}
					}
					continue
				}
				low, high := caustics(halves, p, d)
				for i := range f.Spots {
					l, h := caustics(halves, f.Spots[i], f.Ways[i])
					if math.Abs(l-low) > 1e-9 || math.Abs(h-high) > 1e-9 {
						t.Fatalf("%v %v %v: stretch %d touches %v %v, the first %v %v", bend, turn, tilt, i, l, h, low, high)
					}
				}
			}
		}
	}
}

// In the ball a path never leaves its first plane, and in the capsule it never
// comes nearer to the long axis than its turning about it says.
func TestRoundRoomsKeepTheirTurning(t *testing.T) {
	p, d := RoomEllipsoid.Launch(0, 0.3, 40, 25)
	normal := cross3(p, d)
	for i, q := range FlightOf(RoomEllipsoid, 0, p, d, RoomBouncesMax).Spots {
		if off := math.Abs(dot3(q, normal)); off > 1e-9 {
			t.Fatalf("in the ball bounce %d is %v off the plane", i, off)
		}
	}
	p, d = RoomCapsule.Launch(0.5, 0.3, 40, 25)
	turning := math.Abs(cross3(p, d)[0])
	f := FlightOf(RoomCapsule, 0.5, p, d, 40)
	for i, q := range f.Spots {
		c := cross3(q, f.Ways[i])
		if math.Abs(math.Abs(c[0])-turning) > 1e-9 {
			t.Fatalf("in the capsule stretch %d turns by %v, the first by %v", i, c[0], turning)
		}
		if near := math.Abs(c[0]) / math.Hypot(f.Ways[i][1], f.Ways[i][2]); near < turning-1e-9 {
			t.Fatalf("in the capsule stretch %d comes to %v of the axis", i, near)
		}
	}
}

func cross3(a, b Spot) Spot {
	return Spot{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

// With START at a half and no turn or tilt, the ball in the box is home after
// six bounces and in the tetrahedron after four, one on each wall.
func TestRoomsOwnPathsComeHome(t *testing.T) {
	for _, bend := range []float64{0, 0.25, 0.5, 0.75, 1} {
		for room, walls := range map[Room]int{RoomBox: 6, RoomTetrahedron: 4} {
			p, d := room.Launch(bend, 0.5, 0, 0)
			f := FlightOf(room, bend, p, d, 100)
			if f.Home != walls {
				t.Errorf("%s %v: it is home after %d", RoomNames[room], bend, f.Home)
			}
			met := map[[3]int]bool{}
			for i := 1; i <= walls; i++ {
				out := unit3(along3(f.Ways[i-1], f.Ways[i], -1))
				met[[3]int{int(math.Round(100 * out[0])), int(math.Round(100 * out[1])), int(math.Round(100 * out[2]))}] = true
			}
			if len(met) != walls {
				t.Errorf("%s %v: it meets %d walls", RoomNames[room], bend, len(met))
			}
		}
	}
	// Conway's: in the regular one, each stretch is the edge times the root of a
	// tenth.
	p, d := RoomTetrahedron.Launch(0.5, 0.5, 0, 0)
	f := FlightOf(RoomTetrahedron, 0.5, p, d, 5)
	if long := apart3(f.Spots[1], f.Spots[2]); math.Abs(long-2*math.Sqrt2/math.Sqrt(10)) > 1e-12 {
		t.Errorf("a stretch in the tetrahedron is %v long", long)
	}
	// Beside it no path comes home so soon, and in the box they all do.
	p, d = RoomTetrahedron.Launch(0.5, 0.6, 0, 0)
	if f := FlightOf(RoomTetrahedron, 0.5, p, d, RoomBouncesMax); f.Home != 0 {
		t.Errorf("beside the tetrahedron's own path it is home after %d", f.Home)
	}
	p, d = RoomBox.Launch(0.5, 0.6, 0, 0)
	if f := FlightOf(RoomBox, 0.5, p, d, 100); f.Home != 6 {
		t.Errorf("beside the box's own path it is home after %d", f.Home)
	}
}
