//go:build js && wasm && !canvasonly

package attractor

// The Drums bay: General MIDI's percussion on pads, the numeric keypad,
// channel 10 of a MIDI device or file, and agents (rackctl). Each hit is
// rendered once by pkg/drumkit as the knobs are set, into an AudioBuffer,
// and played at its velocity, so the native rack (rackhost drums.go) plays
// the very same samples. Its sound goes to the Mixer's DR column, with the
// Matrix's drum lanes.

import (
	"encoding/binary"
	"math"
	"strconv"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/drumkit"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/flowdrum"
	"github.com/0magnet/chaosrack/pkg/rhythm"
)

// drumKit is the bay's sound and its pads.
type drumKit struct {
	p      drumkit.Params
	ctx    js.Value
	master js.Value         // the level, into the Mixer's DR
	bufs   map[int]js.Value // each note's hit, rendered at the context's rate
	pads   map[int]js.Value // note → its pad
	open   []drumSounding   // the hits a choke may cut, while they sound
	flow   flowdrum.Drummer // plays them from the model
	flowTo float64          // the audio time it has played up to
}

// drumFlowAhead is how far ahead of the sound the flow's hits are scheduled,
// past a slow frame's length.
const drumFlowAhead = 0.08

// flowTick plays the flow on the screen on the Drums, up to drumFlowAhead from
// now. It reads the equations and not the sound, so it cannot drive itself.
func (d *drumKit) flowTick() {
	if !d.flow.On() {
		return
	}
	sys, ok := dynamics.FlowSteered4(run.selectedMode, nil)
	if !ok || run.stopped || run.paused {
		d.flow.Rest()
		return
	}
	ctx := d.ensureGraph()
	if !ctx.Truthy() || ctx.Get("state").String() != "running" {
		return
	}
	now := ctx.Get("currentTime").Float()
	from := max(d.flowTo, now)
	to := now + drumFlowAhead
	if to <= from {
		return
	}
	d.flowTo = to
	for _, h := range d.flow.Play(run.selectedMode, sys, to-from) {
		d.strike(h.Note, h.Velocity, from+h.At)
	}
}

// drumSounding is a hit that may be choked: its source, its gain and when
// it ends, on the audio clock.
type drumSounding struct {
	note     int
	src, g   js.Value
	from, to float64
}

var drums = drumKit{p: drumkit.Default(), bufs: map[int]js.Value{}, pads: map[int]js.Value{}}

// ensureGraph acquires the shared context and builds the level gain into
// the Mixer's DR column.
func (d *drumKit) ensureGraph() js.Value {
	ctx := acquireAudioCtx("drums")
	if !ctx.Truthy() {
		return js.Undefined()
	}
	if !d.master.Truthy() {
		d.master = ctx.Call("createGain")
		mixEnsure(ctx)
		d.master.Call("connect", mixIn("dr"))
	}
	d.ctx = ctx
	gainSet(d.master, d.p.Level*drumkit.Headroom)
	return ctx
}

// buffer is note's hit as an AudioBuffer, rendered once as the knobs are.
func (d *drumKit) buffer(ctx js.Value, note int) js.Value {
	if b, ok := d.bufs[note]; ok {
		return b
	}
	rate := ctx.Get("sampleRate").Int()
	x := drumkit.Render(note, d.p, rate)
	if len(x) == 0 {
		return js.Undefined()
	}
	raw := make([]byte, 4*len(x))
	for i, v := range x {
		binary.LittleEndian.PutUint32(raw[4*i:], math.Float32bits(v))
	}
	u8 := js.Global().Get("Uint8Array").New(len(raw))
	js.CopyBytesToJS(u8, raw)
	buf := ctx.Call("createBuffer", 1, len(x), rate)
	buf.Call("copyToChannel", js.Global().Get("Float32Array").New(u8.Get("buffer")), 0)
	d.bufs[note] = buf
	return buf
}

// hit strikes note at MIDI velocity vel now,
// lights its pad, and reports whether the kit has the note.
func (d *drumKit) hit(note, vel int) bool {
	_, t, ok := d.strikeAt(note, vel, 0)
	if ok {
		loops.loop.Hit(note, vel, t, true)
	}
	return ok
}

// strike is hit, answering the hit's source too, to stop it before it
// sounds; an undefined value when the kit has not the note.
func (d *drumKit) strike(note, vel int, t float64) (js.Value, bool) {
	src, t, ok := d.strikeAt(note, vel, t)
	if ok {
		loops.loop.Hit(note, vel, t, false)
	}
	return src, ok
}

// strikeAt is strike, answering when it sounds, for the pads and what plays
// them.
func (d *drumKit) strikeAt(note, vel int, t float64) (js.Value, float64, bool) {
	ctx := d.ensureGraph()
	if !ctx.Truthy() {
		return js.Undefined(), 0, false
	}
	return d.strikeInto(d.master, &d.open, note, vel, t, false)
}

// strikeInto strikes note into out at audio time t, answering its source and
// when it sounds. open is the hits it may choke, and keep has every hit join
// them. The graph is made.
func (d *drumKit) strikeInto(out js.Value, open *[]drumSounding, note, vel int, t float64, keep bool) (js.Value, float64, bool) {
	ctx := d.ctx
	buf := d.buffer(ctx, note)
	if !buf.Truthy() {
		return js.Undefined(), 0, false
	}
	now := ctx.Get("currentTime").Float()
	t = max(t, now)
	for _, c := range drumkit.Chokes(note) {
		drumChoke(*open, c, t)
	}
	src := ctx.Call("createBufferSource")
	src.Set("buffer", buf)
	g := ctx.Call("createGain")
	g.Get("gain").Set("value", drumkit.VelocityGain(vel))
	src.Call("connect", g)
	g.Call("connect", out)
	src.Call("start", t)
	end := t + buf.Get("duration").Float()
	live := (*open)[:0]
	for _, s := range *open {
		if s.to > now {
			live = append(live, s)
		}
	}
	if note == 46 || keep {
		live = append(live, drumSounding{note: note, src: src, g: g, from: t, to: end})
	}
	*open = live
	duck.hit(rhythm.DuckVoiceOf(note), t)
	d.light(note, t-now, 0.12)
	return src, t, true
}

// drumFade is how long a hit cut short takes to stop, the native rack's.
const drumFade = 0.005

// drumChoke cuts every hit of note in open at audio time t, so a closed hat
// closes the open one.
func drumChoke(open []drumSounding, note int, t float64) {
	for _, s := range open {
		if s.note != note || s.to <= t || s.from > t {
			continue
		}
		gp := s.g.Get("gain")
		gp.Call("setValueAtTime", gp.Get("value"), t)
		gp.Call("linearRampToValueAtTime", 0, t+drumFade)
		s.src.Call("stop", t+drumFade+0.001)
	}
}

// light lights note's pad lead seconds from now for dur, by the Web
// Animations API on the hit's own schedule.
func (d *drumKit) light(note int, lead, dur float64) {
	el, ok := d.pads[note]
	if !ok {
		return
	}
	lit := map[string]any{"background": "linear-gradient(#ffe2a0,#e0a030)", "boxShadow": "inset 0 0 6px #fff2d0"}
	el.Call("animate", js.ValueOf([]any{lit, lit}), js.ValueOf(map[string]any{
		"delay": max(lead*1000, 0), "duration": dur * 1000,
	}))
}

// retune is a knob turned: every hit is rendered again when next struck.
func (d *drumKit) retune() { clear(d.bufs) }

// drumKnobs are the bay's knobs: the level, then each group's TUNE and DEC.
func drumKnobs() []synthKnob {
	out := []synthKnob{{id: drumkit.LevelID, label: "lvl", min: 0, max: 100, step: 1, def: 80, key: "dl", help: doc(drumkit.LevelID)}}
	for g := range drumkit.GroupCount {
		n := drumkit.GroupNames[g]
		out = append(out,
			synthKnob{id: drumkit.TuneID(g), label: n, min: drumkit.TuneMin, max: drumkit.TuneMax, step: drumkit.TuneStep, def: 0,
				key: "dt" + n[:1], help: doc("drm-tune")},
			synthKnob{id: drumkit.DecayID(g), label: n[:1] + "dec", min: drumkit.DecMin, max: drumkit.DecMax, step: drumkit.DecStep, def: 1,
				key: "dd" + n[:1], help: doc("drm-dec")})
	}
	return append(out, synthKnob{id: drumkit.FlowID, label: "flow", min: 0, max: flowdrum.RateMax, step: 10, def: 0, key: "df", help: doc(drumkit.FlowID)})
}

// drumKnobCell is one of the bay's knobs.
func drumKnobCell(row js.Value, k synthKnob) {
	if k.id == drumkit.FlowID {
		drumKnobCellApply(row, k, func(v float64) { drums.flow.Rate = v })
		return
	}
	f := drums.p.Field(k.id)
	if k.id == drumkit.LevelID {
		drumKnobCellApply(row, k, func(v float64) {
			*f = v / 100
			if drums.master.Truthy() {
				gainSet(drums.master, drums.p.Level*drumkit.Headroom)
			}
		})
		return
	}
	drumKnobCellApply(row, k, func(v float64) {
		*f = v
		drums.retune()
	})
}

// drumKnobCellApply is a knob's cell in row: readout, knob, reset, and
// apply run as it turns.
func drumKnobCellApply(row js.Value, k synthKnob, apply func(float64)) {
	cell, top, stack := synthCell(row, k.id, k.label, k.help)
	led := dom.Doc.Call("createElement", "input")
	led.Set("type", "number")
	led.Set("className", "numin")
	led.Set("id", k.id+"-led")
	led.Set("title", k.help)
	top.Call("appendChild", led)
	sl := dom.Doc.Call("createElement", "input")
	sl.Set("type", "range")
	sl.Set("id", k.id)
	for _, a := range [][2]any{{"min", k.min}, {"max", k.max}, {"step", k.step}, {"value", k.def}} {
		sl.Call("setAttribute", a[0], a[1])
	}
	sl.Set("title", k.help)
	sl.Get("style").Set("display", "none")
	cell.Call("insertBefore", sl, top.Get("nextSibling"))
	stack.Call("appendChild", makeKnob(sl, led, true, false, true))
	adoptDescControl(ControlDesc{
		ID: k.id, Label: k.label, Min: k.min, Max: k.max, Step: k.step, Def: k.def, Signed: k.min < 0,
		PermaKey: k.key, LEDID: k.id + "-led", ResetID: "rst-" + k.id,
		Apply: apply,
	})
}

// buildDrumPads puts the pads in host: four rows of six, each printed with
// its drum and the keypad key that plays it.
func (d *drumKit) buildDrumPads(host js.Value) {
	for _, n := range drumkit.Pads {
		h, _ := drumkit.HitOf(n)
		pad := dom.Doc.Call("createElement", "span")
		pad.Set("className", "drm-pad")
		pad.Call("setAttribute", "data-drum", strconv.Itoa(n))
		pad.Set("title", docf("drm-pad", "name", h.Name, "note", strconv.Itoa(n)))
		lbl := drumkit.PadLabels[n]
		if k := drumkit.KeypadKeyOf(n); k != "" {
			lbl += " · " + k
		}
		pad.Set("textContent", lbl)
		d.pads[n] = pad
		host.Call("appendChild", pad)
	}
	strike := func(e, el js.Value, vel int) {
		if el.Truthy() && !el.Call("hasAttribute", "data-drum").Bool() {
			el = el.Call("closest", "[data-drum]")
		}
		if !el.Truthy() {
			return
		}
		n, err := strconv.Atoi(el.Call("getAttribute", "data-drum").String())
		if err != nil {
			return
		}
		e.Call("preventDefault")
		d.hit(n, vel)
	}
	// Velocity by where the pad is struck: the top edge hardest.
	dom.On(host, "mousedown", func(_ js.Value, a []js.Value) any {
		e := a[0]
		vel := drumkit.KeypadVelocity
		if el := e.Get("target"); el.Truthy() && el.Get("getBoundingClientRect").Truthy() {
			r := el.Call("getBoundingClientRect")
			if h := r.Get("height").Float(); h > 0 {
				f := (e.Get("clientY").Float() - r.Get("top").Float()) / h
				vel = int(127 - 87*min(max(f, 0), 1))
			}
		}
		strike(e, e.Get("target"), vel)
		return nil
	})
	dom.On(host, "touchstart", func(_ js.Value, a []js.Value) any {
		touchesChanged(a[0], func(_ int, t js.Value) { strike(a[0], t.Get("target"), drumkit.KeypadVelocity) })
		return nil
	})
}

// keypadHit is the drum a keydown plays, and whether it plays one: a
// keypad key (by its code, not its character), not a repeat, with no Ctrl,
// Alt or Meta, and not typed into text (keyTargetTakesText: the
// instrument's terminal plays while its panel takes no text).
func keypadHit(e js.Value) (int, bool) {
	if e.Get("repeat").Bool() || e.Get("ctrlKey").Bool() || e.Get("metaKey").Bool() || e.Get("altKey").Bool() ||
		keyTargetTakesText(e.Get("target")) {
		return 0, false
	}
	return drumkit.KeypadNote(e.Get("code").String())
}

// wireDrumsModule builds the Player and the Drums after the Matrix, and
// listens to the keypad. Called once from Run, before the link is applied.
func (d *drumKit) wireDrumsModule() {
	tmMod := dom.Doc.Call("getElementById", "tm-module")
	if !tmMod.Truthy() {
		return
	}
	parent, after := tmMod.Get("parentNode"), tmMod.Get("nextSibling")
	player.buildModule(parent, after)

	mod := dom.Doc.Call("createElement", "div")
	mod.Set("className", "sect gen-osc keys-sect")
	mod.Set("id", "drums-module")
	hdr := dom.Doc.Call("createElement", "div")
	hdr.Set("className", "sect-hdr")
	hdr.Set("textContent", "Drums")
	hdr.Set("title", doc("drums"))
	mod.Call("appendChild", hdr)
	parent.Call("insertBefore", mod, after) // in the page first: the cells are found by id
	flex := dom.Doc.Call("createElement", "div")
	flex.Set("className", "row keysflex")
	mod.Call("appendChild", flex)
	cells := dom.Doc.Call("createElement", "div")
	cells.Set("className", "vmrow")
	flex.Call("appendChild", cells)
	knobs := drumKnobs()
	for _, k := range knobs {
		drumKnobCell(cells, k)
	}
	pads := dom.Doc.Call("createElement", "div")
	pads.Set("className", "drm-pads")
	pads.Set("id", "drm-pads")
	pads.Call("setAttribute", "data-no-drag", "")
	pads.Set("title", doc("drm-pads"))
	// The rest of the row beside the knob columns and the Player's one.
	pads.Get("style").Set("width", rowRestWidth((len(knobs)+2)/3+1))
	flex.Call("appendChild", pads)
	d.buildDrumPads(pads)
	player.wire()
	loops.buildModule(parent, after)
	wandering.buildModule(parent, after)
	buildVoiceModule(parent, after)
	effects.buildModules(parent, after)

	keyCapture(func(e js.Value) {
		if n, ok := keypadHit(e); ok {
			e.Call("preventDefault")
			e.Call("stopPropagation") // nor the panel's, in the instrument's terminal
			d.hit(n, drumkit.KeypadVelocity)
		}
	}, func(js.Value) {})
}

// keypadCode reports whether e is a key of the numeric keypad, which plays
// the Drums and never the Keys.
func keypadCode(e js.Value) bool {
	_, ok := drumkit.KeypadNote(e.Get("code").String())
	return ok
}
