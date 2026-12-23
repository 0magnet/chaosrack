package padic

import (
	"math"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/beadmesh"
)

// nameHigh is how high a name's letters are.
const nameHigh = Extent * 0.085

// eyes are how far off a viewer may be: without end, as on the native rack,
// and three times the model's size, as on the page. Names keep clear of one
// another for both.
var eyes = [...]float64{math.Inf(1), 3 * Extent}

// nameSides are the ways from a bead its name may stand, the first ones
// first. Farther rings go round the same sides.
var nameSides = [...][2]float64{{0, 1}, {0, -1}, {1, 0.35}, {-1, 0.35}, {0.8, 1}, {-0.8, 1}, {0.8, -1}, {-0.8, -1}}

// nameRings are how far out a name may stand from its bead. A name that must
// be shown may use them all, the others the first two.
var nameRings = [...]float64{0.03, 0.15, 0.3, 0.47, 0.66, 0.88}

// nameBox is a rectangle on the screen, for each of eyes: its middle and half
// its size.
type nameBox [len(eyes)][4]float64

// boxOf is a rectangle about a place, w by h either way, as the eyes see it.
func boxOf(at beadmesh.Point, w, h float64) (box nameBox) {
	for i, eye := range eyes {
		near := 1.0
		if !math.IsInf(eye, 1) {
			near = eye / (eye - at[2])
		}
		box[i] = [4]float64{at[0] * near, at[1] * near, w * near, h * near}
	}
	return box
}

// apart reports whether two boxes have room between them, to either eye.
func (a nameBox) apart(b nameBox, room float64) bool {
	for i := range a {
		if math.Abs(a[i][0]-b[i][0]) < a[i][2]+b[i][2]+room && math.Abs(a[i][1]-b[i][1]) < a[i][3]+b[i][3]+room {
			return false
		}
	}
	return true
}

// inFrame reports whether a box is in the picture, to either eye.
func (a nameBox) inFrame() bool {
	for i := range a {
		if math.Abs(a[i][0])+a[i][2] > Extent*1.12 || math.Abs(a[i][1])+a[i][3] > Extent*1.14 {
			return false
		}
	}
	return true
}

// namePlace is where a number's name stands: a slot of nameRings and
// nameSides, and since when.
type namePlace struct {
	shown bool
	slot  int
	since float64
}

// nameWritten is a name in the picture.
type nameWritten struct {
	number int
	box    nameBox
}

// name writes the numbers beside their beads, in front of the tree. The ones
// sounding and 0 always have a place. Then come the prime's powers, from the
// one nearest 0 and then from 1 up, as far as there is room.
func (t *Tree) name(at []beadmesh.Point, radius []float64, p, levels, count int) {
	if len(t.places) != count {
		t.places = make([]namePlace, count)
	}
	t.written = t.written[:0]
	named := make([]bool, count)
	var must, may []int
	for n, lit := range t.lit {
		if n > 0 && lit > 0.3 {
			must = append(must, n)
			named[n] = true
		}
	}
	must = append(must, 0)
	named[0] = true
	for i := range levels {
		k := i - 1
		if i == 0 {
			k = levels - 1
		}
		if n := Power(p, k); n < count && !named[n] {
			may = append(may, n)
			named[n] = true
		}
	}
	// The beads a name must not hide.
	var beads []nameWritten
	for _, n := range must {
		r := max(radius[n], Extent*0.02)
		beads = append(beads, nameWritten{n, boxOf(at[n], r, r)})
	}
	t.mesh.Front()
	for _, n := range must {
		bright := 0.99
		if t.lit[n] <= 0.3 {
			bright = 0.9
		}
		t.write(n, at[n], radius[n], bright, beads, true)
	}
	for _, n := range may {
		t.write(n, at[n], radius[n], 0.8, beads, false)
	}
	for n := range t.places {
		t.places[n].shown = t.places[n].shown && named[n]
	}
}

// write puts number n's name by its bead, where it stood if it can. A name
// that must be shown takes the place the least covered if there is no other.
func (t *Tree) write(n int, bead beadmesh.Point, r, bright float64, beads []nameWritten, must bool) {
	place := &t.places[n]
	text := strconv.Itoa(n)
	w, h := beadmesh.LetteringWidth(text, nameHigh)/2+nameHigh*0.22, nameHigh*0.68
	spot := func(slot int) beadmesh.Point {
		side, out := nameSides[slot%len(nameSides)], r+nameRings[slot/len(nameSides)]*Extent
		return beadmesh.Point{bead[0] + side[0]*(w+out), bead[1] + side[1]*(h+out), bead[2]}
	}
	// crossed is how many names and beads a box is over.
	crossed := func(box nameBox, room float64) int {
		c := 0
		for _, o := range t.written {
			if !box.apart(o.box, room) {
				c += 4
			}
		}
		for _, o := range beads {
			if o.number != n && !box.apart(o.box, 0) {
				c++
			}
		}
		return c
	}
	slots := 2 * len(nameSides)
	room := nameHigh * 0.1
	if must {
		slots = len(nameRings) * len(nameSides)
	}
	best, least := -1, math.MaxInt
	if place.shown {
		if box := boxOf(spot(place.slot), w, h); box.inFrame() && crossed(box, room) == 0 {
			best, least = place.slot, 0
		}
	} else if !must {
		room = nameHigh * 0.45 // so that a name does not come and go
	}
	for slot := 0; slot < slots && least > 0; slot++ {
		box := boxOf(spot(slot), w, h)
		if !box.inFrame() {
			continue
		}
		if c := crossed(box, room); c < least {
			best, least = slot, c
		}
	}
	if best < 0 || least > 0 && !must {
		place.shown = false
		return
	}
	if !place.shown {
		place.shown, place.since = true, t.clock
		if t.clock == 0 {
			place.since = -1
		}
	}
	place.slot = best
	to := spot(best)
	t.written = append(t.written, nameWritten{n, boxOf(to, w, h)})
	come := min((t.clock-place.since)/0.3, 1)
	if best >= len(nameSides) { // a thread to a bead farther off
		t.mesh.Rod(bead, to, [2]float64{Extent * 0.003, Extent * 0.003}, [2]float64{beadmesh.White, beadmesh.White}, [2]float64{0.5 * come, 0.5 * come}, 3)
	}
	x, y, z := to[0], to[1], to[2]+Extent*0.02
	t.mesh.Sheet([]beadmesh.Point{{x - w, y - h, z}, {x + w, y - h, z}, {x + w, y + h, z}, {x - w, y + h, z}}, beadmesh.White, 0.07)
	t.mesh.Lettering(text, beadmesh.Point{x, y, z + Extent*0.01}, nameHigh, beadmesh.White, 0.07+(bright-0.07)*come)
}
