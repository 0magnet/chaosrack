package rackhost

import (
	"image"
	"image/draw"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
	"github.com/go-gl/mathgl/mgl32"
)

// The Grid, natively: the model drawn in up to sixteen cells, side by side or
// one over another, with what varies across them — one of its parameters,
// the coloring, or a flow's start — as the page draws it (views_js.go, which
// says why each rule is as it is). The cells' arithmetic and what each model
// may sweep are shared (attractor/grid.go).

// gridView is the cells' own state.
type gridView struct {
	// params is the rack's constants, which a start sweep's trails run at.
	params *dynamics.ParamSet
	// model and ids are what the sweep dials were filled for, and what they
	// offer, by position.
	model string
	ids   []string
	// focus is the cell whose knobs the panel holds: the focused one,
	// unlinked, and the first otherwise. kept is every other cell's, kept
	// while the panel holds another's (cellKnobs).
	focus int
	kept  [attractor.GridMax]map[string]string
	// stereo is each cell's own Stereo Embedding scope, so a cell's trigger
	// remembers what it caught and not what its neighbor did.
	stereo [attractor.GridMax]stereoView
	// starts are a start sweep's trajectories, one a cell, and eps the ε
	// each began from.
	starts []trail
	eps    []float64
	// shapes are the cells' shapes, built from their knobs: a mesh is the
	// same until they move.
	shapes map[string]attractor.Figure
	// marked is what the swept marks show, and markAt the picture item they
	// begin at, -1 with none placed (placeSweptMarks).
	marked string
	markAt int
	// offset is how far the drift has carried the sheet, in spans, and
	// driftAt when it was last moved on (gridDrift).
	offset  float32
	driftAt time.Time
	// pagedAs is what the page shown is a page of (GridSweep.PagedAs), ""
	// for a page just set.
	pagedAs string
	// marks are the labels and the button as last drawn for a GPU, and
	// markCells their pictures (gridMarkCells).
	marks     []gridMark
	markCells []sceneframe.Cell
	// fittedAs is the sweep the cells were last fitted for, and fitted the
	// figure size they were (cellsFit).
	fittedAs string
	fitted   cellsBox
	// spanOf is what the cells' figures were last measured for, and span how
	// much of a cell they took (cellsScale).
	spanOf string
	span   float64
	// press is a press on the scene that has not yet moved, and clicked the
	// last click on a cell and when, for a second to make a double click
	// (gridPress).
	press   gridPress
	clicked gridLastClick
	// back is the controls a press on a cell changed, as they were before,
	// newest last, for BACK to put back (gridBack).
	back []map[string]string
	// offline is a render's rack, whose every frame is a recording.
	offline bool
}

// gridPress is a press on the scene, and whether it has moved off the
// point it began at: a click is a press that has not.
type gridPress struct {
	x, y  float64
	held  bool
	moved bool
}

// gridLastClick is the last click, on cell at, for a second there to make a
// double click.
type gridLastClick struct {
	cell int
	at   time.Time
}

// cellKnobs are the knobs a cell has of its own once the cells are unlinked:
// its coloring, as the page keeps one per view, and the Stereo Embedding's,
// whose instances the page keeps one a cell.
var cellKnobs = append([]string{"gradient-source", "gradient-colors"}, attractor.StereoKnobs...)

// gridSet is the Grid's settings for a frame.
type gridSet struct {
	n             int
	overlay, link bool
	across, down  string // what each sweep varies, "" for nothing
	lo, hi        float32
	focus         int
	// shown is how many of the cells are drawn (GridSweep.Shown), and cols how
	// many there are across, for the frame's shape.
	shown, cols int
	// sweep is the whole sweep, for a cell's place and label in it.
	sweep attractor.GridSweep
	// labels shows each cell's values on the scene, and labelsRec in a
	// recording too.
	labels, labelsRec bool
	// startable is whether the model can have a start sweep.
	startable bool
}

// gridNow is the Grid's settings now, for a w by h frame. Called with r.mu
// held.
func (r *Rack) gridNow(w, h int) gridSet {
	g := gridSet{
		n:         attractor.GridCount(float32(r.number("view-n"))),
		overlay:   r.value("grid-ovl") == "1",
		link:      r.value("link-sw") != "0",
		lo:        float32(r.number("sweep-lo")),
		hi:        float32(r.number("sweep-hi")),
		focus:     r.grid.focus,
		labels:    r.value("grid-lbl") != "0",
		labelsRec: r.value("grid-lbl-rec") == "1",
	}
	g.across, g.down = r.sweepTarget("sweep-p"), r.sweepTarget("sweep2-p")
	if g.down == g.across {
		// Rows and columns of the same thing say nothing a strip does not:
		// the down axis yields.
		g.down = ""
	}
	g.startable = r.startSweepable(r.grid.model)
	g.sweep = attractor.GridSweep{
		Model: r.grid.model, Across: g.across, Down: g.down, Lo: g.lo, Hi: g.hi,
		Log: r.value("grid-log") == "1", Offset: r.grid.offset, Page: int(r.number("grid-page")),
	}
	if g.across == attractor.SweepLoop || g.down == attractor.SweepLoop {
		r.sound.mu.Lock()
		g.sweep.Loops = r.sound.loop.loop.Filled(nil)
		r.sound.mu.Unlock()
	}
	g.shown = g.n
	if !g.overlay {
		g.shown = g.sweep.Shown(g.n)
	}
	g.cols, _ = attractor.GridShapeFor(g.shown, h > w)
	return g
}

// cellT is where cell i sits on each axis, as a fraction of its target's
// range.
func (g gridSet) cellT(i int) (across, down float32) { return g.sweep.CellT(i, g.n, g.cols) }

// gridDrift moves the drift on to now, at DRIFT spans a second; still, it
// stays where it was left. Called with r.mu held.
func (r *Rack) gridDrift() {
	now := r.sound.now()
	rate := float32(r.number("sweep-drift"))
	gv := &r.grid
	if !gv.driftAt.IsZero() && rate != 0 && attractor.GridCount(float32(r.number("view-n"))) > 1 {
		dt := float32(min(now.Sub(gv.driftAt).Seconds(), 0.25)) // a stall does not jump the sheet
		gv.offset = attractor.SweepDriftStep(gv.offset, rate, dt)
	}
	gv.driftAt = now
}

// gridPageFollow leaves a list sweep's page for the first when the sweep it
// was a page of changes, and holds a page just set. Called with r.mu held.
func (r *Rack) gridPageFollow(g gridSet) {
	as := g.sweep.PagedAs(g.n)
	if r.grid.pagedAs != "" && r.grid.pagedAs != as && g.sweep.Page != 0 {
		_ = r.set("grid-page", "0") //nolint:errcheck // a page there always is
	}
	r.grid.pagedAs = as
}

// sweepTarget is what sweep dial id is on. Called with r.mu held.
func (r *Rack) sweepTarget(id string) string {
	i, err := strconv.Atoi(r.value(id))
	if err != nil || len(r.grid.ids) == 0 {
		return ""
	}
	return r.grid.ids[min(max(i, 0), len(r.grid.ids)-1)]
}

// starting reports whether the cells are a start sweep.
func (g gridSet) starting() bool {
	return g.n > 1 && (g.across == attractor.SweepStart || g.down == attractor.SweepStart) && g.startable
}

// startSweepable is attractor.StartSweepable, of Custom as this rack has it.
func (r *Rack) startSweepable(model string) (sweepable bool) {
	r.params.Use(func() { sweepable = attractor.StartSweepable(model) })
	return sweepable
}

// gridTargets fills the sweep dials with what model may sweep, from none,
// when that is not what they offer already: a position of one model's list
// is another parameter in another's. Called with r.mu held.
func (r *Rack) gridTargets(model string) {
	ids, ring := attractor.GridSweepTargets(model, r.startSweepable(model))
	if slices.Equal(ids, r.grid.ids) {
		r.grid.model = model
		return
	}
	r.grid.model, r.grid.ids = model, ids
	names := make([]string, len(ring))
	for i, s := range ring {
		if s == "—" {
			s = "none" // the dial's display names it, as the page's does
		}
		names[i] = s
	}
	r.refill("sweep-p", names, "0")
	r.refill("sweep2-p", names, "0")
}

// gridCells refills the focus dial with one position a cell, and moves the
// panel's knobs to the cell it now drives. Called with r.mu held.
func (r *Rack) gridCells() {
	n := attractor.GridCount(float32(r.number("view-n")))
	labels := make([]string, n)
	for i := range labels {
		labels[i] = string(rune('A' + i))
	}
	at := r.value("focus-n")
	if f, err := strconv.Atoi(at); err != nil || f >= n {
		at = "0" // focus past the end of a grid that shrank
	}
	r.refill("focus-n", labels, at)
	r.refocus()
}

// refill gives select id new positions, named by labels, and puts it at
// value. Called with r.mu held.
func (r *Rack) refill(id string, labels []string, value string) {
	i, ok := r.byID[id]
	if !ok {
		return
	}
	c := &r.ctls[i]
	c.Options = make([]string, len(labels))
	for k := range labels {
		c.Options[k] = strconv.Itoa(k)
	}
	c.Labels = labels
	c.Value = value
	r.turn(c)
}

// refocus moves the panel's own-cell knobs to the cell they now drive,
// keeping the last one's: the focused cell's, unlinked, and the first's
// otherwise. Called with r.mu held.
func (r *Rack) refocus() {
	to := 0
	if r.value("link-sw") == "0" && attractor.GridCount(float32(r.number("view-n"))) > 1 {
		to, _ = strconv.Atoi(r.value("focus-n")) //nolint:errcheck // a position of the dial
	}
	from := r.grid.focus
	if to == from {
		return
	}
	r.grid.focus = to
	keep := make(map[string]string, len(cellKnobs))
	for _, id := range cellKnobs {
		keep[id] = r.value(id)
	}
	r.grid.kept[from] = keep
	for _, id := range cellKnobs {
		_ = r.set(id, r.keptValue(to, id)) //nolint:errcheck // a value the control held
	}
}

// keptValue is knob id's value in cell i while the panel holds another's:
// what it was left at, or where every cell's begins, the default.
func (r *Rack) keptValue(i int, id string) string {
	if v, ok := r.grid.kept[i][id]; ok {
		return v
	}
	if id == "gradient-source" || id == "gradient-colors" {
		return "2" // Z, two-color: where the page's views open
	}
	return r.calib[id]
}

// cellPlan is how one cell is drawn: the values it has in place of the
// knobs, its coloring, and its figure when that is not the model's own.
type cellPlan struct {
	over     map[string]float64
	gradient rasterview.Gradient
	src      int // its gradient source
	fig      *attractor.Figure
	empty    bool // past the end of the list swept: nothing is drawn
	// sound is what the cell is drawn from (trailAudio), kept for its
	// coloring: the next cell's figure writes over r.color's.
	sound [3][]float32
}

// planCells works out each cell of the frame. Called with r.mu held, after
// hear, which has fed the models what they draw from.
func (r *Rack) planCells(key string, g gridSet) []cellPlan {
	plans := make([]cellPlan, g.n)
	// The model's own sound, for the cells drawn at its own values.
	base := [3][]float32{r.color.w, r.color.l, r.color.r}
	defer func() { r.color.w, r.color.l, r.color.r = base[0], base[1], base[2] }()
	for i := range plans {
		p := &plans[i]
		p.over = r.cellValues(key, i, g)
		r.cellOver = p.over
		p.gradient = r.look().gradient
		p.src = int(r.number("gradient-source"))
		if layer, ok := g.sweep.LoopLayer(i, g.n, g.cols); ok {
			p.fig = r.loopFigure(key, layer)
		} else {
			p.fig = r.cellAudioFigure(key, i, p.over)
		}
		p.sound = base
		if p.fig != nil {
			p.sound = [3][]float32{r.color.w, r.color.l, r.color.r}
		}
		r.cellOver = nil
		p.empty = g.sweep.Empty(i, g.n, g.cols)
		for _, at := range g.sweep.Cell(i, g.n, g.cols) {
			switch {
			case at.Past:
			case at.ID == attractor.SweepSrc:
				p.src = at.Entry
				setSource(&p.gradient, p.src)
			case at.ID == attractor.SweepMap:
				p.gradient.Colors = at.Entry
			}
		}
		if t := g.sweep.Tint(i, g.n, g.cols, g.overlay); t != nil {
			p.gradient = rasterview.Gradient{Source: p.gradient.Source, Colors: t.Colors, Base: t.Base, Mid: t.Mid, Top: t.Top}
		}
	}
	return plans
}

// cellValues are what cell i has in place of the knobs: its own, unlinked,
// and its place along each sweep of one of the model's parameters. Called
// with r.mu held.
func (r *Rack) cellValues(key string, i int, g gridSet) map[string]float64 {
	over := map[string]float64{}
	if !g.link && i != g.focus {
		for _, id := range cellKnobs {
			if f, err := strconv.ParseFloat(r.keptValue(i, id), 64); err == nil {
				over[id] = f
			}
		}
	}
	across, down := g.cellT(i)
	for _, ax := range [...]struct {
		id string
		t  float32
	}{{g.across, across}, {g.down, down}} {
		if v, ok := attractor.SweepValue(key, ax.id, ax.t, g.sweep.Log); ok {
			over[ax.id] = float64(v)
		}
	}
	return over
}

// differs reports whether any of over is a knob of key's own: what makes a
// cell's figure its own rather than the model's.
func differs(key string, over map[string]float64) bool {
	for id := range over {
		if slices.ContainsFunc(attractor.GridSweepParams[key], func(p attractor.GridParam) bool { return p.ID == id }) {
			return true
		}
		if key == "stereo" && slices.Contains(attractor.StereoKnobs, id) {
			return true
		}
	}
	return false
}

// cellAudioFigure is cell i's figure when it is an audio embedding drawn at
// values of its own, nil otherwise. Called with r.mu held and cellOver set.
func (r *Rack) cellAudioFigure(key string, i int, over map[string]float64) *attractor.Figure {
	if !differs(key, over) {
		return nil
	}
	var f attractor.Figure
	switch key {
	case "stereo":
		st := &r.grid.stereo[i]
		if st.scope == nil {
			st.scope = attractor.NewStereoScope()
		}
		f, _, _ = r.stereoFigureOf(st)
	case "takens", "polar":
		f, _, _ = r.audioFigure(key)
	case "waterfall":
		// The surface is the one measured; a cell draws it at its own
		// LINE, STEP, TOP, RANGE and DEPTH, and gives them back.
		w := r.analyzers.wfall.w
		for id, v := range over {
			w.Set(id, float32(v))
		}
		f = w.Figure()
		r.cellOver = nil
		for id := range over {
			w.Set(id, float32(r.number(id)))
		}
		r.cellOver = over
	case "pitchspiral":
		// The one spiral at the cell's knobs, and then back at the panel's.
		p := r.analyzers.spiral.p
		for id, v := range over {
			p.Set(id, float32(v))
		}
		f = p.Figure()
		r.cellOver = nil
		for id := range over {
			p.Set(id, float32(r.number(id)))
		}
		r.cellOver = over
	default:
		if r.analyzers.figures[key] != nil {
			f = r.soundFigureCell(key, over)
			break
		}
		return nil
	}
	return &f
}

// cellShape is cell i's shape at its own knobs, when it has any. Called
// with s.mu held and not r.mu.
func (r *Rack) cellShape(key string, p cellPlan, roll float64) (attractor.Figure, bool) {
	if p.fig != nil || !differs(key, p.over) {
		return attractor.Figure{}, false
	}
	if _, ok := attractor.ShapeFigure(key, func(string) float64 { return 1 }, 0); !ok {
		return attractor.Figure{}, false
	}
	k := r.knobs()
	knob := func(id string) float64 {
		if v, ok := p.over[id]; ok {
			return v
		}
		return k(id)
	}
	sig := key + strconv.FormatFloat(roll, 'g', 6, 64)
	for _, id := range attractor.GridSweepParams[key] {
		sig += "," + strconv.FormatFloat(knob(id.ID), 'g', 6, 64)
	}
	gv := &r.grid
	if f, ok := gv.shapes[sig]; ok {
		return f, true
	}
	f, err := figureFor(r.params, key, knob, roll)
	if err != nil {
		return attractor.Figure{}, false
	}
	if gv.shapes == nil || len(gv.shapes) > 4*attractor.GridMax {
		gv.shapes = map[string]attractor.Figure{} // the knobs have moved on
	}
	gv.shapes[sig] = f
	return f, true
}

// cellsBox is what a swept grid's figures take up between them.
type cellsBox struct {
	lo, hi [3]float64
	far    float64 // how far from its middle any figure reaches
	filled bool
}

// add takes pts in.
func (b *cellsBox) add(pts [][3]float64) {
	for _, p := range pts {
		if !b.filled {
			b.lo, b.hi, b.filled = p, p, true
		}
		for a := range 3 {
			b.lo[a], b.hi[a] = min(b.lo[a], p[a]), max(b.hi[a], p[a])
		}
	}
}

// middle is the box's.
func (b *cellsBox) middle() (mid [3]float64) {
	for a := range 3 {
		mid[a] = (b.lo[a] + b.hi[a]) / 2
	}
	return mid
}

// grownFit is the fit of a figure that runs on, and what it is of.
type grownFit struct {
	of  string
	far float64 // the farthest the figure has reached from the fit's middle
}

// follow is fit made larger, once pts have run past it, to hold them: a
// map's orbit or a wandering flow goes on beyond the run it was framed by.
// It only grows, until the model or its constants, of, change. A run that
// blows up is not followed.
func (f *grownFit) follow(of string, pts, fit [][3]float64) [][3]float64 {
	if of != f.of {
		*f = grownFit{of: of}
	}
	if len(fit) == 0 || len(pts) == 0 {
		return fit
	}
	var b cellsBox
	b.add(fit)
	mid := b.middle()
	near := farthest(fit, mid)
	if now := farthest(pts, mid); now <= 20*near {
		f.far = max(f.far, now)
	}
	if f.far <= near*1.02 {
		return fit
	}
	return fitAround(mid, f.far)
}

// farthest is how far from mid any of pts lies.
func farthest(pts [][3]float64, mid [3]float64) float64 {
	far := 0.0
	for _, p := range pts {
		x, y, z := p[0]-mid[0], p[1]-mid[1], p[2]-mid[2]
		far = max(far, x*x+y*y+z*z)
	}
	return math.Sqrt(far)
}

// fitAround frames a figure that reaches far from mid: two points that far
// either side of it.
func fitAround(mid [3]float64, far float64) [][3]float64 {
	return [][3]float64{{mid[0] - far, mid[1], mid[2]}, {mid[0] + far, mid[1], mid[2]}}
}

// cellsFit is what frames the cells of a grid swept over one of the model's
// own parameters, so the largest figure fits its cell: two points as far
// apart as it is wide, through the middle of them all. Nil for a grid with
// figures all of one size. It is measured afresh when the sweep changes and
// only grows after, so a drifting sheet does not breathe. Called with s.mu
// held and not r.mu.
func (r *Rack) cellsFit(key string, g gridSet, plans []cellPlan, fig attractor.Figure, fit [][3]float64) [][3]float64 {
	gv := &r.grid
	as := ""
	var figs [][][3]float64
	for _, p := range plans {
		switch {
		case p.empty || !differs(key, p.over):
		case p.fig != nil && (key == "waterfall" || key == "pitchspiral"):
			figs = append(figs, p.fig.Points)
		case p.fig == nil:
			if f, ok := r.cellShape(key, p, r.scene.roll); ok {
				figs = append(figs, f.Points)
			}
		}
	}
	if len(figs) > 0 {
		as = g.sweep.FittedAs(g.n) + strconv.FormatBool(g.sweep.Log)
	}
	if as != gv.fittedAs {
		gv.fittedAs, gv.fitted = as, cellsBox{}
	}
	if as == "" {
		return nil
	}
	if attractor.ModelOf(key).Window {
		// Framed at least as the model alone is: its cells may be silent.
		if fit == nil {
			fit = fig.Points
		}
		figs = append(figs, fit)
	}
	b := &gv.fitted
	for _, pts := range figs {
		b.add(pts)
	}
	mid := b.middle()
	for _, pts := range figs {
		b.far = max(b.far, farthest(pts, mid))
	}
	return fitAround(mid, b.far)
}

// snugScale is the View.Scale at which what the scene draws fills its view as
// it is seen (attractor.GridSpan): the largest of a grid's figures its cell, or
// a figure with an outline its view, or, in its opening view, a figure on its
// own and what it has reached. It is own, the scale the model's reach gives it,
// for any other. o frames the whole frame, zoom is the View module's, reach the
// model's, and turning says which axes the model turns about. Called with s.mu
// held and not r.mu.
func (r *Rack) snugScale(key string, g gridSet, plans []cellPlan, fig attractor.Figure, o attractor.DrawOptions, turning [3]bool, inLat bool, zoom, reach float64, opening bool, reached [][3]float64) float64 {
	own := o.View.Scale
	if g.n <= 1 && !inLat {
		if scale, ok := r.soundScale(key, fig, o, turning, zoom, reach); ok {
			return scale
		}
	}
	gv := &r.grid
	swept := slices.ContainsFunc(plans, func(p cellPlan) bool { return differs(key, p.over) })
	outlined := fig.Outline != nil && (g.n <= 1 || !swept)
	fits := (g.n > 1 && !g.overlay && attractor.GridFits(key) || g.n <= 1 && opening && attractor.OpeningFits(key)) && fig.Surface == nil
	if inLat && !(fits && g.n <= 1) || !outlined && !fits {
		gv.spanOf = ""
		return own
	}
	at := image.Rect(0, 0, o.Width, o.Height)
	if g.n > 1 {
		at = gridCells(g, o.Width, o.Height)[0]
	}
	if at.Empty() {
		return own
	}
	aspect := float64(at.Dx()) / float64(at.Dy())
	if o.View.PixelAspect > 0 {
		aspect *= o.View.PixelAspect
	}
	pose := [3]float64{o.View.AngleX, o.View.AngleY, o.View.AngleZ}
	s := attractor.NewGridSpan(mgl32.Ident4(), [3]float32{float32(pose[0]), float32(pose[1]), float32(pose[2])}, turning, float32(aspect), 0)
	// The points as place centers them, on the fit's middle or their own.
	fit := o.Fit
	if fit == nil {
		fit = fig.Points
	}
	mid := attractor.BoundsMid(fit)
	far := farthest(fit, mid)
	add := func(pts [][3]float64) {
		for i := 0; i < len(pts); i += max(len(pts)/snugScalePoints, 1) {
			p := pts[i]
			s.Add(float32(p[0]-mid[0]), float32(p[1]-mid[1]), float32(p[2]-mid[2]))
		}
	}
	fill, keep := attractor.GridFill, attractor.GridSpanKeep
	switch {
	case outlined:
		fill = attractor.OutlineFill
		add(fig.Outline)
	case g.n <= 1:
		if reached == nil {
			reached = append(slices.Clone(fit), fig.Points...)
		}
		add(reached)
		keep = attractor.OpeningKeep(1)
	default:
		add(r.cellsPoints(key, plans, fit, fig.Points))
	}
	if s.Span() <= 0 || far <= 0 {
		return own
	}
	// A trail reaches out and comes back: what it has reached is kept, and let
	// go of slowly, so the cells do not breathe with it.
	as := key + g.sweep.FittedAs(g.n) + strconv.FormatFloat(aspect, 'f', 3, 64)
	for a, on := range turning {
		if !on {
			as += strconv.FormatFloat(pose[a], 'f', 2, 64)
		}
	}
	if gv.spanOf != as {
		gv.spanOf, gv.span = as, 0
	}
	if r.value("pause-sw") == "1" {
		keep = 1
	}
	gv.span = max(float64(s.Span()), gv.span*keep)
	// The renderer makes far reach Scale of the view's lesser half.
	snug := fill * far / (gv.span * min(aspect, 1))
	if zoom <= 0 {
		return snug * zoomGrow(zoom, reach)
	}
	return max(own, snug*zoomGrow(zoom*attractor.SnugZoom, reach))
}

// cellsPoints are the points of the figures the cells show: each one's that has
// a shape of its own, and for the others the model's now and what it is framed by.
func (r *Rack) cellsPoints(key string, plans []cellPlan, fit, now [][3]float64) (out [][3]float64) {
	shared := false
	for _, p := range plans {
		if p.empty {
			continue
		}
		if p.fig == nil && differs(key, p.over) {
			if f, ok := r.cellShape(key, p, r.scene.roll); ok {
				out = append(out, f.Points...)
				continue
			}
		}
		shared = true
	}
	if shared {
		out = append(append(out, fit...), now...)
	}
	return out
}

// snugScalePoints is about how many points snugScale measures.
const snugScalePoints = 12000

// startFigures are a start sweep's cells: one trajectory of the flow a cell,
// each begun ε along x from the model's own and run on as the flow is, the
// frame's run shared between them. Called with s.mu held.
func (gv *gridView) startFigures(key string, g gridSet, paused bool, run int, speed float64, dots bool) []attractor.Figure {
	eps := make([]float64, g.n)
	for i := range eps {
		across, down := g.cellT(i)
		frac := across
		if g.across != attractor.SweepStart {
			frac = down
		}
		eps[i] = attractor.StartEps(frac)
	}
	if len(gv.starts) != g.n || !slices.Equal(eps, gv.eps) || gv.starts[0].key != key {
		// Started together, so what the cells show apart is the dynamics
		// and not when each began.
		gv.eps, gv.starts = eps, make([]trail, g.n)
		for i := range gv.starts {
			gv.starts[i].off, gv.starts[i].params = eps[i], gv.params
		}
	}
	out := make([]attractor.Figure, g.n)
	for i := range gv.starts {
		t := &gv.starts[i]
		if !paused || len(t.pts) == 0 {
			t.advanceIn(key, run, speed, 1, trailBudget/g.n) // a frame a frame, as the page's start sweep runs
		}
		out[i] = attractor.Figure{Kind: attractor.FigurePath, Points: append([][3]float64(nil), t.pts...)}
		if dots {
			out[i].Kind = attractor.FigurePoints
		}
	}
	return out
}

// gridGap is the gutter between cells in a frame w wide: the page's two
// pixels, at the share of the frame they take of its own.
func gridGap(w int) int { return max(1, int(math.Round(2*float64(w)/pageWidth))) }

// gridFrame is a w by h frame of g's cells, each drawn by cell at the size
// it is given: side by side in reading order, gaps between them, or each
// over the last on the whole frame.
func gridFrame(g gridSet, w, h int, cell func(i, cw, ch int) *image.RGBA) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(m, m.Bounds(), &image.Uniform{sceneBack}, image.Point{}, draw.Src)
	for i, at := range gridCells(g, w, h) {
		c := cell(i, at.Dx(), at.Dy())
		switch {
		case c == nil:
		case g.overlay:
			over(m, c)
		default:
			draw.Draw(m, at, c, image.Point{}, draw.Src)
		}
	}
	return m
}

// gridCells are where g's cells are in a w by h frame, by number: side by
// side in reading order with gaps between them, each the whole frame when
// overlaid, or the one cell when the frame is too small to divide.
func gridCells(g gridSet, w, h int) []image.Rectangle {
	whole := image.Rect(0, 0, w, h)
	if g.overlay {
		cells := make([]image.Rectangle, g.n)
		for i := range cells {
			cells[i] = whole
		}
		return cells
	}
	cols, rows := attractor.GridShapeFor(g.shown, h > w)
	gap := gridGap(w)
	xs, okX := attractor.GridEdges(w, cols, gap)
	ys, okY := attractor.GridEdges(h, rows, gap)
	if !okX || !okY {
		// Too small to divide: the one view, as the page draws it.
		return []image.Rectangle{whole}
	}
	cells := make([]image.Rectangle, g.shown)
	for i := range cells {
		x, y := xs[i%cols], ys[i/cols] // numbered from the top left, as a reader starts
		cells[i] = image.Rect(x[0], y[0], x[0]+x[1], y[0]+y[1])
	}
	return cells
}

// drawCells draws the frame o describes as g's cells, each by draw1: the
// model's own figure in its own coloring, or the figure and coloring the
// cell has of its own (planCells, startFigures, cellShape). Every cell is
// framed by one camera, fitted to the figure at the knobs' own values, as
// the page's is. With rec set, each cell's lines are recorded in rec's
// cells for the GPU instead, and the image is nil. Called with s.mu held
// and not r.mu.
func (r *Rack) drawCells(key string, g gridSet, plans []cellPlan, fig attractor.Figure, o attractor.DrawOptions,
	draw1 func(attractor.Figure, attractor.DrawOptions) *image.RGBA, paused bool, run int, speed float64, dots bool,
	rec *sceneframe.Frame,
) *image.RGBA {
	if o.Fit == nil {
		o.Fit = fig.Points
	}
	var starts []attractor.Figure
	if g.starting() {
		starts = r.grid.startFigures(key, g, paused, run, speed, dots)
	}
	if g.overlay && starts == nil {
		surfacesWeave(plans)
	}
	// A model that integrates draws its one trace in every cell, linked:
	// overlaid, those are the one trace where it already is.
	replay := g.link && attractor.IsAttractorMode(key) && starts == nil
	cell := func(i, cw, ch int, rec *sceneframe.Cell) *image.RGBA {
		p := plans[i]
		if p.empty || replay && g.overlay && i > 0 && p.fig == nil {
			return nil
		}

		co := o
		co.Width, co.Height, co.Gradient = cw, ch, p.gradient
		if rec != nil {
			co.View.Record = &rec.Lines
		}
		f := fig
		switch {
		case starts != nil:
			f = starts[i]
		case p.fig != nil:
			f = *p.fig
		default:
			if sf, ok := r.cellShape(key, p, r.scene.roll); ok {
				f = sf
			}
		}
		r.mu.Lock()
		r.color.w, r.color.l, r.color.r = p.sound[0], p.sound[1], p.sound[2]
		f = r.audioColored(f, &co.Gradient, p.src, i)
		r.mu.Unlock()
		if rec != nil {
			surfaceRecord(rec, f, co)
		}
		return draw1(f, co)
	}
	if rec != nil {
		for i, at := range gridCells(g, o.Width, o.Height) {
			c := sceneframe.Cell{At: at}
			c.Lines.Halo, c.Lines.ModelsWanted = key == "xy", true
			c.Lines.Size = at.Size()
			cell(i, at.Dx(), at.Dy(), &c)
			rec.Cells = append(rec.Cells, c)
		}
		return nil
	}
	return gridFrame(g, o.Width, o.Height, func(i, cw, ch int) *image.RGBA {
		return cell(i, cw, ch, nil)
	})
}

// surfacesWeave makes the surfaces of cells drawn over one another a single
// one in the first of them, each in its own colors, so that they pass in front
// of and behind one another. Cells of lines are left as they are.
func surfacesWeave(plans []cellPlan) {
	var figs []*attractor.Figure
	var gradients []rasterview.Gradient
	first := -1
	for i, p := range plans {
		if p.empty {
			continue
		}
		if p.fig == nil || p.fig.Surface == nil {
			return
		}
		if first < 0 {
			first = i
		}
		figs, gradients = append(figs, p.fig), append(gradients, p.gradient)
	}
	surfaces := make([]*rasterview.Surface, len(figs))
	for i, f := range figs {
		surfaces[i] = f.Surface
	}
	one, ok := rasterview.SurfacesJoined(surfaces, gradients)
	if !ok || len(figs) < 2 {
		return
	}
	f := *figs[0]
	f.Surface = one
	for i := range plans {
		plans[i].empty = plans[i].empty || i != first
	}
	plans[first].fig = &f
}

// pictureCells is a flat model's picture — an analyzer's, a terminal's — in
// g's cells, as the page draws the one picture in each; overlaid, they are
// the one picture.
func pictureCells(h heard, v rasterview.View, g gridSet, w, ht int) *image.RGBA {
	if g.n <= 1 {
		return h.picture(v, w, ht)
	}
	return gridFrame(g, w, ht, func(i, cw, ch int) *image.RGBA {
		if g.overlay && i > 0 {
			return nil
		}
		return h.picture(v, cw, ch)
	})
}

// recordPictureCells records a flat model's picture in g's cells of a w by
// ht frame into rec, for the GPU, as pictureCells draws it.
func recordPictureCells(h heard, v rasterview.View, g gridSet, w, ht int, rec *sceneframe.Frame) {
	cells := []image.Rectangle{image.Rect(0, 0, w, ht)}
	if g.n > 1 {
		cells = gridCells(g, w, ht)
		if g.overlay {
			cells = cells[:1]
		}
	}
	for _, at := range cells {
		rec.Cells = append(rec.Cells, h.pictureRecord(v, at)...)
	}
}

// soundColored reports whether a cell may be colored by the sound though the
// panel's coloring is not: a source sweep, or cells with colorings of their
// own.
func (g gridSet) soundColored() bool {
	return g.n > 1 && (g.across == attractor.SweepSrc || g.down == attractor.SweepSrc || !g.link)
}

// The page's marking colors: the swept cell's rim and its arrow.
const (
	sweptRim   = 0xc8871f
	sweptArrow = 0xf0b050
)

// sweptControl is the control a sweep of target overrides, whose cell is
// marked: the parameter's own knob, or the coloring's source or map.
func sweptControl(target string) string {
	switch target {
	case attractor.SweepNone, attractor.SweepStart, attractor.SweepLoop:
		return ""

	case attractor.SweepSrc:
		return "gradient-source"
	case attractor.SweepMap:
		return "gradient-colors"
	}
	return target
}

// placeSweptMarks marks the knobs a sweep is overriding, as the page does: a
// rim round the cell and the sweep's arrow, across or down. A knob whose
// value the sweep overrides no longer says what is on screen, and the panel
// has to say so. Placed after the bank's items, so a new bank takes them
// away and they are placed again. Called with r.mu held.
func (r *Rack) placeSweptMarks() {
	g := r.gridNow(0, 0)
	var marks []*rackpic.Item
	sig := ""
	if g.n > 1 {
		for _, ax := range [...][2]string{{g.across, "⇢"}, {g.down, "⇣"}} {
			box, ok := r.pic.Ctls[sweptControl(ax[0])]
			if !ok {
				continue
			}
			rim, ink := sweptRim, sweptArrow
			marks = append(marks,
				&rackpic.Item{X: box[0], Y: box[1], W: box[2], H: box[3], Border: &rim},
				&rackpic.Item{X: box[0] + box[2] - 26, Y: box[1] + 2, W: 10, H: 10, Text: ax[1], Ink: &ink})
			sig += ax[0] + ax[1]
		}
	}
	if len(r.radio.dial) > 0 {
		marks = append(marks, r.radio.dial...)
		sig += r.radio.sig
	}
	for _, it := range r.modOverlays() {
		marks = append(marks, it)
		sig += strconv.FormatFloat(it.X, 'f', 1, 64) + "," + strconv.FormatFloat(it.Y, 'f', 1, 64) + "," + strconv.FormatFloat(it.H, 'f', 1, 64) + ";"
	}
	gv := &r.grid
	if sig == gv.marked && (gv.markAt >= 0) == (len(marks) > 0) {
		return
	}
	if gv.markAt >= 0 && gv.markAt <= len(r.pic.Items) {
		r.pic.Items = r.pic.Items[:gv.markAt]
	}
	for i := range r.changed {
		if i >= len(r.pic.Items) {
			delete(r.changed, i)
		}
	}
	gv.markAt, gv.marked = -1, sig
	if len(marks) > 0 {
		gv.markAt = len(r.pic.Items)
		r.pic.Items = append(r.pic.Items, marks...)
	}
	r.pic.Gen++
	r.full = r.pic.Gen
}
