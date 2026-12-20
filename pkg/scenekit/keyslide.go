package scenekit

import "math"

// KeySlideEventRate is how many pointer events a second a slide is played
// as: what a browser sends while a pointer moves on a 60 Hz display.
const KeySlideEventRate = 60

// KeySlide is a hand dragged along the Keys from one key to another, a
// glissando. Its notes are the ones a drag across the page's keyboard
// sounds (keysynth.GlideSpan, and the page's glide in keys_js.go): at each
// pointer event the keys crossed since the last are short notes spread
// across the time between the two, and the key landed on is held until the
// pointer leaves it.
type KeySlide struct {
	// From and To are the keys it starts and ends on, either way round.
	From, To int
	// At is when it starts in the scene, in seconds, and Seconds how long it
	// takes.
	At, Seconds float64
	// Curve is how the hand moves along the keys over the slide: CurveLinear
	// at an even speed, CurveSmooth (the zero value) speeding up and slowing.
	Curve Curve
	// White crosses only the white keys, as a drag along their lower half
	// does. Otherwise it crosses every key, as a drag across the black keys.
	White bool
	// Vel is how hard each key is struck, 127 when 0, and Layer the layer
	// whose rack plays it.
	Vel, Layer int
}

// keyWhite reports whether midi is a white key.
func keyWhite(midi int) bool {
	switch ((midi % 12) + 12) % 12 {
	case 1, 3, 6, 8, 10:
		return false
	}
	return true
}

// KeysCrossed are the keys the slide passes over, from From to To in order.
func (s KeySlide) KeysCrossed() []int {
	step := 1
	if s.To < s.From {
		step = -1
	}
	var out []int
	for m := s.From; ; m += step {
		if !s.White || keyWhite(m) {
			out = append(out, m)
		}
		if m == s.To {
			return out
		}
	}
}

// Notes are the slide's notes, At counted in the scene's seconds. Hand
// each frame its own with KeyNotesDue.
func (s KeySlide) Notes() []KeyNote {
	keys := s.KeysCrossed()
	if len(keys) == 0 || s.Seconds <= 0 {
		return nil
	}
	under := func(t float64) int {
		f := Keys(min(max(t/s.Seconds, 0), 1), Key{V: 0, Curve: s.Curve}, Key{At: 1, V: float64(len(keys) - 1)})
		return min(max(int(math.Floor(f+0.5)), 0), len(keys)-1)
	}
	note := func(i int, at, hold float64) KeyNote {
		return KeyNote{Midi: keys[i], Vel: s.Vel, At: at, Len: max(hold, 0), Layer: s.Layer}
	}
	var out []KeyNote
	held, heldAt, last := 0, s.At, s.At
	events := max(int(math.Ceil(s.Seconds*KeySlideEventRate)), 1)
	for e := 1; e <= events; e++ {
		t := s.At + min(float64(e)/KeySlideEventRate, s.Seconds)
		idx, dt := under(t-s.At), t-last
		last = t
		if idx == held {
			continue
		}
		// The page lets the held key go, sounds the keys between as notes
		// spread over GlideSpan, and holds the one landed on after them.
		step := 1
		if idx < held {
			step = -1
		}
		crossed := (idx - held) * step
		per := keySlideSpan(dt) / float64(crossed)
		// GlideSpan can outlast the time between events, so a run starts
		// no sooner than the key the last one landed on.
		start := max(t, heldAt)
		out = append(out, note(held, heldAt, start-heldAt))
		for i := 1; i < crossed; i++ {
			out = append(out, note(held+i*step, start+float64(i-1)*per, per))
		}
		held, heldAt = idx, start+float64(crossed-1)*per
	}
	return append(out, note(held, heldAt, s.At+s.Seconds-heldAt))
}

// KeyNotesDue are the notes that start in the frame in stands for, from
// T up to T+DT, with At made the seconds from its start, as Out.Keys takes
// them.
func KeyNotesDue(notes []KeyNote, in In) []KeyNote {
	var out []KeyNote
	for _, n := range notes {
		// Shifted a hair so a note on the line between two frames falls
		// in one of them, however the times round.
		if n.At >= in.T-1e-9 && n.At < in.T+in.DT-1e-9 {
			n.At = max(n.At-in.T, 0)
			out = append(out, n)
		}
	}
	return out
}

// keySlideSpan is keysynth.GlideSpan, copied because scenekit carries no
// other chaosrack package (scenekit.Source). keyslide_test.go checks they
// agree.
func keySlideSpan(dt float64) float64 { return min(max(dt, 0.02), 0.15) }
