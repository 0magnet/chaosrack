package controlhand

import "math"

// WheelNotchPx is how far a touchpad slides for a notch: what a mouse's wheel
// gives for one.
const WheelNotchPx = 100.0

// wheelRestMs is how long a touchpad rests before what it slid short of a notch
// is forgotten.
const wheelRestMs = 300.0

// WheelClick is how far Chromium and Safari say a mouse's wheel turned at a click
// (WheelEvent.wheelDelta).
const WheelClick = 120

// WheelRoll adds up the small slides of a touchpad to notches. The zero value is
// at rest.
type WheelRoll struct{ slid, at float64 }

// Notches is what a wheel event turns a control by: 1 up, -1 down, or 0 while the
// slide is short of a notch. down is how far it went, in CSS pixels, at nowMs.
// click says that it is a mouse's wheel, whose every event is a notch.
func (w *WheelRoll) Notches(down, nowMs float64, click bool) int {
	if down == 0 {
		return 0
	}
	way := 1
	if down > 0 {
		way = -1
	}
	if click {
		w.slid = 0
		return way
	}
	if nowMs-w.at > wheelRestMs || w.slid*down < 0 {
		w.slid = 0
	}
	w.at = nowMs
	w.slid += down
	if math.Abs(w.slid) < WheelNotchPx {
		return 0
	}
	// One notch an event, as a mouse's: a long one has no more in it.
	w.slid = math.Mod(w.slid, WheelNotchPx)
	return way
}
