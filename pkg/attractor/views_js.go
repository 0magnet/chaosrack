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
	if !run.paused {
		gridDriftStep()
		pausedCells.forget()
	}
	gridPageFollow()
	gridPagerSync()
	rects := viewRects()
	n := grid.n()
	sheet := grid.sweepNow()
	cols, _ := grid.shape()
	// A loop's only layer has the one view, and is still drawn as its cell.
	if _, layer := sheet.LoopLayer(0, n, cols); len(rects) == 1 && !layer {
		generateForMode(mode)
		grid.fitFollow(mode, 0)
		grid.snugFit(mode, nil)
		gridLabelsSync()
		return
	}
	span := grid.spanBegin(mode, rects[0])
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
	// A cell with constants of its own draws a path of its own
	// (gridpaths_js.go), after the ones that share: those may be replays.
	own, ownCount := grid.cellPaths(mode, n)
	// One with a model of its own shares nothing with them (gridmodels_js.go).
	apart, apartCount, apartPaths := grid.cellsApart(mode, n)
	if apartCount > 0 {
		stages.frameBegin()
	}
	paths.frame(mode, ownCount, apartPaths)
	replay := isAttractorMode(mode) && !isAudioEmbedding(mode) &&
		!startSweepOn(mode) && !ring.on && !sect.on && !crtBeam() && !scopeFaceOn()
	if !run.paused {
		gpu.lastTrace.ok = false
	}
	// And every cell at the frame's rainbow, which moves on once a frame.
	phase := style.gradientPhase
	glctx.GL.Call("enable", glctx.Types.ScissorTest)
	order, unseen := gridPassOrder(own, apart, len(rects))
	if unseen && isAttractorMode(mode) && !run.paused {
		// Every cell has a path of its own: the shared one still runs, for
		// what goes by it (λ, HOLD's readout, Model Out, a link).
		viewPass = 0
		glctx.GL.Call("scissor", 0, 0, 0, 0)
		setViewport(rects[0])
		generateForMode(mode)
		if span != nil {
			spanVerts(span, n)
		}
		passFirst = false
	}
	for _, i := range order {
		r := rects[i]
		// Overlaid, replayed cells are the one trace drawn again where it
		// already is: the first is the whole picture.
		if replay && grid.overlay && !passFirst && !own[i] && !apart[i] {
			continue
		}
		if sheet.Empty(i, n, cols) && !apart[i] {
			continue // the list of maps or sources ended before it
		}
		// The sweep is a SOURCE for one parameter rather than a value of
		// it: applied for this cell and put straight back, so the knob
		// still holds what the operator set. What was set for the cell by
		// hand goes over it, the same way.
		restore := applySweep(mode, i, n)
		undo := grid.cellApply(mode, i)
		viewPass = i

		passTint = sheet.Tint(i, n, cols, grid.overlay)
		if grid.hand.cells.GridCellColored(i) {
			passTint = nil
		}
		glctx.GL.Call("scissor", r[0], r[1], r[2], r[3])
		setViewport(r)
		switch {
		case apart[i]:
			style.gradientPhase = phase
			stages.draw(i, grid.hand.cells.Model(i, mode), r)
		case run.paused && !own[i] && isAttractorMode(mode) && surfaceModes[mode] == nil && !swarm.on:
			style.gradientPhase = phase
			pausedCells.draw(mode, i, replay)
		case replay && !own[i] && !passFirst && gpu.lastTrace.ok:
			redrawTrace()
		default:
			end := func() {}
			if own[i] {
				end = paths.begin(mode, i, false)
			}
			style.gradientPhase = phase
			generateForMode(mode)
			if grid.sweepsShape(mode) {
				reach = max(reach, figureReach())
			}
			// A path of a cell's own is fitted to the shared one's box.
			if span != nil && !own[i] {
				spanVerts(span, n)
			}
			end()
		}
		passFirst = false
		undo()
		restore()
	}
	tinted := passTint != nil
	viewPass, passTint, passFirst = -1, nil, true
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

// gridPassOrder is the order cells are drawn in: those that share a trace, so
// that it can be replayed, then those with a path of their own, then those with
// a model of their own. unseen is a shared path that no cell shows.
func gridPassOrder(own, apart [GridMax]bool, cells int) (order []int, unseen bool) {
	order, unseen = make([]int, 0, cells), true
	for turn := range 3 {
		for i := range cells {
			at := 0
			switch {
			case apart[i]:
				at = 2
			case own[i]:
				at = 1
			}
			if at == turn {
				order, unseen = append(order, i), unseen && at > 0
			}
		}
	}
	return order, unseen
}

// pausedGrid is what the cells of a paused grid show, where each has a trace of
// its own that the next frame would run on: a start sweep's, a sound's.
type pausedGrid struct {
	verts [GridMax][]float32
	mode  [GridMax]js.Value
	of    [GridMax]string
}

var pausedCells pausedGrid

// forget lets the traces kept go, once the grid runs again.
func (p *pausedGrid) forget() {
	if p.of != [GridMax]string{} {
		*p = pausedGrid{}
	}
}

// draw draws cell i of a paused grid as it stood. replay is set where every
// cell shows the one trace.
func (p *pausedGrid) draw(mode string, i int, replay bool) {
	switch {
	case densityShowing(mode):
		drawDensityQuad()
		return
	case ring.redraw(mode):
		return
	case replay && gpu.lastTrace.ok:
		redrawTrace()
		return
	}
	of := mode + "|" + strconv.Itoa(grid.n()) + "|" + strconv.Itoa(sim.steps)
	if p.of[i] != of {
		generateForMode(mode)
		p.of[i], p.verts[i], p.mode[i] = of, append([]float32(nil), gpu.verts...), gpu.lastTrace.mode
		return
	}
	if scopeFaceOn() {
		drawScopeGraticule(view.fitExtent)
	}
	glctx.GL.Call("useProgram", gpu.program)
	setTraceUniforms(false)
	center, ready := sim.centerOffset, sim.centerReady
	sim.centerOffset, sim.centerReady = [3]float32{}, true // they were centered when they were kept
	gpu.uploadVerticesOnly(p.verts[i], p.mode[i], len(p.verts[i])/4)
	sim.centerOffset, sim.centerReady = center, ready
}

// differsBy reports whether id is one of mode's own swept parameters.
func differsBy(mode, id string) bool {
	return slices.ContainsFunc(GridSweepParams[mode], func(p GridParam) bool { return p.ID == id })
}

var (
	// viewPass is the cell drawViewPasses is drawing, or -1 outside it.
	viewPass = -1
	// passFirst is set in a frame's first pass, for what is done once a frame.
	passFirst = true
	// passTint is the colors the cell being drawn is drawn in, or nil
	// for its own coloring (setTraceUniforms).
	passTint *GridTint
)

// viewGrid is the grid of views of one model and the parameter sweep across
// it.
type viewGrid struct {
	// hand is what is set by hand in single cells, and FOCUS
	// (gridcells_js.go).
	hand gridHand

	// overlay draws the cells one over another on the whole canvas instead
	// of side by side (the Grid's O button). A start sweep of two, overlaid,
	// is the model and a copy started ε away, coming apart on top of it.
	overlay bool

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
}

// sweepsShape reports whether the cells differ in one of mode's own
// parameters, by a sweep or by hand, so their figures are of different sizes.
// Those of a flow or a map are not: each is fitted to its cell (gridpaths.go).
func (vi *viewGrid) sweepsShape(mode string) bool {
	return vi.n() > 1 && !latticeDraws(mode) && !GridPathed(mode) &&
		(differsBy(mode, vi.sweepTarget()) || differsBy(mode, vi.sweepTarget2()) || vi.hand.cells.Figures(mode, vi.n()))
}

// fitGrowEvery is how many frames pass between looks at whether the figure
// has outgrown its fit.
const fitGrowEvery = 15

// fitGrowRoom is how much larger than the figure the new fit is: room to
// grow until the next look.
const fitGrowRoom = 1.1

// fitGrow stands the camera back from a figure that has run on past its fit,
// so a grid's cells do not cut it off. A map is followed in one view too:
// its constants can be such that it spreads.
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
	as := vi.sweepNow().FittedAs(vi.n()) + vi.hand.cells.Signature(mode, vi.n()) + strconv.FormatBool(vi.log) + strconv.FormatBool(vi.overlay)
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

	outline OutlineSpan
}

// spanVertsMost is about how many points of the figures are measured.
const spanVertsMost = 12000

// fovTan is the tangent of half the camera's field of view, 45 degrees.
const fovTan = 0.41421356

// figureOutline is the outline of mode's figure at its largest (Outlined), or
// nil for one that has none to say.
func figureOutline(mode string) [][3]float64 {
	if mode == modelCoupledPair.Key && coupledPage.pair != nil {
		return coupledPage.pair.Outline()
	}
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
	angle, turning := viewTurning()
	return NewGridSpan(view.ball.orient, angle, turning, aspect, fill*fovTan)
}

// viewTurning is the angles about X, Y and Z the view is at, and which of them
// it turns about.
func viewTurning() (angle [3]float32, turning [3]bool) {
	c := &view.ctl
	return [3]float32{view.angleX, view.angleY, view.angleZ}, [3]bool{c.spinX != 0, c.spinY != 0 || c.autoRotate, c.spinZ != 0}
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
	fill := float32(GridFill)
	if o := figureOutline(mode); o != nil && !latticeDraws(mode) && !vi.sweepsShape(mode) {
		fill = OutlineFill
		aspect := stageAspect(gpu.width, gpu.height)
		if cells := viewRects(); len(cells) > 1 && !vi.overlay {
			aspect = float32(cells[0][2]) / float32(max(cells[0][3], 1))
		}
		angle, turning := viewTurning()
		s = vi.snug.outline.Of(o, view.ball.orient, angle, turning, aspect, fill*fovTan)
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
			keep = 1 // it holds, whatever the figure does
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

	sweepIDs: []string{"", "#src", "#map"},
	sweepNames: []string{
		doc("grid-sweep=none"),
		doc("grid-sweep=src"),
		doc("grid-sweep=map"),
	},
	sweepRing: []string{"—", "csrc", "cmap"},
	sweepHi:   1,
	labels:    true,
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
		// The focus dial has one position per cell, so it is rebuilt with
		// the grid. Past the end of one that shrank, it is on all cells.
		was := vi.hand.cells.Focus
		vi.hand.cells.Within(vi.n())
		vi.buildFocusDial()
		if vi.hand.cells.Focus != was {
			vi.cellsShow()
		}
		buildParamPanel(run.selectedMode)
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

// wireGridSwitches hooks up the Grid's switches and the focus dial.
func (vi *viewGrid) wireGridSwitches() {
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
	// FOCUS's C: what was set by hand in the cell in focus, taken away. A
	// press too.
	wireSwitch("cell-clear", func(on bool) {
		if on {
			vi.cellsClear()
			setSwitch("cell-clear", false)
		}
	})
	vi.buildFocusDial() // wires the focus dial too, on the select it builds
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
		case SweepLoop:
			names[i] = doc("grid-sweep=loop")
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
	case SweepLoop:
		return loopEars.hear(mode, at.Entry)
	case SweepStart:
		// Not a value to set: each cell's trajectory reads where it starts

		// (startEps) as it is drawn.
		return func() {}
	}

	v, ok := SweepValue(mode, id, at.T, vi.log)
	if !ok {
		return func() {}
	}
	if SweepColors(id) {
		return sweepColorValue(id, v)
	}
	f := cellParam(mode, id)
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
	level := grid.sharedColor(strings.TrimSuffix(id, "hue") + "lvl")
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

// buildFocusDial gives the focus select a position for all cells and one for
// each cell of the CURRENT grid, and is dark when there is only one cell.
func (vi *viewGrid) buildFocusDial() { dom.RebuildInto(&vi.focusDialFuncs, vi.buildFocusDialInto) }

func (vi *viewGrid) buildFocusDialInto() {
	sel := dom.Doc.Call("getElementById", "grid-focus")
	holder := dom.Doc.Call("getElementById", "grid-focus-stack")
	if !sel.Truthy() || !holder.Truthy() {
		return
	}
	n := vi.n()
	setCellBlank(dom.Doc.Call("getElementById", "grid-focus-cell"), n <= 1)
	labels := GridFocusNames(n)
	sel.Set("innerHTML", "")
	for i, l := range labels {
		opt := dom.Doc.Call("createElement", "option")
		opt.Set("value", strconv.Itoa(i))
		opt.Set("textContent", l)
		title := doc("grid-focus=0")
		if i > 0 {
			title = l + " — cell " + strconv.Itoa(i) + " of " + strconv.Itoa(n) + ", counting from the top left"
		}
		opt.Set("title", title)
		sel.Call("appendChild", opt)
	}
	sel.Set("value", strconv.Itoa(vi.hand.cells.Focus))
	sel.Get("style").Set("display", "none")

	// Its positions follow the grid, so the ring prints none of them
	// (ledSelector): the display names the cell.
	selectorReadout(holder, sel, labels)
	dom.OnAs(sel, "change", "focus", func(js.Value, []js.Value) any {
		if n, err := strconv.Atoi(sel.Get("value").String()); err == nil {
			vi.focusSet(n)
		}
		return nil
	})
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
