//go:build js && wasm && !canvasonly

package attractor

// A grid of views of one model, and the sweep that makes a grid usable.
//
// It follows drawSplitPasses (split_js.go), which already draws the model
// twice for the Fore knob: a pass is a viewport, a projection and a call to
// generateForMode. Two differences. These passes sit beside each other
// rather than in front and behind, and each gets its OWN projection,
// because a cell has a different aspect from the canvas and reusing the
// canvas matrix draws the figure stretched inside it.
//
// Sixteen cells are sixteen viewports, which is a loop, and sixteen
// parameter sets, which is not a panel anyone could use. The second of
// those is what limits how many cells there can be, so the grid is not
// sixteen instruments configured by hand: it is one setting with one
// parameter varying across the cells. Pick what varies and the grid draws
// that parameter's range — a contact sheet of a setting rather than
// sixteen panels to fill in.
//
// The sweep is the first PARAMETER SOURCE other than a knob. A parameter's
// value for a cell comes from the knob, or from where that cell sits in
// the sweep. The modulation matrix is a third source that already exists
// and Link is a fourth, and they are the same idea: a value with somewhere
// it comes from. They should end up sharing this path.

import (
	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/glctx"
	"slices"
	"sort"
	"strconv"
	"strings"
	"syscall/js"

	"github.com/go-gl/mathgl/mgl32"
)

// viewSplit reports whether more than one cell is drawn.
//
// It was the Views checkbox and is now derived from the grid dial, so
// there is one place that says how many cells there are. Everything that
// asks "are we split" means "is there more than one", which is the same
// question whether the answer is two cells or sixteen.
func viewSplit() bool { return grid.n() > 1 }

// viewGap is the gutter between cells, in pixels. Without one the figures
// touch and a grid reads as a single crowded picture.
const viewGap = 2

// viewRects is where each cell draws, as GL viewport rectangles measured
// from the bottom-left, row-major from the TOP-LEFT cell — so cell 0 is
// where a reader starts and the sweep runs the way text does.
//
// A canvas too small to hold the grid gives ONE rect: GL rejects a zero or
// negative viewport, and a sixteenth of nothing is not a view.
func viewRects() [][4]int {
	w, h := gpu.width, gpu.height
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	full := [][4]int{{0, 0, w, h}}
	// The cells share the stage, the part the panel leaves (stage_js.go).
	st := stageRect(w, h)

	n := grid.shown()
	if n <= 1 {
		return full
	}
	// Overlaid, every cell is the whole canvas: the cells are drawn one over
	// another rather than side by side.
	if grid.overlay {
		out := make([][4]int, n)
		for i := range out {
			out[i] = full[0]
		}
		return out
	}
	cols, rows := grid.shape()
	xs, okX := gridEdges(st[2], cols)
	ys, okY := gridEdges(st[3], rows)
	if !okX || !okY {
		return full
	}
	out := make([][4]int, 0, n)
	for i := range n {
		cx := i % cols
		cy := i / cols
		// GL counts y from the bottom; the cells are numbered from the top.
		gy := rows - 1 - cy
		out = append(out, [4]int{st[0] + xs[cx][0], st[1] + ys[gy][0], xs[cx][1], ys[gy][1]})
	}
	return out
}

// gridEdges divides one axis of length total into n cells with viewGap
// between them, as {start, size} pairs.
//
// The division has to be done on the cut positions rather than on the cell
// size, or integer truncation leaves up to n-1 pixels unpainted at the far
// edge — a column the last view never draws into and nothing else clears.
// Taking each boundary as a fraction of the whole spends the remainder
// across the cells instead, so the sizes differ by at most one pixel and
// the last cell always ends exactly on the edge. The bool is false when the
// canvas is too small for the split to leave a drawable cell, which GL
// rejects outright.
func gridEdges(total, n int) ([][2]int, bool) { return GridEdges(total, n, viewGap) }

// setViewport points GL at one rect and gives the shader the projection for
// its aspect.
//
// The projection has to be per view: a half-width viewport is half the
// aspect ratio, and reusing the full-canvas matrix draws a figure stretched
// to twice its width inside it. gpu.proj is a package variable that
// texp.program also reads, so it is restored by the caller running the full
// rect last.
func setViewport(r [4]int) {
	glctx.GL.Call("viewport", r[0], r[1], r[2], r[3])
	gpu.vpW, gpu.vpH = r[2], r[3]
	h := max(r[3], 1)
	if r == [4]int{0, 0, gpu.width, gpu.height} {
		gpu.proj = stageProjection(gpu.width, gpu.height)
	} else {
		gpu.proj = mgl32.Perspective(mgl32.DegToRad(45.0), float32(r[2])/float32(h), 1, farPlane)
	}
	glctx.GL.Call("useProgram", gpu.program)
	glctx.GL.Call("uniformMatrix4fv",
		gpu.u.proj, false, texp.mat4ToTyped(&gpu.proj))
}

// drawViewPasses draws the mode once per view.
//
// The scissor is what keeps a pass inside its rect: a viewport clips the
// geometry but not a clear or a full-screen effect, and without it the
// second pass's background wipes the first pass's figure.
func drawViewPasses(mode string) {
	gridDriftStep()
	gridPageFollow()
	gridPagerSync()
	rects := viewRects()
	if len(rects) == 1 {
		generateForMode(mode)
		grid.fitFollow(mode, 0)
		grid.snugFit(mode, nil)
		gridLabelsSync()
		return
	}
	n := grid.n()
	sheet := grid.sweepNow()
	span := grid.spanBegin(mode, rects[0])
	cols, _ := grid.shape()
	reach := float32(0) // the largest cell's
	// One frame of the model, however many cells show it. Linked, every
	// cell draws the one instance, and generating it again per cell ran the
	// model on a step per cell: sixteen cells were sixteen successive
	// stretches of its trajectory, at sixteen times the speed. So a model
	// that integrates is advanced by the first cell only, and the others
	// redraw what it drew, in their own colors (a sweep of csrc or cmap is
	// the only kind such a model offers). A start sweep, Ring, the section
	// and the CRT beam draw more than the one trace, and are drawn per cell;
	// so are the audio embeddings, which do not integrate and may be swept,
	// and a scope face, which is drawn before the trace and not replayed.
	replay := grid.link && isAttractorMode(mode) && !isAudioEmbedding(mode) &&
		!startSweepOn(mode) && !ring.on && !sect.on && !crtBeam() && !scopeFaceOn()
	gpu.lastTrace.ok = false
	// And every cell at the frame's rainbow, which moves on once a frame.
	phase := style.gradientPhase
	glctx.GL.Call("enable", glctx.Types.ScissorTest)
	for i, r := range rects {
		// Overlaid, replayed cells are the one trace drawn again where it
		// already is: the first is the whole picture.
		if replay && grid.overlay && i > 0 {
			break
		}
		if sheet.Empty(i, n, cols) {
			continue // the list of maps or sources ended before it
		}
		// Each pass draws ITS cell's instance. Restored below, because
		// everything outside the passes — the readout, the panel, the
		// next frame — means the focused one.
		stereo = grid.instanceFor(i)
		c := grid.colorFor(i)
		style.gradientSource, style.gradientColors = c.src, c.cols
		// And then the sweep, which is a SOURCE for one parameter rather
		// than a value of it: applied for this cell and put straight back,
		// so the knob still holds what the operator set.
		// Per-control link is the same kind of thing, applied the same way:
		// a control pinned to view A takes its value for this pass and
		// gives it back afterwards. Before the sweep, so a control that is
		// both linked and swept is swept — the sweep is the more specific
		// answer to "where does this cell's value come from".
		unlink := grid.applyLinks(mode, i)
		restore := applySweep(mode, i, n)
		viewPass = i
		passTint = overlayTint(i)
		glctx.GL.Call("scissor", r[0], r[1], r[2], r[3])
		setViewport(r)
		if replay && i > 0 && gpu.lastTrace.ok {
			redrawTrace()
		} else {
			style.gradientPhase = phase
			generateForMode(mode)
			if grid.sweepsShape(mode) {
				reach = max(reach, figureReach())
			}
			if span != nil {
				spanVerts(span, n)
			}
		}
		restore()
		unlink()
	}
	tinted := passTint != nil
	viewPass, passTint = -1, nil
	stereo = grid.focusedInst()
	fc := grid.colorFor(grid.focusedColorIdx())
	style.gradientSource, style.gradientColors = fc.src, fc.cols
	glctx.GL.Call("disable", glctx.Types.ScissorTest)
	// Back to the whole canvas, so everything drawn after these passes —
	// the Poincaré overlay, the lens, the next frame's clear — sees the
	// state it has always seen.
	setViewport([4]int{0, 0, gpu.width, gpu.height})
	// After it, which binds the trace's program: the last pass may have
	// left a textured mode's bound.
	if tinted {
		restoreTraceColor()
	}
	grid.fitFollow(mode, reach)
	grid.snugFit(mode, span)
	gridLabelsSync()
}

// differsBy reports whether id is one of mode's own swept parameters.
func differsBy(mode, id string) bool {
	return slices.ContainsFunc(GridSweepParams[mode], func(p GridParam) bool { return p.ID == id })
}

var (
	// viewPass is the cell drawViewPasses is drawing, or -1 outside it.
	viewPass = -1
	// passTint is the one color the cell being drawn is drawn in, or nil
	// for its own coloring (setTraceUniforms).
	passTint *[3]float32
)

// overlayTints are the colors overlaid cells after the first are drawn in:
// golden-ratio steps of hue from green, the color Twin's copy was.
var overlayTints = GridOverlayTints

// overlayTint is the color cell i is drawn in, overlaid: the first in its
// own coloring and each after it in a hue of its own, so cells drawn over
// one another can be told apart. Not where the cells' coloring is what is
// swept: that is what tells them apart already.
func overlayTint(i int) *[3]float32 {
	if !grid.overlay || i <= 0 || i > len(overlayTints) {
		return nil
	}
	if SweepColors(grid.sweepTarget()) || SweepColors(grid.sweepTarget2()) {
		return nil
	}
	return &overlayTints[i-1]
}

// viewGrid is the grid of views of one model and the parameter sweep across
// it.
type viewGrid struct {
	// link shares one parameter set between the views. On, both halves
	// draw the same instance and the panel means both — which is the state
	// that behaves exactly as a single view always did, and is why it is the
	// default. Off, each half has its own and the panel means the focused one.
	//
	// A switch rather than a decision: comparing two settings of one instrument
	// wants them separate, and comparing two COLORINGS or two camera angles of
	// one setting wants them together, and both are things to want.
	link bool

	// overlay draws the cells one over another on the whole canvas instead
	// of side by side (the Grid's O button). A start sweep of two, overlaid,
	// is the model and a copy started ε away, coming apart on top of it.
	overlay bool

	// focused is which view the panel drives while they are unlinked.
	focused int

	// colors is each view's coloring. The defaults are the ones the
	// gradient selects open at — Z, two-color — so an untouched second view
	// looks like the first until something is changed.
	colors [16]viewColor

	// countF is the dial: an index into viewCounts.
	countF float32

	// sweepIDs are what a grid may vary, by control id, and sweepNames and
	// sweepRing are how the dial says them. All three are REBUILT PER MODE by
	// setSweepTargets: a sweep is over the parameters of the model on screen,
	// and a fixed list would offer the stereo embedding's delay while a
	// polyhedron is drawn.
	//
	// The first entry is always "nothing varies", which is the default and
	// makes a grid N copies. Two after the parameters begin with a hash, not
	// parameters at all but the coloring, which has no id in any mode's table
	// because it is not a knob of a model. They are the Warhol case — the same
	// figure, a different reading of it in every cell — and they are the
	// reason the sweep is not restricted to numbers. A flow has one more,
	// "#start": where each cell's trajectory begins (startsweep_js.go).
	sweepIDs   []string
	sweepNames []string
	sweepRing  []string

	// sweepDialMode is the mode the three lists above were built for, so a
	// panel rebuild that is not a mode change leaves the dial alone.
	sweepDialMode string

	// sweepParamF and sweep2ParamF are the two dials, each an index into
	// sweepIDs: across the grid and down it.
	//
	// Two, because a contact sheet of one variable is a strip, and a grid has
	// two directions. With one dial a three by three of nine delays wasted the
	// second direction, and asking for nine palettes meant giving up the nine
	// delays — the sheet could show what a parameter does OR what a coloring
	// does, never one against the other. The second axis is what makes the
	// SHAPE of the grid mean something: a column is one value of across, a row
	// is one value of down, and the cell where they meet is the pair.
	sweepParamF, sweep2ParamF float32

	// sweepLo and sweepHi bound the sweep as a FRACTION of the target's own
	// range, which is what lets one pair of knobs drive any target: 0 is the
	// parameter's minimum and 1 its maximum, whatever those are.
	sweepLo, sweepHi float32

	// log spaces a parameter's values in equal ratios (FROM's G), where its
	// range lies above zero.
	log bool

	// driftRate is DRIFT, in spans a second, and driftOffset how far it has
	// carried the sheet, at driftAt (performance.now, ms).
	driftRate, driftOffset float32

	// page is the page of a list sweep shown, and pagedAs what it is a page
	// of (GridSweep.PagedAs), "" for a page just set.
	page    int
	pagedAs string

	// fittedAs is the sweep the camera was last fitted for, on fittedMode,
	// "" for none, and fitWas the model's own fit before it (fitFollow).
	fittedAs, fittedMode string
	fitWas               float32
	// fitGrowWait is how many frames until fitGrow looks again.
	fitGrowWait int
	// snug is the fit to the cells (snugFit).
	snug    snugCamera
	driftAt float64

	// labels shows each cell's values in its corner (GRID's L).
	labels bool

	// point is the pointer on the cells (gridpoint_js.go): a press, the
	// last click, and what BACK puts back.
	point gridPointer

	// buildSweepDial fills the sweep select from the current target lists and
	// puts a fresh labeled rotary around it.
	//
	// Rebuilt rather than relabeled because the ring is a ring of positioned
	// elements sized to the option count: a mode with three parameters and one
	// with nine are two different dials, and editing one into the other in
	// place is how the label at position n stops meaning option n.
	// sweepDialFuncs is the dial's own arena: its ring is rebuilt per mode,
	// on a different schedule from the panel's.
	sweepDialFuncs []js.Func

	// focusDialFuncs is the focus dial's arena, for buildSweepDial's reason:
	// its ring is rebuilt whenever the grid changes size.
	focusDialFuncs []js.Func

	// paramLinks names the controls that stay shared while the views are
	// unlinked. Absent means unlinked, which is what Link off already meant, so
	// an empty map is exactly today's behavior.
	paramLinks map[string]bool
}

// sweepsShape reports whether a sweep varies one of mode's own parameters, so
// the cells' figures are of different sizes.
func (vi *viewGrid) sweepsShape(mode string) bool {
	return vi.n() > 1 && !latticeDraws(mode) &&
		(differsBy(mode, vi.sweepTarget()) || differsBy(mode, vi.sweepTarget2()))
}

// fitGrowEvery is how many frames pass between looks at whether the figure
// has outgrown its fit.
const fitGrowEvery = 15

// fitGrowRoom is how much larger than the figure the new fit is: room to
// grow until the next look.
const fitGrowRoom = 1.1

// fitGrow stands the camera back from a figure that has run on past its fit,
// so a grid's cells do not cut it off. A map is followed in one view too:
// Hopalong's orbit spreads for as long as it runs.
func (vi *viewGrid) fitGrow(mode string) {
	vi.fitGrowWait--
	if vi.fitGrowWait > 0 || view.fitExtent <= 0 || latticeDraws(mode) {
		return
	}
	vi.fitGrowWait = fitGrowEvery
	switch modeInfo[mode].Class {
	case ClassMap:
	case ClassFlow3D, ClassFlow4D:
		if vi.n() == 1 {
			return
		}
	default:
		return
	}
	if reach := figureReach(); reach > view.fitExtent {
		view.fitTo(reach * fitGrowRoom)
	}
}

// fitFollow keeps the one camera of a swept grid far enough off for its
// largest cell, which reaches reach. A shape is fitted when the sweep changes
// and again when a cell outgrows the fit; a figure drawn from the sound keeps
// its own fit until a cell outgrows it. Unswept, the camera goes back to the
// model's own fit.
func (vi *viewGrid) fitFollow(mode string, reach float32) {
	if !vi.sweepsShape(mode) {
		if vi.fittedAs != "" && vi.fittedMode == mode && !latticeDraws(mode) {
			if modeInfo[mode].Class == ClassGeometry {
				vi.fitWas = figureReach() // this frame drew the knobs' own shape
			}
			view.fitTo(vi.fitWas)
		}
		vi.fittedAs = ""
		vi.fitGrow(mode)
		return
	}
	as := vi.sweepNow().PagedAs(vi.n()) + strconv.FormatBool(vi.log) + strconv.FormatBool(vi.overlay)
	fresh := as != vi.fittedAs
	if vi.fittedAs == "" || vi.fittedMode != mode {
		vi.fitWas = view.fitExtent
	}
	vi.fittedAs, vi.fittedMode = as, mode
	if reach > view.fitExtent*1.01 || fresh && reach > 0 && modeInfo[mode].Class == ClassGeometry {
		view.fitTo(reach)
	}
}

// snugCamera measures how near the camera can stand (view.snug).
type snugCamera struct {
	wait int    // frames until the figures are measured again
	of   string // what was measured
	want float32
}

// spanVertsMost is about how many points of the figures are measured.
const spanVertsMost = 12000

// fovTan is the tangent of half the camera's field of view, 45 degrees.
const fovTan = 0.41421356

// figureOutline is the outline of mode's figure at its largest (Outlined), or
// nil for one that has none to say.
func figureOutline(mode string) [][3]float64 {
	if s := surfaceModes[mode]; s != nil && s.figure != nil {
		if o, ok := s.figure.(Outlined); ok {
			return o.Outline()
		}
	}
	return nil
}

// fitsCells reports whether mode is a grid whose cells are fitted to what is
// seen of the figures (GridFits). One framed by what it can reach is not.
func (vi *viewGrid) fitsCells(mode string) bool {
	return vi.n() > 1 && !vi.overlay && !latticeDraws(mode) && lineModels[mode] == nil && soundReach(mode) == 0 && GridFits(mode)
}

// spanBegin is what the frame's figures are measured into, or nil when they
// are not measured this frame. cell is where the first is drawn.
func (vi *viewGrid) spanBegin(mode string, cell [4]int) *GridSpan {
	if !vi.fitsCells(mode) {
		return nil
	}
	vi.snug.wait--
	if vi.snug.wait > 0 && view.snug > 0 && vi.snug.of == vi.snugOf(mode) {
		return nil
	}
	vi.snug.wait = fitGrowEvery
	return viewSpan(float32(cell[2])/float32(max(cell[3], 1)), GridFill)
}

// viewSpan measures figures as they are posed now, in a view of this aspect
// they are to fill so much of.
func viewSpan(aspect, fill float32) *GridSpan {
	c := &view.ctl
	return NewGridSpan(view.ball.orient, [3]float32{view.angleX, view.angleY, view.angleZ},
		[3]bool{c.spinX != 0, c.spinY != 0 || c.autoRotate, c.spinZ != 0}, aspect, fill*fovTan)
}

// snugOf is what the camera is fitted to: a change of it is fitted at once,
// and not over a few frames.
func (vi *viewGrid) snugOf(mode string) string { return mode + strconv.Itoa(vi.n()) }

// spanVerts measures the figure last drawn into s, one of n.
func spanVerts(s *GridSpan, n int) {
	v, stride := gpu.verts, max(gpu.stride, 3)
	step := max(len(v)/stride*n/spanVertsMost, 1) * stride
	for i := 0; i+2 < len(v); i += step {
		s.Add(v[i], v[i+1], v[i+2])
	}
}

// snugFit finds how near the camera can stand for the largest figure to fill
// its view: a grid's cells as measured into s, or a figure with an outline.
// It moves there over a few frames as a hand turns the figure.
func (vi *viewGrid) snugFit(mode string, s *GridSpan) {
	if soundView.snug(mode) {
		return
	}
	fill := float32(GridFill)
	if o := figureOutline(mode); o != nil && !latticeDraws(mode) && !vi.sweepsShape(mode) {
		fill = OutlineFill
		aspect := stageAspect(gpu.width, gpu.height)
		if cells := viewRects(); len(cells) > 1 && !vi.overlay {
			aspect = float32(cells[0][2]) / float32(max(cells[0][3], 1))
		}
		s = viewSpan(aspect, fill)
		for _, p := range o {
			s.Add(float32(p[0]), float32(p[1]), float32(p[2]))
		}
	} else if opening.fits(mode) {
		vi.snug.wait--
		if vi.snug.wait <= 0 || view.snug <= 0 || vi.snug.of != vi.snugOf(mode) {
			vi.snug.wait = fitGrowEvery
			s = opening.measure(mode, stageAspect(gpu.width, gpu.height))
		}
	} else if !vi.fitsCells(mode) {
		view.snug = 0
		view.middle = mgl32.Vec3{}
		return
	}
	c := &vi.snug
	if of := vi.snugOf(mode); c.of != of {
		c.of, c.want, view.snug = of, 0, 0
	}
	if s != nil && s.Span() > 0 {
		keep := float32(GridSpanKeep)
		if opening.fits(mode) {
			keep = float32(OpeningKeep(fitGrowEvery))
		}
		if run.paused {
			keep = 1
		}
		c.want = min(max(s.Span()/(fill*fovTan), c.want*keep, 2), fitDistMost)
	}
	middle := mgl32.Vec3{}
	if opening.fits(mode) {
		middle = opening.middle()
	}
	if view.snug == 0 {
		view.snug, view.middle = c.want, middle
		return
	}
	view.snug += (c.want - view.snug) * 0.2
	view.middle = view.middle.Add(middle.Sub(view.middle).Mul(0.2))
}

var grid = viewGrid{
	link:     true,
	colors:   newViewColors(),
	sweepIDs: []string{"", "#src", "#map"},
	sweepNames: []string{
		doc("grid-sweep=none"),
		doc("grid-sweep=src"),
		doc("grid-sweep=map"),
	},
	sweepRing:  []string{"—", "csrc", "cmap"},
	sweepHi:    1,
	labels:     true,
	paramLinks: map[string]bool{},
}

// wireViewGridDial hooks up the grid-size dial.
func (vi *viewGrid) wireViewGridDial() {
	sel := dom.Doc.Call("getElementById", "view-n")
	if !sel.Truthy() {
		return
	}
	apply := func() {
		if n, err := strconv.Atoi(sel.Get("value").String()); err == nil {
			vi.countF = float32(n)
		}
		// Focus can be past the end of a grid that just shrank, and the
		// panel has to follow whichever instance is now in play.
		if vi.focused >= vi.n() {
			vi.focused = 0
		}
		// The focus dial has one position per cell, so it is rebuilt
		// with the grid — before refocus, which reads grid.focused.
		vi.buildFocusDial()
		refocus()
		// After the rebuild, or the marking goes onto rows that are
		// about to be replaced.
		syncSweptMarks()
		// The camera was fitted to a full-canvas viewport; a cell of a grid
		// wants a different distance, and the fit is what knows how to pick
		// one.
		view.autoFitCamera()
	}
	dom.On(sel, "change", func(this js.Value, args []js.Value) any {
		apply()
		return nil
	})
	apply()
}

// ── which view the knobs drive, and whether they drive both ─────────────

// instanceFor returns the stereo instance a view draws.
func (vi *viewGrid) instanceFor(i int) *stereoInst {
	if vi.link || i < 0 || i >= len(viewInsts) {
		return viewInsts[0]
	}
	return viewInsts[i]
}

// focusedInst is the instance the panel drives: the focused view's when the
// views are split and unlinked, and view A's otherwise. With one view or
// with the two linked there is only one instance in play, and pointing the
// knobs at the other would be pointing them at something not on screen.
func (vi *viewGrid) focusedInst() *stereoInst {
	if !viewSplit() || vi.link {
		return viewInsts[0]
	}
	return vi.instanceFor(vi.focused)
}

// refocus points the panel at the right instance and rebuilds the rows.
//
// The rebuild is the whole mechanism. A parameter row binds to a field
// address when it is built, so moving `stereo` afterwards changes what the
// DRAW reads and not what a knob WRITES; only building the rows again
// against the new instance moves both.
func refocus() {
	stereo = grid.focusedInst()
	grid.applyFocusedColor()
	buildParamPanel(run.selectedMode)
}

// wireViewLinkSwitches hooks up Link and the A/B focus switch.
func (vi *viewGrid) wireViewLinkSwitches() {
	if sw := dom.Doc.Call("getElementById", "link-sw"); sw.Truthy() {
		dom.On(sw, "change", func(this js.Value, args []js.Value) any {
			vi.link = sw.Get("checked").Bool()
			refocus()
			return nil
		})
	}
	// Overlay: the cells drawn one over another (the Grid's O button).
	wireSwitch("grid-ovl", func(on bool) {
		vi.overlay = on
		// Overlaid, a cell is the whole canvas: refitted, as a change of
		// grid size is (fitDistFor).
		view.autoFitCamera()
	})
	// GRID's L: each cell's values in its corner (gridpoint_js.go). LBL REC
	// is the native rack's: the page records its canvas, and the labels are
	// DOM over it.
	wireSwitch("grid-lbl", func(on bool) { vi.labels = on })
	wireSwitch("grid-lbl-rec", func(bool) {})
	// FROM's G: a parameter's values in equal ratios.
	wireSwitch("grid-log", func(on bool) {
		vi.log = on
		gpu.staticDirty = true
		queueSweepReadouts()
	})
	// FROM's B: what the last press on a cell changed, put back. A press,
	// not a state: the switch springs back.
	wireSwitch("grid-back", func(on bool) {
		if on {
			gridBack()
			setSwitch("grid-back", false)
		}
	})
	vi.buildFocusDial() // wires the focus dial too, on the select it builds
}

// ── color per view ──────────────────────────────────────────────────────
//
// The color SOURCE and the MAP are package variables, because they apply to
// every mode rather than to any one of them — and that made them the one
// thing Link could not split. Two views of the same figure colored two ways
// is the comparison the split is most useful for (the same moment read as
// correlation and as stereo position, side by side), so they are per view
// too.
//
// Kept beside viewState rather than in it: viewState is the camera, which
// is still shared between the views, and putting a split field next to
// unsplit ones in the same struct would be a struct that is half per-view.
// When the camera splits these fold into it.
type viewColor struct {
	src  int // gradientSource
	cols int // gradientColors
}

func newViewColors() [viewMax]viewColor {
	var out [viewMax]viewColor
	for i := range out {
		out[i] = viewColor{src: 2, cols: 2}
	}
	return out
}

// colorFor returns the coloring a view draws with, which is the shared one
// while the views are linked.
func (vi *viewGrid) colorFor(i int) viewColor {
	if vi.link || i < 0 || i >= len(vi.colors) {
		return vi.colors[0]
	}
	return vi.colors[i]
}

// focusedColorIdx is which entry the gradient selects write to.
func (vi *viewGrid) focusedColorIdx() int {
	if !viewSplit() || vi.link {
		return 0
	}
	if vi.focused < 0 || vi.focused >= len(vi.colors) {
		return 0
	}
	return vi.focused
}

// noteGradientSource records a change the gradient select just made, so the
// focused view keeps it. Called from the select's own handler, after the
// global it drives has been set.
func (vi *viewGrid) noteGradientSource(n int) {
	if back.editing {
		return // the back layer's coloring is the globals while it is edited (backlayer_js.go)
	}
	vi.colors[vi.focusedColorIdx()].src = n
}

// noteGradientColors is the same for the map.
func (vi *viewGrid) noteGradientColors(n int) {
	if back.editing {
		return
	}
	vi.colors[vi.focusedColorIdx()].cols = n
}

// applyFocusedColor puts the focused view's coloring back into the globals
// and onto the two selects, so the panel reads what the focused view draws.
//
// The selects are set WITHOUT dispatching: their handlers would write
// straight back into the entry being read, which is harmless but circular,
// and updateGradientUI is what the handlers call anyway.
func (vi *viewGrid) applyFocusedColor() {
	c := vi.colors[vi.focusedColorIdx()]
	style.gradientSource, style.gradientColors = c.src, c.cols
	setSelectQuiet("gradient-source", c.src)
	setSelectQuiet("gradient-colors", c.cols)
	updateGradientUI()
}

// setSelectQuiet sets a select's value and refreshes the knob ring built
// over it, without running the select's change handler.
func setSelectQuiet(id string, v int) {
	el := dom.Doc.Call("getElementById", id)
	if !el.Truthy() {
		return
	}
	el.Set("value", strconv.Itoa(v))
	// What shows the value refreshes on input too (onShown), which is not
	// the change event the handler wants.
	dom.Fire(el, "input")
}

// ── the grid, and the sweep that makes it controllable ──────────────────
//
// Sixteen views are sixteen viewports, which is a loop. Sixteen views are
// also sixteen parameter sets, which is not a panel anyone can use — and
// that, not the rendering, is what limits how many there can be.
//
// So the grid is not N instruments configured by hand. It is ONE setting
// with one parameter varying across the cells: pick what varies and the
// range it covers, and the grid draws that parameter's space. Sixteen
// cells then need two controls rather than sixteen panels, and what you
// get is a contact sheet of a parameter — the same figure sixteen times,
// differing in one dimension, which is the thing worth looking at.
//
// This is the first PARAMETER SOURCE other than a knob. A parameter's
// value for a cell comes from the knob, or from where the cell sits in the
// sweep; the modulation matrix is a third source that already exists, and
// linking is a fourth. They are the same idea and should end up sharing
// this path.

// viewMax is how many cells the grid may hold. Sixteen is four by four,
// which is as many as a figure stays legible in on a normal screen.
const viewMax = GridMax

// viewCounts are the grid sizes the dial offers, by its value: squares, two,
// the side-by-side comparison, and strips and two- and three-row sheets.
var viewCounts = GridCounts

var viewCountNames = []string{
	"1 — a single view",
	"2 — side by side",
	"4 — two by two",
	"9 — three by three",
	"16 — four by four",
	"3 — a strip of three",
	"6 — three by two",
	"8 — four by two",
	"12 — four by three",
}

var viewCountRing = GridCountRing

// n is how many cells are drawn.
func (vi *viewGrid) n() int { return GridCount(vi.countF) }

// ── the sweep: what varies across the grid ──────────────────────────────

// setSweepTargets rebuilds the three lists for a mode and reports whether
// anything changed.
//
// The lists are separate and bound by index, which is the shape of three
// bugs this panel has already had, so the names are made from the ids in
// ONE loop. The ring label is the parameter's own short label — the same
// text the knob under it carries — and the option name is that label plus
// the sentence the help table has for it, so the dial explains what it is
// about to vary rather than naming it twice.
func (vi *viewGrid) setSweepTargets(mode string) bool {
	// What is offered is the shared table's (grid.go), which a native rack
	// reads too; a named setting is a rotary of words and is not in it — its
	// cells would be unrelated pictures, not a range, and the coloring
	// sweeps are how that case is served.
	ids, ring := GridSweepTargets(mode, startSweepable(mode))
	names := make([]string, len(ids))
	for i, id := range ids {
		switch id {
		case SweepNone:
			names[i] = "none — every cell the same"
		case SweepSrc:
			names[i] = doc("grid-sweep=src")
		case SweepMap:
			names[i] = doc("grid-sweep=map")
		case SweepStart:
			// A flow's sweep is of where it starts (startsweep_js.go).
			names[i] = doc("grid-sweep=start")
		default:
			names[i] = ring[i] + " — across its range"
			if h := helpFor(id); h != "" {
				names[i] = ring[i] + " — " + h
			}
		}
	}

	if vi.sweepDialMode == mode && len(ids) == len(vi.sweepIDs) {
		same := true
		for i := range ids {
			if ids[i] != vi.sweepIDs[i] {
				same = false
				break
			}
		}
		if same {
			return false
		}
	}
	vi.sweepIDs, vi.sweepNames, vi.sweepRing = ids, names, ring
	vi.sweepDialMode = mode
	// The dial cannot stay where it was: position 4 of one mode's list is a
	// different parameter in another's, and silently sweeping something the
	// operator did not pick is worse than starting from none.
	vi.sweepParamF, vi.sweep2ParamF = 0, 0
	return true
}

// sweepTarget is the id the across-the-grid sweep varies, sweepTarget2 the
// id the down-the-grid one varies. Either is "" for none.
func (vi *viewGrid) sweepTarget() string { return vi.sweepTargetOf(vi.sweepParamF) }

// The down axis yields to the across one when both name the same thing. A
// grid whose rows and columns vary the SAME parameter is not a comparison:
// every cell on a diagonal would be identical and the sheet would say
// nothing that a strip did not already say. Refused here, in the one place
// that answers "what does this axis vary", rather than by disabling
// options in the dial — the dial is rebuilt per mode and would have to
// re-derive it, and an axis that is off must read as off everywhere,
// including to the marking code.
func (vi *viewGrid) sweepTarget2() string {
	if id := vi.sweepTargetOf(vi.sweep2ParamF); id != vi.sweepTarget() {
		return id
	}
	return ""
}

func (vi *viewGrid) sweepTargetOf(f float32) string {
	return vi.sweepIDs[clampSel(f, len(vi.sweepIDs)-1)]
}

// sweepCellT is where cell i of n sits on each axis as a fraction of its
// target's range: FROM to TO, carried along by the drift (GridSweep.CellT).
func sweepCellT(i, n int) (across, down float32) {
	cols, _ := grid.shapeOf(n)
	return grid.sweepNow().CellT(i, n, cols)
}

// applySweep sets cell i's swept values — both axes — and returns a
// function that puts back what it changed.
//
// Restored rather than left, because the sweep is a SOURCE for a value and
// not a new value: the knob still holds what the operator set, and turning
// the sweep off has to give that back rather than whatever the last cell
// happened to be.
//
// The two axes undo in reverse order. It costs nothing here, since no two
// axes may name the same target, but an undo that runs forwards is a
// restore that stops being correct the first time they overlap, and that
// is not a thing to leave for later to discover.
func applySweep(mode string, i, n int) func() {
	if n <= 1 {
		return func() {}
	}
	cols, _ := grid.shapeOf(n)
	sheet := grid.sweepNow()
	sheet.Model = mode
	at := sheet.Cell(i, n, cols)
	undoA := grid.applySweepAxis(mode, at[0])
	undoB := grid.applySweepAxis(mode, at[1])
	return func() {
		undoB()
		undoA()
	}
}

// applySweepAxis applies what one axis holds in a cell.
func (vi *viewGrid) applySweepAxis(mode string, at SweepPoint) func() {
	id := at.ID
	switch id {
	case SweepNone:
		return func() {}
	case SweepSrc:
		prev := style.gradientSource
		style.gradientSource = at.Entry
		return func() { style.gradientSource = prev }
	case SweepMap:
		prev := style.gradientColors
		style.gradientColors = at.Entry
		return func() { style.gradientColors = prev }
	case SweepStart:
		// Not a value to set: each cell's trajectory reads where it starts
		// (startEps) as it is drawn.
		return func() {}
	}

	// The instance field first, the mode table's pointer second. They are
	// the same value for every model but the stereo embedding, which is the
	// one with a per-cell instance: there the table's pointer names the
	// FOCUSED instance, and writing through it would sweep one cell's
	// parameter n times instead of each cell's once.
	v, ok := SweepValue(mode, id, at.T, vi.log)
	if !ok {
		return func() {}
	}
	if SweepColors(id) {
		return sweepColorValue(id, v)
	}
	f := stereo.field(id)
	if f == nil {
		f = paramValue(mode, id)
	}
	if f == nil {
		return func() {}
	}
	prev := *f
	*f = v
	// A cached mesh is a picture of the PREVIOUS cell's value. Geometry is
	// the one family that keeps its vertices between frames, so a swept
	// grid of it has to pay for a rebuild per cell — which is what the
	// operator asked for by pointing the sweep at a shape.
	if modeInfo[mode].Class == ClassGeometry {
		gpu.staticDirty = true
		return func() {
			*f = prev
			gpu.staticDirty = true // and back to the knob's own shape
		}
	}
	return func() { *f = prev }
}

// sweepColorValue puts color setting id at v for a cell, and returns a
// function that puts back what it was.
func sweepColorValue(id string, v float32) func() {
	set := func(f *float32) func() {
		prev := *f
		*f = v
		return func() { *f = prev }
	}
	switch id {
	case "rainbow-freq":
		return set(&style.gradientFreq)
	case "palette-shift":
		return set(&gradientShift)
	}
	swatch := map[string]*[3]float32{
		"ck-color-base-hue": &style.baseColor, "ck-color-mid-hue": &style.midColor, "ck-color-top-hue": &style.topColor,
	}[id]
	if swatch == nil {
		return func() {}
	}
	prev := *swatch
	level := paramSliderValue(strings.TrimSuffix(id, "hue") + "lvl")
	*swatch = KnobColor(float64(v), level)
	uploadSwatches()
	return func() {
		*swatch = prev
		uploadSwatches()
	}
}

// wireSweepDial brings the sweep marks up to date. The dials themselves are
// wired where they are built; see buildOneSweepDial.
func (vi *viewGrid) wireSweepDial() {
	syncSweepCells()
	syncSweptMarks()
}

// wireOneSweepDial hooks one axis's select to the index it drives. The
// select is the same one every rebuild refills, so the listener is keyed
// and replaces the last build's (dom.OnAs).
func wireOneSweepDial(sel js.Value, into *float32) {
	dom.OnAs(sel, "change", "sweep", func(this js.Value, args []js.Value) any {
		if n, err := strconv.Atoi(sel.Get("value").String()); err == nil {
			*into = float32(n)
		}
		// A start sweep begins again from the start whenever it is chosen,
		// rather than resuming trajectories left running when it was not.
		starts.invalidate()
		// A swept parameter is no longer the knob's to set, and a knob that
		// looks live while a sweep overrides it is the panel lying. The
		// rebuild is what carries the swept marking onto the row.
		buildParamPanel(run.selectedMode)
		syncSweepCells()
		syncSweptMarks()
		return nil
	})
}

// ── saying so on the knob ───────────────────────────────────────────────

// sweepActive reports whether anything is actually being swept: a target
// AND more than one cell to spread it over. A sweep set on a single view
// changes nothing, and must not be announced as though it had.
func sweepActive() bool {
	return grid.n() > 1 && (grid.sweepTarget() != "" || grid.sweepTarget2() != "")
}

// sweptCell finds the panel cell for the swept parameter.
//
// By DOM lookup rather than by threading a flag through each builder,
// because the control the sweep names is built in three different places —
// the parameter grid, the Colors module's src dial, its map dial — and a
// rule that has to be re-implemented per builder is a rule that will be
// missing from the fourth one. Every one of them puts the control's id on
// an element inside its cell, so the cell is one closest() away.
func sweptCell(id string) js.Value {
	switch id {
	case "":
		return js.Undefined()
	case "#src":
		return dom.Doc.Call("getElementById", "src-cell")
	case "#map":
		return dom.Doc.Call("getElementById", "map-cell")
	default:
		el := dom.Doc.Call("getElementById", id)
		if !el.Truthy() {
			return js.Undefined()
		}
		return el.Call("closest", ".punit, .pcell")
	}
}

// syncSweptMarks puts the swept marking on that cell and takes it off
// every other.
//
// A knob whose value the sweep is overriding is a knob that no longer says
// what is on screen, and a panel that does not admit that is a panel
// lying: every dimension added to this instrument has to be visible on the
// control it acts on, or the operator is reading a surface that has quietly
// stopped describing the sound. The marking is the sweep's arrow and a rim
// around the cell, and the cell's own tooltip says what the knob now means
// — the CENTER of nothing, since the ends come from the from/to knobs.
func syncSweptMarks() {
	// Clear first, unconditionally: the target moves, the grid collapses to
	// one cell, the panel rebuilds. All three leave a mark somewhere it no
	// longer belongs.
	for _, sel := range []string{".swept", ".sweptmark"} {
		old := dom.Doc.Call("querySelectorAll", sel)
		for i := range old.Length() {
			el := old.Index(i)
			if sel == ".swept" {
				el.Get("classList").Call("remove", "swept")
				continue
			}
			if p := el.Get("parentNode"); p.Truthy() {
				p.Call("removeChild", el)
			}
		}
	}
	if !sweepActive() {
		return
	}
	// The arrow is the axis: across the grid, or down it. Two knobs both
	// wearing "⇢" would say they vary together, which is the one thing the
	// grid is built to show they do not.
	markSwept(grid.sweepTarget(), "⇢", "across the grid, left to right")
	markSwept(grid.sweepTarget2(), "⇣", "down the grid, top to bottom")
}

// markSwept puts one axis's marking on the cell of the control it varies.
func markSwept(id, arrow, dir string) {
	cell := sweptCell(id)
	if !cell.Truthy() {
		return
	}
	cell.Get("classList").Call("add", "swept")
	m := dom.Doc.Call("createElement", "span")
	m.Set("className", "sweptmark")
	m.Set("textContent", arrow)
	m.Set("title", docf("grid-swept", "dir", dir))
	cell.Call("appendChild", m)
}

// syncSweepCells blanks the sweep's range readouts while no sweep is set.
// The knobs stay, bright and turnable, so the Grid module does not change
// shape as the sweep is set and cleared (setCellBlank).
func syncSweepCells() {
	on := grid.sweepTarget() != "" || grid.sweepTarget2() != ""
	for _, id := range []string{"sweep-lo-cell", "sweep-hi-cell"} {
		setCellBlank(dom.Doc.Call("getElementById", id), !on)
	}
	// And they read in the swept parameter's units, or as fractions.
	queueSweepReadouts()
}

func (vi *viewGrid) buildSweepDial() {
	dom.RebuildInto(&vi.sweepDialFuncs, func() {
		// Both axes, one arena: they are rebuilt together, by the same mode
		// change, from the same target lists.
		vi.buildOneSweepDial("sweep-p", &vi.sweepParamF)
		vi.buildOneSweepDial("sweep2-p", &vi.sweep2ParamF)
	})
}

// buildOneSweepDial fills one axis's select, rings it and wires it.
func (vi *viewGrid) buildOneSweepDial(selID string, into *float32) {
	sel := dom.Doc.Call("getElementById", selID)
	holder := dom.Doc.Call("getElementById", selID+"-stack")
	if !sel.Truthy() || !holder.Truthy() {
		return
	}
	at := *into
	sel.Set("innerHTML", "")
	for i, name := range vi.sweepNames {
		opt := dom.Doc.Call("createElement", "option")
		opt.Set("value", strconv.Itoa(i))
		opt.Set("textContent", vi.sweepRing[i])
		opt.Set("title", name)
		sel.Call("appendChild", opt)
	}
	sel.Set("value", strconv.Itoa(clampSel(at, len(vi.sweepIDs)-1)))
	sel.Get("style").Set("display", "none")

	// The options are this model's parameters, so the ring prints none of
	// them (ledSelector): the display names the one it is on.
	names := make([]string, len(vi.sweepRing))
	for i, r := range vi.sweepRing {
		if r == "—" {
			r = "none"
		}
		names[i] = r
	}
	selectorReadout(holder, sel, names)
	wireOneSweepDial(sel, into)
}

// syncSweepDialMode rebuilds the dial when the mode's parameters have
// changed under it. Called from the panel rebuild, which is the one thing
// that happens on every mode change.
func syncSweepDialMode(mode string) {
	if !grid.setSweepTargets(mode) {
		return
	}
	grid.buildSweepDial()
	syncSweepCells()
	syncSweptMarks()
}

// paramValue is a mode parameter's value pointer, for the models that keep
// one copy of it rather than one per view.
func paramValue(mode, id string) *float32 {
	for _, pd := range attractorParams[mode] {
		if pd.ID == id {
			return pd.Value
		}
	}
	return nil
}

// focusLabels names the cells: A, B, C … in the order viewRects lays them
// out, which is reading order from the top left.
func focusLabels(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = string(rune('A' + i))
	}
	return out
}

// buildFocusDial gives the focus select one position per cell of the
// CURRENT grid, and is dark when there is only one cell to focus.
//
// A two-position A/B switch was right when Views drew the model twice. A
// sixteen-cell sheet with a switch that can only reach two of them is a
// panel that cannot drive what it is showing, so the control follows the
// grid — the same rule as the sweep dial, for the same reason.
func (vi *viewGrid) buildFocusDial() { dom.RebuildInto(&vi.focusDialFuncs, vi.buildFocusDialInto) }

func (vi *viewGrid) buildFocusDialInto() {
	sel := dom.Doc.Call("getElementById", "focus-n")
	holder := dom.Doc.Call("getElementById", "focus-n-stack")
	if !sel.Truthy() || !holder.Truthy() {
		return
	}
	n := vi.n()
	setCellBlank(dom.Doc.Call("getElementById", "focus-n-cell"), n <= 1)
	labels := focusLabels(n)
	sel.Set("innerHTML", "")
	for i, l := range labels {
		opt := dom.Doc.Call("createElement", "option")
		opt.Set("value", strconv.Itoa(i))
		opt.Set("textContent", l)
		opt.Set("title", l+" — cell "+strconv.Itoa(i+1)+" of "+strconv.Itoa(n)+
			", counting from the top left")
		sel.Call("appendChild", opt)
	}
	if vi.focused >= n {
		vi.focused = 0
	}
	sel.Set("value", strconv.Itoa(vi.focused))
	sel.Get("style").Set("display", "none")

	// Its positions follow the grid, so the ring prints none of them
	// (ledSelector): the display names the cell.
	selectorReadout(holder, sel, labels)
	dom.OnAs(sel, "change", "focus", func(js.Value, []js.Value) any {
		if n, err := strconv.Atoi(sel.Get("value").String()); err == nil {
			vi.focused = n
		}
		refocus()
		return nil
	})
}

// ── per-control link ────────────────────────────────────────────────────
//
// Link is one switch: on, every cell is view A; off, every cell is its own
// instrument. That is the right pair of ends and the wrong granularity for
// the thing people actually want, which is "these two settings differ and
// everything else is the same". Unlinked, you had to set every other knob on
// every cell by hand to get there, and keep them in step afterwards.
//
// So Link keeps its meaning as the default for a control, and any individual
// control can be pinned back to view A's copy. It is the same mechanism the
// sweep uses — a value applied for one cell's pass and put straight back —
// because it is the same KIND of thing: the parameter's source for this pass
// is somewhere other than this cell's own knob.

// perControlLinkLive reports whether per-control link can do anything: it
// needs several cells that are NOT already all one instrument.
func (vi *viewGrid) perControlLinkLive() bool { return viewSplit() && !vi.link }

// applyLinks pins this cell's linked controls to view A's copies for the
// pass, and returns a function that puts the cell's own values back.
//
// Cell 0 IS view A, so it is left alone — copying a value onto itself and
// restoring it is work with no effect, and doing it anyway would make the
// undo order matter where it does not.
func (vi *viewGrid) applyLinks(mode string, i int) func() {
	if i <= 0 || !vi.perControlLinkLive() || len(vi.paramLinks) == 0 {
		return func() {}
	}
	inst, a := vi.instanceFor(i), viewInsts[0]
	if inst == a {
		return func() {}
	}
	type held struct {
		p *float32
		v float32
	}
	var saved []held
	for _, pd := range attractorParams[mode] {
		if !vi.paramLinks[pd.ID] {
			continue
		}
		dst, src := inst.field(pd.ID), a.field(pd.ID)
		if dst == nil || src == nil {
			continue
		}
		saved = append(saved, held{dst, *dst})
		*dst = *src
	}
	if len(saved) == 0 {
		return func() {}
	}
	return func() {
		for _, s := range saved {
			*s.p = s.v
		}
	}
}

// linkMarkSel is the badge that says a control is pinned to view A, and the
// click target that pins and unpins it.
const linkMarkSel = "linkmark"

// syncLinkMarks puts a link badge on every control that can be linked, and
// takes them all off when there is nothing to link.
//
// Placed by DOM lookup for syncSweptMarks's reason: the controls are built in
// several places and a rule re-implemented per builder is a rule that will be
// missing from one of them. Rebuilt with the panel, so the click closures go
// in the panel's own arena and die with the DOM they are attached to.
func syncLinkMarks() {
	old := dom.Doc.Call("querySelectorAll", "."+linkMarkSel)
	for i := range old.Length() {
		el := old.Index(i)
		if p := el.Get("parentNode"); p.Truthy() {
			p.Call("removeChild", el)
		}
	}
	if !grid.perControlLinkLive() {
		return
	}
	for _, pd := range attractorParams[run.selectedMode] {
		// Only controls this model keeps per view can be linked. A parameter
		// with no per-instance field is already one copy for every cell, and
		// a badge offering to link it would be a badge that does nothing.
		if viewInsts[0].field(pd.ID) == nil {
			continue
		}
		el := dom.Doc.Call("getElementById", pd.ID)
		if !el.Truthy() {
			continue
		}
		cell := el.Call("closest", ".punit, .pcell")
		if !cell.Truthy() {
			continue
		}
		grid.addLinkMark(cell, pd.ID)
	}
}

// addLinkMark hangs one badge on one cell.
func (vi *viewGrid) addLinkMark(cell js.Value, id string) {
	on := vi.paramLinks[id]
	m := dom.Doc.Call("createElement", "span")
	cls := linkMarkSel
	if on {
		cls += " on"
	}
	m.Set("className", cls)
	if on {
		m.Set("textContent", "⚭") // a closed link
		m.Set("title", doc("grid-linked"))
	} else {
		m.Set("textContent", "⚮") // a broken one
		m.Set("title", doc("grid-unlinked"))
	}
	cell.Get("classList").Call("add", "linkable")
	dom.On(m, "click", func(this js.Value, a []js.Value) any {
		if len(a) > 0 {
			a[0].Call("stopPropagation")
			a[0].Call("preventDefault")
		}
		if vi.paramLinks[id] {
			delete(vi.paramLinks, id)
		} else {
			vi.paramLinks[id] = true
		}
		// Only the badges move; the rows themselves are unchanged, and
		// rebuilding the panel here would destroy the element the click is
		// still inside.
		syncLinkMarks()
		// The pinned set is part of the state a link carries, and nothing
		// else here writes the URL — a control changed without the address
		// bar following is a link that quietly restores something else.
		perma.syncPermalinkNow()
		return nil
	})
	cell.Call("appendChild", m)
}

// linkedParamList serializes the linked set for the permalink, sorted so the
// same state always produces the same link.
func (vi *viewGrid) linkedParamList() string {
	if len(vi.paramLinks) == 0 {
		return ""
	}
	ids := make([]string, 0, len(vi.paramLinks))
	for id, on := range vi.paramLinks {
		if on {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return strings.Join(ids, ".")
}

// setLinkedParamList restores it.
func (vi *viewGrid) setLinkedParamList(s string) {
	for k := range vi.paramLinks {
		delete(vi.paramLinks, k)
	}
	for id := range strings.SplitSeq(s, ".") {
		if id != "" {
			vi.paramLinks[id] = true
		}
	}
}

// redrawTrace draws again the trace the last cell drew, in this cell's
// colors: the frame it showed, not a further step of the model.
func redrawTrace() {
	t := gpu.lastTrace
	if !gpu.program.IsUndefined() {
		glctx.GL.Call("useProgram", gpu.program)
	}
	if gpu.ready {
		setTraceUniforms(false)
	}
	gpu.bindTraceArray()
	gpu.traceDraw(t.mode, t.first, t.n)
}
