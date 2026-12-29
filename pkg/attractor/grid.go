package attractor

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/colorspace"
	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// The Grid's arithmetic and its sweep tables, shared by the page (views_js.go,
// which says what the grid is for and why each rule is as it is) and a native
// rack: how many cells, where each one lies, what a model's sweep dials offer,
// and where a cell sits along each sweep.

// GridMax is how many cells the grid may hold.
const GridMax = 16

// GridCounts are the grid sizes the dial offers, by its value: the five it
// first had, then the ones added after them, so a link's value keeps its
// count.
var GridCounts = []int{1, 2, 4, 9, 16, 3, 6, 8, 12}

// GridCountOrder is the dial's values in the order it turns through them,
// smallest grid first.
var GridCountOrder = []int{0, 1, 5, 2, 6, 7, 3, 8, 4}

// GridCountRing is how the dial says them, in that order.
var GridCountRing = []string{"1", "2", "3", "4", "6", "8", "9", "12", "16"}

// GridCount is the cell count at the dial's value f.
func GridCount(f float32) int { return GridCounts[clampSel(f, len(GridCounts)-1)] }

// GridShape is the grid's columns and rows for n cells in a frame wider than
// tall: the small counts a strip or two rows, the squares as near square as
// they come.
func GridShape(n int) (cols, rows int) {
	switch {
	case n <= 1:
		return 1, 1
	case n <= 3:
		return n, 1
	case n == 7 || n == 8:
		return 4, 2
	case n == 10:
		return 5, 2
	case n > 12 && n < 16:
		return 5, 3
	}
	cols = int(math.Ceil(math.Sqrt(float64(n))))
	rows = (n + cols - 1) / cols
	return cols, rows
}

// GridShapeFor is GridShape for a frame of the given aspect: turned on its
// side in a frame taller than wide, so a strip runs down a tall window.
func GridShapeFor(n int, tall bool) (cols, rows int) {
	cols, rows = GridShape(n)
	if tall {
		return rows, cols
	}
	return cols, rows
}

// GridEdges divides an axis total long into n cells with gap between them,
// as {start, size} pairs, the remainder spent across the cells so the last
// ends on the edge; false when a cell would have no size.
func GridEdges(total, n, gap int) ([][2]int, bool) {
	if n < 1 {
		return nil, false
	}
	span := total + gap // the gaps come out of the boundaries below
	out := make([][2]int, n)
	for i := range n {
		start := i * span / n
		end := (i+1)*span/n - gap
		if end-start < 1 {
			return nil, false
		}
		out[i] = [2]int{start, end - start}
	}
	return out, true
}

// GridCellAt is which of the cells, each {x, y, w, h}, holds the point x, y,
// or -1 for none: a gutter, or outside them all.
func GridCellAt(cells [][4]int, x, y int) int {
	for i, c := range cells {
		if x >= c[0] && x < c[0]+c[2] && y >= c[1] && y < c[1]+c[3] {
			return i
		}
	}
	return -1
}

// GridParam is a parameter a grid may sweep, and the range it covers.
type GridParam struct {
	ID, Label string
	Min, Max  float32
}

// GridSweepParams are the parameters each model's sweep dials offer, in
// order: the numeric ones of the models a numeric sweep is true of (the
// audio embeddings, which redraw a window of sound, and the shapes, which
// rebuild from their knobs). A flow integrates, so a cell's picture there is
// not a function of its value alone; those are GridPathParams. A rotary of
// names is not offered:
// its cells would be unrelated pictures, not a range.
var GridSweepParams = func() map[string][]GridParam {
	out := map[string][]GridParam{}
	for key, m := range modelsByKey {
		if !m.Window && m.Class != ClassGeometry {
			continue
		}
		for _, k := range m.Knobs {
			if k.Names == nil && !k.Unswept && k.Max > k.Min {
				out[key] = append(out[key], GridParam{k.ID, k.Label, k.Min, k.Max})
			}
		}
	}
	return out
}()

// GridPathParams are the constants of a flow or a map that a grid may sweep:
// each cell then runs a path of its own (GridPathed).
func GridPathParams(model string) []GridParam {
	if !GridPathed(model) {
		return nil
	}
	var out []GridParam
	for _, p := range dynamics.Constants(model) {
		if p.Max > p.Min {
			out = append(out, GridParam{p.ID, p.Label, p.Min, p.Max})
		}
	}
	return out
}

// The sweeps that are not parameters: the coloring's source and map, which
// every model has, and a flow's start.
const (
	SweepNone  = ""
	SweepSrc   = "#src"
	SweepMap   = "#map"
	SweepStart = "#start"
)

// GridColorParams are the numeric color settings, which any model may sweep:
// the palette's period and shift, and the hues of the swatches the 2-color and
// 3-color maps mix.
var GridColorParams = []GridParam{
	{"rainbow-freq", "period", 0.05, 20},
	{"palette-shift", "shift", -1, 1},
	{"ck-color-base-hue", "start hue", 0, 360},
	{"ck-color-mid-hue", "mid hue", 0, 360},
	{"ck-color-top-hue", "end hue", 0, 360},
}

// gridColorRing is how the sweep dials' displays say them, eight letters at
// most.
var gridColorRing = map[string]string{"ck-color-base-hue": "hue st", "ck-color-mid-hue": "hue mid", "ck-color-top-hue": "hue end"}

// SweepColors reports whether sweep target id varies the coloring rather than
// the figure.
func SweepColors(id string) bool {
	return id == SweepSrc || id == SweepMap || slices.ContainsFunc(GridColorParams, func(p GridParam) bool { return p.ID == id })
}

// GridSweepTargets is what model's sweep dials offer, by position, and how
// the dial rings them: none, the model's parameters, the two colorings, a
// flow's start, the numeric color settings, the Looper's layers, and a flow's
// or a map's constants last, so the positions a link holds for the others stay.
func GridSweepTargets(model string, startable bool) (ids, ring []string) {
	ids, ring = []string{SweepNone}, []string{"—"}
	for _, p := range GridSweepParams[model] {
		ids = append(ids, p.ID)
		ring = append(ring, p.Label)
	}
	ids = append(ids, SweepSrc, SweepMap)
	ring = append(ring, "csrc", "cmap")
	if startable {
		ids = append(ids, SweepStart)
		ring = append(ring, "start")
	}
	for _, p := range GridColorParams {
		ids = append(ids, p.ID)
		short := gridColorRing[p.ID]
		if short == "" {
			short = p.Label
		}
		ring = append(ring, short)
	}
	if LoopSweepable(model) {
		ids, ring = append(ids, SweepLoop), append(ring, "loops")
	}
	for _, p := range GridPathParams(model) {
		ids, ring = append(ids, p.ID), append(ring, p.Label)
	}
	return ids, ring
}

// GridSweepsPath reports whether sweep target id is a constant of model's
// that a cell runs a path of its own for.
func GridSweepsPath(model, id string) bool {
	return id != SweepNone && slices.ContainsFunc(GridPathParams(model), func(p GridParam) bool { return p.ID == id })
}

// sweepParam is parameter id as model's grid sweeps it: one of its own, a
// color setting, or a flow's or a map's constant.
func sweepParam(model, id string) (GridParam, bool) {
	for _, list := range [...][]GridParam{GridSweepParams[model], GridColorParams, GridPathParams(model)} {
		for _, p := range list {
			if p.ID == id {
				return p, true
			}
		}
	}
	return GridParam{}, false
}

// SweepRange is parameter id's range on model, as its knob covers it.
func SweepRange(model, id string) (lo, hi float32, ok bool) {
	p, ok := sweepParam(model, id)
	return p.Min, p.Max, ok
}

// SweepColorSources is what a source sweep steps through on model, by the
// gradient source's value: only the sources that color it. An embedding draws
// a window of sound, so the sources that read the sound along it come first,
// and then the axes and the trail; any other figure is colored by its axes,
// its trail where it is drawn in time, and by the sound as a whole. Empty for
// a model with colors of its own, as the spectrogram has.
func SweepColorSources(model string) []int {
	const (
		x, y, z, trail       = 0, 1, 2, 3
		audio, level, dB     = 4, 6, 11
		corr, side, bal, pos = 7, 8, 9, 13
		flux, pitch, note    = 10, 12, 15
	)
	switch model {
	case "stereo":
		return []int{audio, level, dB, corr, side, bal, pos, flux, pitch, note, x, y, z, trail}
	case "takens", "polar":
		// One channel, so nothing that compares two.
		return []int{audio, level, dB, flux, pitch, note, x, y, z, trail}
	case "pitchspiral":
		return []int{note, x, y, z, trail, audio, level}
	case "waterfall":
		return []int{audio, level}
	case "bifurcation":
		return []int{y, trail, audio, level} // across is the parameter's own axis

	case modelScanimate.Key:
		return []int{trail, x, y, audio, level} // its trail is the brightness
	case "sacred":
		return []int{x, y, audio, level}
	case "xy", "oscilloscope", "stlfile", "terminal", "termanim", "hostterm", "desk", "lattice", "shader",
		"video", "slowscan", "colorcloud", "waveform3d", "spectrogram", "recurrence", "rta", "xfer":
		return nil
	}
	m := ModelOf(model)
	switch {
	case m.Class == ClassGeometry:
		return []int{x, y, z, audio, level} // a solid has no trail
	case solidMap(model):
		return []int{x, y, z, trail, audio, level}
	case m.Class == ClassMap || m.FaceOn || model == "poincare":
		return []int{x, y, trail, audio, level} // drawn in the plane
	}
	return []int{x, y, z, trail, audio, level}
}

// SweepColorMaps is the order a map sweep steps through, one kind after
// another (ColorMapKinds).
var SweepColorMaps = func() (out []int) {
	for _, k := range ColorMapKinds {
		out = append(out, k.Maps...)
	}
	return out
}()

// ColorMapKind is a kind of color map, and the maps of it by the gradient
// map's value.
type ColorMapKind struct {
	Label string
	Maps  []int
}

// ColorMapKinds are the maps grouped by kind, as every list of them is.
var ColorMapKinds = []ColorMapKind{
	{"your colors", []int{2, 3}},
	{"hue circle", []int{4}},
	{"ramps", []int{5, 6, 7}},
	{"even steps", []int{8, 9, 10}},
	{"signed", []int{11}},
}

// sweepIndex is the position at t, 0..1 along n of them.
func sweepIndex(n int, t float32) int {
	return min(max(int(t*float32(n-1)+0.5), 0), n-1)
}

// SweepFrac is where cell i of n sits in a sweep, 0..1; a single cell at
// the start.
func SweepFrac(i, n int) float32 {
	if n <= 1 {
		return 0
	}
	i = min(max(i, 0), n-1)
	return float32(i) / float32(n-1)
}

// SweepAxisFracs is where cell i of n, laid out cols across, sits on each
// axis, 0..1: a lone sweep runs over every cell in reading order; with a
// second, across is the column and down the row.
func SweepAxisFracs(i, n, cols int, twoAxes bool) (across, down float32) {
	if !twoAxes {
		return SweepFrac(i, n), 0
	}
	cols = max(cols, 1)
	rows := (n + cols - 1) / cols
	i = min(max(i, 0), n-1)
	return SweepFrac(i%cols, cols), SweepFrac(i/cols, rows)
}

// GridSweep is what the Grid's sweep controls say, shared by every rack: what
// each axis varies, the span FROM and TO give as fractions of its range,
// whether LOG spaces a parameter's values in equal ratios, and how far the
// drift has carried the sheet.
type GridSweep struct {
	Model        string
	Across, Down string // SweepNone for nothing
	Lo, Hi       float32
	Log          bool
	Offset       float32 // the drift's offset now, in spans
	// Page is which page of the cells is shown, of a sweep over a list with
	// more entries than cells (Pages).
	Page int
	// Loops are the Looper's layers that hold something, which a sweep of
	// them steps through.
	Loops []int
}

// SweepPoint is what one axis holds in a cell: how far along its target's
// range, for a number or a start, or the entry of its list, for a coloring.
type SweepPoint struct {
	ID    string
	T     float32
	Entry int
	// Past marks a cell past the end of its axis's list, which shows
	// nothing.
	Past bool
}

// list is what a sweep of id steps through, or nil where id is not a sweep of
// a list, or the model has none.
func (s GridSweep) list(id string) []int {
	switch id {
	case SweepSrc:
		return SweepColorSources(s.Model)
	case SweepMap:
		return SweepColorMaps
	case SweepLoop:
		return s.Loops
	}
	return nil
}

// span is the stretch of a list n long that FROM and TO take in: where it
// starts, which way it runs, and how many entries it has.
func (s GridSweep) span(n int) (from, step, count int) {
	from, to := sweepIndex(n, s.Lo), sweepIndex(n, s.Hi)
	if to < from {
		return from, -1, from - to + 1
	}
	return from, 1, to - from + 1
}

// axisSlots is how many places each axis has among n cells, cols across: a
// lone sweep takes every cell in reading order.
func (s GridSweep) axisSlots(n, cols int) (across, down int) {
	if s.Across == SweepNone || s.Down == SweepNone {
		return max(n, 1), max(n, 1)
	}
	cols = max(cols, 1)
	return cols, (n + cols - 1) / cols
}

// axisPages is how many pages target id takes at slots entries a page.
func (s GridSweep) axisPages(id string, slots int) int {
	l := s.list(id)
	if len(l) == 0 {
		return 1
	}
	_, _, count := s.span(len(l))
	return (count + slots - 1) / slots
}

// Pages is how many pages of n cells, cols across, the sweep takes: 1 unless
// it goes over a list of sources or maps longer than the cells it has. With
// both, the pages turn across first and then down.
func (s GridSweep) Pages(n, cols int) int {
	if n <= 1 {
		return 1
	}
	a, d := s.axisSlots(n, cols)
	return s.axisPages(s.Across, a) * s.axisPages(s.Down, d)
}

// PageNow is the page shown: Page, wrapped round the pages there are.
func (s GridSweep) PageNow(n, cols int) int {
	pages := s.Pages(n, cols)
	return ((s.Page % pages) + pages) % pages
}

// PagedAs says what the pages are pages of: a page turned to is left for the
// first when it changes.
func (s GridSweep) PagedAs(n int) string {
	return fmt.Sprintf("%s|%s|%s|%d|%g|%g", s.Model, s.Across, s.Down, n, s.Lo, s.Hi)
}

// SheetAs says what the cells differ by, for a camera fitted to them, and not
// between which values: that holds while FROM and TO are turned.
func (s GridSweep) SheetAs(n, cols int) string {
	as := fmt.Sprintf("%s|%s|%s|%d|%d", s.Model, s.Across, s.Down, n, s.PageNow(n, cols))
	if s.Across == SweepLoop || s.Down == SweepLoop {
		as += fmt.Sprint(s.Loops)
	}
	return as
}

// PageText is what the next-page button says, or "" with one page.
func (s GridSweep) PageText(n, cols int) string {
	pages := s.Pages(n, cols)
	if pages < 2 {
		return ""
	}
	return "next → " + strconv.Itoa(s.PageNow(n, cols)+1) + "/" + strconv.Itoa(pages)
}

// Cell is what each axis holds in cell i of n, laid out cols across. A list
// is stepped through in order, one entry a place and none twice; the drift
// carries it round.
func (s GridSweep) Cell(i, n, cols int) [2]SweepPoint {
	at, dt := s.CellT(i, n, cols)
	slotsA, slotsD := s.axisSlots(n, cols)
	pagesA := s.axisPages(s.Across, slotsA)
	page := s.PageNow(n, cols)
	placeA, placeD := i, i
	if s.Across != SweepNone && s.Down != SweepNone {
		placeA, placeD = i%max(cols, 1), i/max(cols, 1)
	}
	return [2]SweepPoint{
		s.point(s.Across, at, page%pagesA*slotsA+placeA),
		s.point(s.Down, dt, page/pagesA*slotsD+placeD),
	}
}

// point is target id at t of its range, or, for a list, at place along it.
func (s GridSweep) point(id string, t float32, place int) SweepPoint {
	p := SweepPoint{ID: id, T: t}
	if id != SweepSrc && id != SweepMap && id != SweepLoop {
		return p
	}
	l := s.list(id)
	if len(l) == 0 {
		// The model has no source to sweep, or the loop no layer: the one
		// cell is then the model as it is.
		p.ID, p.Past = SweepNone, id == SweepLoop && place > 0
		return p
	}
	from, step, count := s.span(len(l))
	if place >= count {
		p.Past = true
		return p
	}
	if s.Offset != 0 {
		place = (place + int(s.Offset*float32(count))) % count
	}
	p.T = float32(from+step*place) / float32(max(len(l)-1, 1))
	p.Entry = l[from+step*place]
	return p
}

// Empty reports whether cell i shows nothing: the sweep's list ended before
// it.
func (s GridSweep) Empty(i, n, cols int) bool {
	c := s.Cell(i, n, cols)
	return n > 1 && (c[0].Past || c[1].Past)
}

// Shown is how many of n cells show something. A lone sweep of a list with
// fewer entries left than cells ends early, and the cells after it are left out
// of the grid's shape, so that the others have the room. Two at least, for a
// grid to be one, but a single layer of a loop has it all. A list of several
// pages keeps every cell, so that the last page has the shape of the others.
func (s GridSweep) Shown(n int) int {
	if s.Across != SweepNone && s.Down != SweepNone || s.Pages(n, n) > 1 {
		return n
	}
	shown, least := n, 2
	if s.Across == SweepLoop || s.Down == SweepLoop {
		least = 1
	}
	for shown > least && s.Empty(shown-1, n, n) {
		shown--
	}
	return shown
}

// SweepDriftFrac is frac carried along by offset and folded back at each
// end, so a drifting sheet runs to the end of its span and back with no
// jump in any cell's picture.
func SweepDriftFrac(frac, offset float32) float32 {
	if offset == 0 {
		return frac
	}
	x := math.Mod(float64(frac+offset), 2)
	if x < 0 {
		x += 2
	}
	if x > 1 {
		x = 2 - x
	}
	return float32(x)
}

// SweepDriftStep is the drift's offset after dt seconds at rate spans a
// second, kept within one round trip.
func SweepDriftStep(offset, rate, dt float32) float32 {
	x := math.Mod(float64(offset+rate*dt), 2)
	if x < 0 {
		x += 2
	}
	return float32(x)
}

// CellT is where cell i of n, laid out cols across, sits on each axis as a
// fraction of its target's range: FROM to TO, carried along by the drift. A
// start sweep does not drift: each new ε would start its trajectories again.
func (s GridSweep) CellT(i, n, cols int) (across, down float32) {
	a, d := SweepAxisFracs(i, n, cols, s.Down != SweepNone)
	return s.at(s.Across, a), s.at(s.Down, d)
}

func (s GridSweep) at(id string, frac float32) float32 {
	if id != SweepStart {
		frac = SweepDriftFrac(frac, s.Offset)
	}
	return s.Lo + (s.Hi-s.Lo)*frac
}

// SweepLogFits reports whether model's parameter id can be swept in equal
// ratios: its range lies above zero.
func SweepLogFits(model, id string) bool {
	lo, _, ok := SweepRange(model, id)
	return ok && lo > 0
}

// SweepValue is model's parameter id at t of its range: evenly spaced, or in
// equal ratios with log set where that fits.
func SweepValue(model, id string, t float32, log bool) (float32, bool) {
	lo, hi, ok := SweepRange(model, id)
	if !ok {
		return 0, false
	}
	if log && lo > 0 {
		return float32(float64(lo) * math.Pow(float64(hi/lo), float64(t))), true
	}
	return lo + (hi-lo)*t, true
}

// SweepT is SweepValue the other way: where value v lies in the range, so a
// value typed into FROM or TO becomes the fraction they store.
func SweepT(model, id string, v float32, log bool) (float32, bool) {
	lo, hi, ok := SweepRange(model, id)
	if !ok || hi == lo {
		return 0, false
	}
	if log && lo > 0 {
		if v <= lo {
			return 0, true
		}
		return float32(math.Log(float64(v/lo)) / math.Log(float64(hi/lo))), true
	}
	return (v - lo) / (hi - lo), true
}

// SweepValueText is a swept value as a cell's label shows it: three or four
// figures, no trailing zeros.
func SweepValueText(v float32) string {
	dec := 3
	switch a := math.Abs(float64(v)); {
	case a >= 100:
		dec = 0
	case a >= 10:
		dec = 1
	case a >= 1:
		dec = 2
	}
	s := strconv.FormatFloat(float64(v), 'f', dec, 32)
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	if s == "-0" {
		s = "0"
	}
	return s
}

// SweepColorSourceNames and SweepColorMapNames are the colorings' short
// names, by the gradient selects' values, for a cell's label.
var (
	SweepColorSourceNames = map[int]string{
		0: "X", 1: "Y", 2: "Z", 3: "trail", 4: "audio", 6: "level", 11: "dB", 7: "corr", 8: "side",
		9: "bal", 13: "pos", 10: "flux", 12: "pitch", 15: "note",
	}
	SweepColorMapNames = map[int]string{
		2: "2-color", 3: "3-color", 4: "hue", 5: "heat", 6: "blue", 7: "gray", 8: "turbo", 9: "viridis", 10: "magma", 11: "diverge",
	}
)

// sweepParamLabel is the knob label of model's parameter id.
func sweepParamLabel(model, id string) string {
	if p, ok := sweepParam(model, id); ok {
		return p.Label
	}
	return id
}

// PointText is what one axis holds: the parameter's label and value in its
// own units, the coloring's name, or a start sweep's ε.
func (s GridSweep) PointText(p SweepPoint) string {
	switch p.ID {
	case SweepNone:
		return ""
	case SweepSrc:
		return "src " + SweepColorSourceNames[p.Entry]
	case SweepMap:
		return "map " + SweepColorMapNames[p.Entry]
	case SweepLoop:
		return "loop " + strconv.Itoa(p.Entry+1)
	case SweepStart:
		if e := StartEps(p.T); e > 0 {
			return "ε " + strconv.FormatFloat(e, 'e', 1, 64)
		}
		return "ε 0"
	}
	v, ok := SweepValue(s.Model, p.ID, p.T, s.Log)
	if !ok {
		return ""
	}
	return sweepParamLabel(s.Model, p.ID) + " " + SweepValueText(v)
}

// CellLabel is what cell i of n, laid out cols across, shows in its corner:
// each swept axis's value there, across first. Empty with nothing swept, and
// in a cell past the end of a list.
func (s GridSweep) CellLabel(i, n, cols int) string {
	if s.Empty(i, n, cols) {
		return ""
	}
	var parts []string
	for _, p := range s.Cell(i, n, cols) {
		if txt := s.PointText(p); txt != "" {
			parts = append(parts, txt)
		}
	}
	return strings.Join(parts, " · ")
}

// Narrow is FROM and TO closed in on cell i: the span from the value of the
// cell before it to the value of the one after, along the across axis, or in
// reading order for a lone sweep, so the sheet zooms into the parameter space
// around it. Both axes share FROM and TO, so with two the down axis narrows
// to the same fractions. A list narrows to its cell's entry and the one either
// side of it. False where there is nothing to narrow.
func (s GridSweep) Narrow(i, n, cols int) (lo, hi float32, ok bool) {
	if s.Across == SweepNone && s.Down == SweepNone || s.Empty(i, n, cols) {
		return s.Lo, s.Hi, false
	}
	steps := n
	if s.Down != SweepNone {
		steps = cols
	}
	if steps < 2 || s.Hi == s.Lo {
		return s.Lo, s.Hi, false
	}
	c := s.Cell(i, n, cols)
	p := c[0]
	if s.Across == SweepNone {
		p = c[1]
	}
	t := p.T
	step := float32(math.Abs(float64(s.Hi-s.Lo))) / float32(steps-1)
	if l := s.list(p.ID); len(l) > 1 {
		step = 1 / float32(len(l)-1)
	}
	lo, hi = max(t-step, 0), min(t+step, 1)
	if s.Hi < s.Lo {
		lo, hi = hi, lo // the sheet runs backwards, and keeps doing so
	}
	return lo, hi, true
}

// Promote is the controls cell i's values are on the model's own knobs, as
// id and value: each axis's parameter, or the coloring's source or map. A
// start sweep has no knob; its cell is the model at the ε it shows. False for
// a cell past the end of a list, which has nothing to give.
func (s GridSweep) Promote(i, n, cols int) (out map[string]string, ok bool) {
	if s.Empty(i, n, cols) {
		return nil, false
	}
	out = map[string]string{}
	for _, p := range s.Cell(i, n, cols) {
		switch p.ID {
		case SweepNone, SweepStart, SweepLoop:

		case SweepSrc:
			out["gradient-source"] = strconv.Itoa(p.Entry)
		case SweepMap:
			out["gradient-colors"] = strconv.Itoa(p.Entry)
		default:
			if v, ok := SweepValue(s.Model, p.ID, p.T, s.Log); ok {
				out[p.ID] = strconv.FormatFloat(float64(v), 'g', 6, 32)
			}
		}
	}
	return out, true
}

// The span of ε a start sweep covers, as powers of ten: FROM and TO at 0 and
// 1 of it, except that 0 itself is ε = 0, the model's own trajectory.
const (
	StartEpsLo = -9
	StartEpsHi = -1
)

// StartEps is the ε a cell at t along the start sweep (FROM to TO already
// applied) starts away from the model's own trajectory.
func StartEps(t float32) float64 {
	if t <= 0 {
		return 0
	}
	return math.Pow(10, StartEpsLo+(StartEpsHi-StartEpsLo)*float64(t))
}

// GridOverlayTints are the colors overlaid cells after the first are drawn
// in: golden-ratio steps of hue from green, the color Twin's copy was.
var GridOverlayTints = func() (t [GridMax][3]float32) {
	for i := range t {
		t[i] = colorspace.FromHSV(0.39+float32(i)*0.618034, 0.85, 1)
	}
	return t
}()

// StartSweepable reports whether model can have a start sweep: whether it
// is a flow the generic stepper integrates. The bifurcation explorer and the
// Poincaré section are not, as the page draws them.
func StartSweepable(model string) bool {
	if model == "bifurcation" || model == "poincare" {
		return false
	}
	_, ok := dynamics.FlowFor4(model)
	return ok
}
