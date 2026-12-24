//go:build js && wasm && !canvasonly

package attractor

import (
	"slices"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/go-gl/mathgl/mgl32"
)

// openingView is whether the page shows its model in the opening view
// (ModelOpening), and what that is fitted to.
type openingView struct {
	// off is a model a link or a scene shows as it was before there was an
	// opening view.
	off bool
	// stilled is that a plane figure stopped auto-rotate, which the next
	// model that turns gets back.
	stilled bool
	// flat is whether model flatOf was a plane drawing at the last frame.
	flat   bool
	flatOf string
	frame  *OpeningFrame
	of     string
	// at are the constants frame's flow was run at, and seen the ones at the
	// last look: a run is made when a knob has come to rest.
	at, seen []float64
}

var opening openingView

// openingPointsMost is about how many points of a figure on its own are
// measured.
const openingPointsMost = 1500

// chosen is a model chosen: by hand, or by the scene that is playing.
func (o *openingView) chosen() { o.off, soundView.stated = scenePlaying.cond != nil, false }

// pose turns the view to the side mode opens on, unless the turning is in the
// operator's hands: auto-rotate off, or a rate knob turned.
func (o *openingView) pose(mode string) {
	c := &view.ctl
	if o.off {
		return
	}
	if o.stilled && !flatNow(mode) {
		o.stilled = false
		setAutoRotate(true)
	}
	p, posed := OpeningPose(mode, openingFlat(mode))
	if !posed || !c.autoRotate || c.spinX != 0 || c.spinZ != 0 {
		return
	}
	view.angleX, view.angleY, view.angleZ = wrapTwoPi(float32(p[0])), wrapTwoPi(float32(p[1])), wrapTwoPi(float32(p[2]))
	view.ball.orient = mgl32.Ident4()
	view.rebuildModelMatrix()
	view.updateModelMatrix()
	rotKnobs.update()
}

// poseHeld is pose for a link that holds still a model whose old links open as
// it does now (ModelOpening.Links): it gives no pose, and was seen face-on.
func (o *openingView) poseHeld(mode string) {
	if p, posed := OpeningPose(mode, openingFlat(mode)); posed && !view.ctl.autoRotate && ModelOf(mode).Opens.Links {
		setPose([3]float32{wrapTwoPi(float32(p[0])), wrapTwoPi(float32(p[1])), wrapTwoPi(float32(p[2]))})
	}
}

// fits reports whether mode is a figure on its own that its opening view is
// fitted to.
func (o *openingView) fits(mode string) bool {
	return !o.off && grid.n() == 1 && !latticeDraws(mode) && soundReach(mode) == 0 && !isTexturePlane(mode) && OpeningFits(mode)
}

// framed makes the frame of mode at its constants now, if it is not the one
// there is, and reports whether the constants are moving.
func (o *openingView) framed(mode string) (moving bool) {
	now := append(panelKnobValues(mode), openingBeside(mode)...)
	rested := slices.Equal(now, o.seen)
	o.seen = now
	if o.of == mode && (slices.Equal(now, o.at) || !rested) {
		return !rested
	}
	o.of, o.at = mode, now
	if mode == "bifurcation" {
		o.frame = newOpeningBox(BifurcationBox)
		return !rested
	}
	switch {
	case dynamics.IsMap(mode) && density.on:
		lo, hi := density.d.Lo, density.d.Hi
		o.frame = newOpeningBox([][3]float64{{lo[0], lo[1], 0}, {hi[0], hi[1], 0}, {lo[0], hi[1], 0}, {hi[0], lo[1], 0}})
	case dynamics.IsMap(mode), mode == dynamics.CustomKey && custom.iterate:
		o.frame = NewOpeningMap(mode, sim.steps)
	case mode == "lissajou":
		o.frame = NewOpeningWhole(liss.Reach(lissKeysOn))
	case mode == "graphicartist":
		o.frame = NewOpeningWhole(ga.Reach())
	case mode == "poincare":
		o.frame = NewOpeningWhole(sect.Reach(bif.lastFlowMode))
	case mode == dynamics.CustomKey && custom.surface:
		o.frame = NewOpeningFrame(nil)
	default:
		o.frame = NewOpeningFrame(OpeningRun(mode, nil))
	}
	// How far off the last constants had the camera is not this figure's: an orbit
	// that ran off had it 6000 away, and the view never closes in by itself.
	grid.snug.want = 0
	return false
}

// openingBeside is what else than its knobs says how large mode's figure gets.
func openingBeside(mode string) []float64 {
	switch mode {
	case "lissajou":
		if lissKeysOn {
			return []float64{1}
		}
	case "poincare":
		return []float64{float64(sect.Seeds())}
	}
	if dynamics.IsMap(mode) {
		if density.on {
			return []float64{-1}
		}
		return []float64{float64(OpeningMapWhole(mode, sim.steps))}
	}
	return nil
}

// measure takes in the figure last drawn and returns it about its middle, seen
// as it is posed in a view of this aspect.
func (o *openingView) measure(mode string, aspect float32) *GridSpan {
	v, stride := gpu.verts, max(gpu.stride, 3)
	if len(v) < stride {
		return nil
	}
	moving := o.framed(mode)
	step := max(len(v)/stride/openingPointsMost, 1) * stride
	// The page draws a figure about its own center (centerOffset).
	c := sim.centerOffset
	off := [3]float64{float64(c[0]), float64(c[1]), float64(c[2])}
	var pts [][3]float64
	for i := 0; i+2 < len(v); i += step {
		if p := [3]float64{float64(v[i]) + off[0], float64(v[i+1]) + off[1], float64(v[i+2]) + off[2]}; o.frame.Takes(p) {
			pts = append(pts, p)
		}
	}
	o.frame.Follow(pts, moving)
	if o.frame.Reached != nil {
		pts = o.frame.Reached
	}
	mid := o.frame.Middle()
	s := viewSpan(aspect, GridFill)
	for _, p := range pts {
		s.Add(float32(p[0]-mid[0]), float32(p[1]-mid[1]), float32(p[2]-mid[2]))
	}
	return s
}

// middle is the point of the figure as it is drawn that the view turns about.
func (o *openingView) middle() mgl32.Vec3 {
	if o.frame == nil {
		return mgl32.Vec3{}
	}
	m, c := o.frame.Middle(), sim.centerOffset
	return mgl32.Vec3{float32(m[0]) - c[0], float32(m[1]) - c[1], float32(m[2]) - c[2]}
}

// openingFlat is OpeningFlat at the panel's knobs.
func openingFlat(mode string) bool {
	return OpeningFlat(mode, func(id string) float64 {
		for _, p := range attractorParams[mode] {
			if p.ID == id {
				return float64(*p.Value)
			}
		}
		return 0
	})
}

// flatFollow turns the view for mode as its knob makes a plane drawing of it or
// takes it back into space, once on the turn, so that a hand may turn it after.
func (o *openingView) flatFollow(mode string) {
	flat := openingFlat(mode)
	turned := o.flatOf == mode && o.flat != flat
	o.flatOf, o.flat = mode, flat
	switch {
	case !turned || o.off:
	case flat:
		faceFlatModel(mode)
	default:
		o.pose(mode)
	}
}

// viewBeam is the side the model is seen from, for a beam that writes on it.
func viewBeam() beampath.View {
	m, size := view.modelMat, 1.0
	if view.cellScale > 0 {
		size = float64(view.cellScale)
	}
	row := func(r int) beampath.Point {
		return beampath.Point{float64(m.At(r, 0)) / size, float64(m.At(r, 1)) / size, float64(m.At(r, 2)) / size}
	}
	return beampath.View{Across: row(0), Up: row(1), Toward: row(2)}
}
