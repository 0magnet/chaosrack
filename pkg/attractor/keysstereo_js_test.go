//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"strings"
	"syscall/js"
	"testing"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// The page's audio thread makes the samples the native rack does: the same
// chorus and pan, on a sound that is itself left and right, as the knobs are
// thrown about, and nothing at all with them at 0.
func TestTheWorkletSoundsAsTheNativeRack(t *testing.T) {
	const rate, block = 48000.0, 128
	core := js.Global().Get("Function").New("o", keysStereoCore+"return new ChaosrackStereoCore(o)").Invoke(keysStereoOptions(rate))
	native := keysynth.NewStereoSound(rate)
	floats := js.Global().Get("Float32Array")
	outL, outR := floats.New(block), floats.New(block)
	settings := []keysynth.Stereo{
		{ChorusRate: 0.4, PanRate: 0.1}, {Chorus: 1, ChorusRate: 3, PanRate: 0.1}, {Chorus: 0.5, ChorusRate: 0.4, Pan: 1, PanRate: 1, Fan: 1},
		{ChorusRate: 0.4, PanRate: 1}, {Chorus: 1, ChorusRate: 1},
	}
	n := 0
	for i := range 1000 {
		p := settings[i/200]
		l, r := make([]float32, block), make([]float32, block)
		mid, side := make([]float32, block), make([]float32, block)
		for j := range l {
			at := float64(n) / rate
			mid[j], side[j] = float32(0.3*math.Sin(2*math.Pi*440*at)), float32(0.1*math.Sin(2*math.Pi*330*at))
			l[j], r[j] = mid[j]+side[j], mid[j]-side[j]
			n++
		}
		native.Run(p, mid, side)
		core.Set("to", keysStereoTargets(p, rate))
		core.Call("run", float32ArrayOf(l), float32ArrayOf(r), outL, outR)
		for j := range l {
			gotL, gotR := outL.Index(j).Float(), outR.Index(j).Float()
			if i < 200 && (float32(gotL) != l[j] || float32(gotR) != r[j]) {
				t.Fatalf("sample %d is changed with both at 0", i*block+j)
			}
			wantL, wantR := float64(mid[j]+side[j]), float64(mid[j]-side[j])
			if math.Abs(gotL-wantL) > 1e-5 || math.Abs(gotR-wantR) > 1e-5 {
				t.Fatalf("sample %d is %g and %g, natively %g and %g", i*block+j, gotL, gotR, wantL, wantR)
			}
		}
	}
}

// fakeStereoAudioJS is a restrike test's context with the fan's nodes.
var fakeStereoAudioJS = strings.Replace(fakeRestrikeAudioJS, "return ctx;", `
ctx.pans = [];
ctx.createConstantSource = () => node({ offset: param(1), start() {}, disconnect() {} });
ctx.createStereoPanner = () => { const p = node({ pan: param(0) }); ctx.pans.push(p); return p; };
return ctx;`, 1)

// stereoKeys is a keyboard on such a context with the fan at fan.
func stereoKeys(t *testing.T, fan float64) (*keyboard, js.Value) {
	t.Helper()
	k, _ := restrikeKeys(t, keysynth.RestrikePiano, 0)
	src := strings.ReplaceAll(fakeStereoAudioJS, "connect() {}", "connect() {}, disconnect() {}")
	ctx := js.Global().Get("Function").New(src).Invoke()
	k.master = ctx.Call("createGain")
	k.master.Set("context", ctx)
	k.ctx = ctx
	synth.Stereo.Fan = fan
	return k, ctx
}

// With FAN at 0 a note goes where it went before there was one.
func TestNoPannerIsMadeWithTheFanClosed(t *testing.T) {
	k, ctx := stereoKeys(t, 0)
	a := k.strike(ctx, 60, 0, 1)
	k.strike(ctx, 64, 0.1, 1)
	if n := ctx.Get("pans").Length(); n != 0 || a.fanPlace.Truthy() {
		t.Errorf("%d panners made", n)
	}
	synth.Stereo.Fan = 0.5
	k.fanUpdate()
	if n := ctx.Get("pans").Length(); n != 2 {
		t.Errorf("%d panners for the two notes sounding as FAN goes up", n)
	}
	// It opens from the middle, so the notes do not jump.
	calls := k.stereo.fan.Get("offset").Get("calls")
	if n := calls.Length(); n != 1 || calls.Index(0).Index(0).String() != "setTargetAtTime" ||
		math.Abs(calls.Index(0).Index(1).Float()-fanOffset(synth.Stereo)) > 1e-12 {
		t.Errorf("the fan is given %s", js.Global().Get("JSON").Call("stringify", calls).String())
	}
}

// A new note starts in its place and the others make room for it.
func TestTheFanDealsTheChordOnThePage(t *testing.T) {
	k, ctx := stereoKeys(t, 1)
	low := k.strike(ctx, 60, 0, 1)
	high := k.strike(ctx, 67, 0.5, 1)
	place := func(v *keyVoice) js.Value { return v.fanPlace.Get("gain") }
	if v, n := place(low).Get("value").Float(), place(low).Get("calls").Length(); v != 0 || n != 1 {
		t.Errorf("the first note stands at %g and is moved %d times", v, n)
	}
	c := place(low).Get("calls").Index(0)
	if c.Index(1).Float() != -1 || c.Index(2).Float() != 0.5 {
		t.Errorf("the lower note goes to %g at %g, want the left at 0.5", c.Index(1).Float(), c.Index(2).Float())
	}
	if v, n := place(high).Get("value").Float(), place(high).Get("calls").Length(); v != 1 || n != 0 {
		t.Errorf("the higher note stands at %g and is moved %d times", v, n)
	}
}
