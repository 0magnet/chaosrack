//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"syscall/js"
	"unsafe"

	"github.com/0magnet/chaosrack/pkg/dom"
)

// soundBridge keeps a sound going while the page is too busy to make one: the
// last two thirds of a second of what was heard, round and round on the audio
// clock until the next sound is there.
type soundBridge struct {
	ears [2]js.Value // what is heard, left and right
	src  js.Value    // the bridge while it is up, and its level
	gain js.Value
}

const (
	bridgeSamples = 32768 // as many as an AnalyserNode remembers
	bridgeSeam    = 8192  // of them, that the loop's end fades into its start over
	bridgeQuiet   = 1e-3  // the peak under which there is nothing to go on with
	bridgeRise    = 0.04  // seconds it takes to come up under the sound that ends
)

// tap begins listening, so that there is something to go on with later.
func (b *soundBridge) tap() {
	ctx := sharedAudioCtx
	if b.ears[0].Truthy() || !ctx.Truthy() || !mixOut.out.Truthy() {
		return
	}
	split := ctx.Call("createChannelSplitter", 2)
	mixOut.out.Call("connect", split)
	for c := range b.ears {
		b.ears[c] = ctx.Call("createAnalyser")
		b.ears[c].Set("fftSize", bridgeSamples)
		split.Call("connect", b.ears[c], c)
	}
}

// up puts the bridge under the sound playing now.
func (b *soundBridge) up() {
	if !b.ears[0].Truthy() {
		return
	}
	b.down(bridgeRise)
	ctx := sharedAudioCtx
	loud := false
	buf := ctx.Call("createBuffer", 2, bridgeSamples-bridgeSeam, ctx.Get("sampleRate"))
	raw := make([]byte, 4*bridgeSamples)
	heard := js.Global().Get("Float32Array").New(bridgeSamples)
	bytes := js.Global().Get("Uint8Array").New(heard.Get("buffer"))
	for c, ear := range b.ears {
		ear.Call("getFloatTimeDomainData", heard)
		js.CopyBytesToGo(raw, bytes)
		x := unsafe.Slice((*float32)(unsafe.Pointer(&raw[0])), bridgeSamples) //nolint:gosec // the same bytes as floats
		loud = bridgeLoop(x) || loud
		js.CopyBytesToJS(bytes, raw)
		buf.Call("copyToChannel", heard.Call("subarray", 0, bridgeSamples-bridgeSeam), c)
	}
	if !loud {
		return
	}
	now := ctx.Get("currentTime").Float()
	b.gain = ctx.Call("createGain")
	g := b.gain.Get("gain")
	g.Call("setValueAtTime", 0, now)
	g.Call("linearRampToValueAtTime", 1, now+bridgeRise)
	b.gain.Call("connect", ctx.Get("destination"))
	b.src = ctx.Call("createBufferSource")
	b.src.Set("buffer", buf)
	b.src.Set("loop", true)
	b.src.Call("connect", b.gain)
	b.src.Call("start", now)
}

// down takes the bridge away over secs.
func (b *soundBridge) down(secs float64) {
	if !b.src.Truthy() {
		return
	}
	secs = max(secs, bridgeRise)
	now := sharedAudioCtx.Get("currentTime").Float()
	g := b.gain.Get("gain")
	g.Call("cancelScheduledValues", now)
	g.Call("setValueAtTime", g.Get("value"), now)
	g.Call("linearRampToValueAtTime", 0, now+secs)
	b.src.Call("stop", now+secs)
	gain := b.gain
	b.src.Set("onended", dom.FuncOf(func(js.Value, []js.Value) any {
		gain.Call("disconnect")
		return nil
	}))
	b.src, b.gain = js.Undefined(), js.Undefined()
}

// bridgeLoop makes the start of x one that its end, bridgeSeam samples short,
// runs on into, and reports whether there is a sound in it.
func bridgeLoop(x []float32) bool {
	peak := float32(0)
	for i, v := range x {
		if i >= len(x)/2 {
			peak = max(peak, v, -v)
		}
	}
	over := len(x) - bridgeSeam
	for i := range bridgeSeam {
		s, c := math.Sincos(math.Pi / 2 * float64(i) / bridgeSeam)
		x[i] = x[i]*float32(s) + x[over+i]*float32(c)
	}
	return peak > bridgeQuiet
}
