//go:build js && wasm && !canvasonly

package attractor

import (
	"encoding/binary"
	"syscall/js"
	"testing"
	"time"
)

// fakeWorkletJS adds to fakeAudioJS's stand-ins what an observation uses:
// a context with an audio clock and an AudioWorklet, and a worklet node
// whose port the test posts blocks through.
const fakeWorkletJS = `
const made = [];
class FakeWorkletNode {
	constructor(ctx, name, opts) { this.name = name; this.opts = opts; this.port = { sent: [], postMessage(m) { this.sent.push(m); } }; made.push(this); }
}
class FakeWorkletContext {
	constructor(Node) { this.destination = new Node(); this.state = "running"; this.currentTime = 12.5; this.sampleRate = 48000;
		this.audioWorklet = { modules: 0, addModule: () => { this.audioWorklet.modules++; return Promise.resolve(); } }; }
	resume() {} suspend() {}
}
return {FakeWorkletNode, FakeWorkletContext, made};
`

// An observation taps the speaker pair into a worklet, starts a moment
// after the clock, and lays the blocks it was posted on one line of 16-bit
// stereo from the first block's frame, with silence where one is missing.
func TestObservingThePageHearsTheSpeakers(t *testing.T) {
	fakes := js.Global().Get("Function").New(fakeAudioJS).Invoke()
	worklet := js.Global().Get("Function").New(fakeWorkletJS).Invoke()
	oldCtx, oldMixCtx, oldOut, oldUsers, oldGain := sharedAudioCtx, mixOut.ctx, mixOut.out, mixOut.users, speakers.gain
	oldNode := js.Global().Get("AudioWorkletNode")
	defer func() {
		sharedAudioCtx, mixOut.ctx, mixOut.out, mixOut.users, speakers.gain = oldCtx, oldMixCtx, oldOut, oldUsers, oldGain
		js.Global().Set("AudioWorkletNode", oldNode)
		delete(audioCtxUsers, "mixer")
	}()
	js.Global().Set("AudioWorkletNode", worklet.Get("FakeWorkletNode"))
	ctx := worklet.Get("FakeWorkletContext").New(fakes.Get("FakeNode"))
	sharedAudioCtx, mixOut.ctx = ctx, ctx
	mixOut.out, speakers.gain = fakes.Get("FakeNode").New(), fakes.Get("FakeNode").New()
	speakers.gain.Set("context", ctx)
	mixOut.users = 0

	anchor, err := inPageRack{}.ObserveStart(nil)
	if err != nil {
		t.Fatal(err)
	}
	if anchor != 12.5+observeLead {
		t.Errorf("the observation starts at %g, want %g", anchor, 12.5+observeLead)
	}
	if at, err := (inPageRack{}).ObserveClock(); err != nil || at != 12.5 {
		t.Errorf("the clock reads %g", at)
	}
	made := worklet.Get("made")
	for range 100 { // the module's promise, late on a busy machine
		if made.Length() > 0 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if made.Length() != 1 || speakers.gain.Get("out").Length() != 1 || !speakers.gain.Get("out").Index(0).Equal(made.Index(0)) {
		t.Fatal("the speaker pair does not feed a worklet")
	}
	node := made.Index(0)
	post := func(frame int, l, r []any) {
		node.Get("port").Call("onmessage", map[string]any{"data": map[string]any{
			"f": frame, "l": js.Global().Get("Float32Array").New(js.ValueOf(l)), "r": js.Global().Get("Float32Array").New(js.ValueOf(r)),
		}})
	}
	post(600000, []any{0.5, -0.5}, []any{1, -1})
	post(600004, []any{0.25, 0}, []any{0, 0.25}) // two frames missing between

	snd, err := inPageRack{}.ObserveStop()
	rate, start, pcm := snd.Rate, snd.Start, snd.PCM
	if err != nil {
		t.Fatal(err)
	}
	if rate != 48000 || start != 12.5 {
		t.Errorf("rate %d, start %g", rate, start)
	}
	want := []int16{16384, 32767, -16384, -32768, 0, 0, 0, 0, 8192, 0, 0, 8192}
	if len(pcm) != 2*len(want) {
		t.Fatalf("%d bytes of sound, want %d", len(pcm), 2*len(want))
	}
	for i, w := range want {
		if got := int16(binary.LittleEndian.Uint16(pcm[2*i:])); got != w { //nolint:gosec // 16-bit PCM is two's complement
			t.Errorf("sample %d is %d, want %d", i, got, w)
		}
	}
	if snd.Sources != nil || len(snd.Played) != 0 {
		t.Errorf("with no Keys or Drums columns, sources %v and voices %v", snd.Sources, snd.Played)
	}
	if speakers.gain.Get("out").Length() != 0 || mixOut.users != 0 {
		t.Errorf("after the observation the tap is still in (%d) or the Mixer held (%d)", speakers.gain.Get("out").Length(), mixOut.users)
	}
	if _, err := (inPageRack{}).ObserveStop(); err == nil {
		t.Error("a second stop did not say no observation runs")
	}
}

// Chrome's currentFrame now and then stays at the block before and then jumps
// over the one it should have said. The worklet counts on, so the recording
// has no hole there, and one where a block really is missing.
func TestAnObservationCountsItsBlocks(t *testing.T) {
	js.Global().Delete("__chaosObserve")
	defer js.Global().Delete("__chaosObserve")
	run := js.Global().Get("Function").New("script", `
let text = "", made = null, frames = [];
const RealBlob = globalThis.Blob;
globalThis.Blob = class { constructor(parts) { text = parts.join(""); } };
const make = URL.createObjectURL; URL.createObjectURL = () => "blob:";
try {
  (0, eval)(script);
  globalThis.__chaosObserve.start({ audioWorklet: { addModule: () => Promise.resolve() }, sampleRate: 48000 }, null);
  globalThis.__chaosObserve.on = false;
} finally { globalThis.Blob = RealBlob; URL.createObjectURL = make; }
class AudioWorkletProcessor { constructor() { this.port = { postMessage: (m) => frames.push(m.f) }; } }
const clock = { now: 0 };
new Function("AudioWorkletProcessor", "registerProcessor", "clock",
  text.replace(/currentFrame/g, "clock.now"))(AudioWorkletProcessor, (_, c) => { made = c; }, clock);
const p = new made();
for (const f of [1280, 1408, 1408, 1664, 1792, 2048]) { clock.now = f; p.process([[new Float32Array(128)], [], []]); }
return frames.join(" ");`)
	if got, want := run.Invoke(observeScript).String(), "1280 1408 1536 1664 1792 2048"; got != want {
		t.Errorf("the blocks are at %s, want %s", got, want)
	}
}
