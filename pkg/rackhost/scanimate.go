package rackhost

import (
	"strings"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// scanimateView is the Scanimate (attractor/scanimate.go), one for every cell of the
// Grid, which differ by their knobs alone.
type scanimateView struct {
	attractor.Scanimate
	last time.Time
}

// scanimateHeard is the Scanimate's raster this frame, and what it is framed by.
// Called with r.mu held.
func (r *Rack) scanimateHeard(runs bool) (attractor.Figure, [][3]float64) {
	v, now := &r.scanimate, r.sound.now()
	seconds := 0.0
	if runs {
		seconds = min(max(now.Sub(v.last).Seconds(), 0), 0.25)
	}
	v.last = now
	v.Step(seconds, r.number)
	return r.scanimateFigure(), attractor.ScanimateOutline
}

// scanimateFigure is the raster at the knobs in force. Called with r.mu held.
func (r *Rack) scanimateFigure() attractor.Figure {
	source := int(r.number("gradient-source"))
	v := &r.scanimate
	v.Draw(attractor.ScanimateFrame{
		Words: strings.ToUpper(r.value("stext-in")), Picture: r.camPicture, Sound: r.sound.window, Rate: sampleRate, Source: source,
	}, r.number)
	return v.Figure(source)
}
