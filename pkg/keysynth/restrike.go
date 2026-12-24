package keysynth

import "math"

// What a key does when it is struck again while its last note still sounds.
//
// A fresh note for every strike starts its oscillators at phase 0, and the
// last note of the same key is still ringing at the same pitch. The two sum
// with a phase of Δt·f for each partial, Δt the time between the strikes,
// and the string's partials are inharmonic, so each lands somewhere else:
// some reinforce and some cancel. Δt moves by fractions of a millisecond
// with the hand and with the event loop, so the timbre changed from strike
// to strike at random. A piano strikes the string that is already sounding,
// so there is no second copy to interfere with.
const (
	// RestrikePiano strikes the note that is sounding again: its envelopes
	// rise again from where they are, its oscillators run on.
	RestrikePiano = "piano"
	// RestrikeStack starts a new note over the ringing one, its fundamental
	// PHAS degrees from the old one's.
	RestrikeStack = "stack"
	// RestrikeRandom starts a new note over the ringing one wherever the
	// strike lands: the old behavior.
	RestrikeRandom = "random"
	// RestrikeCut fades the ringing note in RestrikeCutFade and starts a new
	// one.
	RestrikeCut = "cut"
)

// RestrikeModes is the selector's positions, in order.
var RestrikeModes = []string{RestrikePiano, RestrikeStack, RestrikeRandom, RestrikeCut}

// RestrikeCutFade is how long the cut mode takes to silence the ringing note.
const RestrikeCutFade = 0.005

// RestrikeMargin is how long a ringing note must still sound after a strike
// to be struck again: closer to its end, its sources may stop before the
// strike reaches them, and it is nearly silent anyway.
const RestrikeMargin = 0.03

// RestrikeMode is the mode p is set to, piano for an unknown or missing one,
// which an old link or preset has.
func (p *Params) RestrikeMode() string {
	for _, m := range RestrikeModes {
		if p.Restrike == m {
			return m
		}
	}
	return RestrikePiano
}

// RestrikeReusable reports whether a note whose sources stop at end can be
// struck again at t, with the audio clock at now.
func RestrikeReusable(end, t, now float64) bool {
	return end > math.Max(t, now)+RestrikeMargin
}

// RestrikeStackStart is when a note of fundamental hz struck at t over one
// that started at oldStart starts, so that its fundamental is phaseDeg
// degrees from the old one's: the first such time at or after t, at most one
// period late. 0° reinforces the fundamental, 180° cancels it.
func RestrikeStackStart(oldStart, hz, phaseDeg, t float64) float64 {
	if hz <= 0 {
		return t
	}
	phi := phaseDeg / 360
	phi -= math.Floor(phi)
	k := math.Ceil((t-oldStart)*hz - phi - 1e-9)
	return math.Max(t, oldStart+(k+phi)/hz)
}

// Envelope is one gain's course from a strike: From at At, a straight line
// to Peak over Atk, then towards Peak·Sus with time constant Tau. It is what
// a layer's gain, the FM index and the filter's cutoff are given, kept so a
// strike again can start from where it is.
type Envelope struct {
	From, At, Peak, Atk, Sus, Tau float64
}

// Value is the envelope at time t, from At on.
func (e Envelope) Value(t float64) float64 {
	dt := t - e.At
	if dt <= 0 {
		return e.From
	}
	if dt < e.Atk {
		return e.From + (e.Peak-e.From)*dt/e.Atk
	}
	floor := e.Peak * e.Sus
	if e.Tau <= 0 {
		return floor
	}
	return floor + (e.Peak-floor)*math.Exp(-(dt-e.Atk)/e.Tau)
}

// Restrike is the envelope struck again at t, rising from where it is to
// its peak over atk.
func (e Envelope) Restrike(t, atk float64) Envelope {
	e.From, e.At, e.Atk = e.Value(t), t, atk
	return e
}

// ReleaseValue is a note's output gain at t: level until relAt, then falling
// towards nothing with time constant tau.
func ReleaseValue(level, relAt, tau, t float64) float64 {
	if t <= relAt {
		return level
	}
	if tau <= 0 {
		return 0
	}
	return level * math.Exp(-(t-relAt)/tau)
}

// PresetSets reports whether a built-in preset sets the knob id: every knob
// of the engine but PHAS and TUNE, which, like RSTK, are how the keys are played
// rather than the instrument, the echo and the reverb, which are the room it
// is played in, the stereo, what Wander moves, and the Voice module. Those stay as they are when the instrument
// changes.
func PresetSets(id string) bool {
	switch id {
	case "syn-phas", "syn-tune", "syn-echo", "syn-etim", "syn-efbk", "syn-verb", "syn-vsiz",
		"syn-chor", "syn-crat", "syn-pan", "syn-prat", "syn-fan",
		"syn-wxt", "syn-wxd", "syn-wyt", "syn-wyd", "syn-wzt", "syn-wzd",
		"syn-bend", "syn-glid", "syn-tch", "syn-att", "syn-atd", "syn-driv", "syn-fold", "syn-sync", "syn-ring",
		"syn-vowl", "syn-mout", "syn-feed":
		return false
	}
	return true
}
