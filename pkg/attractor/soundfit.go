package attractor

import (
	"slices"
	"strings"
)

// A figure drawn from a sound is framed when the sound arrives, and the view
// holds from then on: how large the figure is says how loud the sound is. GAIN
// sizes it and Zoom frames it by hand. The view never closes in by itself, and
// stands back only for a sound that stays outside it (SoundFrame).
//
// The Recurrence Plot alone follows the level, in its threshold and not in its
// size. A link or a scene that says the threshold or a zoom was made against
// full scale, and keeps that (SoundLevelStated).

// soundLeveled says of each model leveled to its sound which knobs of its own
// are a level by hand.
var soundLeveled = map[string][]string{
	"recurrence": {"rec-eps"},
}

// SoundLeveled reports whether model key is leveled to its sound.
func SoundLeveled(key string) bool { return soundLeveled[key] != nil }

// SoundLevelStates reports whether setting control id levels model key by hand.
func SoundLevelStates(key, id string) bool {
	return id == "camera-zoom" || slices.Contains(soundLeveled[key], id)
}

// SoundLevelStated reports whether link levels its model by hand, and was not
// made from an opening view, which was leveled already.
func SoundLevelStated(link string) bool {
	model, rest, _ := strings.Cut(link, "&")
	if LinkOpens(link) {
		return false
	}
	for part := range strings.SplitSeq(rest, "&") {
		k, _, _ := strings.Cut(part, "=")
		if k == LinkZoom {
			return true
		}
		if k, of := strings.CutPrefix(k, "p."); of && (SoundLevelStates(model, k) || SoundLevelStates(model, model+"-"+k)) {
			return true
		}
	}
	return false
}

// SoundFrame is the share of full scale that a sound's figure is framed for. It
// starts as for a key played on the Keys, so that one does not move it. The first
// sound, if louder, is given its room at once, before there is a view of it to
// hold still. A later one that stays outside is given room, once.
type SoundFrame struct {
	level   float32
	heard   float32 // for how long there has been a sound, in sixtieths of a second
	outside float32 // how long the sound has been outside, in sixtieths of a second
	most    float32 // and the most it reached there
}

const (
	soundFrameStart = 1.0 / 4 // a key's stroke is a third of full scale
	soundFrameFirst = 30      // how long the first sound is given its room at once
	soundFrameEdge  = 1.3     // a figure a little larger than its frame is still seen
	soundFrameWait  = 150     // longer than a held key takes to fade into the frame
	soundFrameRoom  = 1.2
)

// Take is that share, for a sound that peaks at peak now, frames sixtieths of a
// second after the last.
func (f *SoundFrame) Take(peak, frames float32) float32 {
	f.level = max(f.level, soundFrameStart)
	if f.heard < soundFrameFirst && !BeamRests(peak) {
		f.heard += frames
		if peak > f.level*soundFrameEdge {
			f.level = min(peak, 1)
		}
		return f.level
	}
	if peak <= f.level*soundFrameEdge {
		// A beat's gap does not start the wait again.
		if f.outside = max(f.outside-frames/2, 0); f.outside == 0 {
			f.most = 0
		}
		return f.level
	}
	f.outside, f.most = f.outside+frames, max(f.most, peak)
	if f.outside >= soundFrameWait {
		*f = SoundFrame{level: min(f.most*soundFrameRoom, 1), heard: f.heard}
	}
	return f.level
}

// beamRestPeak is the peak, a share of full scale, under which a sound's figure
// is smaller than a pixel.
const beamRestPeak = 1e-4

// BeamRests reports whether a sound that peaks at peak leaves the beam at rest,
// in the middle of the screen. A scope blanks it then (its Z input).
func BeamRests(peak float32) bool { return peak < beamRestPeak }

// BeamRested is f, the figure of a sound that peaks at peak, or with the beam at
// rest a spot if that is shown and nothing if not.
func (f Figure) BeamRested(peak float64, shown bool) Figure {
	if !BeamRests(float32(peak)) || len(f.Points) == 0 {
		return f
	}
	if !shown {
		return Figure{Kind: FigurePath}
	}
	return Figure{Kind: FigurePoints, Points: make([][3]float64, 1)}
}

// LinkZoom is the link key of the View module's Zoom.
const LinkZoom = "z"

// spectroSeconds is how much of the time the spectrogram's opening view shows.
const spectroSeconds = 8.0

// SpectroOpened is how much of the spectrogram's picture, at its newest end, its
// opening view shows: the same stretch of time throughout, of width columns of a
// sound at rate sr.
func SpectroOpened(width, sr int) float64 {
	perSecond := float64(sr) / float64(max(SpectroStep(), 1))
	return min(spectroSeconds*perSecond/float64(max(width, 1)), 1)
}
