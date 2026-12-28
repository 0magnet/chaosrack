//go:build js && wasm && !canvasonly

package attractor

// The Synth bay: the knobs of the synthesizer the keyboard plays
// (keysvoice_js.go), above the keyboard. Six modules — SYNTH, the preset and
// how loud; then STRING · STEREO, WAVE · FM · FAN, NOISE, FILTER · TUNE and AMP, the
// engine's parts; and in a row over the keys what plays on every note at once
// (modulesynth.go has them all). Every knob is a standard cell, so it has its readout, its
// reset, its place in a link and in Reset All like any other.
//
// A preset is a starting point, not a mode: it sets every knob, and any of
// them turned after it changes the sound from there. The piano is the
// default, so it is what every knob's reset returns to.

import (
	"strconv"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// synth is the engine's settings, written by the knobs.
var synth keysynth.Params

// synthPage is what the engine's knobs do, on whichever module they are.
func synthPage() modulePage {
	sway := func(float64) { lfo.update() }
	return modulePage{
		turned: map[string]func(float64){
			"keys-lvl": func(float64) { keys.updateRouting() },
			"syn-chor": keysStereoUpdate, "syn-crat": keysStereoUpdate, "syn-pan": keysStereoUpdate, "syn-prat": keysStereoUpdate,
			"syn-fan":  func(float64) { keys.fanUpdate() },
			"syn-tune": func(float64) { tuningSet(synth.Tuning) },
			"syn-lfor": sway, "syn-lfod": sway, "syn-mrph": sway,
			"syn-etim": synthRoomsUpdate, "syn-efbk": synthRoomsUpdate, "syn-echo": synthRoomsUpdate, "syn-verb": synthRoomsUpdate,
			"syn-vsiz": synthRoomsResize,
		},
		picked: map[string]func(string){
			"syn-preset": applySynthPreset,
			"syn-rstk":   func(v string) { synth.Restrike = v },
			"syn-body":   func(v string) { synth.Body = v; keysynth.BodyReady(v) },
			"syn-shape":  setSynthShape,
			"syn-scal":   func(v string) { t := synth.Tuning; t.Scale = v; tuningSet(t) },
			"syn-root":   func(v string) { t := synth.Tuning; t.Root = v; tuningSet(t) },
			"syn-arp":    func(v string) { a := synth.Arp; a.Mode = v; keys.arpSet(a) },
			"syn-arpr":   func(v string) { a := synth.Arp; a.Rate = v; keys.arpSet(a) },
			"syn-arpo":   func(v string) { a := synth.Arp; a.Octaves, _ = strconv.Atoi(v); keys.arpSet(a) }, //nolint:errcheck // the options are numbers
			"syn-lfow":   func(v string) { synth.LFO.Shape = v; lfo.update() },
			"syn-lfot":   func(v string) { synth.LFO.Dest = v; lfo.update() },
		},
		dressed: map[string]func(cell, top, sel js.Value) func(){
			"syn-preset": func(cell, top, sel js.Value) func() {
				synthPresetsAdd(sel)
				synthPresetCell(cell, top)
				return nil
			},
			OutlineShapeID: func(cell, top, _ js.Value) func() {
				synthOutlineCell(cell, top)
				return synthOutlineAdopt
			},
		},
	}
}

// synthCells is every knob and selector of the Synth bay, of the Voice module
// and of the row over the keys.
func synthCells() (out []*ControlDesc) {
	for _, m := range []*RackModule{&moduleSynth, &moduleString, &moduleWave, &moduleNoise, &moduleFilter, &moduleAmp, &moduleVoice, &moduleKeys} {
		for d := range m.Controls {
			out = append(out, d)
		}
	}
	return out
}

// applySynthPreset sets every knob on the bay to preset name: its own values,
// and the piano's for the rest.
func applySynthPreset(name string) {
	if synthPresetQuiet {
		return
	}
	if user, ok := keysynth.UserPresetName(name); ok {
		synthPresetRecall(user)
		return
	}
	p, ok := keysynth.PresetByName(name)
	if !ok {
		return
	}
	for _, c := range synthCells() {
		if c.IsSelect || synth.Field(c.ID) == nil || !keysynth.PresetSets(c.ID) {
			continue
		}
		v, ok := p.Set[c.ID]
		if !ok {
			v = c.Def
		}
		setParamSlider(c.ID, v)
	}
	setSelect("syn-body", keysynth.BodyString)
	setSelect("syn-shape", p.Shape)
}

// setSynthShape is the wave shape knob: the next note's oscillator, and a
// held plain waveform's at once.
func setSynthShape(v string) {
	synth.Shape = v
	keysLines.press, keysLines.last = nil, 0 // FREEZE is about something else now
	switch v {
	case "sine", "triangle", "square", "sawtooth":
		for _, kv := range keys.voices {
			for _, o := range kv.oscs {
				o.Set("type", v)
			}
		}
	}
}

// buildSynthBay builds the bay's modules before the keyboard's, and the row of
// cells over the keys. No knob is there yet for the preset to turn.
func buildSynthBay() {
	keysMod := dom.Doc.Call("getElementById", "keys-module")
	if !keysMod.Truthy() {
		return
	}
	synthPresetQuiet = true
	modulesBuild("gen 4", moduleKeys.Key(), keysMod.Get("parentNode"), keysMod)
	synthPresetQuiet = false
	synthPage().cells(dom.Doc.Call("getElementById", "keys-knobs"), moduleKeys.Cells)
}
