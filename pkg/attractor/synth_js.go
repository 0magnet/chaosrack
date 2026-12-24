//go:build js && wasm && !canvasonly

package attractor

// The Synth bay: the knobs of the synthesizer the keyboard plays
// (keysvoice_js.go), above the keyboard. Six modules — SYNTH, the preset and
// how loud; then STRING · STEREO, WAVE · FM · FAN, NOISE, FILTER · TUNE and AMP, the
// engine's parts; and in a row over the keys what plays on every note at once
// (keysCells). Every knob is a standard cell, so it has its readout, its
// reset, its place in a link and in Reset All like any other.
//
// A preset is a starting point, not a mode: it sets every knob, and any of
// them turned after it changes the sound from there. The piano is the
// default, so it is what every knob's reset returns to.

import (
	"strconv"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// synth is the engine's settings, written by the knobs.
var synth keysynth.Params

// synthKnob is one value knob on the bay.
type synthKnob struct {
	id, label           string
	min, max, step, def float64
	key, help           string
	signed              bool          // its readout has a sign
	then                func(float64) // what follows a turn, or nil
}

// synthSelect is one selector on the bay.
type synthSelect struct {
	id, label, help, def, key string
	opts                      []synthOpt
	readout                   bool // its name on a display rather than printed round it
	apply                     func(string)
}

// synthRings is a cell of two selectors on one shaft: the outer's positions
// printed round it, the inner's on a display.
type synthRings struct{ outer, inner synthSelect }

// synthPair is a cell of two knobs on one shaft, each with its readout.
type synthPair struct{ outer, inner synthKnob }

// synthOpt is one position of a selector: its value, what is printed or
// displayed for it, and what it is.
type synthOpt struct{ value, text, help string }

// synthModule is one module of the bay, its cells in order.
type synthModule struct {
	title, help string
	cells       []any // synthKnob, synthSelect, synthRings or synthPair
}

// synthModules is the bay, left to right: three cells to a column.
var synthModules = []synthModule{
	{"Synth", doc("synth-synth"), []any{
		synthSelect{id: "syn-preset", label: "prst", def: "piano", readout: true, key: "yz",
			help: doc("syn-preset"),
			opts: synthPresetOpts()}, // applied by applySynthPreset, which reads this table
		synthKnob{id: "keys-lvl", label: "lvl", min: 0, max: 100, step: 1, def: 80, key: "kl",
			help: doc("keys-lvl")},
		synthSelect{id: "syn-rstk", label: "rstk", def: keysynth.RestrikePiano, key: "yrs",
			help: doc("syn-rstk"), opts: synthOptsOf("syn-rstk", keysynth.RestrikeModes),
			apply: func(v string) { synth.Restrike = v }},
	}},
	{"String · Stereo", doc("synth-string"), []any{
		synthKnob{id: "syn-str", label: "str", min: 0, max: 1, step: 0.01, def: 1, key: "ys", help: doc("syn-str")},
		synthKnob{id: "syn-part", label: "part", min: 1, max: 16, step: 1, def: 12, key: "yp", help: doc("syn-part")},
		synthKnob{id: "syn-tilt", label: "tilt", min: 0.3, max: 3, step: 0.05, def: 1.15, key: "yt", help: doc("syn-tilt")},
		synthKnob{id: "syn-inhm", label: "inhm", min: 0, max: 20, step: 0.1, def: 2.5, key: "yi", help: doc("syn-inhm")},
		synthKnob{id: "syn-strk", label: "strk", min: 0, max: 0.5, step: 0.005, def: 0.125, key: "yk", help: doc("syn-strk")},
		synthKnob{id: "syn-uni", label: "uni", min: 0, max: 5, step: 0.1, def: 0.6, key: "yu", help: doc("syn-uni")},
		synthKnob{id: "syn-damp", label: "damp", min: 0, max: 2, step: 0.05, def: 0.45, key: "yd", help: doc("syn-damp")},
		synthPair{
			outer: synthKnob{id: "syn-chor", label: "chor", min: 0, max: 1, step: 0.01, def: 0, key: "ych", help: doc("syn-chor"), then: keysStereoUpdate},
			inner: synthKnob{id: "syn-crat", label: "rate", min: 0.05, max: 3, step: 0.05, def: 0.4, key: "ycr", help: doc("syn-crat"), then: keysStereoUpdate}},
		synthPair{
			outer: synthKnob{id: "syn-pan", label: "pan", min: 0, max: 1, step: 0.01, def: 0, key: "ypn", help: doc("syn-pan"), then: keysStereoUpdate},
			inner: synthKnob{id: "syn-prat", label: "rate", min: 0.01, max: 1, step: 0.01, def: 0.1, key: "ypr", help: doc("syn-prat"), then: keysStereoUpdate}},
	}},
	{"Wave · FM · Fan", doc("synth-wave"), []any{
		synthSelect{id: "syn-shape", label: "shp", def: "sine", key: "yw",
			help: doc("syn-shape"),
			opts: []synthOpt{
				{"sine", "sine", doc("syn-shape=sine")},
				{"triangle", "tri", doc("syn-shape=triangle")},
				{"square", "sqr", doc("syn-shape=square")},
				{"sawtooth", "saw", doc("syn-shape=sawtooth")},
				{"organ", "org", doc("syn-shape=organ")},
				{"noise", "nse", doc("syn-shape=noise")},
				{keysynth.ShapeOutline, "outl", doc("syn-shape=outline")},
				{keysynth.ShapeFrozen, "frzn", doc("syn-shape=frozen")},
			}, apply: setSynthShape},
		synthKnob{id: "syn-wave", label: "wave", min: 0, max: 1, step: 0.01, def: 0, key: "yv", help: doc("syn-wave")},
		synthKnob{id: "syn-wav2", label: "wav2", min: 0, max: 1, step: 0.01, def: 0, key: "ywb", help: doc("syn-wav2")},
		synthKnob{id: "syn-det2", label: "det2", min: -1200, max: 1200, step: 1, def: 7, key: "ydb", help: doc("syn-det2"), signed: true},
		synthKnob{id: "syn-fm", label: "fm", min: 0, max: 1, step: 0.01, def: 0, key: "yf", help: doc("syn-fm")},
		synthKnob{id: "syn-rato", label: "rato", min: 0.5, max: 16, step: 0.5, def: 1, key: "yr", help: doc("syn-rato")},
		synthKnob{id: "syn-indx", label: "indx", min: 0, max: 10, step: 0.1, def: 2.6, key: "yx", help: doc("syn-indx")},
		synthKnob{id: "syn-idec", label: "idec", min: 0.01, max: 3, step: 0.01, def: 0.3, key: "ye", help: doc("syn-idec")},
		synthKnob{id: "syn-fan", label: "fan", min: 0, max: 1, step: 0.01, def: 0, key: "yfn", help: doc("syn-fan"), then: func(float64) { keys.fanUpdate() }},
	}},
	{"Noise", doc("synth-noise"), []any{
		synthKnob{id: "syn-nse", label: "nse", min: 0, max: 1, step: 0.01, def: 0.5, key: "yn", help: doc("syn-nse")},
		synthKnob{id: "syn-tone", label: "tone", min: 1, max: 16, step: 0.5, def: 4, key: "yo", help: doc("syn-tone")},
		synthKnob{id: "syn-ndec", label: "ndec", min: 0.002, max: 0.2, step: 0.001, def: 0.008, key: "yc", help: doc("syn-ndec")},
	}},
	{"Filter · Tune", doc("synth-filter"), []any{
		synthKnob{id: "syn-brgt", label: "brgt", min: 1, max: 48, step: 0.5, def: 48, key: "yb", help: doc("syn-brgt")},
		synthKnob{id: "syn-dark", label: "dark", min: 1, max: 48, step: 0.5, def: 48, key: "yg", help: doc("syn-dark")},
		synthKnob{id: "syn-fdec", label: "fdec", min: 0.01, max: 5, step: 0.01, def: 0.5, key: "yh", help: doc("syn-fdec")},
		synthKnob{id: "syn-reso", label: "reso", min: 0.1, max: 12, step: 0.1, def: 0.7, key: "yq", help: doc("syn-reso")},
		synthKnob{id: "syn-tune", label: "tune", min: 0, max: 1, step: 0.01, def: 0, key: "ytn", help: doc("syn-tune"), then: func(float64) { tuningSet(synth.Tuning) }},
		synthRings{
			outer: synthSelect{id: "syn-scal", label: "scal", def: keysynth.TuningJust5, key: "ysc", help: doc("syn-scal"),
				opts:  synthOptsOf("syn-scal", keysynth.TuningScales),
				apply: func(v string) { t := synth.Tuning; t.Scale = v; tuningSet(t) }},
			inner: synthSelect{id: "syn-root", label: "root", def: keysynth.TuningChord, key: "yrt", help: doc("syn-root"),
				opts:  synthRootOpts(),
				apply: func(v string) { t := synth.Tuning; t.Root = v; tuningSet(t) }}},
	}},
	{"Amp", doc("synth-amp"), []any{
		synthKnob{id: "syn-atk", label: "atk", min: 0.001, max: 1, step: 0.001, def: 0.002, key: "ya", help: doc("syn-atk")},
		synthKnob{id: "syn-dec", label: "dec", min: 0.05, max: 10, step: 0.05, def: 3.2, key: "yy", help: doc("syn-dec")},
		synthKnob{id: "syn-ktrk", label: "ktrk", min: 0, max: 2, step: 0.05, def: 1, key: "yj", help: doc("syn-ktrk")},
		synthKnob{id: "syn-sus", label: "sus", min: 0, max: 1, step: 0.01, def: 0, key: "yl", help: doc("syn-sus")},
		synthKnob{id: "syn-rel", label: "rel", min: 0.01, max: 3, step: 0.01, def: 0.25, key: "ym", help: doc("syn-rel")},
		synthKnob{id: "syn-phas", label: "phas", min: 0, max: 360, step: 1, def: 0, key: "yph", help: doc("syn-phas")},
	}},
}

// synthRootOpts is ROOT's positions: the chord, then the keys by name.
func synthRootOpts() []synthOpt {
	out := make([]synthOpt, len(keysynth.TuningRoots))
	for i, r := range keysynth.TuningRoots {
		if i == 0 {
			out[i] = synthOpt{r, "chrd", doc("syn-root=" + r)}
			continue
		}
		out[i] = synthOpt{r, noteNames[i-1], docf("syn-root-key", "key", noteNames[i-1])}
	}
	return out
}

// keysCells is the row of cells over the keys, left to right: what plays on
// every note at once, rather than what one note is made of.
var keysCells = []any{
	synthSelect{id: "syn-arp", label: "arp", def: keysynth.ArpOff, key: "yam", help: doc("syn-arp"), opts: synthOptsOf("syn-arp", keysynth.ArpModes),
		apply: func(v string) { a := synth.Arp; a.Mode = v; keys.arpSet(a) }},
	synthSelect{id: "syn-arpr", label: "div", def: keysynth.ArpRateSixteenths, key: "yar", help: doc("syn-arpr"), opts: synthOptsOf("syn-arpr", keysynth.ArpRates),
		apply: func(v string) { a := synth.Arp; a.Rate = v; keys.arpSet(a) }},
	synthSelect{id: "syn-arpo", label: "oct", def: "1", key: "yao", help: doc("syn-arpo"), opts: synthOptsOf("syn-arpo", []string{"1", "2", "3", "4"}),
		apply: func(v string) { a := synth.Arp; a.Octaves, _ = strconv.Atoi(v); keys.arpSet(a) }}, //nolint:errcheck // the options are numbers
	synthKnob{id: "syn-lfor", label: "lfo", min: 0.05, max: 20, step: 0.05, def: 5, key: "ylr", help: doc("syn-lfor"), then: func(float64) { lfo.update() }},
	synthKnob{id: "syn-lfod", label: "dpth", min: 0, max: 1, step: 0.01, def: 0, key: "yld", help: doc("syn-lfod"), then: func(float64) { lfo.update() }},
	synthSelect{id: "syn-lfow", label: "lwav", def: "sine", key: "ylw", help: doc("syn-lfow"),
		opts: []synthOpt{
			{"sine", "sine", doc("syn-lfow=sine")},
			{"triangle", "tri", doc("syn-lfow=triangle")},
			{"square", "sqr", doc("syn-lfow=square")},
			{"sawtooth", "saw", doc("syn-lfow=sawtooth")},
		}, apply: func(v string) { synth.LFO.Shape = v; lfo.update() }},
	synthSelect{id: "syn-lfot", label: "dest", def: keysynth.LFODestPitch, key: "ylt", help: doc("syn-lfot"),
		opts:  swayDestOpts("syn-lfot"),
		apply: func(v string) { synth.LFO.Dest = v; lfo.update() }},
	synthKnob{id: "syn-etim", label: "time", min: 0.02, max: 1.5, step: 0.01, def: 0.3, key: "yet", help: doc("syn-etim"), then: synthRoomsUpdate},
	synthKnob{id: "syn-efbk", label: "fbk", min: 0, max: 0.95, step: 0.01, def: 0.35, key: "yef", help: doc("syn-efbk"), then: synthRoomsUpdate},
	synthKnob{id: "syn-echo", label: "echo", min: 0, max: 1, step: 0.01, def: 0, key: "yec", help: doc("syn-echo"), then: synthRoomsUpdate},
	synthKnob{id: "syn-vsiz", label: "size", min: 0.3, max: 6, step: 0.1, def: 1.8, key: "yvs", help: doc("syn-vsiz"), then: synthRoomsResize},
	synthKnob{id: "syn-verb", label: "verb", min: 0, max: 1, step: 0.01, def: 0, key: "yvb", help: doc("syn-verb"), then: synthRoomsUpdate},
}

// synthCells is every cell of the Synth bay, of the Voice module and of the row
// over the keys.
func synthCells() []any {
	var out []any
	for _, m := range synthModules {
		for _, c := range m.cells {
			if p, ok := c.(synthPair); ok {
				out = append(out, p.outer, p.inner)
				continue
			}
			if r, ok := c.(synthRings); ok {
				out = append(out, r.outer, r.inner)
				continue
			}
			out = append(out, c)
		}
	}
	return append(append(out, voiceCells...), keysCells...)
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
		kn, ok := c.(synthKnob)
		if !ok || synth.Field(kn.id) == nil || !keysynth.PresetSets(kn.id) {
			continue
		}
		v, ok := p.Set[kn.id]
		if !ok {
			v = kn.def
		}
		setParamSlider(kn.id, v)
	}
	setSelect("syn-shape", p.Shape)
}

// synthPresetOpts is the preset selector's positions.
func synthPresetOpts() []synthOpt {
	out := make([]synthOpt, len(keysynth.Presets))
	for i, p := range keysynth.Presets {
		out[i] = synthOpt{p.Name, p.Text, doc("syn-preset=" + p.Name)}
	}
	return out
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

// buildSynthBay builds the bay's modules before the keyboard's and wires
// their knobs.
func buildSynthBay() {
	keysMod := dom.Doc.Call("getElementById", "keys-module")
	if !keysMod.Truthy() {
		return
	}
	for _, m := range synthModules {
		mod, row := newCellModule("synth-"+strings.ToLower(strings.Fields(m.title)[0]), m.title, m.help)
		keysMod.Get("parentNode").Call("insertBefore", mod, keysMod)
		synthCellsBuild(row, m.cells)
	}
	synthCellsBuild(dom.Doc.Call("getElementById", "keys-knobs"), keysCells)
}

// synthCellsBuild builds cells into row.
func synthCellsBuild(row js.Value, cells []any) {
	for _, c := range cells {
		switch c := c.(type) {
		case synthKnob:
			synthKnobCell(row, c)
		case synthSelect:
			synthSelectCell(row, c)
		case synthPair:
			synthPairCell(row, c)
		case synthRings:
			synthRingsCell(row, c)
		}
	}
}

// newCellModule is an empty module of standard cells, titled, and the row its
// cells go in.
func newCellModule(id, title, help string) (mod, row js.Value) {
	mod = dom.Doc.Call("createElement", "div")
	mod.Set("className", "sect gen-osc")
	mod.Set("id", id)
	h := dom.Doc.Call("createElement", "div")
	h.Set("className", "sect-hdr")
	h.Set("textContent", title)
	h.Set("title", help)
	mod.Call("appendChild", h)
	row = dom.Doc.Call("createElement", "div")
	row.Set("className", "row vmrow")
	mod.Call("appendChild", row)
	return mod, row
}

// synthCell is a standard cell with label, holding place for a knob, and
// reset, in row.
func synthCell(row js.Value, id, label, help string) (cell, top, stack js.Value) {
	cell = dom.Doc.Call("createElement", "span")
	cell.Set("className", "pcell axcol vmcell gen-cell")
	cell.Set("title", help)
	top = dom.Doc.Call("createElement", "span")
	top.Set("className", "punit-top")
	l := dom.Doc.Call("createElement", "span")
	l.Set("className", "plabel")
	l.Set("textContent", label)
	top.Call("appendChild", l)
	cell.Call("appendChild", top)
	bay := dom.Doc.Call("createElement", "span")
	bay.Set("className", "grp vmbay")
	stack = dom.Doc.Call("createElement", "span")
	bay.Call("appendChild", stack)
	cell.Call("appendChild", bay)
	rst := dom.Doc.Call("createElement", "button")
	rst.Set("className", "rst")
	rst.Set("id", "rst-"+id)
	rst.Set("title", docf("reset", "label", label))
	rst.Set("textContent", "↺")
	cell.Call("appendChild", rst)
	row.Call("appendChild", cell)
	return cell, top, stack
}

// synthKnobCell is a value knob's cell: readout, knob with its scale, reset.
func synthKnobCell(row js.Value, k synthKnob) {
	cell, top, stack := synthCell(row, k.id, k.label, k.help)
	sl, led := k.build()
	top.Call("appendChild", led)
	cell.Call("insertBefore", sl, top.Get("nextSibling"))
	stack.Call("appendChild", makeKnob(sl, led, true, false, true))
	k.adopt("rst-" + k.id)
}

// build is the knob's hidden range, and its readout.
func (k synthKnob) build() (sl, led js.Value) {
	led = dom.Doc.Call("createElement", "input")
	led.Set("type", "number")
	led.Set("className", "numin")
	led.Set("id", k.id+"-led")
	led.Set("title", k.help)
	sl = dom.Doc.Call("createElement", "input")
	sl.Set("type", "range")
	sl.Set("id", k.id)
	for _, a := range [][2]any{{"min", k.min}, {"max", k.max}, {"step", k.step}, {"value", k.def}} {
		sl.Call("setAttribute", a[0], a[1])
	}
	sl.Set("title", k.help)
	sl.Get("style").Set("display", "none")
	return sl, led
}

// adopt wires the knob's control, reset by the button reset.
func (k synthKnob) adopt(reset string) {
	apply := func(v float64) { keys.updateRouting() } // LVL
	if k.then != nil {
		apply = k.then
	}
	if p := synth.Field(k.id); p != nil {
		*p = k.def
		apply = func(v float64) {
			*p = v
			if k.then != nil {
				k.then(v)
			}
		}
	}
	adoptDescControl(ControlDesc{
		ID: k.id, Label: k.label, Min: k.min, Max: k.max, Step: k.step, Def: k.def, Signed: k.signed,
		PermaKey: k.key, LEDID: k.id + "-led", ResetID: reset, Apply: apply,
	})
}

// synthSelectCell is a selector's cell: a ring of printed positions, or a
// knob with the setting's name on a display.
func synthSelectCell(row js.Value, s synthSelect) {
	cell, top, stack := synthCell(row, s.id, s.label, s.help)
	sel, texts := s.build()
	if s.id == "syn-preset" {
		synthPresetsAdd(sel)
		synthPresetCell(cell, top)
	}
	if s.id == OutlineShapeID {
		synthOutlineCell(cell, top)
	}
	sel.Set("value", s.def)
	cell.Call("appendChild", sel)
	if s.readout {
		stack.Call("appendChild", selectorKnobReadout(sel))
	} else {
		stack.Call("appendChild", singleSelectorKnob(sel, texts))
	}
	s.adopt("rst-" + s.id)
	if s.id == OutlineShapeID {
		synthOutlineAdopt()
	}
}

// build is the selector's hidden select, and its positions as printed.
func (s synthSelect) build() (sel js.Value, texts []string) {
	sel = dom.Doc.Call("createElement", "select")
	sel.Set("id", s.id)
	sel.Set("title", s.help)
	sel.Get("style").Set("display", "none")
	for _, o := range s.opts {
		opt := dom.Doc.Call("createElement", "option")
		opt.Set("value", o.value)
		opt.Set("textContent", o.text)
		opt.Set("title", o.help)
		sel.Call("appendChild", opt)
		texts = append(texts, o.text)
	}
	return sel, texts
}

// synthRingsCell is the cell of two selectors on one shaft, with one reset.
func synthRingsCell(row js.Value, r synthRings) {
	cell, _, stack := synthCell(row, r.outer.id, r.outer.label, r.outer.help)
	outer, texts := r.outer.build()
	inner, _ := r.inner.build()
	outer.Set("value", r.outer.def)
	inner.Set("value", r.inner.def)
	cell.Call("appendChild", outer)
	cell.Call("appendChild", inner)
	wrap := selectorKnobReadout(inner)
	knobs := wrap.Get("firstChild")
	knob := knobs.Get("firstChild")
	knob.Get("classList").Call("remove", "knob-ring")
	rings := stackKnobs(selk.makeSelectorKnob(outer), knob)
	addSelectorLabels(rings, texts, outer)
	wrap.Call("replaceChild", rings, knobs)
	stack.Call("appendChild", wrap)
	r.outer.adopt("rst-" + r.outer.id)
	r.inner.adopt("rst-" + r.outer.id)
}

// adopt wires the selector's control, reset by the button reset.
func (s synthSelect) adopt(reset string) {
	apply := s.apply
	if s.id == "syn-preset" {
		apply = applySynthPreset
	} else {
		apply(s.def)
	}
	adoptDescControl(ControlDesc{
		ID: s.id, Label: s.label, IsSelect: true, SelectDef: s.def, PermaKey: s.key,
		ResetID: reset, SelectApply: apply,
	})
}

// synthOptsOf is selector id's positions, each printed as its value.
func synthOptsOf(id string, values []string) []synthOpt {
	out := make([]synthOpt, len(values))
	for i, v := range values {
		out[i] = synthOpt{v, v, doc(id + "=" + v)}
	}
	return out
}
