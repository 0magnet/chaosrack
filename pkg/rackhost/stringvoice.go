package rackhost

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/playedstring"
)

// stringVoice is a touch of the Played String sounding, on the Mixer's SOUNDS
// column.
type stringVoice struct {
	playedstring.Stroke
	at   int
	gain float64
	stop bool // another touch, or none, has taken its place
	over bool // it goes over from a bow that was sounding
}

// strokePlay sounds s if it is a new one. Called with the sound's lock held.
func (g *games) strokePlay(s playedstring.Stroke) {
	if s.Count == g.strokeCount {
		if n := len(g.strings); n > 0 && !s.Held {
			g.strings[n-1].Held = false
		}
		return
	}
	g.strokeCount = s.Count
	bowing := false
	for i := range g.strings {
		bowing = bowing || g.strings[i].Held && !g.strings[i].stop
		g.strings[i].stop = true
	}
	if len(s.Sound) > 0 {
		g.strings = append(g.strings, stringVoice{Stroke: s, over: bowing})
	}
}

// next is the voice's next sample, and whether there are more.
func (v *stringVoice) next() (float64, bool) {
	swell := attractor.StrokeBegins
	switch {
	case v.over:
		swell = attractor.StrokeStops
	case v.Loop:
		swell = attractor.StrokeSwells
	}
	switch {
	case v.stop:
		v.gain -= 1 / (attractor.StrokeStops * sampleRate)
	case v.Loop && !v.Held:
		v.gain *= math.Exp(-1 / (v.Fall * sampleRate))
	case v.gain < 1:
		v.gain = min(v.gain+1/(swell*sampleRate), 1)
	}
	if v.gain < 1e-4 && (v.stop || v.Loop && !v.Held) {
		return 0, false
	}
	if v.at == len(v.Sound) {
		if !v.Loop {
			return 0, false
		}
		v.at = 0
	}
	x := float64(v.Sound[v.at])
	v.at++
	return x * v.gain * attractor.StrokeLevel, true
}

// stringsRender adds the voices to out.
func (g *games) stringsRender(out []float32) {
	kept := g.strings[:0]
	for _, v := range g.strings {
		more := true
		for i := range out {
			var x float64
			if x, more = v.next(); !more {
				break
			}
			out[i] += float32(x)
		}
		if more {
			kept = append(kept, v)
		}
	}
	g.strings = kept
}
