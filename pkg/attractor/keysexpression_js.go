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
	force       float64 // the pressure, 0 to 1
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

// strikeLevel is the level a finger at y strikes the key el at.
func (h *keysHand) strikeLevel(el js.Value, y float64) float64 {
	if synth.Expression.Touch == 0 {
		return 1
	}
	box := el.Call("getBoundingClientRect")
	return synth.Expression.TouchVelocity((y - box.Get("top").Float()) / box.Get("height").Float())
}

// pulled is the pressure a finger at p, that went down at downY, puts on the
// key el it holds, if the keys take one.
func (h *keysHand) pulled(el js.Value, downY float64, p js.Value) (float64, bool) {
	if synth.Expression.Press.Depth == 0 || !el.Truthy() {
		return 0, false
	}
	return keysynth.PressPulled(p.Get("clientY").Float()-downY, el.Get("offsetHeight").Float()), true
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
