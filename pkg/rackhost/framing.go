package rackhost

import (
	"fmt"
	"math"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// sceneFraming is what the scene's view is fitted to. It is measured once, when
// a model is chosen, a link is opened or the view is reset, and then holds,
// whatever a knob, a route, a scene or a sound does to the figure.
type sceneFraming struct {
	// of is what was framed (Rack.sheetOf) and the shape of the view, "" for
	// nothing yet.
	of string
	// fit are the points that say where the figure's middle is and how far it
	// reaches, and reach is that (reachOf).
	fit   [][3]float64
	reach float64
	// snug is the scale that has the figure fill its view, 0 for a model that is
	// not fitted so.
	snug float64
}

// hold takes fit, or the figure's own points, as what of is framed by.
func (f *sceneFraming) hold(of string, fit [][3]float64, snug float64) {
	*f = sceneFraming{of: of, fit: framePoints(fit), reach: reachOf(fit), snug: snug}
}

// scale is the View.Scale at zoom, own being the one the reach alone gives.
func (f *sceneFraming) scale(own, zoom float64) float64 {
	switch {
	case f.snug == 0:
		return own
	case zoom <= 0:
		return f.snug * zoomGrow(zoom, f.reach)
	}
	return max(own, f.snug*zoomGrow(zoom*attractor.SnugZoom, f.reach))
}

// framePoints are the few of pts that have its box, its farthest from the middle
// of that, and its reach.
func framePoints(pts [][3]float64) [][3]float64 {
	if len(pts) == 0 {
		return nil
	}
	var low, high [3]int
	for i, p := range pts {
		for a := range 3 {
			if p[a] < pts[low[a]][a] {
				low[a] = i
			}
			if p[a] > pts[high[a]][a] {
				high[a] = i
			}
		}
	}
	mid, far, most := attractor.BoundsMid(pts), 0, 0.0
	for i, p := range pts {
		if d := math.Hypot(math.Hypot(p[0]-mid[0], p[1]-mid[1]), p[2]-mid[2]); d > most {
			far, most = i, d
		}
	}
	out := [][3]float64{pts[far]}
	for a := range 3 {
		out = append(out, pts[low[a]], pts[high[a]])
	}
	return out
}

// frameAnew has the view fitted again to the next frame drawn. Called with r.mu
// held.
func (r *Rack) frameAnew() {
	r.framings++
	r.mutate.FitForget()
	r.analyzers.takensFit, r.analyzers.frame, r.stereo.gainFit = 0, attractor.SoundFrame{}, 0
	for _, v := range r.analyzers.figures {
		attractor.FigureRefit(v.fig)
	}
	for _, run := range r.grid.stages.cells {
		if run != nil {
			run.Reframe()
		}
	}
}

// sheetOf says what the scene shows, for a view framed to it: the model key and,
// of a grid, what its cells differ by. No value of a knob is in it. Called with
// r.mu held.
func (r *Rack) sheetOf(key string, g gridSet, inLat bool) string {
	of := fmt.Sprint(r.framings, "|", key, "|", inLat, "|")
	if g.n > 1 {
		of += g.sweep.SheetAs(g.n, g.cols) + "|" + g.cells.SheetAs(key, g.n) + strconv.FormatBool(g.overlay)
	}
	switch key { // what is typed or loaded is another figure
	case dynamics.CustomKey:
		for i := range 4 {
			of += "|" + r.custom.Equation(i)
		}
		of += fmt.Sprint(r.custom.Kind())
		if _, _, w := r.custom.Flavor(); w {
			of += "|w"
		}
	case "stlfile":
		of += "|" + r.stl.label + "|" + r.value("stlfile-builtin")
	case "scopetext":
		of += "|" + r.value("stext-in")
	case "ruttetra":
		of += "|" + r.value("rutt-src")
	}
	return of
}

// sceneFrame fits the scene's view to what it draws, of being what that is and
// snug the scale that fills the view with it. Called with s.mu held and not r.mu.
func (r *Rack) sceneFrame(of, key string, plans []cellPlan, fig attractor.Figure, o attractor.DrawOptions, snug func(attractor.DrawOptions) float64) {
	if fit := r.cellsFit(key, plans, fig, o.Fit); fit != nil {
		o.Fit = fit
	}
	scale := snug(o)
	if o.Fit == nil {
		o.Fit = fig.Points
	}
	r.scene.framing.hold(of, o.Fit, scale)
	if len(o.Fit) == 0 {
		r.scene.framing.of = "" // nothing to see yet
	}
}

// framedAlready reports whether the scene's view is framed for of. The sound's
// embeddings hold themselves (attractor.SoundFrame).
func (s *scene) framedAlready(key, of string) bool {
	return s.framing.of == of && !attractor.IsAudioModel(key)
}
