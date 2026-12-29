// Package tubemagnet is a bar magnet held at the glass of a picture tube, and where it
// has the beam land.
//
// Each end of the magnet is a pole, whose field at a distance r goes with 1/r². On its
// last part of the way an electron flies toward the glass, and the part of the field that
// lies along the glass pushes it sideways, square to the field. Summed over that way, with
// what is left of the way as the lever, the sum has the closed form of Pole.push. A north
// pole has the picture turn clockwise about it and a south pole the other way.
//
// Lengths are in halves of the picture's height, places from its middle, up and to the
// right.
package tubemagnet

import "math"

const (
	// long is the magnet's length.
	long = 1.0
	// wayLong is how much of the beam's way to the glass the field acts on: about the
	// tube's depth behind it.
	wayLong = 2.0
	// strongest is how far the magnet at full strength throws the beam, for a distance of 1.
	strongest = 4.0
	// nearest is the least distance between a pole and a place, along the glass and square to it.
	nearest = 1e-2
)

// Magnet is one, held to the glass.
type Magnet struct {
	// Strength is from -1 to 1, above 0 with the north pole at the glass.
	Strength float64
	// X and Y are where its middle is over the picture.
	X, Y float64
	// Distance is how far the nearer pole is from the inside of the glass.
	Distance float64
	// Tilt is how far it is laid over, in radians: 0 stands on the glass and a quarter
	// turn lies along it, the pole at the glass then to the side that Turn says,
	// counterclockwise from the right.
	Tilt, Turn float64
}

// Pole is one end of it.
type Pole struct{ X, Y, Distance, Strength float64 }

// Poles are its ends, the one at the glass first.
func (m Magnet) Poles() [2]Pole {
	aside, away := math.Sincos(m.Tilt)
	up, right := math.Sincos(m.Turn)
	aside *= long / 2
	d, s := max(m.Distance, nearest), m.Strength*strongest
	return [2]Pole{
		{m.X + aside*right, m.Y + aside*up, d, s},
		{m.X - aside*right, m.Y - aside*up, d + long*away, -s},
	}
}

// Thrown is how far the beam that lands at x and y was thrown from where it was aimed.
func Thrown(poles [2]Pole, x, y float64) (dx, dy float64) {
	for _, p := range poles {
		px, py := p.push(x, y)
		dx, dy = dx+px, dy+py
	}
	return dx, dy
}

func (p Pole) push(x, y float64) (dx, dy float64) {
	x, y = x-p.X, y-p.Y
	aside := max(math.Hypot(x, y), nearest)
	far := p.Distance + wayLong
	a, b := math.Hypot(aside, p.Distance), math.Hypot(aside, far)
	k := p.Strength * (1/a - 1/b - p.Distance*(far/b-p.Distance/a)/(aside*aside))
	return k * y, -k * x
}

// Shader is Thrown in GLSL: thrown(poles, at), a pole as its X, Y, Distance and Strength.
const Shader = `
vec2 push(vec4 p, vec2 at) {
	at -= p.xy;
	float d = p.z, far = d + 2., s = max(dot(at, at), 1e-4);
	float a = sqrt(s + d * d), b = sqrt(s + far * far);
	return p.w * (1. / a - 1. / b - d * (far / b - d / a) / s) * vec2(at.y, -at.x);
}
vec2 thrown(vec4 p, vec4 q, vec2 at) { return push(p, at) + push(q, at); }
`
