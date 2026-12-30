//go:build js && wasm && !canvasonly

package attractor

import (
	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/scopegames"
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
	// frame is what the view is fitted to, made of the model of.
	frame *OpeningFrame
	of    string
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

// openingFrameOf is the frame of mode at its constants now, worked out before
// all of it has been drawn, or nil for one that is all there from the start.
func openingFrameOf(mode string) *OpeningFrame {
	switch {
	case mode == "lattice": // drawn by a program of its own, with the last model still in gpu.verts
		return NewOpeningWhole(LatticeVolume)
	case mode == "bifurcation":
		return NewOpeningWhole(BifurcationBox)
	case dynamics.IsMap(mode) && density.on:
		lo, hi := density.d.Lo, density.d.Hi
		return NewOpeningWhole([][3]float64{{lo[0], lo[1], 0}, {hi[0], hi[1], 0}, {lo[0], hi[1], 0}, {hi[0], lo[1], 0}})
	case dynamics.IsMap(mode), mode == dynamics.CustomKey && custom.iterate:
		return NewOpeningMap(mode, sim.steps)
	case mode == "lissajou":
		return NewOpeningWhole(liss.Reach(lissKeysOn))
	case mode == "graphicartist":
		return NewOpeningWhole(ga.Reach())
	case mode == "poincare":
		return NewOpeningWhole(sect.Reach(bif.lastFlowMode))
	case mode == "bounceball":
		const r = scopegames.BallWall + 0.1
		return NewOpeningWhole([][3]float64{{-r, -r, 0}, {r, r, 0}})
	case mode == dynamics.CustomKey && (custom.surface || custom.shape):
		return nil
	}
	if run := OpeningRun(mode, nil); len(run) > 0 {
		return NewOpeningFrame(run)
	}
	return nil
}

// framed makes the frame of mode, if there is none yet: of the figure last drawn,
// where that is all of it.
func (o *openingView) framed(mode string) {
	if o.of == mode {
		return
	}
	o.of, o.frame = mode, openingFrameOf(mode)
	if o.frame != nil && len(o.frame.Reached) > 0 {
		return
	}
	v, stride := gpu.verts, max(gpu.stride, 3)
	step := max(len(v)/stride/openingPointsMost, 1) * stride
	// The page draws a figure about its own center (centerOffset).
	c := sim.centerOffset
	var pts [][3]float64
	for i := 0; i+2 < len(v); i += step {
		pts = append(pts, [3]float64{float64(v[i] + c[0]), float64(v[i+1] + c[1]), float64(v[i+2] + c[2])})
	}
	o.frame = NewOpeningWhole(pts)
}

// measure is what the view is fitted to about its middle, seen as it is posed in
// a view of this aspect, and that middle as the figure is drawn.
func (o *openingView) measure(mode string, aspect float32) (*GridSpan, mgl32.Vec3) {
	if len(gpu.verts) < max(gpu.stride, 3) {
		return nil, mgl32.Vec3{}
	}
	o.framed(mode)
	mid, c := o.frame.Middle(), sim.centerOffset
	if mode == "lattice" {
		c = [3]float32{} // it is not drawn about the last model's center
	}
	s := viewSpan(aspect, GridFill)
	for _, p := range o.frame.Reached {
		s.Add(float32(p[0]-mid[0]), float32(p[1]-mid[1]), float32(p[2]-mid[2]))
	}
	return s, mgl32.Vec3{float32(mid[0]) - c[0], float32(mid[1]) - c[1], float32(mid[2]) - c[2]}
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
	e := view.viewMat.Mul4(m).Inv().Col(3)
	eye := beampath.Point{float64(e[0] / e[3]), float64(e[1] / e[3]), float64(e[2] / e[3])}
	return beampath.View{Across: row(0), Up: row(1), Toward: row(2), Eye: eye}
}
