package controlhand

import (
	"math"
	"syscall/js"
)

// WheelMoved is how far wheel event e went, in CSS pixels down, and whether it is
// a click of a mouse's wheel. Shift has the browser say that it went sideways.
func WheelMoved(e js.Value) (down float64, click bool) {
	down, said := e.Get("deltaY").Float(), e.Get("wheelDeltaY")
	if down == 0 && e.Get("shiftKey").Truthy() {
		down, said = e.Get("deltaX").Float(), e.Get("wheelDeltaX")
	}
	// Firefox counts a mouse's in lines, the others in WheelClick.
	click = e.Get("deltaMode").Int() != 0
	if said.Type() == js.TypeNumber && said.Float() != 0 {
		click = click || math.Mod(said.Float(), WheelClick) == 0
	}
	return down, click
}
