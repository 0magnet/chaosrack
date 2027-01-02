package attractor

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/controlhand"
)

// A hand on the scene that has the model inside: with the Inside module's LAYER on inner,
// what turns, zooms and moves the model on the screen does so to that one instead.

// The positions of InsideLayer: the knobs and the hand have the model on the screen, or
// the one inside it.
const (
	InsideLayerOuter = "outer"
	InsideLayerInner = "inner"
)

const (
	insidePerUnit  = 0.01 // radians a CSS pixel, as the view's own drag
	insidePerNotch = 0.04 // of the size a zoom unit, two of which are a notch
	insideAcross   = 300  // percent of POS over the height of the view
)

// InsideHanded reports whether the hand has the model inside: model shows the Video bay's
// picture, one is on there, and LAYER stands at layer.
func InsideHanded(model string, inside bool, layer string) bool {
	return inside && layer == InsideLayerInner && BankSourced(model)
}

// InsideHand is one drag, and the zoom, with what the knobs' steps would round away.
type InsideHand struct {
	turn  Turn
	place [2]float64
	size  float64
	at    [2]float64 // where it was last, in CSS pixels
	roll  bool       // it began near the rim
	theta float64
	mid   [2]float64
}

// Begin starts a drag at x, y of a view w by h, with the model as v has it.
func (d *InsideHand) Begin(v InsideView, x, y, w, h float64) {
	d.turn, d.place = TurnOf(v.radians()), v.Place
	d.at, d.mid = [2]float64{x, y}, [2]float64{w / 2, h / 2}
	d.roll = insideRim(x, y, w, h)
	d.theta = math.Atan2(y-d.mid[1], x-d.mid[0])
}

// Onto has the drag that has begun be on the one model of several that p is on, which
// rolls about its own middle.
func (d *InsideHand) Onto(p VideoPressed) {
	d.mid = [2]float64{d.at[0] + p.Away[0], d.at[1] + p.Away[1]}
	d.roll = insideRim(-p.Away[0]+p.Size, -p.Away[1]+p.Size, 2*p.Size, 2*p.Size)
	d.theta = math.Atan2(-p.Away[1], -p.Away[0])
}

// Turned is the X, Y and Z the knobs have with the drag at x, y: about the screen's axes,
// for the model inside that v shows of what is turned by outer.
func (d *InsideHand) Turned(v InsideView, model string, outer Turn, x, y float64) (deg [3]float64) {
	return d.turnedBy(v, model, outer, outer, x, y)
}

// turnedBy is that on a picture which has what v shows turned by sight.
func (d *InsideHand) turnedBy(v InsideView, model string, outer, sight Turn, x, y float64) (deg [3]float64) {
	by := [3]float64{(y - d.at[1]) * insidePerUnit, (x - d.at[0]) * insidePerUnit, 0}
	theta := math.Atan2(y-d.mid[1], x-d.mid[0])
	if d.roll {
		by = [3]float64{0, 0, -math.Remainder(theta-d.theta, 2*math.Pi)}
	}
	d.at, d.theta = [2]float64{x, y}, theta
	if v.racked(model) {
		sight = sight.After(outer.Back())
	}
	d.turn = sight.Back().After(TurnOf(by)).After(sight).After(d.turn)
	for i, a := range d.turn.angles() {
		deg[i] = controlhand.Circled(a*180/math.Pi, -180, 180)
	}
	return deg
}

// Moved is the POS the knobs have with the drag at x, y of a view high pixels high.
func (d *InsideHand) Moved(v InsideView, model string, outer Turn, x, y, high float64) [2]float64 {
	k := insideAcross / max(high, 1)
	by := [3]float64{(x - d.at[0]) * k, (d.at[1] - y) * k, 0}
	d.at, d.theta = [2]float64{x, y}, math.Atan2(y-d.mid[1], x-d.mid[0])
	if !v.racked(model) {
		by = outer.Back().Of(by)
	}
	for i := range d.place {
		d.place[i] = min(max(d.place[i]+by[i], -insidePlaceMost), insidePlaceMost)
	}
	return d.place
}

// Zoomed is ZOOM after delta of the view's own zoom, down being away.
func (d *InsideHand) Zoomed(size, delta float64) float64 {
	if math.Abs(d.size-size) > 0.5 {
		d.size = size
	}
	c := moduleInside.control(InsideSize)
	d.size = min(max(d.size*math.Exp(-delta*insidePerNotch), c.Min), c.Max)
	return math.Round(d.size)
}

// angles is TurnOf back.
func (t Turn) angles() [3]float64 {
	y := math.Asin(min(max(t[0][2], -1), 1))
	if math.Abs(t[0][2]) > 1-1e-9 { // X and Z turn about one axis then
		return [3]float64{math.Atan2(t[2][1], t[1][1]), y, 0}
	}
	return [3]float64{math.Atan2(-t[1][2], t[2][2]), y, math.Atan2(-t[0][1], t[0][0])}
}
