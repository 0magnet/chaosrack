package rackhost

import (
	"math"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// FOCUS and what is set by hand in single cells of the Grid (gridcells_js.go
// is the page's half, attractor.GridCells what both keep).

// gridHand is what the cells have for themselves. While FOCUS is on one, the
// controls it can have for itself stand at its values, and shared holds what
// they stood at for all of them, which is what the rack goes by
// (Rack.value).
type gridHand struct {
	cells  attractor.GridCells
	shared map[string]string
	// oldUnlinked is set while a scene from before FOCUS had a position for
	// all cells has switched link-sw off (gridOldControl).
	oldUnlinked bool
	// paths are the cells' own paths of a flow or a map, and sharedBox the
	// box the shared one fills.
	paths [attractor.GridMax]gridPath
	// pathsAnew has a bit for each cell whose path is to be made anew.
	pathsAnew  atomic.Uint32
	sharedBox  attractor.GridPathBox
	sharedRest attractor.GridPathRest
	sharedKey  string
	// panelOf is the model whose bank the panel shows, and heard the constants
	// Model Out plays the focused cell at.
	panelOf string
	heard   *dynamics.ParamSet
}

// focusSet puts FOCUS on position n: 0 for all cells, then each. Called with
// r.mu held.
func (r *Rack) focusSet(n int) {
	h := &r.grid.hand
	h.cells.Focus = n
	h.cells.Within(attractor.GridCount(float32(r.number("view-n"))))
	r.cellsShow()
}

// focusAll puts FOCUS on all cells, before the controls are set for them.
// Called with r.mu held.
func (r *Rack) focusAll() {
	if r.grid.hand.cells.Focus != 0 {
		_ = r.set("grid-focus", "0") //nolint:errcheck // a position the dial has
	}
}

// focusAway is focusAll until the function it returns is called.
func (r *Rack) focusAway() (back func()) {
	at := r.grid.hand.cells.Focus
	r.focusAll()
	return func() {
		if at > 0 && r.grid.hand.cells.Focus == 0 {
			_ = r.set("grid-focus", strconv.Itoa(at)) //nolint:errcheck // where it was
		}
	}
}

// cellsForget takes every cell's own values away. Called with r.mu held.
func (r *Rack) cellsForget() {
	r.focusAll()
	r.grid.hand.cells.Forget()
	r.sheetLinked(false)
	r.grid.hand.oldUnlinked = false
	r.cellsChanged()
}

// cellsChanged follows a change of what the cells hold. Called with r.mu held.
func (r *Rack) cellsChanged() {
	r.refigure.Store(true)
	r.sound.mu.Lock()
	r.modelHeardSet()
	r.sound.mu.Unlock()
	r.placeSweptMarks()
}

// cellsShow has the controls stand at the values of the cell in focus, or at
// those of every cell again. Called with r.mu held.
func (r *Rack) cellsShow() {
	h := &r.grid.hand
	if h.cells.Cell() >= 0 && r.back.editing {
		r.backEditSet(false) // the panel is the cell's now
	}
	was := h.shared
	h.shared = nil
	for id, v := range was {
		r.standAt(id, v)
	}
	if i := h.cells.Cell(); i >= 0 {
		h.shared = map[string]string{}
		r.cellModelShow()
		g := r.gridNow(0, 0)
		over := r.cellValues(r.grid.model, i, g)
		for _, id := range h.cells.KnobIDs(i, r.grid.model) {
			k, ok := r.byID[id]
			if !ok {
				continue
			}
			h.shared[id] = r.ctls[k].Value
			if v, has := over[id]; has {
				r.standAt(id, strconv.FormatFloat(v, 'f', -1, 32))
			}
		}
	}
	r.panelFollow()
	r.cellsChanged()
}

// standAt shows control id at v and does nothing else.
func (r *Rack) standAt(id, v string) {
	if i, ok := r.byID[id]; ok && r.ctls[i].Value != v {
		r.ctls[i].Value = v
		r.turn(&r.ctls[i])
	}
}

// cellTakes is control c turned to v with FOCUS on a cell, and reports whether
// the turn was the cell's alone. Called with r.mu held.
func (r *Rack) cellTakes(c *racktui.Control, v string) bool {
	h := &r.grid.hand
	if _, held := h.shared[c.ID]; !held {
		return false
	}
	if c.Value == v {
		return true
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return false
	}
	h.cells.Set(h.cells.Cell(), c.ID, f)
	c.Value = v
	r.turn(c)
	r.cellsChanged()
	return true
}

// cellRelease is the reset of control id: with FOCUS on a cell, the knob goes
// back to the sweep or to what every cell has, and it reports that it did.
// Called with r.mu held.
func (r *Rack) cellRelease(id string) bool {
	h := &r.grid.hand
	if _, held := h.shared[id]; !held {
		return false
	}
	i := h.cells.Cell()
	if id == r.selector && h.cells.ModelRelease(i) || h.cells.Release(i, id) {
		r.cellsShow()
	}
	return true
}

// cellsClear is FOCUS's C: it takes from the cell in focus what was set by
// hand, or with FOCUS on all, from every cell. BACK puts it back. Called with
// r.mu held.
func (r *Rack) cellsClear() {
	h := &r.grid.hand
	if !h.cells.Clearable(h.cells.Cell(), r.grid.model) {
		return
	}
	r.gridBackKeep(attractor.GridBackStep{Cells: h.cells.Copy(), CellsKept: true})
	h.cells.Clear(h.cells.Cell(), r.grid.model)
	r.cellsShow()
}

// gridOldControl sets a control the Grid had before FOCUS had a position for
// all cells, for a scene written then, as the page does. Called with r.mu
// held.
func (r *Rack) gridOldControl(id, v string) (handled bool) {
	h := &r.grid.hand
	switch id {
	case "link-sw":
		h.oldUnlinked = v == "0"
		if !h.oldUnlinked {
			r.focusAll()
		}
	case "focus-n":
		if n, err := strconv.Atoi(v); err == nil && h.oldUnlinked {
			cells := attractor.GridCount(float32(r.number("view-n")))
			_ = r.set("grid-focus", strconv.Itoa(min(max(n, 0)+1, cells))) //nolint:errcheck // a position the dial has
		}
	default:
		return false
	}
	return true
}

// cellsLinked sets the cells to what a link says of them, once the grid it
// describes is made. Called with r.mu held.
func (r *Rack) cellsLinked(link string) {
	cells, old := attractor.GridCellsOld(link)
	focus, sheet := 0, false
	if !old {
		for part := range strings.SplitSeq(link, "&") {
			switch key, val, _ := strings.Cut(part, "="); key {
			case attractor.LinkGridCells:
				cells.LinkRead(r.grid.model, attractor.LinkTextUnescape(val))
			case attractor.LinkGridFocus:
				if n, err := strconv.Atoi(val); err == nil {
					focus = n
				}
			case attractor.LinkMutateSheet:
				sheet = val == "1" && attractor.GridCount(float32(r.number("view-n"))) > 1
			}
		}
	}
	cells.Focus = 0
	r.sheetLinked(sheet)
	r.grid.hand.cells = cells
	r.cellsChanged()
	if focus > 0 {
		_ = r.set("grid-focus", strconv.Itoa(focus)) //nolint:errcheck // past the grid's end it stays on all
	}
}

// cellsNamed sets all the cells at once from text, as a scene gives them
// (attractor.GridCellsNamed).
func (r *Rack) cellsNamed(text string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.focusAll()
	cells, err := attractor.GridCellsNamed(r.model(), text)
	if err != nil {
		return err
	}
	r.grid.hand.cells = cells
	r.cellsChanged()
	return nil
}

// linkGridKey reports whether link key k is read by cellsLinked. pl was a set
// of controls that stayed shared, and drew nothing.
func linkGridKey(k string) bool {
	switch k {
	case attractor.LinkGridCells, attractor.LinkGridFocus, attractor.LinkMutateSheet, attractor.LinkGridShared, attractor.LinkGridFocusOld, "pl":
		return true
	}
	return false
}

// ── a flow's or a map's own path in a cell ──────────────────────────────

// gridPath is the path one cell runs at constants of its own, and where its
// figure is put (attractor/gridpaths.go).
type gridPath struct {
	key    string
	params *dynamics.ParamSet
	trail  trail
	cloud  cloudState
	rest   attractor.GridPathRest
	box    attractor.GridPathBox
	// framing is what box was when the sheet was framed.
	framing attractor.GridPathFraming
}

// pathed reports whether cell i of g runs a path of its own: one with a
// constant by hand, or any under a sweep of one. Called with r.mu held.
func (r *Rack) pathed(key string, g gridSet, i int) bool {
	if g.n <= 1 || g.starting() || !attractor.GridPathed(key) || g.cells.Apart(i, key) {
		return false
	}
	return attractor.GridSweepsPath(key, g.across) || attractor.GridSweepsPath(key, g.down) ||
		r.grid.hand.cells.Figure(key, i)
}

// pathFigures gives each cell of plans with constants of its own the figure of
// its own path, run on for the frame, on sheet (Rack.sheetOf). Called with s.mu
// held and not r.mu.
func (r *Rack) pathFigures(key, sheet string, plans []cellPlan, paused bool, run int, speed, frames float64, dots bool) {
	h := &r.grid.hand
	anew := h.pathsAnew.Swap(0)
	for i := range h.paths {
		if anew>>i&1 != 0 {
			h.paths[i] = gridPath{}
		}
	}
	count := 0
	for _, p := range plans {
		if p.consts != nil {
			count++
		}
	}
	if count == 0 || len(plans) <= 1 {
		return
	}
	if h.sharedKey != key || anew != 0 {
		h.sharedKey = key
		h.sharedRest.Reset()
	}
	r.params.Use(func() {
		if _, due := h.sharedRest.Due(attractor.GridConstants(key, nil)); due {
			h.sharedBox = attractor.GridPathBoxOf(key)
		}
	})
	for i := range plans {
		if plans[i].consts == nil {
			continue
		}
		c, stage := &h.paths[i], plans[i].stage
		key := key
		if stage != nil {
			key = stage.model
		}
		if c.key != key || c.params == nil {

			set := r.params.Copy()
			*c = gridPath{key: key, params: set}
			c.trail.params, c.cloud.params = set, set
		}
		c.params.ValuesSet(plans[i].consts)
		c.params.IntegratorSet(r.params.Integrator())
		at := ""
		c.params.Use(func() {
			consts := attractor.GridConstants(key, nil)
			for _, v := range consts {
				at += "|" + strconv.FormatFloat(float64(v), 'g', -1, 32)
			}
			if _, due := c.rest.Due(plans[i].held); due {
				c.box = attractor.GridPathBoxOf(key)
			}
		})
		if stage != nil {
			c.cloud.within = c.box
			c.framing.Follow(sheet, c.box, nil)
			stage.fit = attractor.GridPathModelFit(key, c.framing.Box)
		} else {
			c.cloud.within = attractor.GridPathBox{}
			c.framing.Follow(sheet, c.box, &h.sharedBox)
		}
		fig := attractor.Figure{Kind: attractor.FigurePath}
		var pts [][3]float64
		if dynamics.IsMap(key) {
			fig.Kind = attractor.FigurePoints
			pts, _ = c.cloud.iterateFigure(key, at, paused, run)
		} else {
			if !paused || len(c.trail.pts) == 0 {
				c.trail.advanceIn(key, run, speed, frames, trailBudget/count)
			}
			pts = c.trail.pts
			if len(c.box.Way) > 0 {
				pts = c.box.Way // it rests on a point: how it came there
			}
			if dots {
				fig.Kind = attractor.FigurePoints
			}
		}
		fig.Points = make([][3]float64, len(pts))
		for k, p := range pts {
			fig.Points[k] = c.framing.Fit.Point(p)
		}
		plans[i].path = &fig
	}
}

// ── the marks ───────────────────────────────────────────────────────────

// The page's colors for what a cell has for itself: the rim, the letters and
// the outline, and the rim of a knob it can have.
const (
	cellInk     = 0x58c4f0
	cellInkDark = 0x2f6379
)

// cellMarks are the marks on the knobs by whose they are, as the page's
// (cellMarksSync), and what they say. Called with r.mu held.
func (r *Rack) cellMarks(n int) (marks []*rackpic.Item, sig string) {
	if n <= 1 {
		return nil, ""
	}
	c := &r.grid.hand.cells
	i := c.Cell()
	for _, id := range append(c.KnobIDs(i, r.grid.model), r.selector) {
		if strings.HasSuffix(id, "-lvl") {
			continue // in the hue's cell
		}
		box, ok := r.pic.Ctls[id]
		if !ok {
			continue
		}
		text, rim := c.Letters(id, n), 0
		if id == r.selector {
			text = c.ModelLetters(n)
		}
		if i >= 0 {
			text, rim = "", cellInkDark
			_, hue := c.Own(i, id)
			_, lvl := c.Own(i, strings.TrimSuffix(id, "-hue")+"-lvl")
			if hue || lvl || id == r.selector && c.OwnModel(i) != "" {
				text, rim = attractor.GridCellName(i), cellInk
			}
		}
		if rim != 0 {
			marks = append(marks, &rackpic.Item{X: box[0], Y: box[1], W: box[2], H: box[3], Border: &rim})
			sig += id + strconv.Itoa(rim)
		}
		if text != "" {
			ink := cellInk
			marks = append(marks, &rackpic.Item{X: box[0] + 3, Y: box[1] + 2, W: 10 * float64(len(text)), H: 10, Text: text, Ink: &ink})
			sig += id + text
		}
	}
	if lit := r.cellClearLit(); len(lit) > 0 {
		marks, sig = append(marks, lit...), sig+"C"
	}
	return marks, sig
}

// The page's lit letter of a P-unit's button and its glow.
const (
	punitLit     = 0xff3b30
	punitLitGlow = 0xff2a20
)

// cellClearLit is FOCUS's C lit, while it has something to clear: the button's
// letter over again. Called with r.mu held.
func (r *Rack) cellClearLit() (lit []*rackpic.Item) {
	c := &r.grid.hand.cells
	box, ok := r.pic.Ctls["cell-clear"]
	if !ok || !c.Clearable(c.Cell(), r.grid.model) {
		return nil
	}
	for _, it := range r.pic.Items[:min(r.outside, len(r.pic.Items))] {
		if it != nil && it.Text == "C" && inside(it, box) {
			on, ink, glow := *it, punitLit, punitLitGlow
			on.Ink, on.TextGlow = &ink, &glow
			lit = append(lit, &on)
		}
	}
	return lit
}

// focusMarks are the outline round the cell in focus on a w by h scene and its
// letter, for the viewer and in no take.
func (r *Rack) focusMarks(w, h int) []gridMark {
	r.mu.Lock()
	g := r.gridNow(w, h)
	i := r.grid.hand.cells.Cell()
	offline := r.grid.offline
	r.mu.Unlock()
	cells := gridCells(g, w, h)
	if i < 0 || offline || g.n <= 1 || g.overlay || i >= len(cells) || len(cells) < g.shown || w < 32 || h < 32 {
		return nil
	}
	ink := [3]uint8{cellInk >> 16, cellInk >> 8 & 0xff, cellInk & 0xff}
	at, t := cells[i], max(1, int(math.Round(2*float64(w)/pageWidth*0.8)))
	line := func(x, y, lw, lh int) gridMark {
		return gridMark{x: x, y: y, right: x + lw, lineH: lh, ink: ink}
	}
	marks := []gridMark{
		line(at.Min.X, at.Min.Y, at.Dx(), t), line(at.Min.X, at.Max.Y-t, at.Dx(), t),
		line(at.Min.X, at.Min.Y, t, at.Dy()), line(at.Max.X-t, at.Min.Y, t, at.Dy()),
	}
	name := attractor.GridCellName(i)
	k := gridMark{text: name, y: at.Min.Y + t + 1, right: at.Max.X - t, px: gridLabelSize(g, cells, h), ink: ink}
	gridLabelMu.Lock()
	defer gridLabelMu.Unlock()
	face := k.face()
	if face == nil {
		return marks
	}
	k.x = max(k.right-gridLabelBox(face, name).X, at.Min.X)
	return append(marks, k)
}

// gridControlSet does what the Grid's control id does at v. Called with r.mu
// held.
func (r *Rack) gridControlSet(id, v string) {
	if r.mutateSet(id, v) || r.roomSet(id, v) {
		return
	}
	switch id {
	case "view-n":
		r.mutate.GridSized(mutateRack{r}, attractor.GridCount(float32(r.number(id))))
		r.gridCells()
		r.placeSweptMarks()
	case "sweep-p", "sweep2-p", "sweep-lo", "sweep-hi", "grid-log", "grid-page":
		if id == "grid-page" {
			r.grid.pagedAs = "" // a page of whatever is swept now
		}
		if r.grid.hand.cells.Focus > 0 {
			r.cellsShow() // where the cell in focus now is
		}
		r.placeSweptMarks()
	case "sweep-drift":
		if r.number(id) == 0 {
			r.grid.offset = 0 // stopped, the sheet is back where FROM and TO put it
		}
	case "grid-focus":
		n, _ := strconv.Atoi(v) //nolint:errcheck // a position of the dial
		r.focusSet(n)
	case "cell-clear":
		if v != "0" {
			r.cellsClear()
			_ = r.set(id, "0") //nolint:errcheck // the switch's own value
		}
	case "grid-back":
		if v != "0" {
			r.gridBack()
			_ = r.set(id, "0") //nolint:errcheck // the switch's own value
		}
	}
}
