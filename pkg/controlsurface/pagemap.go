package controlsurface

import (
	"math"
	"slices"
	"strings"

	"github.com/0magnet/chaosrack/pkg/panelatlas"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// PageMap places the page's picture on the surface, and the surface back on
// the picture. The page packs the same modules into the same bays and
// slots, so a point of the picture is in the module at its bay and slot,
// and lies as far into the module's slots and rows as it does on the page.
// The page's grid is read off the controls the picture places at their
// addresses.
type PageMap struct {
	slotLeft  float64   // the page's x of the first slot's P-unit
	slotPitch float64   // from one slot to the next
	unitWidth float64   // a P-unit's width
	rowPitch  float64   // from one row of a bay to the next
	bayTop    []float64 // each bay's first row's y
	layout    *Layout
	// screens is the grid's cells, by bay, slot and row, that the page
	// fills with a screen or a marked part (screenCells).
	screens map[[3]int]bool
}

// cellDrop is how far down its row, in surface pixels, a cell of bay's row
// sits when all its members on show are small parts (a switch, a lamp), as
// far down as the page puts the highest of them; false for a cell with a
// P-unit or with nothing placed.
func (m *PageMap) cellDrop(bay, row int, ctls []racktui.Control, members []int, boxOf BoxOf) (int, bool) {
	if m == nil || bay >= len(m.bayTop) {
		return 0, false
	}
	top, found := math.Inf(1), false
	for _, i := range members {
		b, ok := boxOf(ctls[i].ID)
		if !ok || b[2] <= 0 || b[3] <= 0 {
			continue
		}
		if b[3] >= 0.5*m.rowPitch {
			return 0, false
		}
		top, found = math.Min(top, b[1]), true
	}
	if !found {
		return 0, false
	}
	_, ky := m.scale()
	drop := (top - m.bayTop[bay]) * ky
	if drop <= float64(row*RowHeight) {
		return 0, false
	}
	return int(math.Round(drop)), true
}

// The page's grid for a rack that places nothing: its panel's own numbers,
// which a picture with addresses replaces.
const (
	pageSlotLeftDefault  = 118
	pageSlotPitchDefault = 134
	pageUnitWidthDefault = 109
	pageRowPitchDefault  = 151
	pageBayPitchDefault  = 492
)

// pageSample is where the page put a full-sized control of an address.
type pageSample struct {
	bay, col, row int
	x, y          float64
}

// pageMapBuild reads the page's grid of at least bays bays off the
// controls' boxes and their addresses. It is not on a surface until its
// layout is set.
func pageMapBuild(ctls []racktui.Control, boxes map[string][4]float64, bays int) PageMap {
	m := PageMap{slotLeft: pageSlotLeftDefault, slotPitch: pageSlotPitchDefault, unitWidth: pageUnitWidthDefault,
		rowPitch: pageRowPitchDefault}
	var samples []pageSample
	widest := 0.0
	for _, c := range ctls {
		if b, ok := boxes[c.ID]; ok {
			widest = max(widest, b[2])
		}
	}
	if widest > 0 {
		m.unitWidth = widest
	}
	for _, c := range ctls {
		b, ok := boxes[c.ID]
		bay, okBay := bayOfLoc(c.Loc)
		a, okLoc := addressParse(c.Loc)
		// Only a P-unit's own box starts where its cell does.
		if !ok || !okBay || !okLoc || widest == 0 || b[2] < 0.95*widest || a.letter != "" && b[3] < b[2] {
			continue
		}
		samples = append(samples, pageSample{bay: bay - 1, col: a.column - 1, row: a.row - 1, x: b[0], y: b[1]})
	}
	if len(samples) >= 2 {
		var pitches, rows []float64
		for i, s := range samples {
			for _, t := range samples[i+1:] {
				if t.col != s.col {
					pitches = append(pitches, (t.x-s.x)/float64(t.col-s.col))
				}
				if t.bay == s.bay && t.row != s.row {
					rows = append(rows, (t.y-s.y)/float64(t.row-s.row))
				}
			}
		}
		if len(pitches) > 0 {
			m.slotPitch = median(pitches)
		}
		if len(rows) > 0 {
			m.rowPitch = median(rows)
		}
		lefts := make([]float64, 0, len(samples))
		for _, s := range samples {
			lefts = append(lefts, s.x-float64(s.col)*m.slotPitch)
		}
		m.slotLeft = median(lefts)
	}
	tops := map[int][]float64{}
	for _, s := range samples {
		bays = max(bays, s.bay+1)
		tops[s.bay] = append(tops[s.bay], s.y-float64(s.row)*m.rowPitch)
	}
	m.bayTop = make([]float64, bays)
	known := make([]bool, bays)
	for b, ys := range tops {
		m.bayTop[b], known[b] = median(ys), true
	}
	// Every bay is a 3U panel, so the bays are evenly spaced: a bay with no
	// control at an address, or one whose controls sit off the grid (the
	// Mod module's), is put where the rest say it is.
	var pitches, bases []float64
	for i := range m.bayTop {
		for j := i + 1; j < len(m.bayTop); j++ {
			if known[i] && known[j] {
				pitches = append(pitches, (m.bayTop[j]-m.bayTop[i])/float64(j-i))
			}
		}
	}
	pitch := float64(pageBayPitchDefault)
	if len(pitches) > 0 {
		pitch = median(pitches)
	}
	for b, top := range m.bayTop {
		if known[b] {
			bases = append(bases, top-float64(b)*pitch)
		}
	}
	base := 0.0
	if len(bases) > 0 {
		base = median(bases)
	}
	for b := range m.bayTop {
		if fit := base + float64(b)*pitch; !known[b] || math.Abs(m.bayTop[b]-fit) > 0.1*m.rowPitch {
			m.bayTop[b] = fit
		}
	}
	return m
}

// screenCells is the cells of the page's grid, by bay, slot and row, that
// a screen or a marked part (a display, a key, a pad) of items fills a
// quarter of or more: no control is put there that has no address of its
// own.
func (m *PageMap) screenCells(items []*rackpic.Item) map[[3]int]bool {
	cover := map[[3]int]float64{}
	for _, it := range items {
		if it == nil || it.Canvas == 0 && (it.Mark == "" || strings.HasPrefix(it.Mark, "ring ")) {
			continue
		}
		bay := m.bayAt(it.Y + it.H/2)
		if bay >= len(m.bayTop) {
			continue
		}
		top := m.bayTop[bay]
		c0 := int(math.Floor((it.X - m.slotLeft) / m.slotPitch))
		c1 := int(math.Floor((it.X + it.W - m.slotLeft) / m.slotPitch))
		r0 := int(math.Floor((it.Y - top) / m.rowPitch))
		r1 := int(math.Floor((it.Y + it.H - top) / m.rowPitch))
		for c := max(c0, 0); c <= c1; c++ {
			for r := max(r0, 0); r <= r1; r++ {
				x0, x1 := m.slotLeft+float64(c)*m.slotPitch, m.slotLeft+float64(c+1)*m.slotPitch
				y0, y1 := top+float64(r)*m.rowPitch, top+float64(r+1)*m.rowPitch
				w := math.Min(x1, it.X+it.W) - math.Max(x0, it.X)
				h := math.Min(y1, it.Y+it.H) - math.Max(y0, it.Y)
				if w > 0 && h > 0 {
					cover[[3]int{bay, c, r}] += w * h
				}
			}
		}
	}
	out := map[[3]int]bool{}
	for k, a := range cover {
		if a >= 0.25*m.slotPitch*m.rowPitch {
			out[k] = true
		}
	}
	return out
}

func median(v []float64) float64 {
	v = slices.Clone(v)
	slices.Sort(v)
	return v[len(v)/2]
}

// scale is how many surface pixels a page pixel is, across and down.
func (m *PageMap) scale() (kx, ky float64) {
	return float64(SlotWidth) / m.slotPitch, float64(RowHeight) / m.rowPitch
}

// bayAt is the bay a page y is in: the last whose first row starts no more
// than a header's height under it.
func (m *PageMap) bayAt(y float64) int {
	head := 0.3 * m.rowPitch
	bay := 0
	for b, top := range m.bayTop {
		if top-head <= y {
			bay = b
		}
	}
	return bay
}

// ModuleAt is the module of the surface the page's point x, y is in, or -1.
func (m *PageMap) ModuleAt(x, y float64) int {
	if m.layout == nil || len(m.bayTop) == 0 {
		return -1
	}
	bay := m.bayAt(y)
	// A slot runs from half the gap before its P-unit to half the gap after.
	col := int(math.Floor((x - m.slotLeft + (m.slotPitch-m.unitWidth)/2) / m.slotPitch))
	for i, mod := range m.layout.Modules {
		if mod.Bay == bay && col >= mod.Slot && col < mod.Slot+mod.Slots {
			return i
		}
	}
	return -1
}

// origin is where module i's first slot and row are, on the page and on the
// surface.
func (m *PageMap) origin(i int) (px, py, sx, sy float64) {
	mod := &m.layout.Modules[i]
	px = m.slotLeft + float64(mod.Slot)*m.slotPitch
	if mod.Bay < len(m.bayTop) {
		py = m.bayTop[mod.Bay]
	}
	sx = float64(mod.Rect.Min.X) + float64(SlotWidth-int(panelatlas.DialWidth))/2
	sy = float64(mod.Rect.Min.Y + ModuleHead)
	return px, py, sx, sy
}

// BoxToSurface is a box of the page (x, y, w, h) on the surface, in the
// module its middle is in, and false for a box in no module.
func (m *PageMap) BoxToSurface(b [4]float64) (r [4]float64, module int, ok bool) {
	module = m.ModuleAt(b[0]+b[2]/2, b[1]+b[3]/2)
	if module < 0 {
		return r, -1, false
	}
	px, py, sx, sy := m.origin(module)
	kx, ky := m.scale()
	return [4]float64{sx + (b[0]-px)*kx, sy + (b[1]-py)*ky, b[2] * kx, b[3] * ky}, module, true
}

// ToPage is a point of module i on the surface, at x, y surface pixels, on
// the page.
func (m *PageMap) ToPage(i int, x, y float64) (float64, float64) {
	if m.layout == nil || i < 0 || i >= len(m.layout.Modules) {
		return 0, 0
	}
	px, py, sx, sy := m.origin(i)
	kx, ky := m.scale()
	return px + (x-sx)/kx, py + (y-sy)/ky
}

// TextUser is a rack that says which text controls its model takes now,
// which the page shows in its bank and its picture does not place, and the
// module of the surface each goes in. *rackhost.Rack is one.
type TextUser interface {
	TextInUse() map[string]string
}

// ModuleBox is module i's box on the page (x, y, w, h): its slots across,
// and down from its header to the bottom of its rows. False before the
// map has a layout.
func (m *PageMap) ModuleBox(i int) (box [4]float64, ok bool) {
	if m.layout == nil || i < 0 || i >= len(m.layout.Modules) || len(m.bayTop) == 0 {
		return box, false
	}
	mod := &m.layout.Modules[i]
	px, py, _, _ := m.origin(i)
	head := 0.3 * m.rowPitch
	rows := max(1, int(math.Round(float64(mod.Rect.Dy()-ModuleHead)/float64(RowHeight))))
	return [4]float64{px - (m.slotPitch-m.unitWidth)/2, py - head, float64(mod.Slots) * m.slotPitch, head + float64(rows)*m.rowPitch}, true
}
