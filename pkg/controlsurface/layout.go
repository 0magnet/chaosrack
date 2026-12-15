package controlsurface

import (
	"image"
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/panelatlas"
	"github.com/0magnet/chaosrack/pkg/rackspec"
	"github.com/0magnet/chaosrack/pkg/racksurface"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// The surface in logical pixels (Gio's Dp). A slot holds one column of
// cells and a bay rackspec.RowsPerPanel rows of them, as on the page, and
// a cell is one panelatlas dial.
const (
	SlotWidth   = int(panelatlas.DialWidth) + 8
	RowHeight   = int(panelatlas.DialHeight) + 6
	ModuleHead  = 16 // the module's name, over its cells
	ModulePad   = 4  // inside the module's frame, round the cells
	BayHead     = 18 // the section names over a bay
	BayGutter   = 10 // between one bay and the next
	PinPitch    = 14 // a pin and the gap to the next
	PinLabelW   = 34 // a pin grid's row names
	LampPitch   = 12 // one switch of a cell of several
	pinsAtLeast = 13 // a cell with this many controls on show is a pin grid
)

// CellKind is how a cell is drawn and what a hand does to it.
type CellKind int

const (
	// CellDial shows one control at a time as a dial, the way the page's
	// P-unit does: a knob, a selector, a lone switch or a text field.
	CellDial CellKind = iota
	// CellLamps is several switches, one lamp and legend a row.
	CellLamps
	// CellPins is a matrix of pins, the Mixer's, filling its module.
	CellPins
)

// Cell is one position of a module and the controls that share it.
type Cell struct {
	Module int
	Rect   image.Rectangle // in surface pixels
	Kind   CellKind
	// Members are indices into Surface.Controls, in the page's letter
	// order.
	Members []int
	// Pins is a CellPins cell's matrix.
	Pins *PinGrid
}

// Module is one module on the surface.
type Module struct {
	Key, Title string
	Rect       image.Rectangle
	Cells      []int // indices into Layout.Cells
	// Bay is the bay the module is in, counting from 0, and Slot and
	// Slots the slots it takes there.
	Bay, Slot, Slots int
}

// Section is one section's name over the modules it holds in a bay.
type Section struct {
	Name string
	Rect image.Rectangle
}

// Layout is the whole rack in surface pixels, laid out once by racksurface.
type Layout struct {
	Size     image.Point
	Modules  []Module
	Cells    []Cell
	Sections []Section
}

// cellAddress is a control's address on the page, bay.column.row[.letter].
type cellAddress struct {
	column, row int
	letter      string
}

// addressParse reads a Loc. The bay is not kept: the module says which bay.
func addressParse(loc string) (cellAddress, bool) {
	f := strings.Split(loc, ".")
	if len(f) < 3 {
		return cellAddress{}, false
	}
	col, err1 := strconv.Atoi(f[1])
	row, err2 := strconv.Atoi(f[2])
	if err1 != nil || err2 != nil {
		return cellAddress{}, false
	}
	a := cellAddress{column: col, row: row}
	if len(f) > 3 {
		a.letter = f[3]
	}
	return a, true
}

// rowsPerBay is how many rows of cells a bay holds, the page's own number.
var rowsPerBay = rackspec.RowsPerPanel()

// moduleCells is one module's cells by column and row within it, before
// they have a place on the surface.
type moduleCells struct {
	at    map[[2]int]int // column, row → index into cells
	pos   [][2]int       // each cell's column and row
	cells []Cell
	rows  int
}

// moduleCellsBuild puts a module's controls in their cells: by address
// where the page placed them inside this module, and otherwise in the
// first free cell down each column, a new row under the rest when there is
// none. boxOf says which controls the page shows now: one it does not
// show and gives no address is left off, as a bank leaves off the controls
// of the models it is not set to. Nor is one put in a cell screens says the
// page fills with a screen, by bay, slot and row.
func moduleCellsBuild(bay, slot, slots int, ctls []racktui.Control, members []int, boxOf BoxOf, screens map[[3]int]bool) moduleCells {
	slots = max(slots, 1)
	mc := moduleCells{at: map[[2]int]int{}, rows: rowsPerBay}
	cellOf := func(col, row int) int {
		k := [2]int{col, row}
		if i, ok := mc.at[k]; ok {
			return i
		}
		mc.at[k] = len(mc.cells)
		mc.cells = append(mc.cells, Cell{})
		mc.pos = append(mc.pos, k)
		mc.rows = max(mc.rows, row+1)
		return mc.at[k]
	}
	var loose []int
	for _, i := range members {
		a, ok := addressParse(ctls[i].Loc)
		col := a.column - 1 - slot
		if !ok || col < 0 || col >= slots || a.row < 1 {
			if _, shown := boxOf(ctls[i].ID); shown {
				loose = append(loose, i)
			}
			continue
		}
		ci := cellOf(col, a.row-1)
		mc.cells[ci].Members = append(mc.cells[ci].Members, i)
	}
	for _, i := range loose {
		col, row := 0, mc.rows
	free:
		for c := range slots {
			for r := range mc.rows {
				if _, taken := mc.at[[2]int{c, r}]; !taken && !screens[[3]int{bay, slot + c, r}] {
					col, row = c, r
					break free
				}
			}
		}
		ci := cellOf(col, row)
		mc.cells[ci].Members = []int{i}
	}
	for ci := range mc.cells {
		c := &mc.cells[ci]
		slices.SortStableFunc(c.Members, func(a, b int) int {
			la, _ := addressParse(ctls[a].Loc)
			lb, _ := addressParse(ctls[b].Loc)
			return strings.Compare(la.letter, lb.letter)
		})
		c.Kind = cellKindOf(ctls, c.Members, boxOf)
		if c.Kind == CellPins {
			c.Pins = pinGridBuild(ctls, c.Members, boxOf)
		}
	}
	return mc
}

// cellKindOf says how a cell with these controls is drawn.
func cellKindOf(ctls []racktui.Control, members []int, boxOf BoxOf) CellKind {
	onShow, switches := 0, 0
	for _, i := range members {
		if _, ok := boxOf(ctls[i].ID); ok {
			onShow++
		}
		if ctls[i].IsSwitch {
			switches++
		}
	}
	switch {
	case onShow >= pinsAtLeast:
		return CellPins
	case len(members) > 1 && switches == len(members):
		return CellLamps
	}
	return CellDial
}

// LayoutBuild lays the rack out: racksurface packs the modules into bays,
// each as tall as its cells need, and each module's cells go where the
// page's addresses put them. page, when not nil, is the page's grid: its
// cells filled with a screen take no control without an address, and a
// cell of small parts sits as low in its row as the page has them.
func LayoutBuild(items []racksurface.Item, slotsPerRow int, ctls []racktui.Control, boxOf BoxOf, page *PageMap) Layout {
	var screens map[[3]int]bool
	if page != nil {
		screens = page.screens
	}
	if slotsPerRow < 1 {
		slotsPerRow = rackspec.SlotsPerRow()
	}
	perModule := map[string][]int{}
	for i, c := range ctls {
		k := fold(c.Module)
		perModule[k] = append(perModule[k], i)
	}
	items = slices.Clone(items)
	// The slot each module starts at is only known once packed, and the
	// addresses count columns from the bay's left edge, so pack once for
	// the slots and again with the heights the cells need.
	metrics := racksurface.Metrics{SlotCols: SlotWidth, PanelRows: moduleHeight(rowsPerBay), HeadRows: BayHead, GutterRows: BayGutter}
	first := racksurface.Build(items, slotsPerRow, nil, metrics)
	orphansAdopt(perModule, items, first, ctls)
	built := make([]moduleCells, len(items))
	for i := range items {
		slot, bay := 0, 0
		if p := first.PanelOf[i]; p >= 0 {
			slot, bay = first.Panels[p].Slot, first.Panels[p].Bay
		}
		built[i] = moduleCellsBuild(bay, slot, items[i].Slots, ctls, perModule[fold(items[i].Key)], boxOf, screens)
		pins := false
		for _, c := range built[i].cells {
			pins = pins || c.Kind == CellPins
		}
		rows := built[i].rows
		if pins {
			rows = rowsPerBay
		}
		items[i].Rows = moduleHeight(rows)
	}
	s := racksurface.Build(items, slotsPerRow, nil, metrics)
	l := Layout{Size: image.Pt(s.Cols, s.Rows)}
	for _, b := range s.Bays {
		for k, r := range b.Runs {
			if k < len(b.SpanX) {
				l.Sections = append(l.Sections, Section{Name: sectionName(r.Section), Rect: image.Rect(b.SpanX[k], b.Y, b.SpanX[k]+b.SpanW[k], b.Y+BayHead)})
			}
		}
	}
	for i, it := range items {
		p := s.PanelOf[i]
		if p < 0 {
			continue
		}
		pan := s.Panels[p]
		title := it.Title
		if title == "" {
			title = it.Key
		}
		m := Module{Key: it.Key, Title: title, Rect: image.Rect(pan.X, pan.Y, pan.X+pan.W, pan.Y+pan.H),
			Bay: pan.Bay, Slot: pan.Slot, Slots: max(it.Slots, 1)}
		inner := image.Rect(m.Rect.Min.X+ModulePad, m.Rect.Min.Y+ModuleHead, m.Rect.Max.X-ModulePad, m.Rect.Max.Y-ModulePad)
		for k, c := range built[i].cells {
			col, row := built[i].pos[k][0], built[i].pos[k][1]
			c.Module = len(l.Modules)
			x := m.Rect.Min.X + col*SlotWidth + (SlotWidth-int(panelatlas.DialWidth))/2
			y := inner.Min.Y + row*RowHeight
			if drop, ok := page.cellDrop(pan.Bay, row, ctls, c.Members, boxOf); ok {
				// Small parts the page puts low in their row, under a screen:
				// as low here, while the cell stays in its module.
				h := int(panelatlas.DialHeight)
				if c.Kind == CellDial && allSwitches(ctls, c.Members) {
					// A lone switch the page draws small is a lamp here too.
					c.Kind = CellLamps
				}
				if c.Kind == CellLamps {
					h = len(c.Members) * LampPitch
				}
				below := built[i].rows
				for r := row + 1; r < built[i].rows; r++ {
					if _, taken := built[i].at[[2]int{col, r}]; taken {
						below = r
						break
					}
				}
				y = max(y, min(inner.Min.Y+drop, inner.Min.Y+below*RowHeight-h))
				c.Rect = image.Rect(x, y, x+int(panelatlas.DialWidth), y+h)
			} else {
				c.Rect = image.Rect(x, y, x+int(panelatlas.DialWidth), y+int(panelatlas.DialHeight))
			}
			if c.Kind == CellPins {
				// The pins fill the module down to the first row holding
				// another cell, as the Mixer's edit row sits under its pins.
				c.Rect = inner
				for _, p := range built[i].pos {
					if p[1] > row {
						c.Rect.Max.Y = min(c.Rect.Max.Y, inner.Min.Y+p[1]*RowHeight)
					}
				}
			}
			m.Cells = append(m.Cells, len(l.Cells))
			l.Cells = append(l.Cells, c)
		}
		l.Modules = append(l.Modules, m)
	}
	return l
}

// allSwitches reports whether every one of members is a switch.
func allSwitches(ctls []racktui.Control, members []int) bool {
	for _, i := range members {
		if !ctls[i].IsSwitch {
			return false
		}
	}
	return len(members) > 0
}

// moduleHeight is a module holding rows of cells, its name and frame
// included.
func moduleHeight(rows int) int { return ModuleHead + rows*RowHeight + ModulePad }

// sectionName is a section as its label says it: "cat:visual" is the
// Visual category's bay.
func sectionName(s string) string {
	if _, after, ok := strings.Cut(s, ":"); ok {
		s = after
	}
	return strings.ToUpper(s)
}

func fold(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// CellAt is the cell under p, in surface pixels, or -1.
func (l *Layout) CellAt(p image.Point) int {
	for i, c := range l.Cells {
		if p.In(c.Rect) {
			return i
		}
	}
	return -1
}

// orphansAdopt gives a control that names no module on the surface to the
// module its address is in: bay b of the surface, counting from 1, and the
// column in it. A control with neither is left off, as the terminal panel
// leaves it in a spare panel of its own.
//
// A control of a module on the surface whose address is in another module
// goes there too: the page puts the model selector, which the Visual module
// names, in the model bank's first cell.
func orphansAdopt(perModule map[string][]int, items []racksurface.Item, s racksurface.Surface, ctls []racktui.Control) {
	known := map[string]bool{}
	for _, it := range items {
		known[fold(it.Key)] = true
	}
	moved := map[string][]int{}
	for k, members := range perModule {
		kept := members[:0:0]
		for _, i := range members {
			key, ok := moduleAtLoc(items, s, ctls[i].Loc)
			switch {
			case ok && key != k:
				moved[key] = append(moved[key], i)
			case known[k]:
				kept = append(kept, i)
			}
		}
		perModule[k] = kept
	}
	for k, members := range moved {
		perModule[k] = append(perModule[k], members...)
	}
}

// moduleAtLoc is the module whose slots hold address loc on the surface.
func moduleAtLoc(items []racksurface.Item, s racksurface.Surface, loc string) (string, bool) {
	bay, ok := bayOfLoc(loc)
	a, ok2 := addressParse(loc)
	if !ok || !ok2 || bay < 1 || bay > len(s.Bays) {
		return "", false
	}
	for _, p := range s.Bays[bay-1].Panels {
		pan := s.Panels[p]
		if col := a.column - 1; col >= pan.Slot && col < pan.Slot+max(items[pan.Item].Slots, 1) {
			return fold(items[pan.Item].Key), true
		}
	}
	return "", false
}

// bayOfLoc is the bay an address names.
func bayOfLoc(loc string) (int, bool) {
	b, _, _ := strings.Cut(loc, ".")
	n, err := strconv.Atoi(b)
	return n, err == nil
}

// BoxOf is where the page shows control id now, x, y, w, h in its pixels,
// and false for a control it does not show.
type BoxOf func(id string) (box [4]float64, shown bool)
