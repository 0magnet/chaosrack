package rackhost

import (
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// ReadoutShown is what control id's display says for value, to six figures: the
// value itself, but where the display has a unit of its own (shown).
func (r *Rack) ReadoutShown(id, value string) string {
	text := shown(id, value)
	if v, err := strconv.ParseFloat(text, 64); err == nil && text != value {
		return strconv.FormatFloat(v, 'g', 6, 64)
	}
	return text
}

// ReadoutTyped is the value of control id for text typed into its display,
// ReadoutShown backwards. Text that is no number is left as it is.
func (r *Rack) ReadoutTyped(id, text string) string {
	v, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil {
		return text
	}
	if half := halfTurn[id]; half > 0 {
		v *= half / 180
	} else if d := attractor.ModuleControl(knobKind(id)); d != nil && d.SliderToVal != nil && d.ValToSlider != nil {
		v = d.ValToSlider(v)
	} else if _, part := genOf(id); part == "freq" {
		v = attractor.KnobFromFreq(v)
	} else {
		return text
	}
	return strconv.FormatFloat(v, 'g', -1, 64)
}
