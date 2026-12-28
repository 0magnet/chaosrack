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
}

// show is what the readout says for c's value now.
func (ro readout) show(c *racktui.Control) string {
	if c.IsSelect {
		return labelOf(c, c.Value)
	}
	v, err := strconv.ParseFloat(shown(c.ID, c.Value), 64)
	if err != nil {
		return c.Value
	}
	// A knob with an off has its readout as its description has it, words and all.
	if d := attractor.ModuleControl(c.ID); d != nil && (d.Off != "" || d.Words != nil) {
		return d.Reading(v)
	}
	// A generator's FREQ spans tenths of a hertz to tens of thousands: the page
	// moves its point to keep four figures (led.Floating), and so does this.
	if d := attractor.ModuleControl(c.ID); d != nil && d.LEDFloat {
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
	for i := lo; i < hi; i++ {
		it := r.pic.Items[i]
		if it == nil || it.Text == "" || !inside(it, box) || len(it.Text) <= bestLen {
			continue
		}
		if c.IsSelect {
			// An empty value reads as its label ("off" for none), not as nothing.
			// A bank is captured with a family's position on its first member.
			t := strings.TrimSpace(it.Text)
			model := c.ID == r.selector && value != "" && (t == r.modelName(value) || t == r.familyFirstName(value))
			label := labelOf(c, value)
			if label == "—" {
				label = "none" // as the page's display has it
			}
			if t != "" && (model || value != "" && strings.EqualFold(t, value) || strings.EqualFold(t, label)) && !r.onButton(it) {
				best, bestLen = readout{item: i}, len(it.Text)
			}
			continue
		}
		if d := attractor.ModuleControl(c.ID); d != nil && (d.Off != "" || d.Words != nil) && numErr == nil && strings.TrimSpace(it.Text) == strings.TrimSpace(d.Reading(want)) {
			best, bestLen = readout{item: i}, len(it.Text)
			continue
		}
		v, ro, ok := parseReadout(it.Text)
		if !ok || numErr != nil || math.Abs(v-want) > 0.5*math.Pow(10, -float64(ro.dec)) {
			continue
		}
		ro.item = i
		best, bestLen = ro, len(it.Text)
	}
	return best, best.item >= 0
}

// onButton reports whether it is the letter on a button that sets controls, as the
// 0 beside a selector is, which reads like the selector's first position.
func (r *Rack) onButton(it *rackpic.Item) bool {
	return slices.ContainsFunc(r.pic.Items, func(b *rackpic.Item) bool {
		return b != nil && strings.HasPrefix(b.Mark, "set ") && inside(it, [4]float64{b.X, b.Y, b.W, b.H})
	})
}

// shown is the number a control's display writes for value, where that is
// not the value itself: a generator's frequency knob counts semitones and
// its LED says hertz.
func shown(id, value string) string {
	if d := attractor.ModuleControl(id); d != nil && d.SliderToVal != nil {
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

// markedReadout is the display the page says shows c (rackpic collect.js
// "read" marks), among items lo to hi: Fore's, which is in Zoom's cell, not
// in the box of Fore's own knob.
func (r *Rack) markedReadout(c *racktui.Control, lo, hi int) (readout, bool) {
	if c.IsSelect || c.IsSwitch {
		return readout{}, false
	}
	mark := "read " + c.ID
	for i := lo; i < hi; i++ {
		it := r.pic.Items[i]
		if it == nil || it.Mark != mark {
			continue
		}
		if _, ro, ok := parseReadout(it.Text); ok {
			ro.item = i
			return ro, true
		}
	}
	return readout{}, false
}
