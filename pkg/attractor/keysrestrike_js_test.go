//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"syscall/js"
	"testing"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// fakeRestrikeAudioJS is an audio context whose nodes take the calls a voice makes,
// counting the oscillators and buffer sources it is asked for.
const fakeRestrikeAudioJS = `
const ctx = { currentTime: 0, sampleRate: 48000, oscs: 0, bufs: 0 };
const param = (v) => {
  const p = { value: v, calls: [] };
  for (const m of ["cancelScheduledValues", "setValueAtTime", "linearRampToValueAtTime", "setTargetAtTime"]) p[m] = function (...a) { p.calls.push([m, ...a]); };
  return p;
};
const node = (o) => Object.assign({ connect() {} }, o);
ctx.createGain = () => node({ gain: param(1) });
ctx.createBiquadFilter = () => node({ type: "", frequency: param(350), Q: param(1) });
ctx.createOscillator = () => { ctx.oscs++; return node({ type: "sine", frequency: param(440), start() {}, stop(t) { this.stopAt = t; }, setPeriodicWave() {} }); };
ctx.createBufferSource = () => { ctx.bufs++; return node({ buffer: null, loop: false, playbackRate: param(1), start() {}, stop() {} }); };
ctx.createBuffer = (c, n) => ({ getChannelData() { return new Float32Array(n); } });
return ctx;
`

// restrikeKeys is a keyboard on a fake context with the Synth bay at its
// defaults and the restrike mode mode.
func restrikeKeys(t *testing.T, mode string, phas float64) (*keyboard, js.Value) {
	t.Helper()
	oldSynth, oldSounding := synth, keysSounding
	t.Cleanup(func() { synth, keysSounding = oldSynth, oldSounding })
	keysSounding = nil
	synth = keysynth.Params{
		Str: 1, Part: 12, Tilt: 1.15, Inhm: 2.5, Strk: 0.125, Uni: 0.6, Damp: 0.45,
		Rato: 1, Indx: 2.6, Idec: 0.3, Shape: "sine", Nse: 0.5, Tone: 4, Ndec: 0.008,
		Brgt: 48, Dark: 48, Fdec: 0.5, Reso: 0.7, Atk: 0.002, Dec: 3.2, Ktrk: 1, Rel: 0.25,
		Restrike: mode, Phas: phas,
	}
	ctx := js.Global().Get("Function").New(fakeRestrikeAudioJS).Invoke()
	k := &keyboard{voices: map[int]*keyVoice{}, keyEls: map[int]js.Value{}, master: ctx.Call("createGain")}
	return k, ctx
}

// Struck again in the piano mode, the note sounding is the one that sounds:
// no new oscillators, a fresh hammer, every envelope rising again from the
// value it had, and nothing let go.
func TestRestrikePianoStrikesTheSoundingNote(t *testing.T) {
	k, ctx := restrikeKeys(t, keysynth.RestrikePiano, 0)
	v := k.strike(ctx, 60, 0, 1)
	v.release(0.1, false)
	oscs, bufs := ctx.Get("oscs").Int(), ctx.Get("bufs").Int()
	ctx.Set("currentTime", 0.15)
	before := v.layers[1].env
	w := k.strike(ctx, 60, 0.2, 0.5)
	if w != v {
		t.Fatal("a new voice for a key still sounding")
	}
	if n := ctx.Get("oscs").Int(); n != oscs {
		t.Errorf("%d oscillators made for the strike again", n-oscs)
	}
	if n := ctx.Get("bufs").Int(); n != bufs+1 {
		t.Errorf("%d hammers for the strike again, want 1", n-bufs)
	}
	if v.released || !math.IsInf(v.end, 1) || !math.IsInf(v.relAt, 1) {
		t.Errorf("still let go: released %v end %v", v.released, v.end)
	}
	calls := v.layers[1].p.Get("calls")
	n := calls.Length()
	from := calls.Index(n - 3)
	if from.Index(0).String() != "setValueAtTime" || from.Index(2).Float() != 0.2 ||
		math.Abs(from.Index(1).Float()-before.Value(0.2)) > 1e-12 {
		t.Errorf("the strike again does not rise from where the envelope is: %v, want %v at 0.2", js.Global().Get("JSON").Call("stringify", from), before.Value(0.2))
	}
	g := v.g.Get("gain").Get("calls")
	last := g.Index(g.Length() - 1)
	if last.Index(0).String() != "linearRampToValueAtTime" || last.Index(1).Float() != 0.5 {
		t.Errorf("the output does not rise to the new level: %v", js.Global().Get("JSON").Call("stringify", last))
	}
	for i := range v.srcs {
		if v.srcs[i].Get("stopAt").Float() < 1000 {
			t.Errorf("source %d still stops at %v", i, v.srcs[i].Get("stopAt"))
		}
	}
	// Past its end it is a note no longer: the next strike is a new one.
	v.release(0.3, false)
	ctx.Set("currentTime", 1)
	if k.strike(ctx, 60, 1, 1) == v {
		t.Error("a note that has stopped was struck again")
	}
}

// The other modes start a second note: random wherever the strike lands,
// stack on the phase PHAS asks, and cut with the ringing one faded out.
func TestRestrikeOtherModesStartANote(t *testing.T) {
	for _, c := range []struct {
		mode string
		phas float64
	}{{keysynth.RestrikeRandom, 0}, {keysynth.RestrikeStack, 180}, {keysynth.RestrikeCut, 0}} {
		k, ctx := restrikeKeys(t, c.mode, c.phas)
		v := k.strike(ctx, 60, 0.0001, 1)
		ctx.Set("currentTime", 0.2)
		w := k.strike(ctx, 60, 0.2, 1)
		if w == v {
			t.Errorf("%s: struck the sounding note again", c.mode)
			continue
		}
		switch c.mode {
		case keysynth.RestrikeRandom:
			if w.start != 0.2 {
				t.Errorf("random: starts at %v", w.start)
			}
		case keysynth.RestrikeStack:
			if want := keysynth.RestrikeStackStart(0.0001, keysynth.Hz(60), 180, 0.2); w.start != want {
				t.Errorf("stack: starts at %v, want %v", w.start, want)
			}
		case keysynth.RestrikeCut:
			if !v.released || v.end > 0.2+0.011 {
				t.Errorf("cut: the ringing note is not faded out: released %v end %v", v.released, v.end)
			}
		}
	}
}
