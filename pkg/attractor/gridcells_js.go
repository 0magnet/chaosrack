//go:build js && wasm && !canvasonly

package attractor

import (
	"strconv"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/colorspace"
	"github.com/0magnet/chaosrack/pkg/dom"
)

// The page's half of the Grid's cells set by hand (gridcells.go). With FOCUS on
// a cell, the knobs a cell can have for itself show that cell's values, and a
// turn of one is kept for the cell and goes no further: every handler that
// writes such a value asks cellTakes first. So the shared values stay where
// they are, in the model's parameters and in style, and a cell's are put there
// for its pass only (cellApply).

// gridHand is what the page keeps to show one cell's knobs.
type gridHand struct {
	cells GridCells
	// showing is set while the panel is written with a cell's values, or with
	// the shared ones again, which is nobody turning a knob.
	showing bool
	// shared is what the color controls held for every cell when FOCUS went to
	// one. The other knobs' shared values are the parameters themselves.
	shared map[string]string
	// marked is what the marks on the panel say (cellMarksSync).
	marked string
	// panelOf is the model whose knobs the panel shows (panelMode), and written
	// the one they were last written for (cellsShow).
	panelOf, written string
	// oldUnlinked is a scene from when FOCUS had no position for all having
	// switched link-sw off (gridOldControl).
	oldUnlinked bool
}

// gridSwatches are the color swatches a cell can have for itself.
var gridSwatches = [...]string{"color-base", "color-mid", "color-top"}

// cellTakes is called with a value a handler is about to write for control id,
// and reports whether it is not the shared one: FOCUS is on a cell, which has
// kept it, or the panel is only being written to show one.
func (vi *viewGrid) cellTakes(id string, v float64) bool {
	h := &vi.hand
	if h.showing {
		return true
	}
	if !vi.cellHolds(id) {
		return false
	}
	h.cells.Set(h.cells.Cell(), id, v)
	vi.cellChanged()
	return true
}

// cellHolds reports whether a turn of control id is the cell's in focus.
func (vi *viewGrid) cellHolds(id string) bool {
	c := &vi.hand.cells
	return c.Focus > 0 && !(back.editing && GridCellColor(id)) && c.Takes(c.Cell(), run.selectedMode, id)
}

// cellRelease is the reset of control id: with FOCUS on a cell, the knob goes
// back to the sweep or to what every cell has, and it reports that it did.
func (vi *viewGrid) cellRelease(ids ...string) bool {
	h, held, released := &vi.hand, false, false
	for _, id := range ids {
		if vi.cellHolds(id) {
			held = true
			released = h.cells.Release(h.cells.Cell(), id) || released
		}
	}
	if released {
		vi.cellChanged()
		vi.cellsShow()
	}
	return held
}

// cellChanged follows a change of what the cells hold: a mesh is built anew,
// the marks and the C button follow, and the link.
func (vi *viewGrid) cellChanged() {
	gpu.staticDirty = true
	vi.cellMarksSync()
	perma.dirty = true
}

// cellsClear is C: it takes from the cell in focus what was set by hand, or
// with FOCUS on all, from every cell. FROM's B puts it back.
func (vi *viewGrid) cellsClear() {
	h := &vi.hand
	if !h.cells.Clearable(h.cells.Cell(), run.selectedMode) {
		return
	}
	gridBackKeep(GridBackStep{Cells: h.cells.Copy(), CellsKept: true})
	h.cells.Clear(h.cells.Cell(), run.selectedMode)
	vi.modelFollow()
	vi.cellChanged()
	vi.cellsShow()
	son.sync()
}

// focusSet puts FOCUS on position n: 0 for all cells, then each.
func (vi *viewGrid) focusSet(n int) {
	h := &vi.hand
	was := h.cells.Focus
	h.cells.Focus = n
	h.cells.Within(vi.n())
	if was == 0 && h.cells.Focus > 0 {
		vi.sharedKeep()
	}
	vi.modelFollow()
	vi.cellsShow()
}

// focusAll puts FOCUS on all cells, before the panel is changed for them.
func (vi *viewGrid) focusAll() {
	if vi.hand.cells.Focus == 0 {
		return
	}
	setSelectQuiet("grid-focus", 0)
	vi.focusSet(0)
}

// focusAway is focusAll until the function it returns is called.
func (vi *viewGrid) focusAway() (back func()) {
	at := vi.hand.cells.Focus
	vi.focusAll()
	return func() {
		if at > 0 && vi.hand.cells.Focus == 0 {
			setSelectQuiet("grid-focus", at)
			vi.focusSet(at)
		}
	}
}

// cellsForget takes every cell's own values away, for a rack put back or a
// link about to say its own.
func (vi *viewGrid) cellsForget() {
	vi.focusAll()
	vi.hand.cells.Forget()
	mutations.SheetLinked(false)
	setSwitch(MutateSheetID, false)
	vi.hand.oldUnlinked = false
	vi.cellMarksSync()
}

// sharedKeep notes what the color controls hold for every cell.
func (vi *viewGrid) sharedKeep() {
	h := &vi.hand
	h.shared = map[string]string{}
	note := func(id string) {
		if el := dom.Doc.Call("getElementById", id); el.Truthy() {
			h.shared[id] = controlValueOf(el)
		}
	}
	for _, c := range gridCellColors {
		note(c.id)
	}
	for _, id := range gridSwatches {
		note(id)
	}
}

// sharedText is what color control id holds for every cell, while the panel
// shows one cell's.
func (vi *viewGrid) sharedText(id string) (string, bool) {
	if vi.hand.cells.Focus == 0 || back.editing {
		return "", false
	}
	v, ok := vi.hand.shared[id]
	return v, ok
}

// sharedColor is color control id's value for every cell.
func (vi *viewGrid) sharedColor(id string) float64 {
	if t, ok := vi.sharedText(id); ok {
		return parseOr0(t)
	}
	return paramSliderValue(id)
}

// cellValue is what cell i has for control id, as its pass draws it: its own,
// what the sweep has it at, or, with ok false, what every cell has.
func (vi *viewGrid) cellValue(i int, id string) (v float64, ok bool) {
	if v, ok := vi.hand.cells.Own(i, id); ok {
		return v, true
	}
	if i < 0 || vi.n() <= 1 {
		return 0, false
	}
	if vi.hand.cells.Apart(i, run.selectedMode) && !GridCellColor(id) {
		return 0, false // the sweep is of the model the others draw
	}
	cols, _ := vi.shape()
	sw := vi.sweepNow()
	for _, p := range sw.Cell(i, vi.n(), cols) {
		if p.Past || p.ID == SweepNone || sweepTargetControl(p.ID) != id {
			continue
		}
		if p.ID == SweepSrc || p.ID == SweepMap {
			return float64(p.Entry), true
		}
		if v, ok := SweepValue(run.selectedMode, id, p.T, vi.log); ok {
			return float64(v), true
		}
	}
	return 0, false
}

// cellsShow writes the panel with the values of the cell in focus, or with
// those of every cell again.
func (vi *viewGrid) cellsShow() {
	h := &vi.hand
	if h.showing {
		return
	}
	h.showing = true
	defer func() { h.showing = false; vi.cellMarksSync() }()
	i, now := h.cells.Cell(), vi.panelMode()
	was := h.written
	h.written = now
	if was != "" && was != now { // its knobs are every cell's again
		for _, p := range attractorParams[was] {
			vi.showControl(p.ID, strconv.FormatFloat(float64(*p.Value), 'g', -1, 32), "input")
		}
	}
	for _, p := range attractorParams[now] {
		if !h.cells.Takes(i, run.selectedMode, p.ID) {
			continue
		}
		v := float64(*p.Value)
		if own, ok := vi.cellValue(i, p.ID); ok {
			v = own
		}
		vi.showControl(p.ID, strconv.FormatFloat(v, 'g', -1, 32), "input")
	}
	if back.editing || h.shared == nil {
		return
	}
	text := func(id string) string {
		if v, ok := vi.cellValue(i, id); ok {
			return strconv.FormatFloat(v, 'g', -1, 32)
		}
		return h.shared[id]
	}
	vi.showControl(gridCellSource, text(gridCellSource), "change")
	vi.showControl(gridCellMap, text(gridCellMap), "change")
	vi.showControl("rainbow-freq", text("rainbow-freq"), "input")
	vi.showControl("palette-shift", text("palette-shift"), "input")
	for _, id := range gridSwatches {
		hue, lvl := "ck-"+id+"-hue", "ck-"+id+"-lvl"
		hex := h.shared[id]
		_, hueOwn := vi.cellValue(i, hue)
		_, lvlOwn := vi.cellValue(i, lvl)
		if hueOwn || lvlOwn {
			hex = colorspace.Hex(KnobColor(parseOr0(text(hue)), parseOr0(text(lvl))))
		}
		vi.showControl(id, hex, "input")
		// A black or a white has no hue to read back from the swatch.
		for _, knob := range [...]string{hue, lvl} {
			colorSyncing = true
			vi.showControl(knob, text(knob), "input")
			colorSyncing = false
		}
	}
	if i < 0 {
		h.shared = nil
	}
	updateGradientUI()
}

// showControl writes control id's element, and has what shows it follow.
func (vi *viewGrid) showControl(id, v, event string) {
	el := dom.Doc.Call("getElementById", id)
	if !el.Truthy() || v == "" || controlValueOf(el) == v {
		return
	}
	setControlValue(el, v)
	dom.Fire(el, event)
}

// swatchTurned is a color swatch turned with FOCUS on a cell, kept as the hue
// and level its knobs stand at, and reports whether it was the cell's.
func (vi *viewGrid) swatchTurned(id string) bool {
	if vi.hand.showing {
		return true
	}
	hue, lvl := "ck-"+id+"-hue", "ck-"+id+"-lvl"
	if !vi.cellHolds(hue) {
		return false
	}
	h, l := paramSliderValue(hue), paramSliderValue(lvl)
	if !colorSyncing { // picked on the swatch itself, before its knobs follow
		hh, s, v := knobHSV(dom.Doc.Call("getElementById", id).Get("value").String())
		h, l = hh, svToLevel(s, v)
	}
	vi.hand.cells.Set(vi.hand.cells.Cell(), hue, h)
	vi.hand.cells.Set(vi.hand.cells.Cell(), lvl, l)
	vi.cellChanged()
	return true
}

// cellParam is the value a pass of mode reads parameter id from. The stereo
// embedding's is the field of the instance drawn, which hearing one layer of a
// loop changes (loopEars).
func cellParam(mode, id string) *float32 {
	if f := stereo.field(id); f != nil {
		return f
	}
	return paramValue(mode, id)
}

// cellApply puts cell i's own values in force for its pass, over the sweep's,
// and returns what puts the shared ones back.
func (vi *viewGrid) cellApply(mode string, i int) (undo func()) {
	c := &vi.hand.cells
	if vi.n() <= 1 || i < 0 || i >= len(c.own) || len(c.own[i]) == 0 {
		return func() {}
	}
	var undos []func()
	put := func(p *float32, v float64) {
		prev := *p
		*p = float32(v)
		undos = append(undos, func() { *p = prev })
	}
	undos = append(undos, vi.cellFigureApply(mode, i))
	if c.Figure(mode, i) && modeInfo[mode].Class == ClassGeometry {
		gpu.staticDirty = true
		undos = append(undos, func() { gpu.staticDirty = true })
	}
	if v, ok := c.Own(i, gridCellSource); ok {
		prev := style.gradientSource
		style.gradientSource = int(v)
		undos = append(undos, func() { style.gradientSource = prev })
	}
	if v, ok := c.Own(i, gridCellMap); ok {
		prev := style.gradientColors
		style.gradientColors = int(v)
		undos = append(undos, func() { style.gradientColors = prev })
	}
	// These two may be moved by a route, about the cell's own value.
	if v, ok := c.Own(i, "rainbow-freq"); ok {
		if shared := vi.sharedColor("rainbow-freq"); shared > 0 {
			v *= float64(style.gradientFreq) / shared
		}
		put(&style.gradientFreq, v)
	}
	if v, ok := c.Own(i, "palette-shift"); ok {
		put(&gradientShift, v+float64(gradientShift)-vi.sharedColor("palette-shift"))
	}
	swatches := false
	for k, at := range [...]*[3]float32{&style.baseColor, &style.midColor, &style.topColor} {
		hue, lvl := "ck-"+gridSwatches[k]+"-hue", "ck-"+gridSwatches[k]+"-lvl"
		_, hueOwn := c.Own(i, hue)
		_, lvlOwn := c.Own(i, lvl)
		if !hueOwn && !lvlOwn {
			continue
		}
		value := func(id string) float64 {
			if v, ok := vi.cellValue(i, id); ok {
				return v
			}
			return vi.sharedColor(id)
		}
		prev := *at
		*at = KnobColor(value(hue), value(lvl))
		undos, swatches = append(undos, func() { *at = prev }), true
	}
	if swatches {
		uploadSwatches()
		undos = append(undos, uploadSwatches)
	}
	return func() {
		for _, u := range undos {
			u()
		}
	}
}

// cellPaths are the cells of n that run a path of their own of mode, a flow or
// a map: those with a constant by hand, or all under a sweep of one.
func (vi *viewGrid) cellPaths(mode string, n int) (own [GridMax]bool, count int) {
	swept := GridSweepsPath(mode, vi.sweepTarget()) || GridSweepsPath(mode, vi.sweepTarget2())
	if n <= 1 || !swept && !vi.hand.cells.Figures(mode, n) || !GridPathed(mode) || startSweepOn(mode) {
		return own, 0
	}
	for i := range min(n, GridMax) {
		if vi.hand.cells.Apart(i, mode) {
			continue
		}
		if swept || vi.hand.cells.Figure(mode, i) {
			own[i] = true
			count++
		}
	}
	return own, count
}

// markModel stands for the MODEL knob among the marks.
const markModel = "#model"

// ── the marks on the knobs ──────────────────────────────────────────────

// cellMarksSync marks the knobs of the model and the colors by whose they are:
// with FOCUS on a cell, a dashed rim for one the cell can have for itself and
// a whole one for one it has, with its letter; with FOCUS on all, the letters
// of the cells that have it. A knob without a mark is every cell's.
func (vi *viewGrid) cellMarksSync() {
	if !dom.Doc.Truthy() {
		return
	}
	mutateButtonsSync()
	h := &vi.hand
	n, i := vi.n(), h.cells.Cell()
	type mark struct{ id, text, class string }
	var marks []mark
	if n > 1 {
		switch letters := h.cells.ModelLetters(n); {
		case back.editing:
		case i >= 0 && h.cells.OwnModel(i) != "":
			marks = append(marks, mark{markModel, GridCellName(i), "cellset"})
		case i >= 0:
			marks = append(marks, mark{markModel, "", "cellable"})
		case letters != "":
			marks = append(marks, mark{markModel, letters, ""})
		}
		for _, id := range h.cells.KnobIDs(i, run.selectedMode) {
			if strings.HasSuffix(id, "-lvl") && GridCellColor(id) { // in the hue's cell
				continue
			}
			letters := h.cells.Letters(id, n)
			lvl := strings.TrimSuffix(id, "-hue") + "-lvl"
			own := func(i int) bool {
				_, a := h.cells.Own(i, id)
				_, b := h.cells.Own(i, lvl)
				return a || b
			}
			switch {
			case i >= 0 && own(i):
				marks = append(marks, mark{id, GridCellName(i), "cellset"})
			case i >= 0:
				marks = append(marks, mark{id, "", "cellable"})
			case letters != "":
				marks = append(marks, mark{id, letters, ""})
			}
		}
	}
	key := run.selectedMode + strconv.Itoa(i) + vi.panelMode()
	for _, m := range marks {
		key += "|" + m.id + m.text + m.class
	}
	lit := h.cells.Clearable(i, run.selectedMode)
	key += strconv.FormatBool(lit)
	if key == h.marked && !h.showing {
		return
	}
	h.marked = key
	for _, class := range [...]string{"cellset", "cellable"} {
		old := dom.Doc.Call("querySelectorAll", "."+class)
		for k := range old.Length() {
			old.Index(k).Get("classList").Call("remove", class)
		}
	}
	old := dom.Doc.Call("querySelectorAll", ".cellmark")
	for k := range old.Length() {
		old.Index(k).Call("remove")
	}
	for _, m := range marks {
		cell := js.Undefined()
		if m.id != markModel {
			cell = sweptCell(m.id)
		} else if b := bayOf(vi.panelMode()); b != nil {
			if sel := dom.Doc.Call("getElementById", baySelectID(b.Label, b.N)); sel.Truthy() {
				cell = sel.Call("closest", ".pcell")
			}
		}
		if !cell.Truthy() {
			continue
		}
		if m.class != "" {
			cell.Get("classList").Call("add", m.class)
		}
		if m.text == "" {
			continue
		}
		el := dom.Doc.Call("createElement", "span")
		el.Set("className", "cellmark")
		el.Set("textContent", m.text)
		el.Set("title", docf("grid-cellset", "cell", m.text))
		cell.Call("appendChild", el)
	}
	if b := dom.Doc.Call("getElementById", "grid-bank"); b.Truthy() {
		syncTriosIn(b, ".trio")
	}
}

// ── older scenes and links ──────────────────────────────────────────────

// gridOldControl sets a control the Grid had before FOCUS had a position for
// all cells, for a scene written then: link-sw, which gave each cell colors of
// its own when it was off, and focus-n, the cell in focus. handled is false
// for any other control.
func gridOldControl(id, v string) (handled bool) {
	h := &grid.hand
	switch id {
	case "link-sw":
		h.oldUnlinked = v == "0"
		if !h.oldUnlinked {
			grid.focusAll()
		}
	case "focus-n":
		if n, err := strconv.Atoi(v); err == nil && h.oldUnlinked {
			_ = inPageRack{}.Set("grid-focus", strconv.Itoa(min(max(n, 0)+1, grid.n()))) //nolint:errcheck // a position the dial has
		}
	default:
		return false
	}
	return true
}

// cellsLinked sets the cells to what link h of the model on screen says of
// them, once the grid it describes is made.
func (vi *viewGrid) cellsLinked(h string) {
	cells, old := GridCellsOld(h)
	focus, sheet := 0, false
	if !old {
		for part := range strings.SplitSeq(h, "&") {
			switch key, val, _ := strings.Cut(part, "="); key {
			case LinkGridCells:
				cells.LinkRead(run.selectedMode, LinkTextUnescape(val))
			case LinkGridFocus:
				if n, err := strconv.Atoi(val); err == nil {
					focus = n
				}
			case LinkMutateSheet:
				sheet = val == "1" && vi.n() > 1
			}
		}
	}
	cells.Focus = 0
	vi.hand.cells = cells
	mutations.SheetLinked(sheet)
	setSwitch(MutateSheetID, sheet)
	vi.cellChanged()
	son.sync()
	if focus > 0 && focus <= vi.n() && vi.n() > 1 {
		_ = inPageRack{}.Set("grid-focus", strconv.Itoa(focus)) //nolint:errcheck // a position the dial has
	}
}

// cellsNamed sets all the cells at once from text, as a scene gives them
// (GridCellsNamed), and says why it could not.
func (vi *viewGrid) cellsNamed(text string) string {
	vi.focusAll()
	cells, err := GridCellsNamed(run.selectedMode, text)
	if err != nil {
		return err.Error()
	}
	vi.hand.cells = cells
	vi.cellChanged()
	son.sync()
	return ""
}

// cellsLink appends what the cells hold, and FOCUS, to a link.
func (vi *viewGrid) cellsLink(b *strings.Builder) {
	c := &vi.hand.cells
	if s := c.Link(run.selectedMode, vi.n(), vi.modelValue); s != "" {
		b.WriteString("&" + LinkGridCells + "=" + s)
	}
	if c.Focus > 0 {
		b.WriteString("&" + LinkGridFocus + "=" + strconv.Itoa(c.Focus))
	}
	if mutations.Sheet() {
		b.WriteString("&" + LinkMutateSheet + "=1")
	}
}

// ── the outline of the cell in focus ────────────────────────────────────

// cellOutline is the box round the cell in focus, over the canvas and in no
// recording of it.
type cellOutline struct {
	el    js.Value
	shown string
}

// gridCellInk is the color of what a cell has for itself: the outline, the
// marks and the letters.
const gridCellInk = "#58c4f0"

// sync puts the outline round cell i of rects, in canvas pixels, or takes it
// away.
func (o *cellOutline) sync(i int, rects [][4]int, left, top, sx, sy float64) {
	key := ""
	if i >= 0 && i < len(rects) {
		r := rects[i]
		key = strings.Join([]string{
			cssPX(left + float64(r[0])*sx), cssPX(top + float64(gpu.height-r[1]-r[3])*sy),
			cssPX(float64(r[2]) * sx), cssPX(float64(r[3]) * sy), GridCellName(i),
		}, " ")
	}
	if key == o.shown {
		return
	}
	o.shown = key
	if !o.el.Truthy() {
		o.el = dom.Doc.Call("createElement", "div")
		o.el.Set("id", "grid-outline")
		o.el.Get("style").Set("cssText", "position:fixed;z-index:2147482000;pointer-events:none;box-sizing:border-box;"+
			"border:2px solid "+gridCellInk+";border-radius:4px;color:"+gridCellInk+";text-align:right;"+
			"padding:0.1em 0.4em;font:700 16px system-ui,sans-serif;line-height:1.2")
		dom.Doc.Get("body").Call("appendChild", o.el)
	}
	st := o.el.Get("style")
	if key == "" {
		st.Set("display", "none")
		return
	}
	f := strings.Fields(key)
	st.Set("display", "")
	st.Set("left", f[0])
	st.Set("top", f[1])
	st.Set("width", f[2])
	st.Set("height", f[3])
	o.el.Set("textContent", f[4])
}

// cellsShowNow is cellsShow, for a panel just built.
func cellsShowNow() { grid.cellsShow() }

// modelValue is where the rack has knob id, whichever model it is of: what a
// cell with a model of its own starts from.
func (vi *viewGrid) modelValue(id string) (v float64, ok bool) {
	for i := range vi.n() {
		if p := cellParam(vi.hand.cells.OwnModel(i), id); p != nil {
			return float64(*p), true
		}
	}
	return 0, false
}

// cellFigureApply is cellApply for the model's knobs alone.
func (vi *viewGrid) cellFigureApply(mode string, i int) (undo func()) {
	c := &vi.hand.cells
	model := c.Model(i, mode)
	type held struct {
		at *float32
		v  float32
	}
	var was []held
	for _, p := range attractorParams[model] {
		if v, ok := c.Own(i, p.ID); ok && c.Takes(i, mode, p.ID) {
			at := cellParam(model, p.ID)
			was = append(was, held{at, *at})
			*at = float32(v)
		}
	}
	return func() {
		for _, h := range was {
			*h.at = h.v
		}
	}
}
