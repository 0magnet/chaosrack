package soundtube

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

// The tube as one beam draws it: a small fast circle added to the slow path,
// as wide as the sound is loud.

const (
	// coilTurns is how many times the beam goes round in a turn of the lowest
	// note: a whole number, so that the turns of a held note lie on one
	// another and the coil stands still.
	coilTurns  = 56
	coilParts  = 14 // the pieces of one time round
	coilPoints = 24000
	coilLight  = 0.85
)

// Advance moves the tube on dt seconds.
func (t *Tube) Advance(dt float64) {
	if dt > 0 {
		t.measure(dt)
	}
	most := points
	if t.Beamed {
		most = pointsBeam
	}
	t.drawn = t.Path.Frame(dt, t.path[:4*most])
}

// Beam puts the tube now in path, as a coil round the sound's own path.
func (t *Tube) Beam(path *beampath.Path) {
	path.Reset()
	ribs := t.ribbed(t.drawn)
	if len(ribs) < 2 {
		return
	}
	round := coilTurns * t.Path.TurnsDrawn()
	steps := min(max(int(round*coilParts), len(ribs)), coilPoints)
	for i := range steps + 1 {
		u := float64(i) / float64(steps)
		k := min(int(u*float64(len(ribs)-1)), len(ribs)-2)
		f := u*float64(len(ribs)-1) - float64(k)
		a, b := &ribs[k], &ribs[k+1]
		sin, cos := math.Sincos(2 * math.Pi * round * u)
		r := a.thick + (b.thick-a.thick)*f
		q := a.at.plus(b.at.plus(a.at, -1), f)
		q = q.plus(a.side.plus(b.side.plus(a.side, -1), f), r*cos)
		q = q.plus(a.up.plus(b.up.plus(a.up, -1), f), r*sin)
		if i == 0 {
			path.Begin(beampath.Point(q), tint(q), coilLight)
		} else {
			path.To(beampath.Point(q), tint(q), coilLight)
		}
	}
}
