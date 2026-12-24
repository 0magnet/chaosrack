package rackhost

import (
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"
	"sync"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
)

// The Grid's cells said and pointed at, as the page does (views_js.go): each
// cell's swept values in its corner, a click on a cell focusing it, a shift
// click narrowing FROM and TO round it, a double click making it the model's
// own setting, and BACK putting back what the last of those changed.

// labelText is cell i's label: its swept values, and those set by hand.
func (g gridSet) labelText(i int) string { return g.cells.Label(g.sweep, i, g.n, g.cols) }

// gridLabelsWanted reports whether the labels go on a frame: on the scene
// with LBL, in a take or a render with its recording switch. Called with
// r.mu held.
func (r *Rack) gridLabelsWanted(g gridSet, take bool) bool {
	if g.n <= 1 || g.across == "" && g.down == "" && !g.cells.Clearable(-1, g.sweep.Model) {
		return false
	}
	if take || r.grid.offline {
		return g.labelsRec
	}
	return g.labels
}

// gridMark is a word or two on the scene: a cell's label, or the next-page
// button. Its face is px pixels tall, and it is cut off at right.
type gridMark struct {
	text        string
	x, y, right int
	px          int
	ink         [3]uint8
	// lineH, when there is one, makes it a bar of ink that high instead, x to
	// right.
	lineH int
}

// face is the mark's font. Called with gridLabelMu held.
func (k gridMark) face() font.Face { return gridLabelFace(k.px) }

// gridLabelsDraw writes each cell's label into its top left corner of m, a
// frame of the grid, when they are wanted there (gridLabelsWanted).
func (r *Rack) gridLabelsDraw(m *rackpic.Image, take bool) {
	if m == nil {
		return
	}
	marks := r.gridLabelMarks(m.W, m.H, take)
	gridLabelMu.Lock()
	defer gridLabelMu.Unlock()
	for _, k := range marks {
		gridLabelPaint(m, k.face(), k.text, k.x, k.y, k.right, k.ink)
	}
}

// gridLabelMarks are the cells' labels on a w by h frame. Overlaid, the cells
// are the one frame, and their labels stand one under another, each in its
// cell's color.
func (r *Rack) gridLabelMarks(w, h int, take bool) []gridMark {
	if w < 32 || h < 32 {
		return nil
	}
	r.mu.Lock()
	g := r.gridNow(w, h)
	want := r.gridLabelsWanted(g, take)
	r.mu.Unlock()
	cells := gridCells(g, w, h)
	if !want || len(cells) < g.shown {
		return nil // too small to divide: one view, nothing to tell apart
	}
	px := gridLabelSize(g, cells, h)
	gridLabelMu.Lock()
	defer gridLabelMu.Unlock()
	face := gridLabelFace(px)
	if face == nil {
		return nil
	}
	lh := face.Metrics().Height.Ceil() + 4
	var marks []gridMark
	for i, at := range cells {
		text := g.labelText(i)
		if text == "" {
			continue
		}
		ink := [3]uint8{235, 238, 245}
		if g.overlay && i == g.cells.Cell() {
			text = attractor.GridCellName(i) + " \u25b8 " + text // no cell to draw an outline round
		}
		y := at.Min.Y + 2
		if g.overlay {
			y += i * lh
		}
		if t := g.sweep.Tint(i, g.n, g.cols, g.overlay); t != nil {
			c := t.Ink()
			ink = [3]uint8{uint8(c[0] * 255), uint8(c[1] * 255), uint8(c[2] * 255)}
		}

		marks = append(marks, gridMark{text: text, x: at.Min.X + 2, y: y, right: at.Max.X, px: px, ink: ink})
	}
	return marks
}

// gridLabelSize is how tall the marks' face is on a frame h high, in pixels.
func gridLabelSize(g gridSet, cells []image.Rectangle, h int) int {
	cellH := cells[0].Dy()
	if g.overlay {
		cellH = h / 4
	}
	return min(max(int(math.Round(float64(cellH)*0.07)), 10), 22)
}

// gridPager is the next-page button on a w by h scene, bottom right, and the
// box it takes: ok while a list sweep has more pages than the one shown.
func (g gridSet) gridPager(w, h int) (k gridMark, box image.Rectangle, ok bool) {
	text := g.sweep.PageText(g.n, g.cols)
	cells := gridCells(g, w, h)
	if text == "" || w < 32 || h < 32 || len(cells) < g.shown {
		return k, box, false
	}
	px := min(gridLabelSize(g, cells, h)+3, 22)
	gridLabelMu.Lock()
	defer gridLabelMu.Unlock()
	face := gridLabelFace(px)
	if face == nil {
		return k, box, false
	}
	size := gridLabelBox(face, text)
	box = image.Rectangle{Max: size}.Add(image.Pt(max(w-size.X-4, 0), max(h-size.Y-4, 0)))
	ink := [3]uint8{sweptArrow >> 16, sweptArrow >> 8 & 0xff, sweptArrow & 0xff}
	return gridMark{text: text, x: box.Min.X, y: box.Min.Y, right: w, px: px, ink: ink}, box, true
}

// gridPagerNow is gridPager as the rack is set now. A render has none, there
// being no hand to press it.
func (r *Rack) gridPagerNow(w, h int) (gridMark, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.grid.offline {
		return gridMark{}, false
	}
	k, _, ok := r.gridNow(w, h).gridPager(w, h)
	return k, ok
}

// sceneNotesDraw writes sceneNotes on the scene shown, m.
func (r *Rack) sceneNotesDraw(m *rackpic.Image) {
	if m == nil {
		return
	}
	marks := r.sceneNotes(m.W, m.H)
	gridLabelMu.Lock()
	defer gridLabelMu.Unlock()
	for _, k := range marks {
		if k.lineH > 0 {
			gridLinePaint(m, k)
			continue
		}
		gridLabelPaint(m, k.face(), k.text, k.x, k.y, k.right, k.ink)
	}
}

// gridLinePaint fills a bar of m.
func gridLinePaint(m *rackpic.Image, k gridMark) {
	for y := max(k.y, 0); y < min(k.y+k.lineH, m.H); y++ {
		for x := max(k.x, 0); x < min(k.right, m.W); x++ {
			copy(m.Px[3*(y*m.W+x):], k.ink[:])
		}
	}
}

// sceneNotes are what is written on a w by h scene for its viewer and is in no
// take: the outline of the cell in focus, the next-page button, and what a
// sound model needs.
func (r *Rack) sceneNotes(w, h int) (marks []gridMark) {
	marks = r.focusMarks(w, h)
	if k, ok := r.gridPagerNow(w, h); ok {
		marks = append(marks, k)
	}
	if k, ok := r.quietMark(w, h); ok {
		marks = append(marks, k)
	}
	return marks
}

// gridMarkCells are the labels and the next-page button as pictures on a w by
// h frame the GPU draws, over what it holds. With take set a recording is
// being made of the frame, which then shows only what the recording may.
func (r *Rack) gridMarkCells(w, h int, take bool) []sceneframe.Cell {
	marks := r.gridLabelMarks(w, h, take)
	if !take {
		marks = append(marks, r.sceneNotes(w, h)...)
	}
	if slices.Equal(marks, r.grid.marks) {
		return r.grid.markCells // the same pictures, which the GPU holds already
	}
	gridLabelMu.Lock()
	defer gridLabelMu.Unlock()
	var cells []sceneframe.Cell
	for _, k := range marks {
		if k.lineH > 0 {
			pic := image.NewRGBA(image.Rect(0, 0, 1, 1))
			copy(pic.Pix, []uint8{k.ink[0], k.ink[1], k.ink[2], 255})
			size := image.Pt(k.right-k.x, k.lineH)
			sx, sy := float32(size.X), float32(size.Y)
			cells = append(cells, sceneframe.Cell{
				At:    image.Rectangle{Max: size}.Add(image.Pt(k.x, k.y)),
				Quads: []sceneframe.Quad{{Pic: pic, BL: [2]float32{0, sy}, BR: [2]float32{sx, sy}}},
			})
			continue
		}
		size := gridLabelBox(k.face(), k.text)
		size.X, size.Y = min(size.X, k.right-k.x, w-k.x), min(size.Y, h-k.y)
		if size.X <= 0 || size.Y <= 0 {
			continue
		}
		band := &rackpic.Image{W: size.X, H: size.Y, Px: make([]byte, 3*size.X*size.Y)}
		gridLabelPaint(band, k.face(), k.text, 0, 0, size.X, k.ink)
		pic := image.NewRGBA(image.Rectangle{Max: size})
		for i := range size.X * size.Y {
			copy(pic.Pix[4*i:], []uint8{band.Px[3*i], band.Px[3*i+1], band.Px[3*i+2], 255})
		}
		sx, sy := float32(size.X), float32(size.Y)
		cells = append(cells, sceneframe.Cell{
			At:    image.Rectangle{Max: size}.Add(image.Pt(k.x, k.y)),
			Quads: []sceneframe.Quad{{Pic: pic, BL: [2]float32{0, sy}, BR: [2]float32{sx, sy}}},
		})
	}
	r.grid.marks, r.grid.markCells = marks, cells
	return cells
}

// gridLabelMu guards the faces, which are not safe to share.
var gridLabelMu sync.Mutex

var gridLabelFaces = map[int]font.Face{}

// gridLabelFace is the labels' face at px pixels, made once per size.
func gridLabelFace(px int) font.Face {
	if f, ok := gridLabelFaces[px]; ok {
		return f
	}
	f, err := opentype.Parse(gobold.TTF)
	if err != nil {
		return nil
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: float64(px), DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return nil
	}
	gridLabelFaces[px] = face
	return face
}

// gridLabelPad is the band's margin either side of the text, in pixels.
const gridLabelPad = 3

// gridLabelBox is how large text's band is.
func gridLabelBox(face font.Face, text string) image.Point {
	return image.Pt(font.MeasureString(face, text).Ceil()+2*gridLabelPad, face.Metrics().Height.Ceil()+2)
}

// gridLabelPaint writes text at x, y of m on a dark band, in ink, cut off at
// right.
func gridLabelPaint(m *rackpic.Image, face font.Face, text string, x, y, right int, ink [3]uint8) {
	met := face.Metrics()
	pad := gridLabelPad
	size := gridLabelBox(face, text)
	bw := min(size.X, right-x, m.W-x)
	bh := min(size.Y, m.H-y)
	if bw <= 0 || bh <= 0 {
		return
	}
	mask := image.NewAlpha(image.Rect(0, 0, bw, bh))
	d := font.Drawer{Dst: mask, Src: image.NewUniform(color.Alpha{255}), Face: face}
	d.Dot = fixed.P(pad, 1+met.Ascent.Ceil())
	d.DrawString(text)
	for row := range bh {
		for col := range bw {
			t := float64(mask.Pix[row*mask.Stride+col]) / 255
			o := 3 * ((y+row)*m.W + x + col)
			for k := range 3 {
				v := float64(m.Px[o+k])*0.45*(1-t) + float64(ink[k])*t
				m.Px[o+k] = uint8(min(255, v))
			}
		}
	}
}

// gridClickSlop is how far, in pixels, a press may move and still be a
// click rather than a drag, and gridDoubleClick how soon a second click on
// the same cell makes a double click.
const (
	gridClickSlop   = 4
	gridDoubleClick = 400 * time.Millisecond
)

// gridPointer follows a hand on a w by h scene for the Grid: kind is
// SceneAct's, with "up-shift" a release with Shift held. A press that comes
// up where it went down is a click on the cell there. Called with s.mu held
// and not r.mu.
func (r *Rack) gridPointer(w, h int, x, y float64, kind string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := &r.grid.press
	switch kind {
	case "down":
		*p = gridPress{x: x, y: y, held: true}
	case "move":
		if p.held && math.Hypot(x-p.x, y-p.y) > gridClickSlop {
			p.moved = true
		}
	case "up", "up-shift":
		click := p.held && !p.moved && math.Hypot(x-p.x, y-p.y) <= gridClickSlop
		*p = gridPress{}
		if click {
			r.gridClick(w, h, x, y, kind == "up-shift")
		}
	}
}

// gridClick is a click at x, y of a w by h scene: on a cell of a tiled grid
// it focuses the cell, on the one in focus all of them; with shift it narrows
// FROM and TO round it; a second on the same cell soon after makes it the model's own setting. Called with
// r.mu held.
func (r *Rack) gridClick(w, h int, x, y float64, shift bool) {
	g := r.gridNow(w, h)
	if _, box, ok := g.gridPager(w, h); ok && image.Pt(int(x), int(y)).In(box) {
		pages := g.sweep.Pages(g.n, g.cols)
		_ = r.set("grid-page", strconv.Itoa((g.sweep.PageNow(g.n, g.cols)+1)%pages)) //nolint:errcheck // within the control's range
		return
	}
	if g.n <= 1 || g.overlay {
		return
	}
	cells := gridCells(g, w, h)
	boxes := make([][4]int, len(cells))
	for i, c := range cells {
		boxes[i] = [4]int{c.Min.X, c.Min.Y, c.Dx(), c.Dy()}
	}
	i := attractor.GridCellAt(boxes, int(x), int(y))
	if i < 0 || len(cells) < g.shown {
		return
	}
	now := time.Now()
	double := !shift && r.grid.clicked.cell == i && now.Sub(r.grid.clicked.at) < gridDoubleClick
	r.grid.clicked = gridLastClick{cell: i, at: now}
	switch {
	case shift:
		if lo, hi, ok := g.sweep.Narrow(i, g.n, g.cols); ok {
			r.gridChange(map[string]string{
				"sweep-lo": strconv.FormatFloat(float64(lo), 'f', 4, 32),
				"sweep-hi": strconv.FormatFloat(float64(hi), 'f', 4, 32),
			})
		}
	case double:
		r.grid.clicked = gridLastClick{cell: -1}
		set, ok := g.cells.Promote(g.sweep, i, g.n, g.cols)
		if !ok {
			return
		}
		set["view-n"] = "0"
		if g.cells.Apart(i, r.grid.model) {
			set[r.selector] = g.cells.OwnModel(i)
		}
		r.gridChange(set)
	default:
		at := i + 1
		if g.cells.Cell() == i {
			at = 0
		}
		_ = r.set("grid-focus", strconv.Itoa(at)) //nolint:errcheck // a position the dial has
	}
}

// gridChange sets the controls to the values given, keeping what they were
// for BACK. Called with r.mu held.
func (r *Rack) gridChange(set map[string]string) {
	if _, ok := set["view-n"]; ok {
		r.focusAll() // the rest are for the one view left
	}
	was := map[string]string{}
	for id := range set {
		was[id] = r.value(id)
	}
	model, chosen := set[r.selector]
	if chosen {
		was[r.selector] = r.model()
		for _, id := range attractor.GridCellColorIDs() {
			was[id] = r.value(id) // a model brings its colors
		}
	}
	// The grid's size first, as a link's are, so a promoted cell's values
	// are set on the one cell the grid is left with.
	if v, ok := set["view-n"]; ok {
		_ = r.set("view-n", v) //nolint:errcheck // a value the dial has
	}
	if chosen {
		_ = r.playModel(model) //nolint:errcheck // a model a cell had
	}
	for id, v := range set {
		if id != "view-n" && id != r.selector {
			_ = r.set(id, v) //nolint:errcheck // a value the cell was drawn with
		}
	}
	r.gridBackKeep(gridBackStep{set: was})
}

// gridBackKeep keeps a step for BACK. Called with r.mu held.
func (r *Rack) gridBackKeep(step gridBackStep) {
	r.grid.back = append(r.grid.back, step)
	if len(r.grid.back) > gridBackDepth {
		r.grid.back = r.grid.back[len(r.grid.back)-gridBackDepth:]
	}
}

// gridBackStep is what one press changed: the controls as they were, and with
// cellsKept what the cells had for themselves.
type gridBackStep struct {
	set       map[string]string
	cells     attractor.GridCells
	cellsKept bool
}

// gridBackDepth is how many presses BACK can undo.
const gridBackDepth = 32

// gridBack puts back what the last press on a cell changed. Called with
// r.mu held.
func (r *Rack) gridBack() {
	gv := &r.grid
	if len(gv.back) == 0 {
		return
	}
	step := gv.back[len(gv.back)-1]
	gv.back = gv.back[:len(gv.back)-1]
	if step.cellsKept {
		focus := gv.hand.cells.Focus
		gv.hand.cells = step.cells
		gv.hand.cells.Focus = focus
		r.cellsShow()
		return
	}
	was := step.set
	if _, ok := was["view-n"]; ok {
		r.focusAll()
	}
	if v, ok := was["view-n"]; ok {
		_ = r.set("view-n", v) //nolint:errcheck // the value it had
	}
	if v, ok := was[r.selector]; ok {
		_ = r.playModel(v) //nolint:errcheck // the model it was
	}
	for id, v := range was {
		if id != "view-n" && id != r.selector {
			_ = r.set(id, v) //nolint:errcheck // the value it had
		}
	}
}
