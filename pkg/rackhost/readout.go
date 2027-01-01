package rackhost

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlhand"
	"github.com/0magnet/chaosrack/pkg/led"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// readout is a control's display in the picture — the LED a dial's value is
// written on, the window a selector's choice is named in — and how the page
// wrote the catalog's value there, so a new value is written the same way.
type readout struct {
	item int
	// For a number, how the page wrote it: the spaces it is indented by, a
	// sign column (a space, a sign, or none), whether a positive value is
	// written with its +, the integer digits zeros pad it to (0 for none),
	// the decimals, and what follows the digits (a degree sign).
	lead   int
	column bool
	plus   bool
	width  int
	dec    int
	suffix string
	// dots is a dot-matrix display, which has a plus and no zeros in front.
	dots bool
}

// show is what the readout says for c's value now.
func (ro readout) show(c *racktui.Control) string {
	if c.IsSelect {
		return labelOf(c, c.Value)
	}
	text := ro.written(c)
	if attractor.AngleRate(bankFaceOf(c.ID)) != "" {
		if v, err := strconv.ParseFloat(c.Value, 64); err == nil {
			text = attractor.AngleText(v)
		}
	}
	if ro.dots {
		return attractor.DotsReading(text)
	}
	return text
}

func (ro readout) written(c *racktui.Control) string {
	v, err := strconv.ParseFloat(shown(c.ID, c.Value), 64)
	if err != nil {
		return c.Value
	}
	// A knob with an off has its readout as its description has it, words and all.
	if d := attractor.ModuleControl(knobKind(c.ID)); d != nil && (d.Off != "" || d.Words != nil) {
		return d.Reading(v)
	}
	// A generator's FREQ spans tenths of a hertz to tens of thousands: the page
	// moves its point to keep four figures (led.Floating), and so does this.
	if d := attractor.ModuleControl(knobKind(c.ID)); d != nil && d.LEDFloat {
		digits, dec := led.IntDigits(d.LEDMin, d.LEDMax), led.Decimals(d.LEDStep, controlhand.FineRatio)
		text := strings.Repeat(" ", ro.lead) + led.Floating(v, digits, dec, d.Signed) + ro.suffix
		return attractor.ModuleReadoutText(c.ID, text)
	}
	if _, part := genOf(c.ID); part == "freq" && ro.width > 0 {
		return strings.Repeat(" ", ro.lead) + led.Floating(v, ro.width, ro.dec, false) + ro.suffix
	}
	s := strconv.FormatFloat(math.Abs(v), 'f', ro.dec, 64)
	intLen := len(s)
	if i := strings.IndexByte(s, '.'); i >= 0 {
		intLen = i
	}
	if pad := ro.width - intLen; pad > 0 {
		s = strings.Repeat("0", pad) + s
	}
	neg := v < 0 && math.Abs(v) >= 0.5*math.Pow(10, -float64(ro.dec))
	switch {
	case neg:
		s = "-" + s
	case ro.plus:
		s = "+" + s
	case ro.column:
		s = " " + s
	}
	return strings.Repeat(" ", ro.lead) + s + ro.suffix
}

// optionName is how a selector's window names an option: the page shows a
// model by its name, which for most is the key with a capital; "" is off.
func optionName(v string) string {
	if v == "" {
		return "off"
	}
	r := []rune(v)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

// parseReadout reads a number the way a panel LED writes it — " 000.0",
// "-23", "130°", "0.60" — and reports the format with its value.
func parseReadout(t string) (float64, readout, bool) {
	var ro readout
	body := strings.TrimRight(t, " ")
	trimmed := strings.TrimLeft(body, " ")
	spaces := len(body) - len(trimmed)
	switch {
	case strings.HasPrefix(trimmed, "+"):
		ro.lead, ro.column, ro.plus = spaces, true, true
		trimmed = trimmed[1:]
	case strings.HasPrefix(trimmed, "-"):
		ro.lead, ro.column = spaces, true
	case spaces > 0:
		// A space before the digits is where a minus would go.
		ro.lead, ro.column = spaces-1, true
	}
	body = trimmed
	end := len(body)
	for end > 0 && !unicode.IsDigit(rune(body[end-1])) {
		end--
	}
	ro.suffix = body[end:]
	num := body[:end]
	if num == "" || strings.ContainsAny(ro.suffix, "0123456789") {
		return 0, ro, false
	}
	v, err := strconv.ParseFloat(num, 64)
	if err != nil {
		return 0, ro, false
	}
	digits := strings.TrimPrefix(num, "-")
	intDigits := digits
	if i := strings.IndexByte(digits, '.'); i >= 0 {
		intDigits, ro.dec = digits[:i], len(digits)-i-1
	}
	// Padded to a fixed number of digits only where the page pads: a
	// leading zero says so ("000.0", "036.0"), and so do degrees ("130°"
	// beside "002°"); "-23" is just a number.
	if (len(intDigits) > 1 && intDigits[0] == '0') || ro.suffix == "°" {
		ro.width = len(intDigits)
	}
	return v, ro, true
}

// findReadout is a control's readout: of the text among items lo to hi in
// its box, what shows value. Of several (a dial's scale has a 0 on it, and
// so does its LED at zero), the longest, which is the LED's.
func (r *Rack) findReadout(c *racktui.Control, value string, box [4]float64, lo, hi int) (readout, bool) {
	if c.IsSwitch {
		return readout{}, false
	}
	want, numErr := strconv.ParseFloat(shown(c.ID, value), 64)
	best, bestLen := readout{item: -1}, 0
	display, off := -1, 0.0
	if !c.IsSelect {
		if display = r.valueDisplay(box, lo, hi); display >= 0 {
			off = c.Step / 2 // the control's value is on its step, where the page's may not be
		}
	}
	for _, i := range r.partsIn(box, lo, hi) {
		it := r.pic.Items[i]
		if it == nil || it.Text == "" || !inside(it, box) || len(it.Text) <= bestLen || display >= 0 && i != display {
			continue
		}
		if c.IsSelect {
			// An empty value reads as its label ("off" for none), not as nothing.
			t := strings.TrimSpace(it.Text)
			model := r.headed(c.ID) && value != "" && t == r.modelName(value)
			name := r.displayed(c, value)
			if name == "—" {
				name = "none" // as the page's display has it
			}
			label := dotsName(it, name)
			// By its value only where that is its name: "1" may be another display's.
			byValue := value != "" && strings.EqualFold(t, value) && strings.EqualFold(labelOf(c, value), optionName(value))
			if t != "" && (model || byValue || strings.EqualFold(t, strings.TrimSpace(label)) || strings.EqualFold(t, labelOf(c, value))) && !r.onButton(it) {
				best, bestLen = readout{item: i}, len(it.Text)
			}
			continue
		}
		if d := attractor.ModuleControl(knobKind(c.ID)); d != nil && (d.Off != "" || d.Words != nil) && numErr == nil && strings.TrimSpace(it.Text) == strings.TrimSpace(d.Reading(want)) {
			best, bestLen = readout{item: i, dots: i == display}, len(it.Text)
			continue
		}
		v, ro, ok := parseReadout(it.Text)
		if !ok || numErr != nil || math.Abs(v-want) > max(off, 0.5*math.Pow(10, -float64(ro.dec)))+1e-9 || r.onButton(it) {
			continue
		}
		ro.item, ro.dots = i, i == display
		ro.plus = ro.plus || ro.dots && c.Min < 0
		best, bestLen = ro, len(it.Text)
	}
	return best, best.item >= 0
}

// onButton reports whether it is the letter on a button that sets controls, as the
// 0 beside a selector is, which reads like the selector's first position.
func (r *Rack) onButton(it *rackpic.Item) bool {
	on := func(b *rackpic.Item) bool {
		return b != nil && strings.HasPrefix(b.Mark, "set ") && inside(it, [4]float64{b.X, b.Y, b.W, b.H})
	}
	if r.parts != nil {
		return slices.ContainsFunc(r.parts.sets, func(i int) bool { return on(r.pic.Items[i]) })
	}
	return slices.ContainsFunc(r.pic.Items, on)
}

// halfTurn is how far from 0 a knob of the View that the page writes in degrees
// goes in half a turn (pkg/attractor degreesOf).
var halfTurn = map[string]float64{"camera-zoom": 95, "pan-x": 8, "pan-y": 8}

// shown is the number a control's display writes for value, where that is
// not the value itself: a generator's frequency knob counts semitones and
// its LED says hertz.
func shown(id, value string) string {
	if half := halfTurn[knobKind(id)]; half > 0 {
		if v, err := strconv.ParseFloat(value, 64); err == nil {
			return strconv.FormatFloat(v*180/half, 'f', -1, 64)
		}
	}
	if d := attractor.ModuleControl(knobKind(id)); d != nil && d.SliderToVal != nil {
		if v, err := strconv.ParseFloat(value, 64); err == nil {
			return strconv.FormatFloat(d.SliderToVal(v), 'f', -1, 64)
		}
	}
	if _, part := genOf(id); part == "freq" {
		if v, err := strconv.ParseFloat(value, 64); err == nil {
			return strconv.FormatFloat(attractor.FreqFromKnob(v), 'f', -1, 64)
		}
	}
	return value
}

// labelOf is how a selector's window names option v: the page's own name for
// it where the catalog has one ("2-color" for "2"), else optionName.
func labelOf(c *racktui.Control, v string) string {
	for i, o := range c.Options {
		if o == v && i < len(c.Labels) && c.Labels[i] != "" {
			return c.Labels[i]
		}
	}
	return optionName(v)
}

// besideReadout is the display of c, a selector on a small knob: beside the knob
// and not in its box, as OUT's of a generator is.
func (r *Rack) besideReadout(c *racktui.Control, value string, box [4]float64, lo, hi int) (readout, bool) {
	if !c.IsSelect {
		return readout{}, false
	}
	for i := lo; i < hi; i++ {
		it := r.pic.Items[i]
		if it == nil || it.DotChars == 0 || it.Vertical != 0 || it.Mark != "" || it.X < box[0]+box[2] || it.X > box[0]+2*box[2] {
			continue
		}
		if y := it.Y + it.H/2; y > box[1] && strings.EqualFold(strings.TrimSpace(it.Text), dotsName(it, r.displayed(c, value))) {
			return readout{item: i}, true
		}
	}
	return readout{}, false
}

// smallReadout is the display beside the small knob of selector c, which is in the
// place of the step's in its cell, among items lo to hi.
func (r *Rack) smallReadout(c *racktui.Control, lo, hi int) (readout, bool) {
	if !c.IsSelect {
		return readout{}, false
	}
	for id, box := range r.pic.Ctls {
		if attractor.SmallSelectorIn(id) != c.ID {
			continue
		}
		place := box
		for i := lo; i < hi; i++ {
			switch it := r.pic.Items[i]; {
			case it == nil:
			case it.Mark == "ustep" && inside(it, box): // the display's place, drawn before it
				place = [4]float64{it.X, it.Y, it.W, it.H}
			case place != box && it.DotChars > 0 && inside(it, place):
				return readout{item: i}, true
			}
		}
	}
	return readout{}, false
}

// markedReadout is the display the page says shows c (rackpic collect.js
// "read" marks), among items lo to hi: Fore's, which is in Zoom's cell, not
// in the box of Fore's own knob.
func (r *Rack) markedReadout(c *racktui.Control) (readout, bool) {
	if c.IsSelect || c.IsSwitch {
		return readout{}, false
	}
	mark := "read " + c.ID
	for _, i := range r.parts.reads[mark] {
		it := r.pic.Items[i]
		if _, ro, ok := parseReadout(it.Text); ok {
			ro.item = i
			return ro, true
		}
	}
	return readout{}, false
}
