//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
)

// knobShaft is two selectors on the one shaft of a MODEL cell: the ring and the cap in
// the middle of the knob are the categories', and the knob itself turns the models.
type knobShaft struct {
	sel, list js.Value // the models', and what a finger's tap on the knob opens
	help      string
	turn      func() smallKnobTurn
}

// knobShafts are they by the id of the ring's selector.
var knobShafts = map[string]knobShaft{}

// shaftOf is the shaft of the knob that ring is round.
func shaftOf(ring js.Value) (knobShaft, bool) {
	s, ok := knobShafts[ring.Get("id").String()]
	return s, ok
}

// onKnobCap reports whether the pointer of e, or the wheel's, is a mouse on the cap of
// knob. The cap is too small for a finger.
func onKnobCap(knob, e js.Value) bool {
	if kind := e.Get("pointerType"); kind.Type() == js.TypeString && kind.String() != "mouse" {
		return false
	}
	c := knob.Call("querySelector", ".knob-fine")
	if !c.Truthy() {
		return false
	}
	r := c.Call("getBoundingClientRect")
	half := r.Get("width").Float() / 2
	return math.Hypot(e.Get("clientX").Float()-r.Get("left").Float()-half, e.Get("clientY").Float()-r.Get("top").Float()-half) <= half
}

// knobCapShow has the cap of cell's knob say what it turns.
func knobCapShow(cell js.Value, help string) {
	c := cell.Call("querySelector", ".knob.knobb .knob-fine")
	c.Get("classList").Call("remove", "finenone")
	c.Get("classList").Call("add", "shaftcap")
	c.Set("title", help)
}

// shaftWatch has a knob know whether the mouse over it is on its cap, for the arrow keys.
func shaftWatch(knob js.Value) (onCap func() bool) {
	on := false
	dom.On(knob, "pointermove", func(_ js.Value, a []js.Value) any {
		on = onKnobCap(knob, a[0])
		return nil
	})
	return func() bool { return on }
}
