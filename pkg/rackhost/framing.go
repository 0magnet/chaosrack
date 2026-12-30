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
	// goes, far is how far that is from the middle and reach the same along an
	// axis, which is what the page's camera is fitted by.
	fit        [][3]float64
	reach, far float64
	// aspect is how many times as wide as high the view is, or each cell of it.
	aspect float64
	// snug is how far off the figure fills its view, 0 for a model that is not
	// fitted so.
	snug float64
}

// hold takes fit, or the figure's own points, as what of is framed by, in a view
// of aspect. round is that how far it goes counts and not its reach.
func (f *sceneFraming) hold(of string, fit [][3]float64, snug, aspect float64, round bool) {
	mid := attractor.BoundsMid(fit)
	*f = sceneFraming{of: of, fit: framePoints(fit), snug: snug, aspect: aspect, reach: reachFrom(fit, mid), far: farthest(fit, mid)}
	if round {
		f.reach = f.far
	}
}

// eye is how far off the page's camera stands from the figure at zoom.
func (f *sceneFraming) eye(zoom float64) float64 {
	own := attractor.FitDist(float32(f.reach), float32(f.aspect))
	return float64(attractor.ZoomDist(own, float32(f.snug), float32(zoom)))
}

// eyeAt is where the camera stands at zoom from the figure posed at angle, in the
// figure's own axes, or its middle for a view that is not framed yet.
func (f *sceneFraming) eyeAt(angle [3]float64, zoom float64) (eye [3]float64) {
	if f.of == "" || f.reach <= 0 {
		return eye
	}
	eye = attractor.BoundsMid(f.fit)
	far, toward := f.eye(zoom), poseOf(angle)[2]
	for i := range eye {
		eye[i] += far * toward[i]
	}
	return eye
}

// scale is the View.Scale that shows the figure from there. The XY, unless the
// Lattice draws it, is flat at XYScale (xy_js.go xyDeflection).
func (f *sceneFraming) scale(key string, inLat bool, zoom float64) float64 {
	if key == "xy" && !inLat {
		return attractor.XYScale
	}
	return f.far / (attractor.ViewTan * f.eye(zoom) * min(f.aspect, 1))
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
// snug how far off it fills the view. Called with s.mu held and not r.mu.
func (r *Rack) sceneFrame(of, key string, plans []cellPlan, fig attractor.Figure, o attractor.DrawOptions, snug func(attractor.DrawOptions) (dist, aspect float64)) {
	if fit := r.cellsFit(key, plans, fig, o.Fit); fit != nil {
		o.Fit = fit
	}
	near, aspect := snug(o)
	if o.Fit == nil {
		o.Fit = fig.Points
	}
	r.scene.framing.hold(of, o.Fit, near, aspect, attractor.ModelOf(key).Lines != nil)
	if len(o.Fit) == 0 {
		r.scene.framing.of = "" // nothing to see yet
	}
}

// framedAlready reports whether the scene's view is framed for of. The sound's
// embeddings hold themselves (attractor.SoundFrame).
func (s *scene) framedAlready(key, of string) bool {
	return s.framing.of == of && !attractor.IsAudioModel(key)
}
