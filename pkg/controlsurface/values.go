package controlsurface

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/controlhand"
	"github.com/0magnet/chaosrack/pkg/encoder"
	"github.com/0magnet/chaosrack/pkg/panelatlas"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// DragTravel is how far, in logical pixels, a drag turns a knob from one
// stop to the other. FineFactor slows it, with Shift held.
const (
	DragTravel = 200.0
	FineFactor = 1 / controlhand.FineRatio
)

// number is c's value as a number, or its default when it says none.
func number(c *racktui.Control) float64 {
	v, err := strconv.ParseFloat(strings.TrimSpace(c.Value), 64)
	if err != nil {
		return c.Def
	}
	return v
}

// optionIndex is which of a selector's options it is on, "" being its default where
// it is none of them.
func optionIndex(c *racktui.Control) int {
	v := c.Value
	if v == "" && !slices.Contains(c.Options, "") {
		v = c.SelectDef
	}
	return max(slices.Index(c.Options, v), 0)
}

// SwitchOn reports whether a switch is on, or a pin is in.
func SwitchOn(c *racktui.Control) bool {
	if c.IsSwitch {
		return c.Value == "1"
	}
	return number(c) != 0
}

// Turn is how far round c's knob is, 0 at its left stop and 1 at its right.
func Turn(c *racktui.Control) float64 {
	switch {
	case c.IsSelect:
		if n := len(c.Options); n > 1 {
			return float64(optionIndex(c)) / float64(n-1)
		}
	case c.IsSwitch:
		if SwitchOn(c) {
			return 1
		}
	case c.Max > c.Min:
		return controlhand.TurnOf(controlhand.Taper(c.ID), number(c), c.Min, c.Max)
	}
	return 0
}

// Legend is what c's legend window says.
func Legend(c *racktui.Control) string {
	l := c.Label
	if l == "" {
		l = c.ID
	}
	return panelatlas.LegendOf(l)
}

// Readout is what c's readout window says.
func Readout(c *racktui.Control) string {
	switch {
	case c.IsSwitch:
		if SwitchOn(c) {
			return "on"
		}
		return "off"
	case c.IsSelect:
		i := optionIndex(c)
		if i < len(c.Labels) && strings.TrimSpace(c.Labels[i]) != "" {
			// A wide gap starts a column of its own: "Rossler    8" counts the
			// model's constants.
			name, _, _ := strings.Cut(strings.TrimSpace(c.Labels[i]), "  ")
			return strings.Join(strings.Fields(name), "")
		}
		if i < len(c.Options) {
			return c.Options[i]
		}
		return c.Value
	case c.IsText:
		return c.Value
	}
	v := number(c)
	// A small step's value needs its decimals: dt 0.005 is not 0.01.
	if s := strconv.FormatFloat(v, 'f', -1, 64); v != 0 && math.Abs(v) < 0.1 && len(s) <= panelatlas.ReadoutChars {
		return s
	}
	return panelatlas.ReadoutOf(v)
}

// ValueAtTurn is the value c takes with its knob at turn: a selector's
// nearest detent, or a number on the control's step.
func ValueAtTurn(c *racktui.Control, turn float64) string {
	turn = max(0, min(1, turn))
	switch {
	case c.IsSelect:
		if len(c.Options) == 0 {
			return c.Value
		}
		return c.Options[int(math.Round(turn*float64(len(c.Options)-1)))]
	case c.IsSwitch:
		if turn >= 0.5 {
			return "1"
		}
		return "0"
	case c.IsText || !(c.Max > c.Min):
		return c.Value
	}
	return numberFormat(c, controlhand.ValueAt(controlhand.Taper(c.ID), turn, c.Min, c.Max))
}

// numberFormat is v held to c's travel and put on its step, written with
// no more decimals than the step has.
func numberFormat(c *racktui.Control, v float64) string {
	v = max(c.Min, min(c.Max, v))
	decimals := -1
	if c.Step > 0 {
		v = c.Min + math.Round((v-c.Min)/c.Step)*c.Step
		v = max(c.Min, min(c.Max, v))
		s := strconv.FormatFloat(c.Step, 'f', -1, 64)
		decimals = 0
		if _, frac, ok := strings.Cut(s, "."); ok {
			decimals = len(frac)
		}
	}
	if decimals >= 0 {
		p := math.Pow(10, float64(decimals))
		v = math.Round(v*p) / p
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// Dragged is c's value after a drag of dx right and dy down logical pixels
// that started with its knob at from: up and right turn it clockwise.
func Dragged(c *racktui.Control, from, dx, dy float64, fine bool) string {
	travel := DragTravel
	if fine {
		travel *= FineFactor
	}
	return ValueAtTurn(c, from+(dx-dy)/travel)
}

// Stepped is c's value moved notches detents or steps: a wheel's turn.
func Stepped(c *racktui.Control, notches int) string {
	switch {
	case c.IsSelect:
		if len(c.Options) == 0 {
			return c.Value
		}
		return c.Options[max(0, min(len(c.Options)-1, optionIndex(c)+notches))]
	case c.IsSwitch || c.IsText || !(c.Max > c.Min):
		return c.Value
	}
	step := c.Step
	// A P-unit moves a step a detent whatever its step, as the page's
	// encoder does: its step knob can make it as fine as it likes.
	if step <= 0 || !c.PUnit && (c.Max-c.Min)/step > 200 {
		step = (c.Max - c.Min) / 100
	}
	return numberFormat(c, number(c)+float64(notches)*step)
}

// Toggled is c's value pressed: a switch the other way, a pin in at full or
// out, a selector on its next option round to the first.
func Toggled(c *racktui.Control) string {
	switch {
	case c.IsSwitch:
		if SwitchOn(c) {
			return "0"
		}
		return "1"
	case c.IsSelect:
		if len(c.Options) == 0 {
			return c.Value
		}
		return c.Options[(optionIndex(c)+1)%len(c.Options)]
	case c.IsText || !(c.Max > c.Min):
		return c.Value
	}
	if number(c) != 0 {
		return numberFormat(c, 0)
	}
	return numberFormat(c, c.Max)
}

// Default is c's value as the rack starts.
func Default(c *racktui.Control) string {
	switch {
	case c.IsSelect:
		if c.SelectDef != "" {
			return c.SelectDef
		}
		if len(c.Options) > 0 {
			return c.Options[0]
		}
		return c.Value
	case c.IsSwitch:
		if c.Def != 0 {
			return "1"
		}
		return "0"
	case c.IsText || !(c.Max > c.Min):
		return c.Value
	}
	return numberFormat(c, c.Def)
}

// KnobHand is how c's knob answers a hand, as far as c says: a rack knows the
// rest (rackcanvas.KnobHander).
func KnobHand(c *racktui.Control) controlhand.Knob {
	k := controlhand.Knob{Lo: c.Min, Hi: c.Max, Step: c.Step, Sweep: controlhand.SweepDeg(c.ID), Taper: controlhand.Taper(c.ID)}
	if k.Step <= 0 {
		k.Step = (c.Max - c.Min) / 100
	}
	if c.PUnit {
		k.Detents = encoder.Detents
	}
	return k
}

// SteppedPage is c's value after notches of the wheel over knob, the page's for
// it, on its fine cap or not: a step a notch whatever the range, a color's hue
// ring round and round, and a selector up toward its earlier options, held at
// the ends.
func SteppedPage(c *racktui.Control, knob *controlhand.Knob, notches int, fine bool) string {
	if c.IsSelect {
		v := c.Value
		up := notches > 0
		for range max(notches, -notches) {
			step := *c
			step.Value = v
			v = OptionStepped(&step, controlhand.SelectorWheelStep(up), false)
		}
		return v
	}
	if c.IsSwitch || c.IsText || !(c.Max > c.Min) {
		return c.Value
	}
	if HueRing(c) {
		return strconv.FormatFloat(controlhand.HueNudged(number(c), notches), 'f', 0, 64)
	}
	v := number(c)
	for range max(notches, -notches) {
		v = knob.Nudged(v, notches > 0, fine)
	}
	return knob.Text(v)
}

// Number is c's value as a number, or its default when it says none.
func Number(c *racktui.Control) float64 { return number(c) }

// HueRing reports whether c is turned by a color's hue ring, which goes
// round and round (pkg/attractor colorknob_js.go makeHueKnob).
func HueRing(c *racktui.Control) bool {
	return strings.HasPrefix(c.ID, "ck-") && strings.HasSuffix(c.ID, "-hue")
}

// HueAt is the hue c's ring takes from a press or drag at dx, dy from its
// middle.
func HueAt(c *racktui.Control, dx, dy float64) string {
	return strconv.FormatFloat(controlhand.HueAt(dx, dy), 'f', 0, 64)
}

// OptionStepped is selector c moved one option by dir: round if wrap (a
// drag), otherwise held at the ends (the wheel).
func OptionStepped(c *racktui.Control, dir int, wrap bool) string {
	if len(c.Options) == 0 {
		return c.Value
	}
	i, _ := controlhand.SelectorStepped(optionIndex(c), dir, len(c.Options), wrap)
	return c.Options[i]
}
