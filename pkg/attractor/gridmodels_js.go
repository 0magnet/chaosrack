//go:build js && wasm && !canvasonly

package attractor

import (
	"strconv"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/go-gl/mathgl/mgl32"
)

// The page's half of the cells' own models (gridmodels.go). A cell with one is
// drawn after those that draw the rack's model, from buffers of its own, so
// that nothing of the rack's is written over: a cell without one costs, and
// looks, what it did.

// gridStage is one cell's own model on the page.
type gridStage struct {
	model   string
	run     *GridModel
	surface *surfaceMode // draws a sound's surface, or its beam
	upload  renderer     // the buffers, and what is in them
	sent    string       // the still figure they hold
	verts   []float32
	color   AudioColor
	beam    beamPath // the figure as Model Out goes round it
	traced  bool     // beam is of what upload holds
	fit     GridModelFit
	framed  int // the framing (gridPaths.framed) that run is of
	of      *gridStages
	figure  Figure              // what upload holds, but for a surface and a path
	solid   *rasterview.Surface // the surface drawn last
}

// stageNow is the one being drawn, nil for the rack's model.
var stageNow *gridStage

// gridStages are every cell's, and what they are given for a frame.
type gridStages struct {
	cells [GridMax]*gridStage

	frame   GridModelFrame
	at      float64 // the frame the sound was last taken in
	cursor  int
	strikes int
	seconds float64 // how long that frame is
	fresh   [4][]float32
	// inside has them be what the picture can have (NewInsideModel).
	inside bool
}

var stages = gridStages{cursor: tapUnjoined}

// gridStagesRestMS is how long the sound may have gone unread before a cell
// starts from what is heard now.
const gridStagesRestMS = 1000

// secondsNow is how long the frame is, for each of the models inside that are drawn in it.
func (g *gridStages) secondsNow() float64 {
	if run.paused {
		return 0
	}
	return g.seconds
}

// frameBegin takes the frame's sound and keys, once for every cell.
func (g *gridStages) frameBegin() {
	f := &g.frame
	if g.at != frameNowMs {
		seconds := min(max(frameNowMs-g.at, 0)/1000, 0.25)
		if frameNowMs-g.at > gridStagesRestMS {
			g.cursor, g.strikes = tapUnjoined, keys.strikes.Count()
			seconds = 1.0 / 60
		}
		g.at = frameNowMs
		g.seconds = seconds
		f.Seconds, f.Now, f.Rate = seconds, clockNow(), takensSourceRate()
		if g.fresh[0] == nil {
			for c := range g.fresh {
				g.fresh[c] = make([]float32, tapDrainCap)
			}
		}
		n := 0
		if tap.ready() {
			n = tap.readFour(&g.cursor, g.fresh)
		}
		for c := range f.Fresh {
			f.Fresh[c] = g.fresh[c][:max(n, 0)]
		}
		f.Struck = keys.strikes.Since(&g.strikes)
		f.Held = keys.sounding()
		f.Sweep = aud.rackBus().SweepPosition()
		gaFeeds.SampleRate = float64(aud.activeAudioSource().SampleRate())
	} else {
		f.Seconds = 0
	}
	if run.paused {
		f.Seconds = 0
	}
	f.Picture, f.Mono = cameraPicture, aud.activeAudioSource().Channels() < 2
	f.Trail, f.Steps, f.Scale = sim.steps, sim.speedSteps, float64(sim.speedScale)
	f.Cells = grid.n()
	f.Window, f.Feeds, f.Text, f.Follow, f.Rest = g.window, gaFeeds, ftext.str, lissKeysOn, style.beamRest
}

// window is the newest n samples the frame shows.
func (g *gridStages) window(n int) (left, right []float32) {
	n = min(n, tapRingSize, max(tap.head(), 0))
	if tap.ringL == nil || n <= 0 {
		return nil, nil
	}
	left, right = make([]float32, n), make([]float32, n)
	for i := range n {
		j := (tap.head() - n + i) % tapRingSize
		left[i], right[i] = tap.ringL[j], tap.ringR[j]
	}
	return left, right
}

// stage is cell i's, ready to draw model.
func (g *gridStages) stage(i int, model string) *gridStage {
	s := g.cells[i]
	if s == nil {
		s = g.stageMade()
		g.cells[i] = s
	}
	s.modelSet(model)
	return s
}

// stageMade is a stage with buffers and no model.
func (g *gridStages) stageMade() *gridStage {
	s, gl := &gridStage{of: g}, glctx.GL
	s.upload.aPosition, s.upload.aTrailT, s.upload.aDwell = gpu.aPosition, gpu.aTrailT, gpu.aDwell
	s.upload.vbuf, s.upload.ibuf = gl.Call("createBuffer"), gl.Call("createBuffer")
	s.upload.setupVertexArrays()
	return s
}

func (s *gridStage) modelSet(model string) {
	if s.model != model {
		s.model, s.sent, s.run, s.surface = model, "", nil, nil
		s.color, s.fit = NewAudioColor(), GridModelFit{}
		s.figure, s.solid = Figure{}, nil
		switch {
		case GridPathed(model):
		case s.of.inside:
			s.run = NewInsideModel(model)
		default:
			s.run = NewGridModel(model)
		}
		if s.run != nil && s.run.Sound != nil && (surfaceModes[model] != nil || insideSheeted(model)) {
			figure, _ := s.run.Sound.(SoundSurface)
			s.surface = &surfaceMode{key: model, figure: figure, cell: true}
			s.of.strikes = keys.strikes.Count()
		}
	}
}

// gridStagePass is how a stage is drawn.
type gridStagePass struct {
	path   int // the place of its path (gridPaths.cells)
	aspect float64
	// shown has its readouts on the panel, routed the Mod matrix move its knobs, and
	// refit has it framed anew with the rack's model.
	shown, routed, refit bool
	// turned has a drawing on a plane be turned as the view is, and sized is what it is
	// framed by, or nil.
	turned bool
	sized  func(GridModelFit) GridModelFit
	// again has it stand as it was drawn last.
	again bool
}

// draw draws cell i's own model in the viewport set for it, with the cell's
// values in force (cellApply).
func (g *gridStages) draw(i int, model string, rect [4]int) {
	g.stage(i, model).draw(gridStagePass{
		path: i, aspect: float64(rect[2]) / float64(max(rect[3], 1)), shown: i == grid.hand.cells.Cell(), routed: true, refit: true,
	})
}

// draw draws the stage's model in the viewport set, with its values in force.
func (s *gridStage) draw(p gridStagePass) {
	g, model := s.of, s.model
	if s.run == nil && !GridPathed(model) {
		return // one that stands only once: the label says so
	}
	if p.refit {
		if s.run != nil && s.framed != paths.framed {
			s.run.Reframe()
		}
		s.framed = paths.framed
	}
	stageNow = s
	was, center, settled, warm := gpu, sim.centerOffset, sim.centerReady, sim.centerWarmup
	sim.centerOffset, sim.centerReady = [3]float32{}, true
	defer func() {
		s.upload = gpu
		held := gpu.u
		gpu = was
		gpu.u = held // what the uniforms hold now
		sim.centerOffset, sim.centerReady, sim.centerWarmup = center, settled, warm
		gpu.gradientRangeSend()
		gpu.bindTraceArray()
		stageNow = nil
	}()
	own := &s.upload
	gpu.gradientRange = own.gradientRange
	gpu.vbuf, gpu.ibuf, gpu.dwell = own.vbuf, own.ibuf, own.dwell
	gpu.vaoTrail, gpu.vaoBeam, gpu.vaoStatic, gpu.traceArray = own.vaoTrail, own.vaoBeam, own.vaoStatic, own.traceArray
	gpu.verts, gpu.indices, gpu.indexMode, gpu.stride = own.verts, own.indices, own.indexMode, own.stride
	gpu.vertU8, gpu.vertF32, gpu.vertRoom = own.vertU8, own.vertF32, own.vertRoom
	gpu.lights, gpu.lightsNext, gpu.dwell.even = nil, nil, false

	if s.run == nil {
		s.path(p)
		return
	}
	if p.routed {
		defer restoreAudioModulation(pmod.collectAudioModulation(model))
	}
	s.run.Set(s.value)
	if v := viewBeam(); s.run.Fit().Flat && !p.turned {
		v = beampath.ViewFront
		g.frame.Rows = [3][3]float64{v.Across, v.Up, v.Toward}
	} else {
		g.frame.Rows = [3][3]float64{v.Across, v.Up, v.Toward}
	}
	if s.surface != nil {
		s.traced = false
		s.run.Hear(&g.frame)
		s.fit = p.fitted(s.run.Fit())
		defer view.cellPose(s.fit, p.aspect, p.turned)()
		s.traceBegin(s.fit)
		s.surface.frame(g.frame.Seconds)
		if p.shown {
			figureReadoutsWrite(s.run.Sound)
		}
		return
	}
	g.frame.Source = style.gradientSource
	if !p.again {
		s.figure = s.run.Next(&g.frame, s.value)
	}
	s.fit = p.fitted(s.run.Fit())
	defer view.cellPose(s.fit, p.aspect, p.turned)()
	s.traceBegin(s.fit)
	if s.run.stereo != nil {
		s.run.stereo.drawGraticule()
	}
	s.figureDraw(s.figure)
}

// value is where knob id of the model is.
func (s *gridStage) value(id string) float64 {
	if p := cellParam(s.model, id); p != nil {
		return float64(*p)
	}
	return 0
}

func (p *gridStagePass) fitted(fit GridModelFit) GridModelFit {
	if p.sized == nil {
		return fit
	}
	return p.sized(fit)
}

// path draws a flow or a map of the stage's own.
func (s *gridStage) path(p gridStagePass) {
	end := paths.begin(s.model, p.path, true)
	defer end()
	if p.routed {
		defer restoreAudioModulation(pmod.collectAudioModulation(s.model))
	}
	s.fit = p.fitted(GridPathModelFit(s.model, paths.cells[p.path].frame.Box))
	defer view.cellPose(s.fit, p.aspect, p.turned)()
	s.traceBegin(s.fit)
	paths.draw(s.model)
	if p.shown {
		holdShow(s.model)
	}
}

// traceBegin sets the trace's program for the cell: its colors, and what a
// color source of place runs between.
func (s *gridStage) traceBegin(f GridModelFit) {
	glctx.GL.Call("useProgram", gpu.program)
	gpu.gradientRange = [6]float32{
		float32(f.Low[0]), float32(f.High[0]), float32(f.Low[1]), float32(f.High[1]), float32(f.Low[2]), float32(f.High[2]),
	}
	gpu.gradientRangeSend()
	setTraceUniforms(false)
	gpu.setDepthCue(0, 1)
}

// colorsFill is the table of a color source of sound, from what the cell's
// figure is drawn from.
func (s *gridStage) colorsFill() [audioColorLUTSize]float32 {
	if NoteColored(s.model, style.gradientSource) {
		s.color.FillNotes()
		return s.color.lut
	}
	var signal, left, right []float32
	if s.run != nil {
		signal, left, right = s.run.Heard()
	}
	s.color.Fill(style.gradientSource, signal, left, right, s.of.frame.Rate, af.feat[audioColorFeature], af.feat["amp"], colorRangeLock, followK)
	return s.color.lut
}

// figureDraw draws fig from the cell's buffers.
func (s *gridStage) figureDraw(fig Figure) {
	if len(fig.Points) == 0 {
		return
	}
	t := &glctx.Types
	own := PictureClouded(s.model) || s.model == modelScanimate.Key && len(fig.Colors) > 0
	if own {
		gpu.ownColorsNext = true
	} else if len(fig.Colors) > 0 && passTint == nil && !phos.active() {
		c := fig.Colors[0]
		gpu.u.gradientColors.set1i(1)
		gradientEndsSet(c, c, c)
		defer restoreTraceColor()
	}
	if fig.Kind == FigureLines && len(fig.Ages) == 0 {
		if of := s.run.Changed(); of == "" || of != s.sent || gpu.staticDirty {
			s.traced = false
			s.sent = of
			s.verts = s.verts[:0]
			for _, p := range fig.Points {
				s.verts = append(s.verts, float32(p[0]), float32(p[1]), float32(p[2]))
			}
			gpu.staticDirty = true
			gpu.uploadBuffersIndexed(s.verts, fig.Edges, t.Line)
			return
		}
		gpu.staticDirty = false
		gpu.uploadBuffersIndexed(gpu.verts, gpu.indices, t.Line)
		return
	}
	s.traced = false
	mode := gpu.drawMode
	if fig.Kind == FigurePoints {
		mode = t.Points
	}
	s.verts = s.verts[:0]
	inv := 1 / float32(max(len(fig.Points)-1, 1))
	put := func(k int) {
		age := float32(k) * inv
		if k < len(fig.Ages) {
			age = fig.Ages[k]
		}
		if own {
			age = colorPacked(fig.Colors[k])
		}
		p := fig.Points[k]
		s.verts = append(s.verts, float32(p[0]), float32(p[1]), float32(p[2]), age)
	}
	if fig.Kind == FigureLines {
		mode = t.Line
		gpu.dwell.even = true // lines of a figure, and no beam's path
		for _, k := range fig.Edges {
			put(int(k))
		}
	} else {
		for k := range fig.Points {
			put(k)
		}
	}
	gpu.lightsNext = nil
	if fig.Kind == FigurePath && len(fig.Lights) == len(fig.Points) {
		gpu.lightsNext, mode = fig.Lights, t.LineStrip
	}
	gpu.uploadVerticesOnly(s.verts, mode, len(s.verts)/4)
}

// cellPose turns the camera to a cell with a model of its own until the
// function it returns is called: turned as the rack's is, at the zoom and the
// pan it is at, about the figure's middle, and as near as fit fills the cell. A
// drawing on a plane is face-on, unless it is turned too.
func (c *camera) cellPose(fit GridModelFit, aspect float64, turned bool) (undo func()) {
	was := c.modelMat
	turn := was.Mat3().Mat4()
	if fit.Flat && !turned {
		turn = mgl32.Ident4()
	}
	away := ZoomDist(c.initDist, c.snug, 0)
	c.cellScale = away * ViewTan / float32(fit.Span(aspect))
	mid := fit.Mid
	c.modelMat = turn.Mul4(mgl32.Scale3D(c.cellScale, c.cellScale, c.cellScale)).
		Mul4(mgl32.Translate3D(-float32(mid[0]), -float32(mid[1]), -float32(mid[2])))
	c.updateModelMatrix()
	return func() {
		c.modelMat, c.cellScale = was, 0
		c.updateModelMatrix()
	}
}

// ── the MODEL knob with a cell in focus ─────────────────────────────────

// panelMode is the model the panel's knobs are of: the focused cell's, or the
// rack's.
func (vi *viewGrid) panelMode() string {
	if i := vi.hand.cells.Cell(); i >= 0 {
		return vi.hand.cells.Model(i, run.selectedMode)
	}
	return run.selectedMode
}

// modelTakes is MODEL turned to model, and reports whether it was the focused
// cell's alone.
func (vi *viewGrid) modelTakes(model string) bool {
	h := &vi.hand
	if h.cells.Focus == 0 || back.editing || vi.n() <= 1 || !knownMode(model) {
		return false
	}
	h.cells.ModelSet(h.cells.Cell(), model, run.selectedMode,
		ModelColors{Src: vi.sharedWord(gridCellSource), Map: vi.sharedWord(gridCellMap)}, !opening.off)
	vi.modelShow()
	return true
}

// sharedWord is color ring id's position for every cell.
func (vi *viewGrid) sharedWord(id string) string { return strconv.Itoa(int(vi.sharedColor(id))) }

// modelShow has the panel show the model of the cell in focus, with its knobs.
func (vi *viewGrid) modelShow() {
	mode := vi.panelMode()
	vi.hand.panelOf = mode
	if ms := dom.Doc.Call("getElementById", "mode-select"); ms.Truthy() {
		ms.Set("value", editMode())
	}
	syncCategoryRotaries()
	if params := dom.Doc.Call("getElementById", "params"); params.Truthy() && mode != "custom" && run.selectedMode != "custom" && rowOf(mode) != "" {
		custom.buildEquationView(mode, params)
	}
	updateInfoOverlay()
	updateGradientUI()
	vi.cellChanged()
	vi.cellsShow()
	son.sync()
	perma.syncPermalinkNow()
}

// modelFollow is modelShow for a FOCUS that has gone to a cell of another model.
func (vi *viewGrid) modelFollow() {
	was := vi.hand.panelOf
	if was == "" {
		was = run.selectedMode
	}
	if was != vi.panelMode() {
		vi.modelShow()
	}
}

// modelsAny reports whether wants holds for the rack's model or a cell's own.
func (vi *viewGrid) modelsAny(wants func(model string) bool) bool {
	if wants(run.selectedMode) {
		return true
	}
	for i := range vi.n() {
		if vi.n() > 1 && vi.hand.cells.Apart(i, run.selectedMode) && wants(vi.hand.cells.OwnModel(i)) {
			return true
		}
	}
	return false
}

// apartNow reports whether some cell of the grid draws a model of its own.
func (vi *viewGrid) apartNow() bool {
	return vi.n() > 1 && vi.hand.cells.ApartCount(run.selectedMode, vi.n()) > 0
}

// cellsApart are the cells of n that are drawn from buffers of their own, and
// how many of them run a path. Beside a cell with a model of its own, the rack's
// XY is drawn so too: alone it has a program and the whole canvas for itself.
func (vi *viewGrid) cellsApart(mode string, n int) (apart [GridMax]bool, count, pathed int) {
	if !vi.apartNow() {
		return apart, 0, 0
	}
	for i := range min(n, GridMax) {
		model := vi.hand.cells.Model(i, mode)
		if model == mode && !isAudioMode(mode) {
			continue
		}
		apart[i] = true
		count++
		if GridPathed(model) {
			pathed++
		}
	}
	return apart, count, pathed
}

// ── Model Out ───────────────────────────────────────────────────────────

// modelHeard is the model Model Out plays: the focused cell's, or the rack's.
func (vi *viewGrid) modelHeard() string {
	if i := vi.hand.cells.Cell(); i >= 0 && vi.n() > 1 {
		return vi.hand.cells.Model(i, run.selectedMode)
	}
	return run.selectedMode
}

// stageOut plays the figure of the focused cell's own model: its waveform where
// it has one, a solid by the beam going round it, and any other by its trail.
func (v *modelVoice) stageOut(out *[3][]float32, n int, sr float64, mode string) {
	for c := range out {
		clear(out[c])
	}
	s := stages.cells[max(grid.hand.cells.Cell(), 0)]
	if s == nil || s.model != mode || s.run == nil {
		return
	}
	level := float64(modelOut.level) / 100
	if f, ok := s.run.Sound.(CycledFigure); ok {
		v.phase = CyclePlay(out, f.Cycle(), v.phase, modelSpeed(), level, sr)
		return
	}
	u := &s.upload
	if !hasModelOut(mode) || u.stride == 0 || len(u.verts) < 2*u.stride {
		return
	}
	if !beamGeometry(mode) {
		if v.scanTrail(out, n, sr, u.verts, len(u.verts)/4) {
			v.scale.Scale(out, n, level, sr)
		}
		return
	}
	switch {
	case s.traced:
	case u.stride == 3:
		s.beam.fromLines(u.verts, 3, u.indices, len(u.indices))
	case u.dwell.even:
		s.beam.fromLines(u.verts, 4, nil, len(u.verts)/4)
	default:
		s.beam.fromStrip(u.verts, u.lights, 0, len(u.verts)/4)
	}
	s.traced = true
	if len(s.beam.pts) < 2 {
		return
	}
	mid, size := s.fit.Mid, 1/max(s.fit.Reach, 1e-9)
	v.beamRound(out, n, sr, &s.beam, beamFrame{of: size, place: func(p [3]float32) [3]float64 {
		return [3]float64{(float64(p[0]) - mid[0]) * size, (float64(p[1]) - mid[1]) * size, (float64(p[2]) - mid[2]) * size}
	}})
}
