//go:build js && wasm && !canvasonly

package attractor

import "syscall/js"

// audioRack is ?models=audio: the rack offers the models drawn from sound
// and keeps only the modules they use (audioonly.go).
var audioRack bool

// audioRackCutClass hides a module the audio rack does not keep. The module
// stays in the page, so its controls still answer the link, Reset All and
// MIDI, and the packer gives it no room (relayoutUnits).
const audioRackCutClass = "rack-cut"

// setupAudioRack reads ?models= before the panel is built, so the model
// selector, the MODEL knobs and the category rows are built from the audio
// models alone.
func setupAudioRack() {
	if queryParam("models") != "audio" {
		return
	}
	audioRack = true
	modeGroups = audioRackGroups()
}

// audioRackOffers reports whether the rack offers model mode.
func audioRackOffers(mode string) bool { return !audioRack || audioRackModels[mode] }

// audioRackCut marks the modules in els that the audio rack does not keep.
func audioRackCut(els js.Value) {
	if !audioRack {
		return
	}
	for i := range els.Get("length").Int() {
		m := els.Index(i)
		key := moduleKeyOf(m)
		m.Get("classList").Call("toggle", audioRackCutClass, key != "" && !audioRackModules[key])
	}
}
