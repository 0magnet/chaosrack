//go:build js && wasm && !canvasonly

package attractor

import (
	"strconv"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// The hand on the Keys (keysynth.Expression), as the native rack has it
// (rackhost/keyexpression.go).

// keysHand is the bend and the pressure of the hand that plays the Synth bay,
// each a voltage on the audio context once it has been used.
type keysHand struct {
	bend, press js.Value
	force       float64         // the pressure, 0 to 1
	keys        map[int]float64 // what a MIDI keyboard says of each key
	y           float64         // where a pointer went down on a key
	level       float64         // and how hard, which a glissando goes on at
}

var hand keysHand

// handConstant is a voltage of v on ctx.
func handConstant(ctx js.Value, v float64) js.Value {
	c := ctx.Call("createConstantSource")
	gainGlide(c, "offset", v, 0) // which starts there
	c.Call("start")
	return c
}

// bendSet has the notes sounding follow BEND.
func (h *keysHand) bendSet(semitones float64) {
	if !h.bend.Truthy() {
		if semitones == 0 || !keys.ctx.Truthy() && !tm.ctx.Truthy() {
			return // the first note finds it there
		}
		h.bend = handConstant(sharedAudioCtx, 0)
		for _, k := range []*voicePool{&keys.voicePool, &tm.synth} {
			for _, v := range k.notes {
				v.follows(h.bend, v.srcs)
			}
		}
	}
	gainGlide(h.bend, "offset", 100*semitones, keysynth.BendGlide)
}

// pressSet is the pressure x on the keys.
func (h *keysHand) pressSet(x float64) {
	h.force = x
	if h.press.Truthy() {
		gainGlide(h.press, "offset", x, keysynth.PressGlide)
	}
}

// pressOut is the pressure as a voltage on ctx.
func (h *keysHand) pressOut(ctx js.Value) js.Value {
	if !h.press.Truthy() {
		h.press = handConstant(ctx, h.force)
	}
	return h.press
}

// keyPressed is a MIDI keyboard's pressure on one key, whose hardest counts.
func (h *keysHand) keyPressed(midi int, x float64) {
	if h.keys == nil {
		h.keys = map[int]float64{}
	}
	h.keys[midi] = x
	if x == 0 {
		delete(h.keys, midi)
	}
	most := 0.0
	for _, y := range h.keys {
		most = max(most, y)
	}
	h.pressSet(most)
}

// down is the level a pointer at p strikes the key el at.
func (h *keysHand) down(el, p js.Value) float64 {
	h.y, h.level = p.Get("clientY").Float(), 1
	if synth.Expression.Touch == 0 {
		return h.level
	}
	box := el.Call("getBoundingClientRect")
	h.level = synth.Expression.TouchVelocity((h.y - box.Get("top").Float()) / box.Get("height").Float())
	return h.level
}

// pulled is the pointer at p on the key el it holds.
func (h *keysHand) pulled(el, p js.Value) {
	if synth.Expression.Press.Depth != 0 && el.Truthy() {
		h.pressSet(keysynth.PressPulled(p.Get("clientY").Float()-h.y, el.Get("offsetHeight").Float()))
	}
}

// follows adds the voltage from, in cents, to the pitch of the sources.
func (v *keyVoice) follows(from js.Value, sources []js.Value) {
	if !from.Truthy() {
		return
	}
	for _, s := range sources {
		if d := s.Get("detune"); d.Truthy() {
			v.mods = append(v.mods, swayConnect([]swayWire{{from, d}})...)
		}
	}
}

// handStart has a note just made slide to its pitch and follow the bend.
func (k *voicePool) handStart(ctx js.Value, v *keyVoice) {
	e, sources := k.params().Expression, v.srcs
	if s := k.glide.Struck(v.midi, v.start, e.Glide); s.From != 0 {
		v.slide = handConstant(ctx, s.From)
		o := v.slide.Get("offset")
		o.Call("setValueAtTime", s.From, v.start)
		o.Call("linearRampToValueAtTime", 0, v.start+s.Over)
		v.follows(v.slide, sources)
		v.srcs = append(v.srcs, v.slide)
	}
	if k.sound != nil {
		return // a loop's notes are not in the hand
	}
	if e.Bend != 0 && !hand.bend.Truthy() {
		hand.bend = handConstant(ctx, 100*e.Bend)
	}
	v.bend = hand.bend
	v.follows(v.bend, sources)
}

// midiSliderSet turns control id to value, as a hand would.
func midiSliderSet(id string, value float64) {
	if sl := dom.Doc.Call("getElementById", id); sl.Truthy() {
		sl.Set("value", strconv.FormatFloat(value, 'g', 6, 64))
		dom.Fire(sl, "input")
	}
}

// midi takes a MIDI keyboard's message of the given kind, one key pressed
// harder, the whole keyboard pressed, or the pitch wheel.
func (h *keysHand) midi(kind, d1, d2 int) {
	switch kind {
	case 0xA0:
		h.keyPressed(d1, float64(d2)/127)
	case 0xD0:
		h.pressSet(float64(d1) / 127)
	case 0xE0:
		midiSliderSet("syn-bend", keysynth.BendWheel*float64(d2<<7+d1-8192)/8192)
	}
}
