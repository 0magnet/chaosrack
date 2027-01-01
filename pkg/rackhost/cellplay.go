package rackhost

import (
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// A cell that has nothing to do now stays on the panel, and turns, with its ring
// dark and its display dimmed or blank, as the page has it (panel.css .cell-off
// and .cell-blank).

// cellOffLight is how much of its light a display keeps while its cell's switch
// is off.
const cellOffLight = 0.4

// cellSwitches are what brings such cells into play, but for the model.
var cellSwitches = []string{
	"sect-sw", "phys-sw", "bif-drive", "sweep-p", "sweep2-p", "grid-log", "view-n", "gradient-source", "gradient-colors", "phosphor", attractor.RuttColor, attractor.InsideModel,
}

// cellLight is how much of its light control id's display keeps now, and whether
// that ever changes. Called with r.mu held.
func (r *Rack) cellLight(id string) (light float64, changes bool) {
	lit := func(in bool, off float64) (float64, bool) {
		if in {
			return 1, true
		}
		return off, true
	}
	switch {
	case slices.Contains(attractor.PoincareKnobs[:3], id): // its VIEW is the model's own
		return lit(r.panelModel() == "poincare" || r.value("sect-sw") == "1", cellOffLight)
	case slices.ContainsFunc(attractor.TurtlePhysicsKnobs, func(k attractor.TurtlePhysicsKnob) bool { return k.ID == id }):
		return lit(r.value("phys-sw") == "1", cellOffLight)
	case slices.Contains(colorCells, id):
		return lit(r.colorCellUsed(id), 0)
	case id == "trail-slider":
		_, tube := r.phosphor()
		return lit(attractor.IsAttractorMode(r.model()) && !tube, 0)
	case id == "bif-depth":
		return lit(r.value("bif-drive") == "1", 0)
	case id == "sweep-lo" || id == "sweep-hi":
		return lit(r.sweepTarget("sweep-p") != "" || r.sweepTarget("sweep2-p") != "", 0)
	case id == "grid-focus":
		return lit(attractor.GridCount(float32(r.number("view-n"))) > 1, 0)
	}
	return 1, false
}

// colorCells are the dials of the Colors module that not every model, SRC and MAP use.
var colorCells = []string{"gradient-source", "gradient-colors", "rainbow-freq", "palette-shift"}

// colorCellUsed reports whether such a cell, or a swatch by its color's id, does something
// now. Called with r.mu held.
func (r *Rack) colorCellUsed(id string) bool {
	if _, on := r.phosphor(); on && slices.Contains(attractor.ColorCellPhosphor, id) {
		return false
	}
	model := r.panelModel()
	if model == r.model() {
		model = r.colorsModel()
	}
	if id == "rainbow-freq" && r.videoChannelsColoring() != nil && r.insideColored() {
		return true // the size of the picture on the model inside
	}
	return attractor.ColorCellUsed(id, model, int(r.number("gradient-source")), int(r.number("gradient-colors")))
}

// displayLight gives c's display the light it has now, if that changes. Called
// with r.mu held.
func (r *Rack) displayLight(c *racktui.Control) {
	light, changes := r.cellLight(c.ID)
	ro, shown := r.reads[c.ID]
	if !changes || !shown {
		return
	}
	r.itemLight(ro.item, light)
	r.labelLight(c, light)
	r.stepLight(c, light > 0)
}

// labelLight darkens the display of c's name with one that is dark, and writes the name
// where the catalog has it dark. Called with r.mu held.
func (r *Rack) labelLight(c *racktui.Control, light float64) {
	box := r.pic.Ctls[c.ID]
	for i, it := range r.pic.Items {
		if it == nil || it.Vertical == 0 || it.FontFace != "dmd" || !inside(it, box) {
			continue
		}
		if light > 0 {
			if it.Text == "" {
				r.write(i, strings.ToLower(c.Label))
			}
			light = 1
		}
		r.itemLight(i, light)
		return
	}
}

// itemLight gives the writing of item i that much of its light. Called with r.mu held.
func (r *Rack) itemLight(i int, light float64) {
	look := attractor.LEDColors[r.ledColorIndex()]
	it := *r.pic.Items[i]
	ink, glow := hexColor(look.Col), hexColor(look.Glow)
	it.Ink, it.TextGlow = &ink, &glow
	if light < 1 {
		dim := mixRGB(hexColor(look.BG), ink, light)
		it.Ink, it.TextGlow = &dim, nil
	}
	if old := r.pic.Items[i]; !eqInt(old.Ink, it.Ink) || !eqInt(old.TextGlow, it.TextGlow) {
		r.setItem(i, &it)
	}
}

// cellsLight shows every cell whose light changes as it is now: after a switch,
// or a new model. Called with r.mu held.
func (r *Rack) cellsLight() {
	for i, it := range r.pic.Items {
		if it == nil {
			continue
		}
		if swatch, one := strings.CutPrefix(it.Mark, "hex "); one {
			light := 0.0
			if r.colorCellUsed(swatch) {
				light = 1
			}
			r.itemLight(i, light)
		}
	}
	for id, i := range r.byID {
		if _, changes := r.cellLight(id); changes {
			if _, shown := r.pic.Ctls[id]; shown {
				r.turn(&r.ctls[i])
			}
		}
	}
}

// valueDisplay is the dot-matrix display among items lo to hi in box that a
// control's value is on, or -1 if there is none or more than one. The one beside
// a small knob, whose place is marked before it, is another control's.
func (r *Rack) valueDisplay(box [4]float64, lo, hi int) int {
	at, small := -1, [4]float64{}
	for _, i := range r.partsIn(box, lo, hi) {
		it := r.pic.Items[i]
		if it != nil && it.Mark == "ustep" {
			small = [4]float64{it.X, it.Y, it.W, it.H}
		}
		if it == nil || inside(it, small) || it.DotChars == 0 || it.Vertical != 0 || it.Mark != "" || !inside(it, box) {
			continue
		}
		if at >= 0 {
			return -1
		}
		at = i
	}
	return at
}

// darkReadout is c's display among items lo to hi in box where the page had
// nothing on it, its cell being out of play, and how it writes c's value.
func (r *Rack) darkReadout(c *racktui.Control, box [4]float64, lo, hi int) (readout, bool) {
	i := r.valueDisplay(box, lo, hi)
	if _, changes := r.cellLight(c.ID); !changes || i < 0 || r.pic.Items[i].Text != "" {
		return readout{}, false
	}
	ro := readout{}
	if !c.IsSelect {
		_, ro, _ = parseReadout(attractor.BankReading(c.Def, c.Min, c.Max, c.Step))
		ro.plus, ro.dots = c.Min < 0, true
	}
	ro.item = i
	r.dotsAs(i, lo, hi)
	return ro, true
}

// dotsAs gives the dark display i the type of a lit one among items lo to hi: the
// page says how a text is printed only where there is one.
func (r *Rack) dotsAs(i, lo, hi int) {
	cp := *r.pic.Items[i]
	for k := lo; k < hi; k++ {
		like := r.pic.Items[k]
		if like == nil || like.Text == "" || like.FontFace != "dmd" || like.Vertical != 0 || like.DotChars != cp.DotChars || like.Mark != "" {
			continue
		}
		r.pic.Items[i] = dotsLike(cp, like)
		return
	}
}

func dotsLike(it rackpic.Item, like *rackpic.Item) *rackpic.Item {
	it.FontFace, it.FontSize, it.FontBold, it.LetterSpacing = like.FontFace, like.FontSize, like.FontBold, like.LetterSpacing
	it.Ink, it.TextGlow, it.Align, it.PadLeft, it.PadRight = like.Ink, like.TextGlow, like.Align, like.PadLeft, like.PadRight
	return &it
}

// sweepReading is what FROM and TO of the Grid say at value v: the parameter
// swept there, as on the page, or the share of its range. Called with r.mu held.
func (r *Rack) sweepReading(v string) string {
	t, err := strconv.ParseFloat(v, 32)
	if err != nil {
		return v
	}
	for _, axis := range []string{"sweep-p", "sweep2-p"} {
		if at, ok := attractor.SweepValue(r.grid.model, r.sweepTarget(axis), float32(t), r.value("grid-log") == "1"); ok {
			return attractor.DotsReading(attractor.SweepValueText(at))
		}
	}
	return attractor.DotsReading(strconv.FormatFloat(t, 'f', 2, 32))
}
