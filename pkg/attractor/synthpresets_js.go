//go:build js && wasm && !canvasonly

package attractor

import (
	"strconv"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/preset"
)

// The presets a person saves, on the PRST knob after the built-in ones: a
// name field and SAVE and DEL in the knob's own cell. They are kept in the
// browser's storage (keysynth.UserPresetsKey).

func synthPresetStore() preset.List {
	raw, _ := lsGet(keysynth.UserPresetsKey)
	return preset.Decode(raw)
}

// synthPresetQuiet is set while PRST is turned to a name whose knobs are
// already as they should be: a preset just saved or deleted, or a link's,
// which carries the knobs beside it.
var synthPresetQuiet bool

// synthPresetShow turns PRST to value, with the store's presets on it, and
// moves no knob.
func synthPresetShow(value string) {
	sel := dom.Doc.Call("getElementById", "syn-preset")
	for sel.Get("length").Int() > len(keysynth.Presets) {
		sel.Call("remove", len(keysynth.Presets))
	}
	synthPresetsAdd(sel)
	synthPresetQuiet = true
	setSelect("syn-preset", value)
	synthPresetQuiet = false
}

// synthPresetsAdd puts the store's presets on sel, after the built-in ones.
func synthPresetsAdd(sel js.Value) {
	for _, p := range synthPresetStore() {
		opt := dom.Doc.Call("createElement", "option")
		opt.Set("value", keysynth.UserPresetOption(p.Name))
		opt.Set("textContent", p.Name)
		opt.Set("title", docf("syn-preset-user", "name", p.Name))
		sel.Call("appendChild", opt)
	}
}

// synthControlValue is control id's value, as a link would carry it.
func synthControlValue(id string) string {
	return dom.Doc.Call("getElementById", id).Get("value").String()
}

// synthPresetSave saves the bay under the name in the field
// (keysynth.UserPresetSaveName), and turns PRST to it.
func synthPresetSave() {
	saved := synthPresetStore()
	field := dom.Doc.Call("getElementById", "syn-name")
	name := keysynth.UserPresetSaveName(field.Get("value").String(), synthControlValue("syn-preset"), saved)
	var ids []string
	for _, c := range synthCells() {
		switch c := c.(type) {
		case synthKnob:
			ids = append(ids, c.id)
		case synthSelect:
			ids = append(ids, c.id)
		}
	}
	ids = append(ids, OutlineFrozenID)
	lsSet(keysynth.UserPresetsKey, saved.Put(name, keysynth.UserPresetState(ids, synthControlValue)).Encode())
	field.Set("value", "")
	synthPresetShow(keysynth.UserPresetOption(name))
}

// synthPresetDelete deletes the saved preset PRST is on, and leaves the
// sound as it is.
func synthPresetDelete() {
	name, ok := keysynth.UserPresetName(synthControlValue("syn-preset"))
	if !ok {
		return
	}
	lsSet(keysynth.UserPresetsKey, synthPresetStore().Delete(name).Encode())
	synthPresetShow(keysynth.Presets[0].Name)
}

// synthPresetRecall sets the whole bay as the saved preset name has it, a
// control it does not know at its default.
func synthPresetRecall(name string) {
	p, ok := synthPresetStore().Find(name)
	if !ok {
		return
	}
	vals := keysynth.UserPresetValues(p.State)
	outlineFrozenSet(vals[OutlineFrozenID])
	for _, c := range synthCells() {
		switch c := c.(type) {
		case synthKnob:
			v := c.def
			if f, err := strconv.ParseFloat(vals[c.id], 64); err == nil {
				v = f
			}
			if keysynth.UserPresetHolds(c.id) {
				setParamSlider(c.id, v)
			}
		case synthSelect:
			if v, ok := vals[c.id]; ok {
				setSelect(c.id, v)
			} else if keysynth.UserPresetHolds(c.id) {
				setSelect(c.id, c.def)
			}
		}
	}
}

// synthPresetCell puts the name field and the two buttons in PRST's cell.
func synthPresetCell(cell, top js.Value) {
	cell.Get("classList").Call("add", "syn-prst")
	field := dom.Doc.Call("createElement", "input")
	field.Set("type", "text")
	field.Set("id", "syn-name")
	field.Set("className", "stext-in")
	field.Set("maxLength", keysynth.UserPresetNameMax)
	field.Set("placeholder", "name")
	field.Set("title", doc("syn-name"))
	field.Call("setAttribute", "data-no-drag", "")
	top.Call("appendChild", field)
	registerControl(ControlDesc{ID: "syn-name", Label: "name", IsText: true}, "synth")
	row := dom.Doc.Call("createElement", "span")
	row.Set("className", "syn-prst-btns")
	for _, b := range []struct {
		id, label string
		press     func()
	}{{"syn-save", "Save", synthPresetSave}, {"syn-del", "Del", synthPresetDelete}} {
		btn := dom.Doc.Call("createElement", "button")
		btn.Set("className", "pushbtn")
		btn.Set("id", b.id)
		btn.Set("title", doc(b.id))
		btn.Call("setAttribute", "data-press", "")
		dom.On(btn, "click", func(js.Value, []js.Value) any {
			b.press()
			return nil
		})
		lbl := dom.Doc.Call("createElement", "span")
		lbl.Set("className", "btn-lbl")
		lbl.Set("textContent", b.label)
		row.Call("append", btn, lbl)
	}
	cell.Call("appendChild", row)
}
