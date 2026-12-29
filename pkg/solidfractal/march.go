package solidfractal

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

// View is where the solid is seen from: across the picture, up it and toward the
// eye, each 1 long and square to the others.
type View struct {
	Across, Up, Toward beampath.Point
	// Eye is how far off the eye is, in radii of the ball around the solid, or 0
	// for one so far off that all lines of sight are alike.
	Eye float64
}

// eyeNear is as near as an eye is taken to be: nearer, it would be in the ball.
const eyeNear = 1.1

// ViewOf is the view of an eye at a place, or toward it from very far off, with
// across about what is to the right.
func ViewOf(across, toward beampath.Point, far float64) View {
	v := View{Toward: unit(toward)}
	if far > 0 {
		v.Eye = max(far, eyeNear)
	}
	along := dot(across, v.Toward)
	for i := range across {
		across[i] -= along * v.Toward[i]
	}
	v.Across = unit(across)
	v.Up = cross(v.Toward, v.Across)
	return v
}

func dot(a, b beampath.Point) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

func cross(a, b beampath.Point) beampath.Point {
	return beampath.Point{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

func unit(a beampath.Point) beampath.Point {
	long := math.Sqrt(dot(a, a))
	if long < 1e-12 {
		return beampath.Point{0, 0, 1}
	}
	return beampath.Point{a[0] / long, a[1] / long, a[2] / long}
}

// Half is half the side of the sheet through the middle that the ball is seen on.
func (v View) Half() float64 {
	if v.Eye == 0 {
		return 1
	}
	return 1 / math.Sqrt(1-1/(v.Eye*v.Eye))
}

// Sheet is the place at x, y of that sheet, -1 to 1 each way.
func (v View) Sheet(x, y float64) (p beampath.Point) {
	half := v.Half()
	for i := range p {
		p[i] = half * (x*v.Across[i] + y*v.Up[i])
	}
	return p
}

// At is the place on the line of sight through x, y of the sheet that is so high
// above it, toward the eye.
func (v View) At(x, y, high float64) beampath.Point {
	p := v.Sheet(x, y)
	nearer := 1.0
	if v.Eye > 0 {
		nearer = (v.Eye - high) / v.Eye
	}
	for i := range p {
		p[i] = p[i]*nearer + high*v.Toward[i]
	}
	return p
}

// Seen is where on the sheet the place p is, and how high above it.
func (v View) Seen(p beampath.Point) (x, y, high float64) {
	high = dot(p, v.Toward)
	by := 1 / v.Half()
	if v.Eye > 0 {
		by *= v.Eye / (v.Eye - high)
	}
	return dot(p, v.Across) * by, dot(p, v.Up) * by, high
}

// The marching and the light. The shader has the same numbers (cardshader_js.go).
const (
	// marchMost is how many steps along a line of sight are made.
	marchMost = 160
	// marchShare is how much of an estimate is gone at a time: the ones here are
	// a little too long at places.
	marchShare = 0.8
	// shadeMost is how many steps toward the lamp are made.
	shadeMost = 24
	// shadeFrom is how far from the surface they begin.
	shadeFrom = 0.01
	// shadeSharp is how sharp the shadow's edge is.
	shadeSharp = 10.0
	// cavities is at how many places over the surface it is asked how open it is.
	cavities = 5
)

// lamp is where the light is, which turns with the solid.
var lamp = unit(beampath.Point{0.55, 0.75, 0.5})

// Hit is what a line of sight comes to.
type Hit struct {
	Found bool
	// At is where, in radii of the ball.
	At beampath.Point
	// Place is along the colors and Lit how bright, 0 to 1 both.
	Place, Lit float64
}

// estimate is Estimate in radii of the ball, of the solid as it is cut.
func (l *Law) estimate(p beampath.Point) (far, place float64) {
	for i := range p {
		p[i] *= l.Ball
	}
	far, place = l.Estimate(p)
	return max(far, p[2]-l.Cut*l.Ball) / l.Ball, place
}

// March goes along a line of sight, from a place in a direction 1 long, to the
// solid. fine is how near is there: about half a pixel.
func (l *Law) March(from, way beampath.Point, fine float64) (h Hit) {
	along := dot(from, way)
	off := along*along - dot(from, from) + 1
	if off <= 0 {
		return h
	}
	off = math.Sqrt(off)
	at, end := max(-along-off, 0), -along+off
	face := false
	if front := from[2] + at*way[2] - l.Cut; front > 0 {
		if way[2] >= 0 {
			return h
		}
		at += front / -way[2]
		face = true
	} else if way[2] > 0 {
		end = min(end, (l.Cut-from[2])/way[2])
	}
	for step := range marchMost {
		if at > end {
			return h
		}
		p := moved(from, way, at)
		far, place := l.estimate(p)
		if far < fine {
			h = Hit{Found: true, At: p, Place: place}
			square := beampath.Point{0, 0, 1}
			if !face || step > 0 {
				square = l.square(p, way, fine)
			}
			h.Lit = l.light(p, square, fine)
			return h
		}
		at += far * marchShare
	}
	return h
}

func moved(from, way beampath.Point, far float64) beampath.Point {
	return beampath.Point{from[0] + far*way[0], from[1] + far*way[1], from[2] + far*way[2]}
}

// square is the direction out of the surface at p, which way came to.
func (l *Law) square(p, way beampath.Point, fine float64) (out beampath.Point) {
	for _, k := range [4]beampath.Point{{1, -1, -1}, {-1, -1, 1}, {-1, 1, -1}, {1, 1, 1}} {
		far, _ := l.estimate(moved(p, k, fine))
		out = moved(out, k, far)
	}
	if dot(out, out) < 1e-24 {
		return beampath.Point{-way[0], -way[1], -way[2]}
	}
	return unit(out)
}

// light is how bright the surface is at p: how open it is there, the lamp with its
// shadow, and a little from the sky and from the other side.
func (l *Law) light(p, square beampath.Point, fine float64) float64 {
	shut, share := 0.0, 1.0
	for i := range cavities {
		high := 2*fine + 0.028*float64(i*i+1)
		far, _ := l.estimate(moved(p, square, high))
		shut += max(high-far, 0) / high * share
		share *= 0.72
	}
	open := max(1-0.3*shut, 0)
	facing := max(dot(square, lamp), 0)
	if facing > 0 {
		facing *= l.shadow(moved(p, square, 3*fine))
	}
	sky := 0.5 + 0.5*square[1]
	back := max(-0.6*square[0]-0.8*square[2], 0)
	return 1 - math.Exp(-2.4*math.Pow(open, 1.3)*(0.16+0.28*sky+0.3*back+0.85*facing))
}

// shadow is how much of the lamp is seen from p.
func (l *Law) shadow(p beampath.Point) float64 {
	seen, at := 1.0, shadeFrom
	for range shadeMost {
		q := moved(p, lamp, at)
		if dot(q, q) > 1 || q[2] > l.Cut {
			break
		}
		far, _ := l.estimate(q)
		if far < 1e-4 {
			return 0
		}
		seen = min(seen, shadeSharp*far/at)
		at += min(max(far, 0.01), 0.15)
	}
	return seen
}

// Sight is the line of sight through x, y of the sheet: from where and which way.
func (v View) Sight(x, y float64) (from, way beampath.Point) {
	from = v.Sheet(x, y)
	if v.Eye == 0 {
		for i := range way {
			way[i] = -v.Toward[i]
		}
		return moved(from, v.Toward, 1), way
	}
	eye := beampath.Point{v.Eye * v.Toward[0], v.Eye * v.Toward[1], v.Eye * v.Toward[2]}
	return eye, unit(beampath.Point{from[0] - eye[0], from[1] - eye[1], from[2] - eye[2]})
}
