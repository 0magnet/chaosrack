package rackhost

import (
	"image"
	"math"
	"strings"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
)

// Cells of the Grid with a model of their own (attractor/gridmodels.go;
// gridmodels_js.go is the page's half). Such a cell's figure, frame and pose are
// its own, and the rack's model is drawn in the others as it always was.

// gridStages run the cells' own models, but for the flows and maps, whose paths
// gridHand has.
type gridStages struct {
	cells [attractor.GridMax]*attractor.GridModel
	frame attractor.GridModelFrame
	last  time.Time
	// read is the sound read up to, and strikes the keys struck.
	read    [2]int
	strikes int
	// beam is the beam round the focused cell's own figure, for Model Out.
	beam beamView
}

// gridStagesRest is how long the sound may have gone unread before a cell
// starts from what is heard now.
const gridStagesRest = time.Second

// frameNow takes the frame's sound and keys, once for every cell. Called with
// r.mu held.
func (g *gridStages) frameNow(r *Rack) {
	f, s := &g.frame, r.sound
	now := s.now()
	gap := now.Sub(g.last)
	f.Seconds = min(max(gap.Seconds(), 0), 0.25)
	left, right, a, b := s.fourSince(&g.read)
	f.Fresh = [4][]float32{left, right, a, b}
	f.Held = s.keysSounding()
	s.mu.Lock()
	f.Struck = s.keys.strikes.Since(&g.strikes)
	s.mu.Unlock()
	if gap > gridStagesRest {
		f.Seconds, f.Struck = 1.0/60, nil
		for c := range f.Fresh {
			f.Fresh[c] = f.Fresh[c][max(len(f.Fresh[c])-sampleRate/60, 0):]
		}
	}
	g.last = now
	if r.value("pause-sw") == "1" {
		f.Seconds = 0
	}
	f.Now, f.Rate, f.Window = now, sampleRate, s.window
	f.Trail = max(int(r.number("trail-slider")), 2)
	f.Steps, f.Scale = speedSteps(r.number("speed-slider"))
	f.Cells = r.cellCount()
	f.Sweep, f.Feeds = s.sweepPos(), r.graphicArtistFeeds()
	f.Picture = r.camPicture
	f.Text = strings.ToUpper(r.value("stext-in"))
	f.Follow = r.value(attractor.LissajousKeysID) == "1"
	f.Dots, f.Rest = r.value("use-points") == "1", r.beamRest()
}

// cellStage is what a cell with a model of its own is drawn by.
type cellStage struct {
	model string
	fit   attractor.GridModelFit
	// turn is the pose the scene is drawn at, and zoom the View module's.
	turn [3]float64
	zoom float64
}

// planStage works out cell i's own model for the frame, with p.over in force
// (Rack.cellOver). Called with r.mu held, after frameNow.
func (r *Rack) planStage(p *cellPlan, i int, model string) {
	p.stage = &cellStage{model: model}
	if !attractor.GridModelStands(model) {
		p.empty = true // the label says why
		return
	}
	if attractor.GridPathed(model) {
		p.consts, p.held = r.flowValues(), r.pathHeld(model)
		return
	}
	g := &r.grid.stages
	run := g.cells[i]
	if run == nil || run.Model != model {
		run = attractor.NewGridModel(model)
		g.cells[i] = run
		r.color.tables[i] = attractor.NewAudioColor()
	}
	run.Set(r.number)
	pose := poseOf(r.viewAngle)
	if run.Fit().Flat {
		pose = poseOf([3]float64{})
	}
	g.frame.Rows = pose
	g.frame.Source = int(r.number("gradient-source"))
	fig := run.Next(&g.frame, r.number)
	p.fig, p.stage.fit = &fig, run.Fit()
	p.sound[0], p.sound[1], p.sound[2] = run.Heard()
	if r.grid.hand.cells.Cell() != i {
		return
	}
	c, cycled := run.Sound.(attractor.CycledFigure)
	if cycled {
		r.cycleSet(model, c.Cycle())
		r.roundPut(modelRound{})
	} else {
		r.stageHeard(model, fig, p.stage.fit)
	}
	if run.Sound == nil {
		return
	}
	texts := attractor.FigureReadoutTexts(run.Sound)
	for k, label := range attractor.ModelOf(model).Readouts {
		if at, ok := r.analyzers.ro.item[label]; ok {
			r.write(at, texts[k])
		}
	}
}

// drawStage draws cell i, which has a model of its own, as wide and high as o
// has it: framed for its model alone and, a drawing on a plane, face-on. Called
// with s.mu held and not r.mu.
func (r *Rack) drawStage(p *cellPlan, i int, look sceneLook, o attractor.DrawOptions, rec *sceneframe.Cell) *image.RGBA {
	s := p.stage
	fig := p.path
	if fig == nil {
		fig = p.fig
	}
	if p.empty || fig == nil || len(fig.Points) == 0 || s.fit.Reach <= 0 {
		return nil
	}
	aspect := float64(o.Width) / float64(max(o.Height, 1))
	if o.View.PixelAspect > 0 {
		aspect *= o.View.PixelAspect
	}
	o.Gradient = p.gradient
	o.View.BackDim = 0
	o.View.AngleX, o.View.AngleY, o.View.AngleZ = s.turn[0], s.turn[1], s.turn[2]
	if s.fit.Flat {
		o.View.AngleX, o.View.AngleY, o.View.AngleZ = 0, 0, 0
	}
	o.Fit = fitAround(s.fit.Mid, s.fit.Reach)
	o.View.Scale = s.fit.Reach / (s.fit.Span(aspect) * min(aspect, 1)) * zoomGrow(s.zoom, s.fit.Reach)
	r.mu.Lock()
	was := r.color.model
	r.color.model = s.model
	r.color.w, r.color.l, r.color.r = p.sound[0], p.sound[1], p.sound[2]
	f := r.audioColored(*fig, &o.Gradient, p.src, i)
	r.color.model = was
	r.mu.Unlock()
	f, o = look.dotted(f, o, figureEachFrame(s.model), false)
	if rec != nil {
		o.View.Record = &rec.Lines
		rec.Lines.Halo = s.model == "xy"
		surfaceRecord(rec, f, o)
	}
	return heard{}.draw(look.beaded(f, o))
}

// stagesPose gives the cells with models of their own the frame's pose.
func stagesPose(plans []cellPlan, turn [3]float64, zoom float64) {
	for _, p := range plans {
		if p.stage != nil {
			p.stage.turn, p.stage.zoom = turn, zoom
		}
	}
}

// staged reports whether any of plans has a model of its own.
func staged(plans []cellPlan) bool {
	for _, p := range plans {
		if p.stage != nil {
			return true
		}
	}
	return false
}

// ── the MODEL knob with a cell in focus ─────────────────────────────────

// panelModel is the model the panel's knobs are of: the focused cell's, or the
// rack's. Called with r.mu held.
func (r *Rack) panelModel() string {
	if r.back.editing {
		return r.backModel()
	}
	h := &r.grid.hand
	if i := h.cells.Cell(); i >= 0 && h.cells.Apart(i, r.grid.model) {
		return h.cells.OwnModel(i)
	}
	return r.model()
}

// panelBank is the bank that has panelModel's knobs. Called with r.mu held.
func (r *Rack) panelBank() string {
	h := &r.grid.hand
	if !r.back.editing && !h.cells.Apart(h.cells.Cell(), r.grid.model) && r.value(r.selector) == "lattice" {
		return "lattice"
	}
	return r.panelModel()
}

// modelIDs are the controls that choose the model: MODEL and the families'
// lettered dials. Called with r.mu held.
func (r *Rack) modelIDs() []string {
	ids := []string{r.selector}
	for _, c := range r.ctls {
		if isFamily(c.ID) {
			ids = append(ids, c.ID)
		}
	}
	return ids
}

// cellModelTakes is MODEL, or a family's dial, turned to v with FOCUS on a
// cell, and reports whether the turn was the cell's alone. Called with r.mu
// held.
func (r *Rack) cellModelTakes(id, v string) bool {
	h := &r.grid.hand
	i := h.cells.Cell()
	if i < 0 || id != r.selector && !isFamily(id) {
		return false
	}
	if id == r.selector {
		v = r.familyShown(v)
	}
	h.cells.ModelSet(i, v, r.grid.model,
		attractor.ModelColors{Src: r.value("gradient-source"), Map: r.value("gradient-colors")}, r.opening.on())
	r.cellsShow()
	return true
}

// cellModelShow has MODEL stand at the focused cell's own model. Called with
// r.mu held, once the controls stand at the rack's.
func (r *Rack) cellModelShow() {
	h := &r.grid.hand
	i := h.cells.Cell()
	if i < 0 {
		return
	}
	for _, id := range r.modelIDs() {
		if k, ok := r.byID[id]; ok {
			h.shared[id] = r.ctls[k].Value
		}
	}
	if !h.cells.Apart(i, r.grid.model) {
		return
	}
	model := h.cells.OwnModel(i)
	if dial, first := r.familyOf(model); dial != "" {
		r.standAt(dial, model)
		model = first
	}
	r.standAt(r.selector, model)
}

// panelFollow puts the panel's bank and its model switches on the model the
// knobs are now of. Called with r.mu held.
func (r *Rack) panelFollow() {
	if bank := r.panelBank(); r.selector != "" && bank != r.grid.hand.panelOf {
		r.useBank(bank)
		r.showModelSwitches(r.panelModel())
	}
}

// modelsAny reports whether wants holds for the rack's model or a cell's own.
// Called with r.mu held.
func (r *Rack) modelsAny(wants func(model string) bool) bool {
	if wants(r.model()) {
		return true
	}
	cells := &r.grid.hand.cells
	for i := range r.cellCount() {
		if cells.Apart(i, r.grid.model) && wants(cells.OwnModel(i)) {
			return true
		}
	}
	return false
}

// cellCount is how many cells the Grid has, 0 for one view. Called with r.mu
// held.
func (r *Rack) cellCount() int {
	if n := attractor.GridCount(float32(r.number("view-n"))); n > 1 {
		return n
	}
	return 0
}

// ── Model Out ───────────────────────────────────────────────────────────

// modelHeard is the model Model Out plays, the focused cell's or the rack's,
// and that cell, or -1. Called with r.mu held.
func (r *Rack) modelHeard() (model string, cell int) {
	h := &r.grid.hand
	if i := h.cells.Cell(); i >= 0 && r.cellCount() > 0 {
		return h.cells.Model(i, r.model()), i
	}
	return r.model(), -1
}

// modelHeardSet gives Model Out its model, and the constants the focused cell
// has it at. Called with r.mu and the sound's lock held.
func (r *Rack) modelHeardSet() {
	m, h := &r.sound.model, &r.grid.hand
	model, cell := r.modelHeard()
	was := r.cellOver
	params := r.params
	if cell >= 0 {
		r.cellOver = r.cellValues(r.grid.model, cell, r.cellsNow())
		if attractor.GridPathed(model) {
			if h.heard == nil {
				h.heard = r.params.Copy()
			}
			h.heard.ValuesSet(r.flowValues())
			h.heard.IntegratorSet(r.params.Integrator())
			params = h.heard
		}
	}
	for _, k := range attractor.ModelOf(coupledKey).Knobs {
		m.pair.Set(k.ID, float32(r.number(k.ID)))
	}
	r.cellOver = was
	m.want, m.cell, m.params = model, cell, params
}

// cellsNow is gridNow for the places of the cells along the sweeps, which may
// be had with the sound's lock held.
func (r *Rack) cellsNow() gridSet {
	g := gridSet{
		n: attractor.GridCount(float32(r.number("view-n"))), cells: r.grid.hand.cells,
		across: r.sweepTarget("sweep-p"), down: r.sweepTarget("sweep2-p"),
	}
	if g.down == g.across {
		g.down = ""
	}
	g.sweep = attractor.GridSweep{
		Model: r.grid.model, Across: g.across, Down: g.down,
		Lo: float32(r.number("sweep-lo")), Hi: float32(r.number("sweep-hi")),
		Log: r.value("grid-log") == "1", Offset: r.grid.offset, Page: int(r.number("grid-page")),
	}
	g.shown = g.n
	if g.cols = r.grid.cols; g.cols == 0 {
		g.cols, _ = g.sweep.Shape(g.shown, 16, 9)
	}
	return g
}

// cycleSet gives Model Out the waveform of a figure that has one, if it is the
// one heard. Called with r.mu held.
func (r *Rack) cycleSet(model string, cycle beampath.Cycle) {
	if heard, _ := r.modelHeard(); heard != model {
		return
	}
	r.sound.mu.Lock()
	r.sound.model.cycle, r.sound.model.cycled = cycle, model
	r.sound.mu.Unlock()
}

// stagesBeside draws the cells that have a model of their own in a scene w
// wide whose shared model is a flat picture.
func (r *Rack) stagesBeside(plans []cellPlan, look sceneLook, shape float64, w int) stageDraw {
	return func(i, cw, ch int, c *sceneframe.Cell) (*image.RGBA, bool) {
		if plans[i].stage == nil {
			return nil, false
		}
		own := attractor.DrawOptions{Width: cw, Height: ch, Background: sceneBack, View: rasterview.View{
			PixelAspect: 1 / shape, Lens: attractor.ViewTan, PanX: look.pan[0], PanY: look.pan[1], LineWidth: lineWidth(look.line, w),
		}}
		if c != nil {
			own.View.LineWidth = max(1, int(math.Round(look.line)))
		}
		return r.drawStage(&plans[i], i, look, own, c), true
	}
}
