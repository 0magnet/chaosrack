//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"
	"unsafe"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// synthRoom is the Synth bay's echo and reverb on one instrument: the Keys
// have one, and the Matrix's synth pads another, since each is heard on its
// own Mixer column. Its nodes are made the first time a send is up, and
// while one is down nothing is connected to its half.
type synthRoom struct {
	from, to              js.Value // what is sent, and where the room is heard
	delay, turns, echoOut js.Value
	verb, verbOut         js.Value
	echoing, verbing      bool
	size                  float64 // of the reverb the convolver holds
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
	if p.Echo > 0 && !r.delay.Truthy() {
		r.delay = ctx.Call("createDelay", keysynth.EchoSecondsMost)
		r.turns, r.echoOut = ctx.Call("createGain"), ctx.Call("createGain")
		r.delay.Call("connect", r.turns)
		r.turns.Call("connect", r.delay)
		r.delay.Call("connect", r.echoOut)
	}
	if r.delay.Truthy() {
		r.delay.Get("delayTime").Set("value", p.Time)
		r.turns.Get("gain").Set("value", p.Feedback)
		r.echoOut.Get("gain").Set("value", p.Echo)
	}
	r.echoing = r.wire(r.echoing, p.Echo > 0, r.delay, r.echoOut)
	if p.Verb > 0 && r.size != p.Size {
		// A new convolver for each size: one that is playing crackles when
		// its buffer is changed.
		r.verbing = r.wire(r.verbing, false, r.verb, r.verbOut)
		r.verb, r.verbOut = ctx.Call("createConvolver"), ctx.Call("createGain")
		r.verb.Set("normalize", false)
		r.verb.Set("buffer", synthImpulse(ctx, p.Size))
		r.verb.Call("connect", r.verbOut)
		r.size = p.Size
	}
	if r.verbOut.Truthy() {
		r.verbOut.Get("gain").Set("value", p.Verb)
	}
	r.verbing = r.wire(r.verbing, p.Verb > 0, r.verb, r.verbOut)
}

// wire connects one half of the room, in to out, when it is wanted and not
// yet, and takes it away when it is there and not wanted. It answers whether
// it is there.
func (r *synthRoom) wire(there, wanted bool, in, out js.Value) bool {
	switch {
	case wanted && !there:
		r.from.Call("connect", in)
		out.Call("connect", r.to)
	case there && !wanted:
		r.from.Call("disconnect", in)
		out.Call("disconnect", r.to)
	}
	return wanted
}

// synthImpulses keeps the last reverb made, which both rooms play.
var synthImpulses struct {
	size float64
	buf  js.Value
}

// synthImpulse is the reverb's impulse at size, as a buffer.
func synthImpulse(ctx js.Value, size float64) js.Value {
	if synthImpulses.buf.Truthy() && synthImpulses.size == size {
		return synthImpulses.buf
	}
	rate := ctx.Get("sampleRate").Float()
	ir := keysynth.ReverbImpulse(rate, size)
	buf := ctx.Call("createBuffer", 1, len(ir), rate)
	buf.Call("copyToChannel", float32ArrayOf(ir), 0)
	synthImpulses.size, synthImpulses.buf = size, buf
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
			return nil
		})
	}
	if r.timer.Truthy() {
		js.Global().Call("clearTimeout", r.timer)
	}
	r.timer = js.Global().Call("setTimeout", r.fn, synthRoomResizeMS)
}
