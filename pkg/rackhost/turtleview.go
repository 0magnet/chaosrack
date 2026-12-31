package rackhost

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// The Turtle's VIEW, natively: the scene turned so the walk's axis points
// where the view says — end-on, from the back, across or up — as the page
// turns its model (turtleview_js.go). Set once when the view or the figure
// changes, so a hand can still turn it after; auto-rotate is put away while
// a view is held and given back at free.

// turtleAim is what the view was last set for.
type turtleAim struct {
	idx     int
	label   string
	set     bool
	saved   bool
	spinWas string
}

// aimTurtle turns the scene for the Turtle's VIEW, if it asks. Called with
// r.mu held, after the walk has stepped.
func (r *Rack) aimTurtle() {
	a := &r.turtleAim
	idx := int(r.number("turtle-view") + 0.5)
	to, aim := attractor.TurtleViewTarget(idx)
	if !aim {
		r.releaseTurtleAim()
		return
	}
	sm := &r.analyzers.scope
	axis, ok := sm.turtle.Axis()
	if !ok {
		return // a figure with no single direction: nothing to aim down
	}
	label := sm.turtle.Label()
	if a.set && a.idx == idx && a.label == label {
		return
	}
	if !a.saved {
		a.spinWas, a.saved = r.value("auto-rotate"), true
	}
	_ = r.set("auto-rotate", "0") //nolint:errcheck // a switch's own value
	angles := aimAngles(axis, [3]float64{float64(to[0]), float64(to[1]), float64(to[2])})
	r.poseTo = &angles
	a.idx, a.label, a.set = idx, label, true
}

// releaseTurtleAim gives auto-rotate back when the Turtle is left with a view
// held, as free does: the view put it away for the Turtle's sake, and no
// other model asked for that. Called with r.mu held.
func (r *Rack) releaseTurtleAim() {
	a := &r.turtleAim
	if a.saved {
		_ = r.set("auto-rotate", a.spinWas) //nolint:errcheck // the value it had
		a.saved = false
	}
	a.set = false
}

// aimAngles is the scene's pose — the angles rasterview turns a model by,
// Rx·Ry·Rz — that turns direction from onto direction to by the least
// rotation.
func aimAngles(from, to [3]float64) [3]float64 {
	m := attractor.TurnBetween(from, to)
	// Rx(a)·Ry(b)·Rz(c) has sin b at (0,2), -sin a cos b at (1,2), cos a cos b
	// at (2,2), -cos b sin c at (0,1) and cos b cos c at (0,0).
	b := math.Asin(max(-1, min(1, m[0][2])))
	if math.Cos(b) < 1e-9 {
		return [3]float64{math.Atan2(m[2][1], m[1][1]), b, 0}
	}
	return [3]float64{math.Atan2(-m[1][2], m[2][2]), b, math.Atan2(-m[0][1], m[0][0])}
}
