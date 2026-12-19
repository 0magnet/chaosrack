package rackhost

import (
	"image"
	"image/color"
	"math"
	"strconv"
	"sync"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// The Grid's cells said and pointed at, as the page does (views_js.go): each
// cell's swept values in its corner, a click on a cell focusing it, a shift
// click narrowing FROM and TO round it, a double click making it the model's
// own setting, and BACK putting back what the last of those changed.

// labelText is cell i's label: its swept values.
func (g gridSet) labelText(i int) string { return g.sweep.CellLabel(i, g.n, g.cols) }

// gridLabelsWanted reports whether the labels go on a frame: on the scene
// with LBL, in a take or a render with its recording switch. Called with
// r.mu held.
func (r *Rack) gridLabelsWanted(g gridSet, take bool) bool {
	if g.n <= 1 || (g.across == "" && g.down == "") {
		return false
	}
	if take || r.grid.offline {
		return g.labelsRec
	}
	return g.labels
}

// gridLabelsDraw writes each cell's label into its top left corner of m, a
// frame of the grid, when they are wanted there (gridLabelsWanted).
// Overlaid, the cells are the one frame, and their labels stand one under
// another, each in its cell's color.
func (r *Rack) gridLabelsDraw(m *rackpic.Image, take bool) {
	if m == nil || m.W < 32 || m.H < 32 {
		return
	}
	r.mu.Lock()
	g := r.gridNow(m.W, m.H)
	want := r.gridLabelsWanted(g, take)
	var texts []string
	if want {
		for i := range g.n {
			texts = append(texts, g.labelText(i))
		}
	}
	r.mu.Unlock()
	if !want {
		return
	}
	cells := gridCells(g, m.W, m.H)
	if len(cells) < g.n {
		return // too small to divide: one view, nothing to tell apart
	}
	gridLabelMu.Lock()
	defer gridLabelMu.Unlock()
	cellH := cells[0].Dy()
	if g.overlay {
		cellH = m.H / 4
	}
	face := gridLabelFace(min(max(int(math.Round(float64(cellH)*0.07)), 10), 22))
	if face == nil {
		return
	}
	lh := face.Metrics().Height.Ceil() + 4
	for i, at := range cells {
		ink := [3]uint8{235, 238, 245}
		if !g.link && i == g.focus {
			ink = [3]uint8{sweptArrow >> 16, sweptArrow >> 8 & 0xff, sweptArrow & 0xff}
		}
		y := at.Min.Y + 2
		if g.overlay {
			y += i * lh
			if i > 0 {
				t := attractor.GridOverlayTints[i-1]
				ink = [3]uint8{uint8(t[0] * 255), uint8(t[1] * 255), uint8(t[2] * 255)}
			}
		}
		gridLabelPaint(m, face, texts[i], at.Min.X+2, y, at.Max.X, ink)
	}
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

// gridLabelPaint writes text at x, y of m on a dark band, in ink, cut off at
// right.
func gridLabelPaint(m *rackpic.Image, face font.Face, text string, x, y, right int, ink [3]uint8) {
	met := face.Metrics()
	pad := 3
	bw := min(font.MeasureString(face, text).Ceil()+2*pad, right-x, m.W-x)
	bh := min(met.Height.Ceil()+2, m.H-y)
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
// it focuses the cell; with shift it narrows FROM and TO round it; a second
// on the same cell soon after makes it the model's own setting. Called with
// r.mu held.
func (r *Rack) gridClick(w, h int, x, y float64, shift bool) {
	g := r.gridNow(w, h)
	if g.n <= 1 || g.overlay {
		return
	}
	cells := gridCells(g, w, h)
	boxes := make([][4]int, len(cells))
	for i, c := range cells {
		boxes[i] = [4]int{c.Min.X, c.Min.Y, c.Dx(), c.Dy()}
	}
	i := attractor.GridCellAt(boxes, int(x), int(y))
	if i < 0 || len(cells) < g.n {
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
		set := g.sweep.Promote(i, g.n, g.cols)
		set["view-n"] = "0"
		r.gridChange(set)
	default:
		_ = r.set("focus-n", strconv.Itoa(i)) //nolint:errcheck // a position the dial has
	}
}

// gridChange sets the controls to the values given, keeping what they were
// for BACK. Called with r.mu held.
func (r *Rack) gridChange(set map[string]string) {
	was := map[string]string{}
	for id := range set {
		was[id] = r.value(id)
	}
	// The grid's size first, as a link's are, so a promoted cell's values
	// are set on the one cell the grid is left with.
	if v, ok := set["view-n"]; ok {
		_ = r.set("view-n", v) //nolint:errcheck // a value the dial has
	}
	for id, v := range set {
		if id != "view-n" {
			_ = r.set(id, v) //nolint:errcheck // a value the cell was drawn with
		}
	}
	r.grid.back = append(r.grid.back, was)
	if len(r.grid.back) > gridBackDepth {
		r.grid.back = r.grid.back[len(r.grid.back)-gridBackDepth:]
	}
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
	was := gv.back[len(gv.back)-1]
	gv.back = gv.back[:len(gv.back)-1]
	if v, ok := was["view-n"]; ok {
		_ = r.set("view-n", v) //nolint:errcheck // the value it had
	}
	for id, v := range was {
		if id != "view-n" {
			_ = r.set(id, v) //nolint:errcheck // the value it had
		}
	}
}
