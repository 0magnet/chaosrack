//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/playedstring"
)

// stringVoice sounds the Played String's touches, on the Mixer's SOUNDS column.
type stringVoice struct {
	ctx, src, gain js.Value
	count          int
	risen          float64 // when its gain has come up
	held           bool
}

var stringSound stringVoice

// play sounds s if it is a new one, and lets go of a bowed one no longer held.
func (v *stringVoice) play(s playedstring.Stroke) {
	if s.Count == v.count {
		if v.held && !s.Held && v.src.Truthy() {
			now := max(v.ctx.Get("currentTime").Float(), v.risen)
			g := v.gain.Get("gain")
			g.Call("setTargetAtTime", 0, now, s.Fall)
			v.src.Call("stop", now+10*s.Fall)
			v.held = false
		}
		return
	}
	bowing := v.held
	v.count, v.held = s.Count, s.Held
	if v.src.Truthy() {
		now := max(v.ctx.Get("currentTime").Float(), v.risen)
		g := v.gain.Get("gain")
		g.Call("setTargetAtTime", 0, now, StrokeStops/3)
		v.src.Call("stop", now+3*StrokeStops)
		v.src = js.Undefined()
	}
	if len(s.Sound) == 0 {
		return
	}
	ctx := acquireAudioCtx("string")
	if !ctx.Truthy() {
		return
	}
	mixEnsure(ctx)
	buf := ctx.Call("createBuffer", 1, len(s.Sound), playedstring.Rate)
	buf.Call("copyToChannel", glctx.SliceToTypedArray(s.Sound), 0)
	v.ctx, v.src, v.gain = ctx, ctx.Call("createBufferSource"), ctx.Call("createGain")
	v.src.Set("buffer", buf)
	v.src.Set("loop", s.Loop)
	now, swell := ctx.Get("currentTime").Float(), StrokeBegins
	switch {
	case bowing:
		swell = StrokeStops // it goes over from the last
	case s.Loop:
		swell = StrokeSwells
	}
	g := v.gain.Get("gain")
	v.risen = now + swell
	g.Call("setValueAtTime", 0, now)
	g.Call("linearRampToValueAtTime", StrokeLevel, v.risen)
	v.src.Call("connect", v.gain)
	v.gain.Call("connect", mixIn("fx"))
	v.src.Call("start")
}
