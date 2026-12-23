package attractor

import (
	"math"
	"slices"
	"strings"
)

// A model that draws the waveform draws a quiet sound small, down to a dot. Its
// view follows how loud the sound is, so that the figure fills it: quick to make
// room for a louder one, and slow to close in on a quieter one, so that a beat
// does not pump the picture (SoundFit). GAIN still sizes the figure.
//
// A link or a scene that says a gain or a zoom was framed by hand against the
// view as it was, and keeps that one (SoundFitStated).

// soundFitted says of each model fitted to its sound which knobs of its own are
// a framing by hand.
var soundFitted = map[string][]string{
	"xy":         {"xy-gain"},
	"takens":     {"takens-gain"},
	"stereo":     {"stereo-gain", "stereo-vg"},
	"polar":      {"polar-gain", "polar-drive"},
	"recurrence": {"rec-eps"},
}

// SoundFitted reports whether model key is fitted to the level of its sound.
func SoundFitted(key string) bool { return soundFitted[key] != nil }

// SoundFitStates reports whether setting control id frames model key by hand.
func SoundFitStates(key, id string) bool {
	return id == "camera-zoom" || slices.Contains(soundFitted[key], id)
}

// SoundFitStated reports whether link frames its model by hand: it says a gain
// or a zoom, and was not made from an opening view, which was fitted already.
func SoundFitStated(link string) bool {
	model, rest, _ := strings.Cut(link, "&")
	if LinkOpens(link) {
		return false
	}
	for part := range strings.SplitSeq(rest, "&") {
		k, _, _ := strings.Cut(part, "=")
		if k == LinkZoom {
			return true
		}
		if k, of := strings.CutPrefix(k, "p."); of && (SoundFitStates(model, k) || SoundFitStates(model, model+"-"+k)) {
			return true
		}
	}
	return false
}

// SoundFitGains is what the figure of model key is drawn at, gain and vg being
// its knobs (vg the Stereo Embedding's, 1 without), and of that how much shows
// it full size. The Stereo Embedding's gain does not size it, and its vg does.
func SoundFitGains(key string, gain, vg float64) (drawn, full float64) {
	if gain <= 0 || vg <= 0 {
		return 1, 1
	}
	switch key {
	case "xy":
		return gain, 1
	case "stereo":
		return gain * vg, gain
	}
	return gain, AudioGainFit
}

// LinkZoom is the link key of the View module's Zoom.
const LinkZoom = "z"

// SoundFitQuiet is the peak below which a sound is not followed: its figure
// goes out with it.
const SoundFitQuiet = quietPeak

// SoundFit follows the room a figure drawn from a sound needs.
type SoundFit struct {
	room   float64
	recent [soundFitSlots]float64 // the most it needed in each stretch, newest first
	frames float64                // of the newest stretch
	age    float64                // how long this sound has been heard
	quiet  float64                // and how long there has been none
}

// The most room of the last second is held, so that the beats of a tune find it
// as they left it, and then let go of by half in half a second.
const (
	soundFitSlots = 6
	soundFitSlot  = 10.0
	soundFitGrow  = 0.7
	soundFitKeep  = 0.98
	// A sound out of the quiet starts with a stroke much louder than the rest
	// of it: for so long nothing is held, and more is let go of.
	soundFitNew     = 100.0
	soundFitNewKeep = 0.95
	// It is out of the quiet after so long, or when it is so much louder.
	soundFitRest   = 60.0
	soundFitLouder = 3.0
)

// Follow takes in the room the figure needs now, the given sixtieths of a second
// after the last, and is the room to give it. With 0 there is nothing to fit,
// and the room stays as it was.
func (f *SoundFit) Follow(now, frames float64) float64 {
	if now <= 0 || math.IsNaN(now) || math.IsInf(now, 0) {
		f.quiet += max(frames, 0)
		return f.room
	}
	if f.room <= 0 {
		*f = SoundFit{room: now}
	}
	if f.quiet > soundFitRest || now > soundFitLouder*f.room {
		f.age = 0
	}
	f.quiet, f.age = 0, f.age+max(frames, 0)
	f.frames += min(max(frames, 0), soundFitSlots*soundFitSlot)
	for f.frames >= soundFitSlot {
		f.frames -= soundFitSlot
		copy(f.recent[1:], f.recent[:soundFitSlots-1])
		f.recent[0] = 0
	}
	f.recent[0] = max(f.recent[0], now)
	if frames <= 0 {
		return f.room
	}
	most, keep := slices.Max(f.recent[:]), soundFitKeep
	if f.age < soundFitNew {
		most, keep = now, soundFitNewKeep
	}
	if most > f.room {
		f.room = most + (f.room-most)*math.Pow(soundFitGrow, frames)
	} else {
		f.room = max(most, f.room*math.Pow(keep, frames))
	}
	return f.room
}

// SpectroView is the part of the spectrogram's picture its opening view shows:
// from where the sound begins to now, and from the bottom to a little above the
// highest that sounds.
type SpectroView struct {
	fit  SoundFit
	rows [spectroHeld]int // how far up the newest columns are lit
	put  int
	lit  bool
	// age is how many columns ago the sound began, dark how many the last it
	// lit is, and sounded how many it lit.
	age, dark, sounded int
	high               int
}

const (
	// spectroHeld is for how many columns a row is lit before the view rises to
	// it: a note's click is a column or two, all the way up.
	spectroHeld = 8
	// spectroLit is how far from the map's floor, of 765, a pixel is lit.
	spectroLit = 60
	// The view shows between so many seconds, and at least so many hertz.
	spectroSecondsLeast, spectroSecondsMost = 1.5, 8.0
	spectroHertzLeast                       = 1500.0
	spectroNotesLeast                       = 0.4
	spectroRoom                             = 1.15
)

// Column takes in a column of the picture, floor being the map's lowest color.
func (s *SpectroView) Column(col []byte, floor [3]byte) {
	top := 0
	for i := len(col)/4 - 1; i >= 0; i-- {
		off := 0
		for c := range 3 {
			d := int(col[4*i+c]) - int(floor[c])
			off += max(d, -d)
		}
		if off > spectroLit {
			top = i + 1
			break
		}
	}
	s.rows[s.put%spectroHeld] = top
	s.put++
	s.age++
	s.dark++
	if top > 0 {
		// A silence longer than all that sounded before it, a click say, is what
		// the sound begins after.
		if !s.lit || s.dark > max(s.sounded, spectroHeld) {
			s.age, s.sounded, s.lit = 1, 0, true
		}
		s.dark = 0
		s.sounded++
	}
	s.high = max(s.high, slices.Min(s.rows[:]))
}

// Part is how much of the picture's width, at its newest end, and of its height,
// from the bottom, to show, the given sixtieths of a second after the last:
// width columns wide and rows high, of a sound at rate sr.
func (s *SpectroView) Part(ctl *SpectroControls, width, rows, sr int, frames float64) (wide, high float64) {
	perSecond := float64(sr) / float64(max(SpectroStep(), 1))
	most := min(spectroSecondsMost*perSecond, float64(width))
	if float64(s.dark) > most {
		s.lit = false
	}
	wide = min(max(float64(s.age), spectroSecondsLeast*perSecond), most) / float64(width)
	least := spectroNotesLeast
	if !ctl.Notes() {
		least = spectroHertzLeast / (float64(max(sr, 1)) / 2)
	}
	now := max(float64(s.high)*spectroRoom/float64(max(rows, 1)), least)
	s.high = 0
	return wide, min(s.fit.Follow(now, frames), 1)
}
