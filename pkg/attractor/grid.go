package attractor

import (
	"math"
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
	case n == 8:
		return 4, 2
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

// GridFitFactor is how much closer the camera comes for a figure fitted to
// the whole frame to fill one cell of n: what the tighter axis lost. 1
// overlaid, where every cell is the whole frame.
func GridFitFactor(n int, overlay bool) int {
	if overlay {
		return 1
	}
	cols, rows := GridShape(n) // turned on its side, the same two numbers
	return min(cols, rows)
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
// rebuild from their knobs) — a flow integrates, so a cell's picture there
// is not a function of its value alone. A rotary of names is not offered:
// its cells would be unrelated pictures, not a range.
var GridSweepParams = map[string][]GridParam{
	"ruttetra": {
		{"rutt-lines", "line", 4, 240},
		{"rutt-disp", "disp", 0, 2},
		{"rutt-thresh", "thr", 0, 1},
		{"rutt-contrast", "cont", 0.2, 4},
	},
	"globe": {
		{"globe-lat", "lat", 0, 90},
		{"globe-lon", "lon", 0, 180},
		{"globe-twist", "twist", -8, 8},
		{"globe-dim", "dim", 2, 3},
	},
	"torus": {
		{"torus-R", "R", 0.1, 5},
		{"torus-r", "r", 0.1, 3},
		{"torus-stacks", "stacks", 3, 100},
		{"torus-slices", "slices", 3, 100},
		{"torus-roll", "roll", -8, 8},
		{"torus-dim", "dim", 2, 3},
	},
	"polyhedron": {
		{"polyhedron-p", "sides", 3, 6},
		{"polyhedron-q", "meet", 3, 6},
		{"polyhedron-morph", "morph", 0, 2},
		{"polyhedron-kis", "kis", -0.9, 1},
		{"polyhedron-dim", "dim", 2, 3},
	},
	"nestedcube": {
		{"nestedcube-dim", "dim", 2, 3},
	},
	"chestahedron": {
		{"chestahedron-morph", "morph", 0, 2},
		{"chestahedron-detail", "detail", 0, 8},
	},
	"sacred": {
		{"sacred-morph", "morph", 0, 2},
		{"sacred-detail", "detail", 0, 10},
		{"sacred-dim", "dim", 2, 3},
	},
	"gyroid": {
		{"gyroid-morph", "morph", 0, 1},
		{"gyroid-level", "level", -1, 1},
		{"gyroid-wall", "wall", 0, 1},
		{"gyroid-cells", "cells", 0.5, 4},
		{"gyroid-lines", "lines", 4, 40},
	},
	"algebraic": {
		{"algebraic-level", "level", -1, 1},
		{"algebraic-size", "size", 0.3, 2},
		{"algebraic-lines", "lines", 4, 40},
	},
	"takens": {
		{"takens-tau", "τ", 1, 512},
		{"takens-win", "win", 5, 500},
		{"takens-gain", "gain", 0.5, 50},
		{"takens-smooth", "smth", 1, 16},
	},
	"polar": {
		{"polar-drive", "drv", 0.2, 10},
		{"takens-tau", "τ", 1, 512},
		{"polar-win", "win", 5, 500},
		{"polar-gain", "gain", 0.5, 50},
		{"takens-smooth", "smth", 1, 16},
	},
	"stereo": {
		{"stereo-tau", "τ", 1, 512},
		{"stereo-win", "win", 5, 250},
		{"stereo-gain", "gain", 0.5, 50},
		{"stereo-align", "algn", -96, 96},
		{"stereo-width", "wide", 0, 3},
		{"stereo-vg", "vg", 0.1, 8},
		{"stereo-span", "span", 0.25, 8},
		{"stereo-lvl", "lvl", -1, 1},
		{"stereo-hyst", "hyst", 0, 0.5},
		{"stereo-hold", "hold", 0, 500},
		{"stereo-tpos", "tpos", 0, 1},
		{"takens-smooth", "smth", 1, 16},
	},
	"pitchspiral": {
		{"pitchspiral-top", "top", -60, 20},
		{"pitchspiral-range", "rnge", 10, 100},
		{"pitchspiral-link", "link", 0, 8},
		{"pitchspiral-rise", "rise", 0, 0.5},
	},
	"waterfall": {
		{"wfall-lines", "line", 4, 64},
		{"wfall-step", "step", 1, 100},
		{"wfall-top", "top", -60, 20},
		{"wfall-range", "rnge", 10, 80},
		{"wfall-depth", "dpth", 0.2, 3},
	},
}

// The sweeps that are not parameters: the coloring's source and map, which
// every model has, and a flow's start.
const (
	SweepNone  = ""
	SweepSrc   = "#src"
	SweepMap   = "#map"
	SweepStart = "#start"
)

// GridSweepTargets is what model's sweep dials offer, by position, and how
// the dial rings them: none, the model's parameters, the two colorings, and
// a flow's start last, so the positions a link holds for the others stay.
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
	return ids, ring
}

// SweepRange is parameter id's range on model, as its knob covers it.
func SweepRange(model, id string) (lo, hi float32, ok bool) {
	for _, p := range GridSweepParams[model] {
		if p.ID == id {
			return p.Min, p.Max, true
		}
	}
	return 0, 0, false
}

// SweepColorSources is the order a source sweep steps through, by the
// gradient source's value: the audio-fed sources — audio, level, dB,
// correlation, side, balance, position, flux, pitch.
var SweepColorSources = []int{4, 6, 11, 7, 8, 9, 13, 10, 12}

// SweepColorMaps is the order a map sweep steps through: every genuine
// mapping for an amount, two-color first. Not diverge (11): its gray middle
// means "zero" only for a signed value. Nine, so a 3x3 grid shows each once
// beside the nine sources.
var SweepColorMaps = []int{2, 3, 4, 5, 6, 7, 8, 9, 10}

// SweepPick is the entry of list at t, 0..1 along it.
func SweepPick(list []int, t float32) int {
	return list[min(max(int(t*float32(len(list)-1)+0.5), 0), len(list)-1)]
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
	SweepColorSourceNames = map[int]string{4: "audio", 6: "level", 11: "dB", 7: "corr", 8: "side", 9: "bal", 13: "pos", 10: "flux", 12: "pitch"}
	SweepColorMapNames    = map[int]string{2: "2-color", 3: "3-color", 4: "hue", 5: "heat", 6: "blue", 7: "gray", 8: "turbo", 9: "viridis", 10: "magma"}
)

// sweepParamLabel is the knob label of model's parameter id.
func sweepParamLabel(model, id string) string {
	for _, p := range GridSweepParams[model] {
		if p.ID == id {
			return p.Label
		}
	}
	return id
}

// AxisText is what one axis holds at t: the parameter's label and value in
// its own units, the coloring's name, or a start sweep's ε.
func (s GridSweep) AxisText(id string, t float32) string {
	switch id {
	case SweepNone:
		return ""
	case SweepSrc:
		return "src " + SweepColorSourceNames[SweepPick(SweepColorSources, t)]
	case SweepMap:
		return "map " + SweepColorMapNames[SweepPick(SweepColorMaps, t)]
	case SweepStart:
		if e := StartEps(t); e > 0 {
			return "ε " + strconv.FormatFloat(e, 'e', 1, 64)
		}
		return "ε 0"
	}
	v, ok := SweepValue(s.Model, id, t, s.Log)
	if !ok {
		return ""
	}
	return sweepParamLabel(s.Model, id) + " " + SweepValueText(v)
}

// CellLabel is what cell i of n, laid out cols across, shows in its corner:
// each swept axis's value there, across first. Empty with nothing swept.
func (s GridSweep) CellLabel(i, n, cols int) string {
	a, d := s.CellT(i, n, cols)
	var parts []string
	if txt := s.AxisText(s.Across, a); txt != "" {
		parts = append(parts, txt)
	}
	if txt := s.AxisText(s.Down, d); txt != "" {
		parts = append(parts, txt)
	}
	return strings.Join(parts, " · ")
}

// Narrow is FROM and TO closed in on cell i: the span from the value of the
// cell before it to the value of the one after, along the across axis, or in
// reading order for a lone sweep, so the sheet zooms into the parameter space
// around it. Both axes share FROM and TO, so with two the down axis narrows
// to the same fractions. False where there is nothing to narrow.
func (s GridSweep) Narrow(i, n, cols int) (lo, hi float32, ok bool) {
	if s.Across == SweepNone && s.Down == SweepNone {
		return s.Lo, s.Hi, false
	}
	steps := n
	if s.Down != SweepNone {
		steps = cols
	}
	if steps < 2 || s.Hi == s.Lo {
		return s.Lo, s.Hi, false
	}
	a, d := s.CellT(i, n, cols)
	t := a
	if s.Across == SweepNone {
		t = d
	}
	step := float32(math.Abs(float64(s.Hi-s.Lo))) / float32(steps-1)
	lo, hi = max(t-step, 0), min(t+step, 1)
	if s.Hi < s.Lo {
		lo, hi = hi, lo // the sheet runs backwards, and keeps doing so
	}
	return lo, hi, true
}

// Promote is the controls cell i's values are on the model's own knobs, as
// id and value: each axis's parameter, or the coloring's source or map. A
// start sweep has no knob; its cell is the model at the ε it shows.
func (s GridSweep) Promote(i, n, cols int) map[string]string {
	out := map[string]string{}
	a, d := s.CellT(i, n, cols)
	for _, ax := range [...]struct {
		id string
		t  float32
	}{{s.Across, a}, {s.Down, d}} {
		switch ax.id {
		case SweepNone, SweepStart:
		case SweepSrc:
			out["gradient-source"] = strconv.Itoa(SweepPick(SweepColorSources, ax.t))
		case SweepMap:
			out["gradient-colors"] = strconv.Itoa(SweepPick(SweepColorMaps, ax.t))
		default:
			if v, ok := SweepValue(s.Model, ax.id, ax.t, s.Log); ok {
				out[ax.id] = strconv.FormatFloat(float64(v), 'g', 6, 32)
			}
		}
	}
	return out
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
