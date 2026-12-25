//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"
	"unsafe"

	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/looper"
)

// synthRoom is the Synth bay's echo and reverb on one instrument: the Keys
// have one, and the Matrix's synth pads another, since each is heard on its
// own Mixer column. Its nodes are made the first time a send is up, and
// while one is down nothing is connected to its half.
type synthRoom struct {
	sound    *keysynth.Params // whose room it is, the Synth bay's when nil
	from, to js.Value         // what is sent, and where the room is heard
	// echo is two delays of all that goes in and comes round again, one heard
	// at a time (echoOn): a new TIME is set on the silent one, which then takes
	// over. Sliding one there, a large jump was a whoop.
	echo                   [2]synthDelay
	echoIn, turns, echoOut js.Value
	echoOn                 int
	echoBusy               float64 // the audio clock's time one is over
	verb, verbOut          js.Value
	echoWaits              bool // a timer will set it to a newer TIME
	echoing, verbing       bool
	size                   float64 // of the reverb the convolver holds
	// fades has what goes into a half just switched on fade in, for a sound
	// that never stops: cut in half way it would come back as a click.
	fades            bool
	echoFed, verbFed js.Value // what each half is fed by, from itself without fades
}

// connect puts the room between from and to and sets it as the knobs are.
func (r *synthRoom) connect(from, to js.Value) {
	r.from, r.to = from, to
	r.update()
}

// synthRoomsUpdate sets both rooms as the knobs are.
func synthRoomsUpdate(float64) {
	keys.room.update()
	tm.room.update()
}

// update sets the room as the knobs are, if the instrument has sounded.
func (r *synthRoom) update() {
	if !r.from.Truthy() {
		return
	}
	ctx, p := r.from.Get("context"), synth.Room
	if r.sound != nil {
		p = r.sound.Room
	}
	p = p.On(keysynth.Clock{BPM: tm.bpm()})
	if p.Echo > 0 && !r.echoIn.Truthy() {
		r.echoMake(ctx, p.Time)
	}
	if r.echoIn.Truthy() {
		r.echoTime(ctx, p.Time)
		gainSet(r.turns, p.Feedback)
		sendSet(r.echoOut, p.Echo)
	}
	r.echoing = r.wire(r.echoing, p.Echo > 0, &r.echoFed, r.echoIn, r.echoOut)
	if p.Verb > 0 && r.size != p.Size {
		// A new convolver for each size: one that is playing crackles when
		// its buffer is changed. The old one is given nothing more, and fades.
		if r.verbing {
			gainGlide(r.verbOut, "gain", 0, keysynth.RoomTailFade/3)
			r.wireLater(r.verbFed, r.verb, r.verbOut, 2*keysynth.RoomTailFade)
			r.verbing = false
		} else {
			reverbEnd(r.verb)
		}
		r.verb, r.verbOut = ctx.Call("createConvolver"), ctx.Call("createGain")
		r.verb.Set("normalize", false)
		r.verb.Set("buffer", synthImpulseOf(ctx, p.Size))
		r.verb.Call("connect", r.verbOut)
		r.size = p.Size
		r.reverbHandOver(ctx)
	}
	if r.verbOut.Truthy() {
		sendSet(r.verbOut, p.Verb)
	}
	r.verbing = r.wire(r.verbing, p.Verb > 0, &r.verbFed, r.verb, r.verbOut)
}

// feed is what a half switched on now is fed by.
func (r *synthRoom) feed() js.Value {
	if !r.fades {
		return r.from
	}
	fed := r.from.Get("context").Call("createGain")
	r.from.Call("connect", fed)
	gainSet(fed, 0)
	gainSet(fed, 1)
	return fed
}

// wire connects one half of the room, in to out, when it is wanted and not
// yet, and takes it away, once it has faded, when it is there and not wanted.
// It answers whether it is there.
func (r *synthRoom) wire(there, wanted bool, fed *js.Value, in, out js.Value) bool {
	switch {
	case wanted && !there:
		*fed = r.feed()
		fed.Call("connect", in)
		out.Call("connect", r.to)
	case there && !wanted:
		r.wireLater(*fed, in, out, 2*keysynth.RoomTailFade)
	}
	return wanted
}

// wireLater takes in and out away: what goes in now, and what comes out in
// seconds, once it has faded.
func (r *synthRoom) wireLater(fed, in, out js.Value, seconds float64) {
	if r.fades {
		gainSet(fed, 0)
	} else {
		fed.Call("disconnect", in)
	}
	from, fades := r.from, r.fades
	var done js.Func
	done = js.FuncOf(func(js.Value, []js.Value) any {
		done.Release()
		if fades {
			fed.Call("disconnect")
			if r.from.Truthy() {
				from.Call("disconnect", fed)
			}
		}
		if out.Equal(r.echoOut) && r.echoing || out.Equal(r.verbOut) && r.verbing {
			return nil // wanted again meanwhile
		}
		out.Call("disconnect")
		if !out.Equal(r.verbOut) {
			reverbEnd(in)
		}
		return nil
	})
	js.Global().Call("setTimeout", done, 1000*seconds)
}

// end lets go of the room, for a way that is no longer used.
func (r *synthRoom) end() {
	reverbEnd(r.verb)
	for _, n := range []js.Value{r.echoIn, r.turns, r.echoOut, r.verb, r.verbOut, r.echoFed, r.verbFed} {
		if n.Truthy() {
			n.Call("disconnect")
		}
	}
	r.from, r.verb, r.verbing, r.echoing = js.Undefined(), js.Undefined(), false, false
}

// reverbEnd ends the worklet verb is, if it is one.
func reverbEnd(verb js.Value) {
	if verb.Truthy() && verb.Get("port").Truthy() {
		verb.Get("port").Call("postMessage", 0)
	}
}

// synthDelay is one of an echo's two delays, and how much of it is heard.
type synthDelay struct {
	delay, heard js.Value
	time         float64
}

// echoMake makes the echo's nodes, at a time of seconds.
func (r *synthRoom) echoMake(ctx js.Value, seconds float64) {
	r.echoIn, r.turns, r.echoOut = ctx.Call("createGain"), ctx.Call("createGain"), ctx.Call("createGain")
	r.turns.Call("connect", r.echoIn)
	for i := range r.echo {
		d := synthDelay{delay: ctx.Call("createDelay", keysynth.EchoSecondsMost), heard: ctx.Call("createGain"), time: seconds}
		d.delay.Get("delayTime").Set("value", seconds)
		d.heard.Get("gain").Set("value", 1-i)
		r.echoIn.Call("connect", d.delay)
		d.delay.Call("connect", d.heard)
		d.heard.Call("connect", r.turns)
		d.heard.Call("connect", r.echoOut)
		r.echo[i] = d
	}
	r.echoOn = 0
}

// echoTime has the echo go over to a time of seconds, or, while it is still
// going over to another, once it is there.
func (r *synthRoom) echoTime(ctx js.Value, seconds float64) {
	if r.echo[r.echoOn].time == seconds {
		return
	}
	now := ctx.Get("currentTime").Float()
	if now < r.echoBusy {
		r.echoWait(1000 * (r.echoBusy - now + synthEchoLead))
		return
	}
	r.echoBusy = now + keysynth.EchoTimeFade + synthEchoLead
	was, d := &r.echo[r.echoOn], &r.echo[1-r.echoOn]
	r.echoOn = 1 - r.echoOn
	d.time = seconds
	d.delay.Get("delayTime").Set("value", seconds)
	for _, e := range []struct {
		gain     js.Value
		from, to float64
	}{{was.heard.Get("gain"), 1, 0}, {d.heard.Get("gain"), 0, 1}} {
		e.gain.Call("setValueAtTime", e.from, now+synthEchoLead)
		e.gain.Call("linearRampToValueAtTime", e.to, now+synthEchoLead+keysynth.EchoTimeFade)
	}
}

// echoWait has the room set again in ms, by when the echo is over.
func (r *synthRoom) echoWait(ms float64) {
	if r.echoWaits {
		return
	}
	r.echoWaits = true
	var done js.Func
	done = js.FuncOf(func(js.Value, []js.Value) any {
		done.Release()
		r.echoWaits = false
		r.update()
		return nil
	})
	js.Global().Call("setTimeout", done, ms)
}

// synthEchoLead is how far ahead the echo's going over is set, so that it
// has not begun when the audio thread reads it.
const synthEchoLead = 0.01

// synthImpulse is a reverb as a buffer, and its size.
type synthImpulse struct {
	size float64
	buf  js.Value
}

// synthImpulses keeps the last reverbs made, the newest last: the Synth bay's,
// one for each of the Looper's layers, and the Effects bay's.
var synthImpulses []synthImpulse

const synthImpulsesMost = 2 + looper.LayersMost

// synthImpulseOf is the reverb's impulse at size, as a buffer.
func synthImpulseOf(ctx js.Value, size float64) js.Value {
	for _, i := range synthImpulses {
		if i.size == size {
			return i.buf
		}
	}
	rate := ctx.Get("sampleRate").Float()
	ir := keysynth.ReverbImpulse(rate, size)
	buf := ctx.Call("createBuffer", 1, len(ir), rate)
	buf.Call("copyToChannel", float32ArrayOf(ir), 0)
	if len(synthImpulses) >= synthImpulsesMost {
		synthImpulses = append(synthImpulses[:0], synthImpulses[1:]...)
	}
	synthImpulses = append(synthImpulses, synthImpulse{size, buf})
	return buf
}

// float32ArrayOf is x as a Float32Array, copied in one call.
func float32ArrayOf(x []float32) js.Value {
	b := js.Global().Get("Uint8Array").New(4 * len(x))
	js.CopyBytesToJS(b, unsafe.Slice((*byte)(unsafe.Pointer(&x[0])), 4*len(x))) //nolint:gosec // x's own bytes, little-endian as wasm is
	return js.Global().Get("Float32Array").New(b.Get("buffer"))
}

// synthRoomResize is the SIZE knob: a reverb is worked out whole, so it
// waits until the knob has been still a moment.
var synthRoomResize struct {
	fn    js.Func
	timer js.Value
}

const synthRoomResizeMS = 150

func synthRoomsResize(float64) {
	r := &synthRoomResize
	if r.fn.IsUndefined() {
		r.fn = js.FuncOf(func(js.Value, []js.Value) any {
			synthRoomsUpdate(0)
			effects.update()
			return nil
		})
	}
	if r.timer.Truthy() {
		js.Global().Call("clearTimeout", r.timer)
	}
	r.timer = js.Global().Call("setTimeout", r.fn, synthRoomResizeMS)
}

// sendSet sets how much of one half of the room is heard. What still rings
// when it is turned to 0 fades.
func sendSet(out js.Value, v float64) {
	seconds := keysynth.LevelGlideSeconds
	if v == 0 {
		seconds = keysynth.RoomTailFade / 3
	}
	gainGlide(out, "gain", v, seconds)
}
