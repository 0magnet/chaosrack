//go:build js && wasm && !canvasonly

package attractor

import (
	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/led"
	"strconv"
	"strings"
	"syscall/js"
)

// builtControls holds Controls constructed from descriptors (persistent, unlike
// paramControls which is cleared per param-panel rebuild). buildControlModel
// will reuse these so reset / permalink / tooltip read owned metadata rather
// than re-deriving from the DOM.
var builtControls []*Control

// adoptDescControl wires an EXISTING template-declared control (slider + LED
// readout + reset button already in the DOM) onto a descriptor, making the
// descriptor the single owner of its behavior: LED format, slider→state
// plumbing, typed LED entry, wheel-to-step, and reset (button + Reset All via
// builtControls). The template keeps owning layout/labels/tooltips; this owns
// everything that used to be spread across attachSliderInput,
// linkNumToSlider, a bespoke reset handler, and an onResetAll literal — each
// of which could (and did) silently miss a control.
func adoptDescControl(d ControlDesc) *Control { //nolint:unparam // callers will use the Control as migration continues
	// The module it is mounted in, read off the panel as it is adopted: the
	// descriptor does not name one, and the DOM is the only thing that knows.
	registerControl(d, moduleOfControl(d.ID)) // see ControlRegistry
	if d.IsSelect || d.IsText {               // a field's value is a string too
		return adoptSelectControl(d)
	}
	slider := dom.Doc.Call("getElementById", d.ID)
	if !slider.Truthy() {
		return nil
	}
	// LED format derives from the DISPLAY domain (differs from the slider
	// domain only for mapped controls like Speed's log slider).
	ledStep, ledMin, ledMax := d.Step, d.Min, d.Max
	if d.LEDStep != 0 {
		ledStep = d.LEDStep
	}
	if d.LEDMax != 0 {
		ledMin, ledMax = d.LEDMin, d.LEDMax
	}
	dec := led.Decimals(ledStep, fineRatio)
	intDig := led.IntDigits(ledMin, ledMax)

	ctl := &Control{
		module: "", kind: kindGeneric, slider: slider, def: float32(d.Def),
		ledInt: intDig, ledDec: dec, ledSign: d.Signed, ledFloat: d.LEDFloat, permaKey: d.PermaKey,
		resetHook: d.ResetExtra,
	}

	disp := func(s float64) float64 {
		if d.SliderToVal != nil {
			return d.SliderToVal(s)
		}
		return s
	}

	led := dom.Doc.Call("getElementById", d.LEDID)
	if led.Truthy() {
		// Which control it shows, for a front end without this page (rackhost).
		led.Get("dataset").Set("shows", d.ID)
		// A readout is free-form text so +/- and trailing zeros stick. The
		// markup declares it type=number with min/max/step, which is valid
		// there and invalid the moment the type changes — 105 of the
		// validator's complaints were these, left behind by this line. The
		// range lives on the slider this readout mirrors, so nothing reads
		// them here.
		led.Set("type", "text")
		for _, a := range []string{"min", "max", "step"} {
			led.Call("removeAttribute", a)
		}
		sizeLEDField(led, ledMin, ledMax, dec, d.Signed)
		if v, err := strconv.ParseFloat(slider.Get("value").String(), 64); err == nil {
			led.Set("value", ctl.formatValue(disp(v)))
		}
	}

	dom.On(slider, "input", func(this js.Value, a []js.Value) any {
		if v, err := strconv.ParseFloat(slider.Get("value").String(), 64); err == nil {
			if d.Apply != nil {
				d.Apply(v)
			}
			if led.Truthy() {
				led.Set("value", ctl.formatValue(disp(v)))
			}
		}
		return nil
	})
	if led.Truthy() {
		// Typed entry commits on Enter/blur ("change", not "input", so the
		// slider handler's formatted write-back doesn't fight typing).
		dom.On(led, "change", func(this js.Value, a []js.Value) any {
			if v, err := parseReadout(led.Get("value").String()); err == nil {
				if d.ValToSlider != nil {
					v = d.ValToSlider(v)
				}
				slider.Set("value", strconv.FormatFloat(v, 'g', -1, 64))
				dom.Fire(slider, "input")
			}
			return nil
		})
		wheelNudge(led, slider, d.Step, d.Min, d.Max)
	}
	if rb := dom.Doc.Call("getElementById", d.ResetID); rb.Truthy() {
		resetsNote(rb, d.ID)
		// Keyed by the control: one reset button can reset several (Zoom's
		// resets Fore too), one listener each.
		dom.OnAs(rb, "click", "reset:"+d.ID, func(this js.Value, a []js.Value) any {
			ctl.resetToDefault()
			return nil
		})
	}

	builtControls = append(builtControls, ctl)
	return ctl
}

// adoptSelectControl is adoptDescControl's selector half: it takes over a
// <select> that already exists in the markup, wires its effect, and registers a
// Control so the reset button, Reset All and the permalink all reach it.
//
// Selectors were the last controls wired entirely by hand, and it showed in a
// way nothing else did. Eight of them — the test signal, the counter's gate,
// the Keys range and output, the Matrix step count and output, the Rhythm
// output, the distortion channel — had no reset button, were not touched by
// Reset All, and were not in the permalink. Turn one and there was no way back
// short of reloading the page, and no way to share the view you had made. That
// is not a missing convenience; it is state with no way home.
//
// The value is the select's own, exactly as for a slider-backed control: the
// element is the source of truth and everything else follows it, so a permalink
// restore and a reset and a click on the ring all take the same path.
func adoptSelectControl(d ControlDesc) *Control {
	sel := dom.Doc.Call("getElementById", d.ID)
	if !sel.Truthy() {
		return nil
	}
	ctl := &Control{
		module: "", kind: kindGeneric,
		sel: sel, selDef: d.SelectDef,
		skipResetAll: d.SkipResetAll,
		permaKey:     d.PermaKey, resetHook: d.ResetExtra,
	}
	if d.SelectApply != nil {
		dom.On(sel, "change", func(js.Value, []js.Value) any {
			d.SelectApply(sel.Get("value").String())
			return nil
		})
	}
	if rb := dom.Doc.Call("getElementById", d.ResetID); rb.Truthy() {
		resetsNote(rb, d.ID)
		dom.OnAs(rb, "click", "reset:"+d.ID, func(js.Value, []js.Value) any {
			ctl.resetToDefault()
			return nil
		})
	}
	builtControls = append(builtControls, ctl)
	return ctl
}

// moduleOfControl is the panel a control sits in, by the name the rack knows
// it by — its header text. Empty for a control that is not in a module, which
// the Console's own switches are.
func moduleOfControl(id string) string {
	if id == "" {
		return ""
	}
	el := dom.Doc.Call("getElementById", id)
	if !el.Truthy() {
		return ""
	}
	sect := el.Call("closest", ".sect")
	if !sect.Truthy() {
		return ""
	}
	return moduleKeyOf(sect)
}

// resetsNote writes on a reset button the controls it resets, as
// data-resets, so a front end without the page's listeners can press it
// (rackpic collect.js, rackhost step.go). A button can reset several.
func resetsNote(rb js.Value, ids ...string) {
	ds := rb.Get("dataset")
	s := ""
	if old := ds.Get("resets"); old.Truthy() {
		s = old.String() + " "
	}
	ds.Set("resets", s+strings.Join(ids, " "))
}
