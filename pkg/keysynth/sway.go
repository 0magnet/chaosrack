package keysynth

import "math"

// SwayRoute is one of the Wander module's voltages moving the notes: what
// Dest says, as far as Depth says, which is negative to move it the other
// way and 0 for not at all.
type SwayRoute struct {
	Dest  string
	Depth float64
}

// SwayControls are the selector and the depth of each route in Params.Sway.
var SwayControls = [3]struct{ Dest, Depth string }{
	{"syn-wxt", "syn-wxd"}, {"syn-wyt", "syn-wyd"}, {"syn-wzt", "syn-wzd"},
}

// SwayControl is the route in Params.Sway that control id is of, or -1.
func SwayControl(id string) int {
	for i, c := range SwayControls {
		if id == c.Dest || id == c.Depth {
			return i
		}
	}
	return -1
}

// SwayDefaults are the routes as the rack starts: to three things that sound
// unlike each other, none of them moved.
var SwayDefaults = [3]SwayRoute{{Dest: LFODestFilter}, {Dest: LFODestStrike}, {Dest: LFODestLevel}}

// Swayed reports whether a voltage moves the notes.
func (p *Params) Swayed() bool {
	return p.Sway[0].Depth != 0 || p.Sway[1].Depth != 0 || p.Sway[2].Depth != 0
}

// Moves reports whether the route moves dest.
func (r SwayRoute) Moves(dest string) bool { return r.Depth != 0 && r.Dest == dest }

// Route is the LFO as a route.
func (l LFO) Route() SwayRoute { return SwayRoute{l.Dest, l.Depth} }

// How far the newer destinations are moved at full depth.
const (
	// swayRatioCents either way is an octave of the FM's modulator.
	swayRatioCents = 1200
	// swayInhmCents is what a partial goes sharp or flat, times one less than
	// its number squared, as a stiffer string has it. The fundamental stays.
	swayInhmCents = 1.2
	// swayStrike is how far along the string the hammer moves.
	swayStrike = 0.25
	// swayTilt is the change of the partials' slope.
	swayTilt = 0.6
)

// Cents is how far the route moves the pitch, the filter or the FM's modulator
// at voltage x, -1 to 1.
func (r SwayRoute) Cents(x float64) float64 {
	switch r.Dest {
	case LFODestFilter:
		return x * r.Depth * LFOFilterCents
	case PressVibrato:
		return x * r.Depth * pressVibratoCents
	case LFODestRatio:
		return x * r.Depth * swayRatioCents
	}
	return x * r.Depth * LFOPitchCents
}

// PartialCents is how far the route moves partial n at voltage x.
func (r SwayRoute) PartialCents(n int, x float64) float64 {
	return x * r.Depth * swayInhmCents * float64(n*n-1)
}

// Factor is what the route multiplies a level by at voltage x: the note's,
// from full to nothing, or the FM's index, from twice it to nothing.
func (r SwayRoute) Factor(x float64) float64 {
	if r.Dest == LFODestIndex {
		return 1 + x*r.Depth
	}
	return 1 - (math.Abs(r.Depth)-x*r.Depth)/2
}

// PartialFactor is what a route to dest multiplies partial n by when it is
// moved by by, -1 to 1, on body struck at strk.
func PartialFactor(body, dest string, n int, strk, by float64) float64 {
	struck, far := func(strk float64) float64 { return strikeWeight(n, strk) }, float64(n)
	if of, ok := bodyModes[body]; ok {
		m := &of()[n-1]
		struck, far = func(strk float64) float64 { return bodyStruck(m, strk) }, max(m.far, 1)
	}
	switch dest {
	case LFODestStrike:
		was := 1.0
		if strk > 0 {
			was = struck(strk)
		}
		return struck(strk+swayStrike*by) / was
	case LFODestTilt:
		return math.Pow(far, swayTilt*by)
	}
	return 1
}

// strikeFloor is what is left of a partial struck where it stands still, so
// that none goes quite silent.
const strikeFloor = 0.35

// strikeWeight is how much of partial n a hammer at strk of the string's
// length wakes.
func strikeWeight(n int, strk float64) float64 {
	return strikeFloor + (1-strikeFloor)*math.Abs(math.Sin(math.Pi*float64(n)*strk))
}

// ToPartials reports whether the route moves each partial by itself.
func (r SwayRoute) ToPartials() bool {
	return r.Moves(LFODestStrike) || r.Moves(LFODestTilt) || r.Moves(LFODestInhm)
}
