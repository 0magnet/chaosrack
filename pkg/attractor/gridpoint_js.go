//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"strconv"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/glctx"
)

// The Grid's cells said and pointed at. Each cell shows what it holds in its
// corner (GRID's L), in the parameter's own units, so a sheet can be read
// without counting cells against FROM and TO. A click on a cell focuses it, or
// the cell in focus all of them again,
// a shift click narrows FROM and TO to its neighbours' values, so the sheet
// zooms into the parameter space there, and a double click makes the cell
// the model's own setting and the grid one cell again. FROM's B puts back
// what the last of those changed. The arithmetic is shared with the native
// rack (grid.go); this is the page's half.

// gridPointer is a press on the scene that may be a click on a cell, the
// last click, and what BACK puts back.
type gridPointer struct {
	x, y          float64 // where the press went down, client pixels
	held, moved   bool
	clickCell     int
	clickAt       float64 // performance.now of the last click, ms
	back          []GridBackStep
	outline       cellOutline
	labelsEl      js.Value
	labelsShown   string // what the labels show now, to touch the DOM only on a change
	pagerEl       js.Value
	pagerShown    string // what the next-page button shows and where, "" hidden
	readoutQueued bool
}

// gridClickSlop is how far, in CSS pixels, a press may move and still be a
// click rather than a drag; gridDoubleMS how soon a second click on the same
// cell makes a double click; gridBackDepth how many presses BACK can undo.
const (
	gridClickSlop = 4
	gridDoubleMS  = 400
	gridBackDepth = 32
)

// shape is the grid's columns and rows on the stage now, and shapeOf the
// same for n cells: turned on its side on a stage taller than wide.
func (vi *viewGrid) shape() (cols, rows int) { return vi.shapeOf(vi.shown()) }

// shown is how many cells there are on screen (GridSweep.Shown).
func (vi *viewGrid) shown() int {
	if vi.overlay {
		return vi.n()
	}
	return vi.sweepNow().Shown(vi.n())
}

func (vi *viewGrid) shapeOf(n int) (cols, rows int) {
	st := stageRect(max(gpu.width, 1), max(gpu.height, 1))
	return vi.sweepNow().Shape(n, st[2], st[3])
}

// sweepNow is the sweep as the shared arithmetic takes it.
func (vi *viewGrid) sweepNow() GridSweep {
	s := GridSweep{
		Model: run.selectedMode, Across: vi.sweepTarget(), Down: vi.sweepTarget2(),
		Lo: vi.sweepLo, Hi: vi.sweepHi, Log: vi.log, Offset: vi.driftOffset, Page: vi.page,
	}
	if s.Across == SweepLoop || s.Down == SweepLoop {
		s.Loops = loops.loop.Filled(nil)
	}
	return s
}

// ── the pages of a list ─────────────────────────────────────────────────

// gridPageSet is the page control turned: the page is one of whatever is
// swept now.
func gridPageSet(v float64) {
	grid.page, grid.pagedAs = int(v), ""
}

// gridPageFollow leaves a page for the first when the sweep it was a page of
// changes.
func gridPageFollow() {
	vi := &grid
	as := vi.sweepNow().PagedAs(vi.n())
	if vi.pagedAs != "" && vi.pagedAs != as && vi.page != 0 {
		_ = inPageRack{}.Set("grid-page", "0") //nolint:errcheck // a page there always is
	}
	vi.pagedAs = as
}

// gridPageNext turns to the next page, and from the last to the first.
func gridPageNext() {
	vi := &grid
	cols, _ := vi.shape()
	sw := vi.sweepNow()
	next := (sw.PageNow(vi.n(), cols) + 1) % sw.Pages(vi.n(), cols)
	_ = inPageRack{}.Set("grid-page", strconv.Itoa(next)) //nolint:errcheck // within the control's range
}

// gridPagerSync shows the next-page button over the cells' bottom right
// corner while there is a next page.
func gridPagerSync() {
	p := &grid.point
	cols, _ := grid.shape()
	text := ""
	if len(viewRects()) > 1 {
		text = grid.sweepNow().PageText(grid.n(), cols)
	}
	if text == "" || !glctx.Canvas.Truthy() {
		if p.pagerShown != "" {
			p.pagerShown = ""
			p.pagerEl.Get("style").Set("display", "none")
		}
		return
	}
	b := glctx.Canvas.Call("getBoundingClientRect")
	st := stageRect(max(gpu.width, 1), max(gpu.height, 1))
	sx, sy := b.Get("width").Float()/float64(max(gpu.width, 1)), b.Get("height").Float()/float64(max(gpu.height, 1))
	win := js.Global()
	right := win.Get("innerWidth").Float() - b.Get("left").Float() - float64(st[0]+st[2])*sx + 8
	bottom := win.Get("innerHeight").Float() - b.Get("bottom").Float() + float64(st[1])*sy + 8
	key := text + cssPX(right) + cssPX(bottom)
	if key == p.pagerShown {
		return
	}
	p.pagerShown = key
	if !p.pagerEl.Truthy() {
		p.pagerEl = dom.Doc.Call("createElement", "button")
		p.pagerEl.Set("id", "grid-pager")
		p.pagerEl.Set("title", doc("grid-pager"))
		p.pagerEl.Get("style").Set("cssText", gridPagerCSS)
		dom.On(p.pagerEl, "click", func(js.Value, []js.Value) any {
			gridPageNext()
			return nil
		})
		dom.Doc.Get("body").Call("appendChild", p.pagerEl)
	}
	p.pagerEl.Set("textContent", text)
	s := p.pagerEl.Get("style")
	s.Set("display", "")
	s.Set("right", cssPX(right))
	s.Set("bottom", cssPX(bottom))
}

// gridPagerCSS is the next-page button's own style: the labels' band, in the
// swept marks' amber.
const gridPagerCSS = "position:fixed;z-index:2147482001;cursor:pointer;padding:0.3em 0.7em;" +
	"background:rgba(0,0,0,0.7);color:#f0b050;border:1px solid #c8871f;border-radius:0.3em;" +
	"font:600 14px system-ui,sans-serif;line-height:1.2"

// gridDriftStep moves the drift on to now. Still, the sheet stays where FROM
// and TO put it.
func gridDriftStep() {
	now := js.Global().Get("performance").Call("now").Float()
	vi := &grid
	if vi.driftRate != 0 && vi.driftAt > 0 && vi.n() > 1 {
		dt := float32(min((now-vi.driftAt)/1000, 0.25)) // a stalled tab does not jump the sheet
		vi.driftOffset = SweepDriftStep(vi.driftOffset, vi.driftRate, dt)
		if run.selectedMode != "" && modeInfo[run.selectedMode].Class == ClassGeometry {
			gpu.staticDirty = true
		}
	}
	vi.driftAt = now
}

// gridDriftSet is DRIFT turned: 0 stops the sheet and puts it back where
// FROM and TO put it.
func gridDriftSet(v float64) {
	grid.driftRate = float32(v)
	if v == 0 {
		grid.driftOffset = 0
		gpu.staticDirty = true
	}
}

// ── the labels ──────────────────────────────────────────────────────────

// gridLabelsSync shows each cell's label over it, as DOM over the canvas, and
// leaves the same in __chaosGridLabels for a screenshot to paint (rackpic
// collect.js). Called once a frame, after the cells are drawn; the DOM is
// touched only when what it shows changes.
func gridLabelsSync() {
	vi := &grid
	win := js.Global()
	n := vi.n()
	sw := vi.sweepNow()
	c := &vi.hand.cells
	on := vi.labels && n > 1 && (sw.Across != SweepNone || sw.Down != SweepNone || c.Clearable(-1, sw.Model))
	rects := viewRects()
	vi.outlineSync(rects)
	if !on || len(rects) < vi.shown() || !glctx.Canvas.Truthy() {
		if vi.point.labelsShown != "" {
			vi.point.labelsShown = ""
			if vi.point.labelsEl.Truthy() {
				vi.point.labelsEl.Set("innerHTML", "")
			}
			win.Set("__chaosGridLabels", js.Null())
		}
		return
	}
	cols, _ := vi.shape()
	b := glctx.Canvas.Call("getBoundingClientRect")
	bl, bt, bw, bh := b.Get("left").Float(), b.Get("top").Float(), b.Get("width").Float(), b.Get("height").Float()
	if bw <= 0 || bh <= 0 {
		return
	}
	sx, sy := bw/float64(max(gpu.width, 1)), bh/float64(max(gpu.height, 1))
	type label struct {
		text, ink          string
		left, top, fontCSS float64
	}
	labels := make([]label, 0, n)
	key := strings.Builder{}
	for i, r := range rects {
		cellH := float64(r[3]) * sy
		if vi.overlay {
			cellH = bh / 4
		}
		fs := min(max(cellH*0.07, 10), 18)
		l := label{
			text: c.Label(sw, i, n, cols), ink: "#ebeef5",
			left: float64(r[0])*sx + 3, top: float64(gpu.height-r[1]-r[3])*sy + 3, fontCSS: fs,
		}
		if vi.overlay {
			l.top += float64(i) * fs * 1.4
		}
		if t := sw.Tint(i, n, cols, vi.overlay); t != nil {
			l.ink = cssRGB(t.Ink())
		}
		if vi.overlay && i == c.Cell() && l.text != "" {
			l.text = GridCellName(i) + " ▸ " + l.text // no cell to draw an outline round
		}
		if l.text == "" {
			continue
		}
		labels = append(labels, l)
		key.WriteString(l.text + "|" + l.ink + "|" + strconv.FormatFloat(l.left, 'f', 0, 64) + "," +
			strconv.FormatFloat(l.top, 'f', 0, 64) + "," + strconv.FormatFloat(fs, 'f', 1, 64) + ";")
	}
	k := key.String() + strconv.FormatFloat(bl, 'f', 0, 64) + "," + strconv.FormatFloat(bt, 'f', 0, 64)
	if k == vi.point.labelsShown {
		return
	}
	vi.point.labelsShown = k
	box := gridLabelsBox()
	box.Set("innerHTML", "")
	shot := make([]any, 0, len(labels))
	for _, l := range labels {
		el := dom.Doc.Call("createElement", "span")
		el.Set("textContent", l.text)
		st := el.Get("style")
		st.Set("cssText", gridLabelCSS)
		st.Set("left", cssPX(bl+l.left))
		st.Set("top", cssPX(bt+l.top))
		st.Set("fontSize", cssPX(l.fontCSS))
		st.Set("color", l.ink)
		box.Call("appendChild", el)
		shot = append(shot, []any{l.text, l.left / bw, l.top / bh, l.fontCSS / bh, l.ink})
	}
	win.Set("__chaosGridLabels", shot)
}

// outlineSync puts the outline round the cell in focus, tiled.
func (vi *viewGrid) outlineSync(rects [][4]int) {
	o, i := &vi.point.outline, vi.hand.cells.Cell()
	if i < 0 || vi.overlay || len(rects) < vi.shown() || vi.n() <= 1 || !glctx.Canvas.Truthy() {
		o.sync(-1, nil, 0, 0, 0, 0)
		return
	}
	b := glctx.Canvas.Call("getBoundingClientRect")
	o.sync(i, rects, b.Get("left").Float(), b.Get("top").Float(),
		b.Get("width").Float()/float64(max(gpu.width, 1)), b.Get("height").Float()/float64(max(gpu.height, 1)))
}

// gridLabelsBox is the labels' layer over the canvas, built on first use:
// under the caption, letting every press through to the canvas.
func gridLabelsBox() js.Value {
	if el := grid.point.labelsEl; el.Truthy() {
		return el
	}
	el := dom.Doc.Call("createElement", "div")
	el.Set("id", "grid-labels")
	st := el.Get("style")
	for k, v := range map[string]string{
		"position": "fixed", "left": "0", "top": "0", "zIndex": "2147482000", "pointerEvents": "none",
	} {
		st.Set(k, v)
	}
	dom.Doc.Get("body").Call("appendChild", el)
	grid.point.labelsEl = el
	return el
}

// cssRGB is a color of 0..1 channels as CSS.
func cssRGB(c [3]float32) string {
	ch := func(v float32) string { return strconv.Itoa(int(min(max(v, 0), 1)*255 + 0.5)) }
	return "rgb(" + ch(c[0]) + "," + ch(c[1]) + "," + ch(c[2]) + ")"
}

// ── pointing at a cell ──────────────────────────────────────────────────

// gridPressBegin notes a press on the scene that may come up as a click.
func gridPressBegin(clientX, clientY float64) {
	p := &grid.point
	p.x, p.y, p.held, p.moved = clientX, clientY, true, false
}

// gridPressMove marks the press a drag once it has moved off its point.
func gridPressMove(clientX, clientY float64) {
	p := &grid.point
	if p.held && math.Hypot(clientX-p.x, clientY-p.y) > gridClickSlop {
		p.moved = true
	}
}

// gridPressEnd is the press coming up: a click on a cell when it has not
// moved. count is the browser's click count, the event's detail: 2 on a
// double click.
func gridPressEnd(clientX, clientY float64, shift bool, count int) {
	p := &grid.point
	click := p.held && !p.moved && math.Hypot(clientX-p.x, clientY-p.y) <= gridClickSlop
	p.held, p.moved = false, false
	if click {
		gridClick(clientX, clientY, shift, count)
	}
}

// gridCellAtClient is the cell of a tiled grid under client point x, y, or
// -1.
func gridCellAtClient(x, y float64) int {
	if grid.n() <= 1 || grid.overlay || !glctx.Canvas.Truthy() {
		return -1
	}
	b := glctx.Canvas.Call("getBoundingClientRect")
	bw, bh := b.Get("width").Float(), b.Get("height").Float()
	if bw <= 0 || bh <= 0 {
		return -1
	}
	cx := (x - b.Get("left").Float()) * float64(gpu.width) / bw
	cy := (y - b.Get("top").Float()) * float64(gpu.height) / bh
	rects := viewRects()
	if len(rects) < grid.shown() {
		return -1
	}
	// The rects are GL's, counted from the bottom.
	return GridCellAt(rects, int(cx), gpu.height-1-int(cy))
}

// gridClick is a click at client point x, y: on a cell it focuses the
// cell, on the one in focus all of them; with shift it narrows FROM and TO round it; a second on the same
// cell, as the browser counts it or soon after, makes it the model's own
// setting. On a sheet of variations a click takes the cell for the next ones'
// parent, and a second closes the sheet with it.
func gridClick(x, y float64, shift bool, count int) {
	i := gridCellAtClient(x, y)
	if i < 0 {
		return
	}
	vi := &grid
	now := js.Global().Get("performance").Call("now").Float()
	double := !shift && vi.point.clickCell == i && (count >= 2 || now-vi.point.clickAt < gridDoubleMS)
	vi.point.clickCell, vi.point.clickAt = i, now
	n := vi.n()
	cols, _ := vi.shape()
	sw := vi.sweepNow()
	switch {
	case shift:
		if lo, hi, ok := sw.Narrow(i, n, cols); ok {
			gridChange(map[string]string{
				"sweep-lo": strconv.FormatFloat(float64(lo), 'f', 4, 32),
				"sweep-hi": strconv.FormatFloat(float64(hi), 'f', 4, 32),
			})
		}
	case mutations.Sheet() && double: // the first click has taken it
		vi.point.clickCell = -1
		mutations.SheetSet(mutatePageRack{}, false, 0)
	case mutations.Sheet():
		mutations.Take(mutatePageRack{}, i, mutateAmountNow())
	case double:
		vi.point.clickCell = -1
		set, ok := vi.hand.cells.Promote(sw, i, n, cols)
		if !ok {
			return
		}
		set["view-n"] = "0"
		if vi.hand.cells.Apart(i, run.selectedMode) {
			set[GridModelControl] = vi.hand.cells.OwnModel(i)
		}
		gridChange(set)
	default:
		at := i + 1
		if vi.hand.cells.Cell() == i {
			at = 0
		}
		_ = inPageRack{}.Set("grid-focus", strconv.Itoa(at)) //nolint:errcheck // a position the dial has
	}
}

// gridChange sets the controls as a hand would, keeping what they were for
// BACK. The grid's size first, so a promoted cell's values land on the one
// cell left.
func gridChange(set map[string]string) {
	if _, ok := set["view-n"]; ok {
		grid.focusAll() // the rest are for the one view left
	}
	was := map[string]string{}
	keep := func(id string) {
		if el := dom.Doc.Call("getElementById", id); el.Truthy() {
			was[id] = controlValueOf(el)
		}
	}
	for id := range set {
		keep(id)
	}
	if _, ok := set[GridModelControl]; ok {
		for _, id := range GridCellColorIDs() {
			keep(id) // a model brings its colors
		}
	}
	gridSetAll(set)
	gridBackKeep(GridBackStep{Set: was})
}

// gridBackKeep keeps a step for BACK.
func gridBackKeep(step GridBackStep) {
	p := &grid.point
	p.back = append(p.back, step)
	if len(p.back) > gridBackDepth {
		p.back = p.back[len(p.back)-gridBackDepth:]
	}
}

// gridSetAll sets each control, the grid's size first and then the model.
func gridSetAll(set map[string]string) {
	if v, ok := set["view-n"]; ok {
		_ = inPageRack{}.Set("view-n", v) //nolint:errcheck // a value the dial has
	}
	if v, ok := set[GridModelControl]; ok {
		_ = inPageRack{}.Set(GridModelControl, v) //nolint:errcheck // a model a cell had
	}
	for id, v := range set {
		if id != "view-n" && id != GridModelControl {
			_ = inPageRack{}.Set(id, v) //nolint:errcheck // a value the cell was drawn with
		}
	}
	perma.syncPermalinkNow()
}

// gridBack puts back what the last press on a cell changed.
func gridBack() {
	p := &grid.point
	if len(p.back) == 0 {
		return
	}
	was := p.back[len(p.back)-1]
	p.back = p.back[:len(p.back)-1]
	if was.Mutated {
		mutations.Back(mutatePageRack{}, was)
		return
	}
	if was.CellsKept {
		vi := &grid
		focus := vi.hand.cells.Focus
		vi.hand.cells = was.Cells
		vi.hand.cells.Focus = focus
		vi.modelFollow()
		vi.cellChanged()
		vi.cellsShow()
		perma.syncPermalinkNow()
		return
	}
	if _, ok := was.Set["view-n"]; ok {
		grid.focusAll()
	}
	gridSetAll(was.Set)
}

// ── FROM and TO in the parameter's units ────────────────────────────────

// sweepUnitTarget is the parameter FROM and TO read in: the across axis's
// when it is a parameter, else the down axis's, else "" for fractions.
func sweepUnitTarget() string {
	for _, id := range []string{grid.sweepTarget(), grid.sweepTarget2()} {
		if _, _, ok := SweepRange(run.selectedMode, id); ok {
			return id
		}
	}
	return ""
}

// sweepReadoutText is FROM or TO at t, as its readout shows it: the
// parameter's value there while one is swept, the fraction otherwise.
func sweepReadoutText(t float32) string {
	if id := sweepUnitTarget(); id != "" {
		if v, ok := SweepValue(run.selectedMode, id, t, grid.log); ok {
			return SweepValueText(v)
		}
	}
	return strconv.FormatFloat(float64(t), 'f', 2, 32)
}

// sweepReadoutToT is a value typed into FROM or TO as the fraction it stores.
func sweepReadoutToT(v float64) float64 {
	if id := sweepUnitTarget(); id != "" {
		if t, ok := SweepT(run.selectedMode, id, float32(v), grid.log); ok {
			return float64(min(max(t, 0), 1))
		}
	}
	return v
}

// syncSweepReadouts writes FROM and TO's readouts, leaving one being typed
// into alone.
func syncSweepReadouts() {
	active := dom.Doc.Get("activeElement")
	for _, r := range [...]struct {
		id string
		t  float32
	}{{"slider-value-swlo", grid.sweepLo}, {"slider-value-swhi", grid.sweepHi}} {
		el := dom.Doc.Call("getElementById", r.id)
		if !el.Truthy() || el.Equal(active) {
			continue
		}
		el.Set("value", sweepReadoutText(r.t))
	}
}

// sweepReadoutsLater writes the readouts once the knob's own handler has
// written its fraction into them.
var sweepReadoutsLater = js.FuncOf(func(js.Value, []js.Value) any {
	grid.point.readoutQueued = false
	syncSweepReadouts()
	return nil
})

func queueSweepReadouts() {
	if grid.point.readoutQueued {
		return
	}
	grid.point.readoutQueued = true
	js.Global().Call("queueMicrotask", sweepReadoutsLater)
}

// gridLabelCSS is each label's own style. It is set on the label itself:
// a sheet inside the layer went with the labels each time they were redrawn.
const gridLabelCSS = "position:fixed;white-space:nowrap;padding:0.1em 0.3em;" +
	"background:rgba(0,0,0,0.55);border-radius:0.2em;font:600 1em system-ui,sans-serif;line-height:1.2"
