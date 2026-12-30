package controlhand

import "math"

// WheelEvent is what a browser's wheel event says, read by the front end.
type WheelEvent struct {
	DeltaX, DeltaY float64
	// Unit is deltaMode: 0 for CSS pixels, as opposed to lines and pages.
	Unit int
	// TurnX and TurnY are wheelDeltaX and wheelDeltaY, 0 where there are none.
	TurnX, TurnY float64
	Shift        bool
}

// Moved is how far the wheel went, in CSS pixels down, and whether it is a click
// of a mouse's wheel. Shift has the browser say that it went sideways.
func (e WheelEvent) Moved() (down float64, click bool) {
	down, turn := e.DeltaY, e.TurnY
	if down == 0 && e.Shift {
		down, turn = e.DeltaX, e.TurnX
	}
	// Firefox counts a mouse's in lines, the others in WheelClick.
	return down, e.Unit != 0 || turn != 0 && math.Mod(turn, WheelClick) == 0
}
