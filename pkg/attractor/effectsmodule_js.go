//go:build js && wasm && !canvasonly

package attractor

import (
	"strconv"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
)

// The Effects bay's two modules, Effects and Wobbulator.

// effectsKnob is a knob of the bay's settings.
func effectsKnob(id, label string, lo, hi, step, def float64, key string) synthKnob {
	return synthKnob{id: id, label: label, min: lo, max: hi, step: step, def: def, key: key, help: doc(id),
		then: func(v float64) {
			effects.Set(id, v)
			effects.update()
		}}
}

// effectsCells are the first module's, but BYPASS, which stands third.
func effectsCells() []any {
	size := effectsKnob("fx-vsiz", "size", 0.3, 6, 0.1, 1.8, "")
	size.key, size.then = "exz", func(v float64) {
		effects.Set("fx-vsiz", v)
		synthRoomsResize(v)
	}
	source := synthSelect{id: EffectsSourceID, label: "src", def: EffectsAll, key: "exs", help: doc(EffectsSourceID),
		apply: func(v string) {
			effects.Source = v
			effects.update()
		}}
	for _, s := range EffectsSources {
		source.opts = append(source.opts, synthOpt{s, EffectsSourceLabels[s], doc(EffectsSourceID + "=" + s)})
	}
	return []any{
		source,
		effectsKnob(EffectsWetID, "wet", 0, 1, 0.01, 1, "exw"),
		effectsKnob("fx-driv", "drive", 0, 1, 0.01, 0, "exd"),
		effectsKnob("fx-fold", "fold", 0, 1, 0.01, 0, "exf"),
		effectsKnob("fx-vowl", "vowl", 0, 1, 0.01, 0, "exv"),
		effectsKnob("fx-mout", "mouth", 0, 1, 0.01, 0, "exm"),
		effectsKnob("fx-etim", "time", 0.02, 1.5, 0.01, 0.3, "ext"),
		effectsKnob("fx-efbk", "fbk", 0, 0.95, 0.01, 0.35, "exk"),
		effectsKnob("fx-echo", "echo", 0, 1, 0.01, 0, "exe"),
		size,
		effectsKnob("fx-verb", "verb", 0, 1, 0.01, 0, "exr"),
	}
}

// wobbulatorCells are the second's, between its two switches.
func wobbulatorCells() []any {
	set := func(id string, v float64) {
		fvf.Set(id, float32(v))
		effects.wobbulatorFollow()
	}
	knob := map[string]synthKnob{}
	for _, k := range wobbulatorKnobs {
		knob[k.ID] = synthKnob{id: k.ID, label: k.Label, min: knobStep(k.Min), max: knobStep(k.Max), step: knobStep(k.Step), def: knobStep(k.Def),
			key: "p." + k.ID, help: doc("p." + k.ID), then: func(v float64) { set(k.ID, v) }}
	}
	pick := func(id, label, def, key string, texts ...string) synthSelect {
		s := synthSelect{id: id, label: label, def: def, help: doc(id), apply: func(v string) { set(id, parseOr0(v)) }}
		s.key = key
		for i, t := range texts {
			s.opts = append(s.opts, synthOpt{strconv.Itoa(i), t, doc(id + "=" + strconv.Itoa(i))})
		}
		return s
	}
	return []any{
		knob["fvf-gain"], knob["fvf-offset"], knob["fvf-fmin"], knob["fvf-fmax"], knob["fvf-glide"],
		pick("fvf-wave", "wave", "1", LinkFVFWave, "square", "pulse", "sub/2"), knob["fvf-duty"],
		pick("fvf-mod", "mod", "0", LinkFVFMod, "ring", "AM"), knob["fvf-mix"],
	}
}

// wobbulatorFollow has the effects take the wobbulator's knobs, as the Mod
// matrix has them.
func (e *effectsRack) wobbulatorFollow() {
	if now := fvf.modulated(); now != *e.Wob {
		*e.Wob = now
		e.update()
	}
}

// switchCell is a cell of a switch and nothing else.
func switchCell(row js.Value, id, text string) js.Value {
	c := loopEl("span", "pcell axcol vmcell", "")
	lab := loopEl("label", "grp", doc(id))
	lab.Get("style").Set("cursor", "pointer")
	in := loopEl("input", "sw", "")
	in.Set("type", "checkbox")
	in.Set("id", id)
	lab.Call("appendChild", in)
	lab.Call("appendChild", dom.Doc.Call("createTextNode", " "+text))
	c.Call("appendChild", lab)
	row.Call("appendChild", c)
	return in
}

// buildModules puts the two in parent before before.
func (e *effectsRack) buildModules(parent, before js.Value) {
	mod, row := newCellModule("effects-module", "Effects", doc("effects"))
	parent.Call("insertBefore", mod, before)
	cells := effectsCells()
	synthCellsBuild(row, cells[:2])
	switchCell(row, EffectsBypassID, "Bypass")
	synthCellsBuild(row, cells[2:])
	wireSwitch(EffectsBypassID, func(on bool) {
		e.Bypass = on
		e.update()
	})

	mod, row = newCellModule("wobbulator-module", "Wobbulator", doc("wobbulator"))
	parent.Call("insertBefore", mod, before)
	switchCell(row, WobbulatorSwitch, "FX")
	synthCellsBuild(row, wobbulatorCells())
	route := switchCell(row, WobbulatorRoute, "Rout")
	route.Set("disabled", !fvfRouteOffered())
	route.Set("checked", fvf.routed)
	wireSwitch(WobbulatorSwitch, func(on bool) {
		fvf.SetBypass(!on)
		e.wobbulatorFollow()
		modMxDestsFollow()
		if on {
			syncFVFRoute() // the machine may have been rewired while it was off
		}
	})
	wireSwitch(WobbulatorRoute, setFVFRoute)
}

// knobStep is x as it was written, which a float32 is not quite.
func knobStep(x float32) float64 {
	return parseOr0(strconv.FormatFloat(float64(x), 'g', -1, 32))
}
