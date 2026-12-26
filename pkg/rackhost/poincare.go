package rackhost

import (
	"math"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// The Poincaré section, natively: the page's section (attractor.
// PoincareSection) of the last flow shown, as its own model, and as the
// LINE S overlay over a running flow.

// sectView is the native section: its crossings, when it last ran, and what the
// model is fitted to.
type sectView struct {
	sect    *attractor.PoincareSection
	last    time.Time
	opened  *attractor.OpeningFrame // of the section now, nil for not yet
	framing int                     // the framing (Rack.framings) opened is of
}

// runSection brings the section of flow up to now, while running. Called
// with r.mu held.
func (r *Rack) runSection(flow string, running bool) {
	sv := &r.analyzers.sect
	for _, id := range attractor.PoincareKnobs {
		sv.sect.Set(id, float32(r.number(id)))
	}
	now := r.sound.now()
	frames := 0.0
	if running && !sv.last.IsZero() {
		// The page integrates a frame's budget at 60 frames a second.
		frames = math.Min(now.Sub(sv.last).Seconds()*60, 10)
	}
	sv.last = now
	_, scale := speedSteps(r.number("speed-slider"))
	if frames > 0 || sv.sect.Crossings() == 0 {
		sv.sect.Pause = r.params.Yield
		r.params.Use(func() { sv.sect.Run(flow, float32(scale), max(frames, 1)) })
	}
}

// sectionFigure is the Poincaré model: the section of the last flow in the
// view its knob picks, framed to the whole of the section it was framed at.
// Called with r.mu held.
func (r *Rack) sectionFigure(running bool) (fig attractor.Figure, fit, reached [][3]float64) {
	sv := &r.analyzers.sect
	r.runSection(r.analyzers.lastFlow, running)
	f := attractor.Figure{Kind: attractor.FigurePoints}
	sv.sect.Points(sv.sect.View(), math.MaxInt32, func(x, y, z, _ float32) {
		f.Points = append(f.Points, [3]float64{float64(x), float64(y), float64(z)})
	})
	if len(f.Points) == 0 {
		return f, nil, nil
	}
	if sv.opened == nil || sv.framing != r.framings {
		sv.framing, sv.sect.Pause = r.framings, r.params.Yield
		r.params.Use(func() { sv.opened = attractor.NewOpeningWhole(sv.sect.Reach(r.analyzers.lastFlow)) })
	}
	fit, reached = openingBox(sv.opened)
	if !r.opening.on() {
		reached = nil
	}
	return f, fit, reached
}

// sectionOverlay is LINE S over a running flow: the crossings in place, to
// draw in gold over the trail, or none. Called with r.mu held.
func (r *Rack) sectionOverlay(key string, running bool) attractor.Figure {
	if r.value("sect-sw") != "1" || key == "poincare" {
		return attractor.Figure{}
	}
	r.runSection(key, running)
	f := attractor.Figure{Kind: attractor.FigurePoints}
	r.analyzers.sect.sect.Points(0, math.MaxInt32, func(x, y, z, _ float32) {
		f.Points = append(f.Points, [3]float64{float64(x), float64(y), float64(z)})
	})
	return f
}

// sectGold is the overlay's color: the page's monochrome gold.
var sectGold = [3]float32{1.0, 0.8, 0.15}
