package attractor

import (
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// GridCells are the values set by hand for single cells of the Grid. FOCUS
// picks the cell; while it does, a knob the cell can have for itself (Takes)
// is that cell's. What the panel shares stays where it always was and is
// never changed by a cell, so a cell cleared is as if it had never been set.
//
// A cell's values are kept by control id, whichever model the control belongs
// to, so a model's come back with it.
type GridCells struct {
	// Focus is FOCUS's position: 0 for all cells, then each cell.
	Focus int

	own [GridMax]map[string]float64

	// colorsUnsaid leaves the colors out of the labels, as an older link's
	// picture had them, until a value is set.
	colorsUnsaid bool
}

// The two color rings a cell can have for itself.
const (
	gridCellSource = "gradient-source"
	gridCellMap    = "gradient-colors"
)

// gridCellColors are the color controls a cell can have for itself, and how a
// link says them.
var gridCellColors = []struct{ id, key string }{
	{gridCellSource, ".gs"}, {gridCellMap, ".gc"},
	{"rainbow-freq", ".rf"}, {"palette-shift", ".ps"},
	{"ck-color-base-hue", ".sh"}, {"ck-color-base-lvl", ".sl"},
	{"ck-color-mid-hue", ".mh"}, {"ck-color-mid-lvl", ".ml"},
	{"ck-color-top-hue", ".eh"}, {"ck-color-top-lvl", ".el"},
}

// GridCellColor reports whether id is a color control a cell can have for
// itself.
func GridCellColor(id string) bool {
	for _, c := range gridCellColors {
		if c.id == id {
			return true
		}
	}
	return false
}

// GridPathed reports whether model's cells each run a path of their own when
// their constants differ: a flow the generic stepper runs, or a map.
func GridPathed(model string) bool {
	switch model {
	case dynamics.CustomKey, "bifurcation", "poincare":
		return false
	}
	if dynamics.IsMap(model) {
		return true
	}
	return StartSweepable(model)
}

// GridCellKnobs are model's own knobs that a cell can have for itself, in
// panel order. The rest are shared: those of a model there is one of, those
// that go on from the last frame (Unswept), and a flow's INTG.
func GridCellKnobs(model string) []GridParam {
	var out []GridParam
	if GridPathed(model) {
		for _, p := range dynamics.Params(model) {
			if !strings.HasSuffix(p.ID, dynamics.IntegratorSuffix) {
				out = append(out, GridParam{p.ID, p.Label, p.Min, p.Max})
			}
		}
		return out
	}
	m := ModelOf(model)
	if !m.Window && m.Class != ClassGeometry {
		return nil
	}
	for _, k := range m.Knobs {
		if !k.Unswept && k.Max > k.Min {
			out = append(out, GridParam{k.ID, k.Label, k.Min, k.Max})
		}
	}
	return out
}

// GridCellTakes reports whether a cell of model can have control id for
// itself.
func GridCellTakes(model, id string) bool {
	return GridCellColor(id) || slices.ContainsFunc(GridCellKnobs(model), func(p GridParam) bool { return p.ID == id })
}

// Cell is the cell FOCUS is on, or -1 for all of them.
func (c *GridCells) Cell() int { return c.Focus - 1 }

// Within keeps FOCUS on a grid of n cells: past its end, or on a grid of one,
// it is on all of them.
func (c *GridCells) Within(n int) {
	if n <= 1 || c.Focus > n || c.Focus < 0 {
		c.Focus = 0
	}
}

// Own is cell i's own value of control id, if it has one.
func (c *GridCells) Own(i int, id string) (v float64, ok bool) {
	if i < 0 || i >= len(c.own) {
		return 0, false
	}
	v, ok = c.own[i][id]
	return v, ok
}

// Set gives cell i its own value of control id.
func (c *GridCells) Set(i int, id string, v float64) {
	if i < 0 || i >= len(c.own) {
		return
	}
	if c.own[i] == nil {
		c.own[i] = map[string]float64{}
	}
	c.own[i][id] = v
	c.colorsUnsaid = false
}

// Release has cell i follow the sweep or the shared knob again for id, and
// reports whether it had a value of its own.
func (c *GridCells) Release(i int, id string) bool {
	if _, ok := c.Own(i, id); !ok {
		return false
	}
	delete(c.own[i], id)
	return true
}

// Clear takes from cell i what model shows of its own values, or from every
// cell with i below 0.
func (c *GridCells) Clear(i int, model string) {
	for cell := range c.own {
		if i >= 0 && cell != i {
			continue
		}
		for id := range c.own[cell] {
			if GridCellTakes(model, id) {
				delete(c.own[cell], id)
			}
		}
	}
}

// Forget takes every value from every cell, of any model, and puts FOCUS on
// them all.
func (c *GridCells) Forget() { *c = GridCells{} }

// Clearable reports whether Clear(i, model) has something to take.
func (c *GridCells) Clearable(i int, model string) bool {
	for cell := range c.own {
		if i >= 0 && cell != i {
			continue
		}
		for id := range c.own[cell] {
			if GridCellTakes(model, id) {
				return true
			}
		}
	}
	return false
}

// Copy is the cells' values as they are now, for what puts them back.
func (c *GridCells) Copy() GridCells {
	out := *c
	for i, m := range c.own {
		if m == nil {
			continue
		}
		out.own[i] = make(map[string]float64, len(m))
		for id, v := range m {
			out.own[i][id] = v
		}
	}
	return out
}

// Figure reports whether cell i has a knob of model's figure for itself, and
// so draws one of its own.
func (c *GridCells) Figure(model string, i int) bool {
	if i < 0 || i >= len(c.own) || len(c.own[i]) == 0 {
		return false
	}
	return slices.ContainsFunc(GridCellKnobs(model), func(p GridParam) bool {
		_, ok := c.own[i][p.ID]
		return ok
	})
}

// Figures reports whether any of the first n cells draws a figure of its own.
func (c *GridCells) Figures(model string, n int) bool {
	if n <= 1 {
		return false
	}
	for i := range min(n, len(c.own)) {
		if c.Figure(model, i) {
			return true
		}
	}
	return false
}

// GridCellColored reports whether cell i has a color setting of its own.
func (c *GridCells) GridCellColored(i int) bool {
	return slices.ContainsFunc(gridCellColors, func(k struct{ id, key string }) bool {
		_, ok := c.Own(i, k.id)
		return ok
	})
}

// Letters are the cells of n that have control id for themselves, as FOCUS
// names them: "BD".
func (c *GridCells) Letters(id string, n int) string {
	var b strings.Builder
	for i := range min(n, len(c.own)) {
		if _, ok := c.own[i][id]; ok {
			b.WriteString(GridCellName(i))
		}
	}
	return b.String()
}

// GridCellName is cell i's letter, in reading order from the top left.
func GridCellName(i int) string { return "ABCDEFGHIJKLMNOP"[i : i+1] }

// GridFocusNames are FOCUS's positions on a grid of n cells.
func GridFocusNames(n int) []string {
	out := []string{"all"}
	if n > 1 {
		for i := range n {
			out = append(out, GridCellName(i))
		}
	}
	return out
}

// sweepTargetControl is the control a sweep of target id turns.
func sweepTargetControl(id string) string {
	switch id {
	case SweepSrc:
		return gridCellSource
	case SweepMap:
		return gridCellMap
	}
	return id
}

// gridCellLabelMost is how many of its own values a cell's label names.
const gridCellLabelMost = 3

// Label is what cell i of n, laid out cols across, says in its corner: what
// the sweep s has it at (GridSweep.CellLabel), but for what is set by hand,
// and then that.
func (c *GridCells) Label(s GridSweep, i, n, cols int) string {
	if s.Empty(i, n, cols) {
		return ""
	}
	var parts []string
	for _, p := range s.Cell(i, n, cols) {
		if _, own := c.Own(i, sweepTargetControl(p.ID)); own {
			continue
		}
		if txt := s.PointText(p); txt != "" {
			parts = append(parts, txt)
		}
	}
	set := c.texts(s.Model, i)
	if more := len(set) - gridCellLabelMost; more > 0 {
		set = append(set[:gridCellLabelMost:gridCellLabelMost], "+"+strconv.Itoa(more))
	}
	return strings.Join(append(parts, set...), " · ")
}

// texts are cell i's own values of model, each as its label says it.
func (c *GridCells) texts(model string, i int) []string {
	var out []string
	for _, p := range GridCellKnobs(model) {
		v, ok := c.Own(i, p.ID)
		if !ok {
			continue
		}
		text := SweepValueText(float32(v))
		for _, k := range ModelOf(model).Knobs {
			if at := int(v + 0.5); k.ID == p.ID && at >= 0 && at < len(k.Names) {
				text = k.Names[at]
				if at < len(k.Ring) {
					text = k.Ring[at]
				}
			}
		}
		out = append(out, p.Label+" "+text)
	}
	swatch := map[string]string{"base": "start", "mid": "mid", "top": "end"}
	said := ""
	if c.colorsUnsaid {
		return out
	}
	for _, k := range gridCellColors {
		v, ok := c.Own(i, k.id)
		if !ok {
			continue
		}
		text := ""
		switch k.id {
		case gridCellSource:
			text = "src " + SweepColorSourceNames[int(v)]
			if int(v) == GradientSourceOff {
				text = "src off"
			}
		case gridCellMap:
			text = "map " + SweepColorMapNames[int(v)]
		case "rainbow-freq":
			text = "period " + SweepValueText(float32(v))
		case "palette-shift":
			text = "shift " + SweepValueText(float32(v))
		default: // a swatch, said once for its hue and level
			name := swatch[strings.Split(k.id, "-")[2]]
			if name == said {
				continue
			}
			said, text = name, name+" color"
		}
		out = append(out, text)
	}
	return out
}

// Signature changes with what the cells of model's figure are set to, so that
// what is fitted or built from them is made anew.
func (c *GridCells) Signature(model string, n int) string {
	var b strings.Builder
	for i := range min(n, len(c.own)) {
		if len(c.own[i]) == 0 {
			continue
		}
		b.WriteString(GridCellName(i))
		for _, p := range GridCellKnobs(model) {
			if v, ok := c.own[i][p.ID]; ok {
				b.WriteString(p.ID + ":" + strconv.FormatFloat(v, 'g', -1, 32) + ",")
			}
		}
	}
	return b.String()
}

// Link keys of the cells' own values and of FOCUS. LinkGridFocusOld and
// LinkGridShared are what older links have in their place (GridCellsOld).
const (
	LinkGridCells    = "cs"
	LinkGridFocus    = "fc"
	LinkGridFocusOld = "vf"
	LinkGridShared   = "vl"
)

// Link is the cells of an n-cell grid as a link of model carries them:
// "B:rho:99.96,.gc:4;C:rho:160". A model's knobs go without its name.
func (c *GridCells) Link(model string, n int) string {
	if n <= 1 {
		return ""
	}
	var cells []string
	for i := range min(n, len(c.own)) {
		var vals []string
		add := func(id, key string) {
			if v, ok := c.own[i][id]; ok {
				vals = append(vals, key+":"+strconv.FormatFloat(v, 'g', -1, 32))
			}
		}
		for _, p := range GridCellKnobs(model) {
			add(p.ID, strings.TrimPrefix(p.ID, model+"-"))
		}
		for _, k := range gridCellColors {
			add(k.id, k.key)
		}
		if len(vals) > 0 {
			cells = append(cells, GridCellName(i)+":"+strings.Join(vals, ","))
		}
	}
	return strings.Join(cells, ";")
}

// LinkRead sets the cells to what a link of model says, each value held to
// its knob's range. What it does not know it leaves out.
func (c *GridCells) LinkRead(model, text string) {
	knobs := GridCellKnobs(model)
	for cell := range strings.SplitSeq(text, ";") {
		name, vals, ok := strings.Cut(cell, ":")
		if !ok || len(name) != 1 || name[0] < 'A' || int(name[0]-'A') >= GridMax {
			continue
		}
		i := int(name[0] - 'A')
		for pair := range strings.SplitSeq(vals, ",") {
			key, val, _ := strings.Cut(pair, ":")
			v, ok := linkFloat(val)
			if !ok {
				continue
			}
			for _, p := range knobs {
				if p.ID == key || p.ID == model+"-"+key {
					c.Set(i, p.ID, min(max(v, float64(p.Min)), float64(p.Max)))
				}
			}
			for _, k := range gridCellColors {
				if k.key != key {
					continue
				}
				if lo, hi, ranged := gridCellColorRange(k.id); ranged {
					v = min(max(v, lo), hi)
				} else if !gridCellColorListed(k.id, int(v)) {
					continue
				}
				c.Set(i, k.id, v)
			}
		}
	}
}

// gridCellColorRange is the range of a color control that is a quantity.
func gridCellColorRange(id string) (lo, hi float64, ok bool) {
	if strings.HasSuffix(id, "-lvl") {
		return 0, 100, true
	}
	for _, p := range GridColorParams {
		if p.ID == id {
			return float64(p.Min), float64(p.Max), true
		}
	}
	return 0, 0, false
}

// gridCellColorListed reports whether v is a position of ring id.
func gridCellColorListed(id string, v int) bool {
	if id == gridCellMap {
		return slices.Contains(SweepColorMaps, v)
	}
	return v >= 0 && v <= gradientSourceMax
}

// gridCellOldColor is the source and the map of a cell nobody had colored
// while each had colors of its own.
const gridCellOldColor = 2

// GridCellsOld is the cells of a link from when the grid was LINKED or not
// (vl=0) and FOCUS (vf) had no position for all: unlinked, each cell had its
// own source and map, and the link carries those of the one in focus. The
// rest of what it says was, and is, every cell's. The picture is as it was,
// with FOCUS on all and no label. ok is false for a link that has nothing of
// the kind.
func GridCellsOld(link string) (cells GridCells, ok bool) {
	var colors [GridMax][2]float64
	for i := range colors {
		colors[i] = [2]float64{gridCellOldColor, gridCellOldColor}
	}
	shared, linked, focus, n, named := colors[0], true, 0, 1, false
	_, rest, _ := strings.Cut(link, "&")
	for part := range strings.SplitSeq(rest, "&") {
		key, val, _ := strings.Cut(part, "=")
		key, val, known := currentLinkKey(link, key, val)
		if !known {
			continue
		}
		v, err := strconv.Atoi(val)
		if err != nil {
			continue
		}
		at := 0
		if !linked && n > 1 {
			at = focus
		}
		switch key {
		case "gs":
			colors[at][0], shared[0], named = float64(v), float64(v), true
		case "gc":
			colors[at][1], shared[1], named = float64(v), float64(v), true
		case "vw":
			n = GridCount(float32(v))
		case LinkGridShared:
			linked = v == 1
		case LinkGridFocusOld:
			focus = min(max(v, 0), GridMax-1)
		}
	}
	if linked || n <= 1 {
		return cells, false
	}
	for i := range min(n, GridMax) {
		// With no color named, the cell in focus took the model's own.
		if !named && i == focus {
			continue
		}
		if !named || colors[i][0] != shared[0] {
			cells.Set(i, gridCellSource, colors[i][0])
		}
		if !named || colors[i][1] != shared[1] {
			cells.Set(i, gridCellMap, colors[i][1])
		}
	}
	cells.colorsUnsaid = true
	return cells, true
}

// Promote is the controls that give the whole model cell i's setting under
// sweep s of n cells, cols across (GridSweep.Promote), with what the cell has
// by hand over what it is swept to.
func (c *GridCells) Promote(s GridSweep, i, n, cols int) (out map[string]string, ok bool) {
	out, ok = s.Promote(i, n, cols)
	if !ok || i < 0 || i >= len(c.own) {
		return out, ok
	}
	for id, v := range c.own[i] {
		if GridCellTakes(s.Model, id) {
			out[id] = strconv.FormatFloat(v, 'g', 6, 32)
		}
	}
	return out, true
}

// GridCellColorIDs are the color controls a cell can have for itself.
func GridCellColorIDs() []string {
	ids := make([]string, len(gridCellColors))
	for i, c := range gridCellColors {
		ids[i] = c.id
	}
	return ids
}
