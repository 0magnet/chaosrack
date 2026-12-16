//go:build js && wasm

package attractor

import (
	"errors"
	"fmt"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/notesched"
	"github.com/0magnet/chaosrack/pkg/racklink"
)

// What the page offers an agent observing it over the rack link
// (racklink.PageObserver, pkg/rackmcp's perform_observe and listen): what
// the speakers play, tapped from the Mixer's speaker pair as a take's sound
// is (record_js.go), kept by an AudioWorklet with the audio clock's frame
// of each block, so the sound, the notes and the frames all count time on
// AudioContext.currentTime.
var _ racklink.PageObserver = inPageRack{}

// observeLead is how far after the audio clock now an observation starts:
// time for the worklet to be running before the first note.
const observeLead = 0.2

// observeScript defines globalThis.__chaosObserve: start taps a node into a
// worklet that posts each block with its frame, stop takes it out, and
// assemble lays the blocks on one line of 16-bit stereo from the first
// block's frame, silence where a block is missing.
const observeScript = `(function () {
if (globalThis.__chaosObserve) return;
const src = "class ChaosrackObserve extends AudioWorkletProcessor {" +
  "constructor() { super(); this.on = true; this.port.onmessage = () => { this.on = false; }; }" +
  "process(inputs) { if (!this.on) return false; const inp = inputs[0];" +
  "const n = inp && inp.length ? inp[0].length : 128;" +
  "const l = inp && inp.length ? inp[0].slice() : new Float32Array(n);" +
  "const r = inp && inp.length > 1 ? inp[1].slice() : l;" +
  "this.port.postMessage({f: currentFrame, l: l, r: r}); return true; } }" +
  "registerProcessor('chaosrack-observe', ChaosrackObserve);";
const O = { chunks: [], node: null, src: null, ctx: null, loaded: null, err: "" };
O.start = function (ctx, node) {
  O.stop();
  O.chunks = []; O.ctx = ctx; O.src = node; O.err = ""; O.on = true;
  if (!O.loaded) {
    const url = URL.createObjectURL(new Blob([src], { type: "application/javascript" }));
    O.loaded = ctx.audioWorklet.addModule(url);
  }
  O.loaded.then(function () {
    if (!O.on) return;
    O.node = new AudioWorkletNode(ctx, "chaosrack-observe", { numberOfInputs: 1, numberOfOutputs: 0, channelCount: 2, channelCountMode: "explicit" });
    O.node.port.onmessage = function (e) { O.chunks.push(e.data); };
    node.connect(O.node);
  }, function (e) { O.err = String(e); });
};
O.stop = function () {
  O.on = false;
  if (O.node) {
    try { O.node.port.postMessage("stop"); O.src.disconnect(O.node); } catch (e) {}
    O.node = null;
  }
  const ch = O.chunks; O.chunks = [];
  return O.assemble(ch, O.ctx ? O.ctx.sampleRate : 48000);
};
O.assemble = function (ch, rate) {
  if (!ch.length) return { rate: rate, start: 0, pcm: new Uint8Array(0), err: O.err || "no sound was captured" };
  const f0 = ch[0].f, last = ch[ch.length - 1];
  const n = Math.max(last.f + last.l.length - f0, 0);
  const pcm = new Int16Array(2 * n);
  const s16 = function (v) { v = Math.max(-1, Math.min(1, v)); return v < 0 ? Math.round(v * 32768) : Math.round(v * 32767); };
  for (const c of ch) {
    const off = c.f - f0;
    for (let i = 0; i < c.l.length && off + i < n; i++) {
      pcm[2 * (off + i)] = s16(c.l[i]);
      pcm[2 * (off + i) + 1] = s16(c.r[i]);
    }
  }
  return { rate: rate, start: f0 / rate, pcm: new Uint8Array(pcm.buffer), err: "" };
};
globalThis.__chaosObserve = O;
})();`

// observeHeld is whether this page holds a lease on the Mixer for an
// observation.
var observeHeld bool

// observeObject is globalThis.__chaosObserve, defined on first use.
func observeObject() js.Value {
	if o := js.Global().Get("__chaosObserve"); o.Truthy() {
		return o
	}
	js.Global().Call("eval", observeScript)
	return js.Global().Get("__chaosObserve")
}

// ObserveStart taps the speakers and plays notes from observeLead on.
func (inPageRack) ObserveStart(notes []notesched.Note) (float64, error) {
	if observeHeld {
		observeObject().Call("stop")
		mixRelease()
		observeHeld = false
	}
	ctx := mixAcquire()
	if !ctx.Truthy() || !mixOut.spk.Truthy() {
		if ctx.Truthy() {
			mixRelease()
		}
		return 0, errNoAudio
	}
	if !ctx.Get("audioWorklet").Truthy() || !js.Global().Get("AudioWorkletNode").Truthy() {
		mixRelease()
		return 0, errors.New("this browser has no AudioWorklet to hear the page with")
	}
	observeHeld = true
	observeObject().Call("start", ctx, mixOut.spk)
	anchor := ctx.Get("currentTime").Float() + observeLead
	if len(notes) > 0 && !player.playNotesAt(notes, anchor) {
		return 0, errNoAudio
	}
	return anchor, nil
}

// ObserveClock is the audio clock.
func (inPageRack) ObserveClock() (float64, error) {
	if !sharedAudioCtx.Truthy() {
		return 0, errNoAudio
	}
	return sharedAudioCtx.Get("currentTime").Float(), nil
}

// ObserveFrameJSON reads the scene fresh, w by h, with the audio clock
// time and the measures.
func (p inPageRack) ObserveFrameJSON(w, h int) (string, float64, map[string]float64, error) {
	at, err := p.ObserveClock()
	if err != nil {
		return "", 0, nil, err
	}
	scene := picCall(fmt.Sprintf("window.__rackpic.scene(%d, %d, 1, true)", w, h))
	return scene, at, p.Measures(), nil
}

// ObserveStop takes the tap out and answers what it heard.
func (inPageRack) ObserveStop() (int, float64, []byte, error) {
	if !observeHeld {
		return 0, 0, nil, errors.New("no observation is running")
	}
	observeHeld = false
	defer mixRelease()
	a := observeObject().Call("stop")
	if e := a.Get("err").String(); e != "" {
		return 0, 0, nil, errors.New("the page heard nothing: " + e)
	}
	u8 := a.Get("pcm")
	pcm := make([]byte, u8.Get("length").Int())
	js.CopyBytesToGo(pcm, u8)
	return a.Get("rate").Int(), a.Get("start").Float(), pcm, nil
}

// playNotesAt plays notes from audio clock time at, over the song, and
// reports whether the page has audio to play them on.
func (p *midiPlayer) playNotesAt(ns []notesched.Note, at float64) bool {
	if _, ok := p.clock(); !ok {
		return false
	}
	p.notes = notesched.New(ns, 0)
	p.notes.Play(at)
	p.run()
	p.tick()
	return true
}
