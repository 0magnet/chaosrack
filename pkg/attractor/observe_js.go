//go:build js && wasm && !canvasonly

package attractor

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strconv"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/audiosrc"
	"github.com/0magnet/chaosrack/pkg/listen"
	"github.com/0magnet/chaosrack/pkg/notesched"
	"github.com/0magnet/chaosrack/pkg/racklink"
)

// What the page offers an agent observing it over the rack link
// (racklink.PageObserver, pkg/rackmcp's perform_observe and listen): what
// the speakers play, tapped from the Mixer's speaker pair as a take's sound
// is (record_js.go), and the Keys and the Drums each as the speakers hear
// it, kept by an AudioWorklet with the audio clock's frame of each block, so
// the sound, the notes and the frames all count time on
// AudioContext.currentTime. Every voice the notes start is logged. A frame
// is snapped on the GPU (createImageBitmap) and read back only once the
// window is over, so watching does not hold up the page.
var (
	_ racklink.PageObserver    = inPageRack{}
	_ racklink.PageTapObserver = inPageRack{}
)

// observeLead is how far after the audio clock now an observation starts:
// time for the worklet to be running before the first note.
const observeLead = 0.2

// observeScript defines globalThis.__chaosObserve: start taps the speakers,
// and the Keys and the Drums when given, into a worklet that posts each
// block with its frame; stop takes them out; assemble lays the blocks on
// one line of 16-bit stereo from the first block's frame, each source on
// its own line of 16-bit mono, silence where a block is missing. A block's
// frame is counted, not only read: Chrome now and then says the frame of the
// block before again, and jumps over the one it should have said, and the
// sound would have a hole there with no block missing. snap takes
// a frame on the GPU and snapsRead reads them back. stall is a test hook
// that blocks the page's thread.
const observeScript = `(function () {
if (globalThis.__chaosObserve) return;
let loaded = null;
const src = "class ChaosrackObserve extends AudioWorkletProcessor {" +
  "constructor() { super(); this.on = true; this.due = 0; this.port.onmessage = () => { this.on = false; }; }" +
  "process(inputs) { if (!this.on) return false; const inp = inputs[0];" +
  "const n = inp && inp.length ? inp[0].length : 128;" +
  "const l = inp && inp.length ? inp[0].slice() : new Float32Array(n);" +
  "const r = inp && inp.length > 1 ? inp[1].slice() : l;" +
  "const k = inputs[1] && inputs[1].length ? inputs[1][0].slice() : null;" +
  "const d = inputs[2] && inputs[2].length ? inputs[2][0].slice() : null;" +
  "const f = Math.max(currentFrame, this.due); this.due = f + n;" +
  "this.port.postMessage({f: f, l: l, r: r, k: k, d: d}); return true; } }" +
  "registerProcessor('chaosrack-observe', ChaosrackObserve);";
const make = function () {
const O = { chunks: [], node: null, src: null, taps: [], ctx: null, err: "", snaps: [], snapAges: [] };
O.start = function (ctx, node, keys, drums) {
  O.stop();
  O.chunks = []; O.ctx = ctx; O.src = node; O.err = ""; O.on = true; O.taps = [];
  O.snapsClear();
  if (!loaded) {
    const url = URL.createObjectURL(new Blob([src], { type: "application/javascript" }));
    loaded = ctx.audioWorklet.addModule(url);
  }
  loaded.then(function () {
    if (!O.on) return;
    O.node = new AudioWorkletNode(ctx, "chaosrack-observe", { numberOfInputs: 3, numberOfOutputs: 0, channelCount: 2, channelCountMode: "explicit" });
    O.node.port.onmessage = function (e) { O.chunks.push(e.data); };
    node.connect(O.node, 0, 0);
    [keys, drums].forEach(function (t, i) {
      if (!t) return;
      t.connect(O.node, 0, i + 1);
      O.taps.push(t);
    });
  }, function (e) { O.err = String(e); });
};
O.stop = function () {
  O.on = false;
  if (O.node) {
    try { O.node.port.postMessage("stop"); O.src.disconnect(O.node); } catch (e) {}
    O.taps.forEach(function (t) { try { t.disconnect(); } catch (e) {} });
    O.node = null;
  }
  O.taps = [];
  const ch = O.chunks; O.chunks = [];
  return O.assemble(ch, O.ctx ? O.ctx.sampleRate : 48000);
};
O.assemble = function (ch, rate) {
  if (!ch.length) return { rate: rate, start: 0, pcm: new Uint8Array(0), keys: null, drums: null, err: O.err || "no sound was captured" };
  const f0 = ch[0].f, last = ch[ch.length - 1];
  const n = Math.max(last.f + last.l.length - f0, 0);
  const pcm = new Int16Array(2 * n);
  let keys = null, drums = null;
  const s16 = function (v) { v = Math.max(-1, Math.min(1, v)); return v < 0 ? Math.round(v * 32768) : Math.round(v * 32767); };
  for (const c of ch) {
    const off = c.f - f0;
    for (let i = 0; i < c.l.length && off + i < n; i++) {
      pcm[2 * (off + i)] = s16(c.l[i]);
      pcm[2 * (off + i) + 1] = s16(c.r[i]);
    }
    if (c.k) {
      if (!keys) keys = new Int16Array(n);
      for (let i = 0; i < c.k.length && off + i < n; i++) keys[off + i] = s16(c.k[i]);
    }
    if (c.d) {
      if (!drums) drums = new Int16Array(n);
      for (let i = 0; i < c.d.length && off + i < n; i++) drums[off + i] = s16(c.d[i]);
    }
  }
  const u8 = function (a) { return a ? new Uint8Array(a.buffer) : null; };
  return { rate: rate, start: f0 / rate, pcm: u8(pcm), keys: u8(keys), drums: u8(drums), err: "" };
};
// snap takes the part sx, sy, sw, sh of canvas c as w x h on the GPU, read
// back by snapsRead.
O.snap = function (c, sx, sy, sw, sh, w, h) {
  const i = O.snaps.length;
  O.snaps.push(null);
  // How long ago the page last drew, and whether its tab is shown, as the
  // frame is taken (pkg/rackpic collect.js, stamp).
  const at = globalThis.__chaosFrameAt;
  O.snapAges.push(',"vis":' + JSON.stringify(document.visibilityState || "") +
    (typeof at === "number" ? ',"age":' + Math.max(0, (performance.now() - at) / 1000).toFixed(3) : ""));
  try {
    createImageBitmap(c, sx, sy, sw, sh, { resizeWidth: w, resizeHeight: h, resizeQuality: "high" }).then(
      function (b) { O.snaps[i] = b; }, function (e) { O.snaps[i] = { err: String(e) }; });
  } catch (e) { O.snaps[i] = { err: String(e) }; }
};
O.snapsClear = function () {
  O.snaps.forEach(function (b) { if (b && b.close) b.close(); });
  O.snaps = [];
  O.snapAges = [];
};
O.snapsRead = function () {
  const out = [];
  for (const [n, b] of O.snaps.entries()) {
    if (!b) { out.push(JSON.stringify({ err: "the frame was not taken in time" })); continue; }
    if (b.err) { out.push(JSON.stringify({ err: b.err })); continue; }
    const w = b.width, h = b.height;
    const cv = document.createElement("canvas"); cv.width = w; cv.height = h;
    const g = cv.getContext("2d", { willReadFrequently: true });
    g.fillStyle = "#000"; g.fillRect(0, 0, w, h); g.drawImage(b, 0, 0);
    const d = g.getImageData(0, 0, w, h).data, rgb = new Uint8Array(w * h * 3);
    for (let i = 0, j = 0; i < d.length; i += 4) { rgb[j++] = d[i]; rgb[j++] = d[i + 1]; rgb[j++] = d[i + 2]; }
    let s = "";
    for (let k = 0; k < rgb.length; k += 0x8000) s += String.fromCharCode.apply(null, rgb.subarray(k, k + 0x8000));
    const pic = JSON.stringify({ w: w, h: h, px: btoa(s) });
    out.push(pic.slice(0, -1) + (O.snapAges[n] || "") + "}");
  }
  O.snapsClear();
  return out;
};
O.stall = function (ms) { const end = performance.now() + ms; while (performance.now() < end) {} return ms; };
return O;
};
globalThis.__chaosObserve = make();
globalThis.__chaosObserve.another = make;
})();`

// observeHeld is whether this page holds a lease on the Mixer for an
// observation.
var observeHeld bool

// observeVoices is the voice log of the observation running, and
// observeLogging whether one runs.
var (
	observeVoices  []listen.Played
	observeLogging bool
)

// observeObject is globalThis.__chaosObserve, defined on first use, with
// its mute test hook: mute(ms) cuts the Keys and the Drums for ms from now,
// a dropout a test can ask the critic to hear.
func observeObject() js.Value {
	if o := js.Global().Get("__chaosObserve"); o.Truthy() {
		return o
	}
	js.Global().Call("eval", observeScript)
	o := js.Global().Get("__chaosObserve")
	o.Set("mute", js.FuncOf(func(_ js.Value, a []js.Value) any {
		if len(a) == 0 || !sharedAudioCtx.Truthy() {
			return false
		}
		now := sharedAudioCtx.Get("currentTime").Float()
		ms := a[0].Float()
		for _, m := range []js.Value{keys.master, drums.master} {
			if !m.Truthy() {
				continue
			}
			g := m.Get("gain")
			v := g.Get("value").Float()
			g.Call("setValueAtTime", 0, now)
			g.Call("setValueAtTime", v, now+ms/1000)
		}
		return true
	}))
	return o
}

// observeSourceTap is a gain from the Mixer's column key at the level the
// speakers hear it, for the worklet; undefined when the column is not
// built.
func observeSourceTap(ctx js.Value, key string) js.Value {
	s := mixSrcIndex(key)
	in := mixIn(key)
	if !in.Truthy() || s < 0 {
		return js.Undefined()
	}
	g := ctx.Call("createGain")
	g.Set("channelCount", 1) // the Keys, left and right, as one
	g.Set("channelCountMode", "explicit")
	g.Get("gain").Set("value", (float64(mixer.pin[0][s])+float64(mixer.pin[1][s]))/2)
	in.Call("connect", g)
	return g
}

// observeTap is the point the next observation hears (listen.Taps), and
// observeTapAt the bus's point while one hears it.
var (
	observeTap   = listen.TapSpeakers
	observeTapAt audiosrc.BusPoint
	// observeSceneJoin joins the scene's two columns into one stereo node
	// while an observation hears the scene.
	observeSceneJoin js.Value
)

// observeTapColumns are the points that are a Mixer column made in Web
// Audio, heard straight from the column's input.
var observeTapColumns = map[string]string{"keys": "ky", "drums": "dr", "matrix": "tm", "sounds": "fx"}

// observeTapPoints are the points the bus makes, kept as it drains them.
var observeTapPoints = map[string]audiosrc.BusPoint{
	"rack": audiosrc.BusPointRack, "mod": audiosrc.BusPointMod, "capture": audiosrc.BusPointCapture,
	"gen1": audiosrc.BusPointGen, "gen2": audiosrc.BusPointGen + 1, "gen3": audiosrc.BusPointGen + 2, "gen4": audiosrc.BusPointGen + 3,
	"model-x": audiosrc.BusPointModel, "model-y": audiosrc.BusPointModel + 1, "model-z": audiosrc.BusPointModel + 2,
}

// ObserveTap has the next observation hear tap, until its stop.
func (inPageRack) ObserveTap(tap string) error {
	t, err := listen.TapNamed(tap)
	if err != nil {
		return err
	}
	observeTap = t
	return nil
}

// observeTapNode is the node the worklet hears for the point asked for,
// the speakers for a point the bus keeps, which it starts keeping.
func observeTapNode(ctx js.Value) js.Value {
	if col, ok := observeTapColumns[observeTap]; ok && mixIn(col).Truthy() {
		return mixIn(col)
	}
	switch p, ok := observeTapPoints[observeTap]; {
	case observeTap == "scene" && mixIn("scl").Truthy():
		observeSceneJoin = ctx.Call("createChannelMerger", 2)
		mixIn("scl").Call("connect", observeSceneJoin, 0, 0)
		mixIn("scr").Call("connect", observeSceneJoin, 0, 1)
		return observeSceneJoin
	case ok:
		aud.ensureAudioSource()
		observeTapAt = p
		aud.rackBus().RecordStart(p)
	}
	return speakers.into(ctx)
}

// observeTapUndo lets go of what hearing the point took, and asks for the
// speakers again. It answers what the bus kept, if it kept a point.
func observeTapUndo() (l, r []float32, start int64, rate int) {
	if observeSceneJoin.Truthy() {
		for _, k := range []string{"scl", "scr"} {
			mixIn(k).Call("disconnect", observeSceneJoin)
		}
		observeSceneJoin = js.Undefined()
	}
	if observeTapAt != audiosrc.BusPointNone {
		l, r, start, rate = aud.rackBus().RecordStop()
		observeTapAt = audiosrc.BusPointNone
	}
	observeTap = listen.TapSpeakers
	return l, r, start, rate
}

// ObserveStart taps the point asked for, the speakers unless another was,
// and plays notes from observeLead on.
func (inPageRack) ObserveStart(notes []notesched.Note) (float64, error) {
	if observeHeld {
		tap := observeTap
		observeObject().Call("stop")
		observeTapUndo()
		observeTap = tap
		mixRelease()
		observeHeld = false
	}
	ctx := mixAcquire()
	if !ctx.Truthy() || !mixOut.out.Truthy() {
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
	observeVoices, observeLogging = []listen.Played{}, true
	observeObject().Call("start", ctx, observeTapNode(ctx), observeSourceTap(ctx, "ky"), observeSourceTap(ctx, "dr"))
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

// ObserveSnap snaps the scene as the person sees it, w by h, on the GPU,
// with the audio clock time and the measures.
func (p inPageRack) ObserveSnap(w, h int) (float64, map[string]float64, error) {
	at, err := p.ObserveClock()
	if err != nil {
		return 0, nil, err
	}
	box := picCall(fmt.Sprintf("window.__rackpic.sceneBox(%d, %d, 1)", w, h))
	var k [4]float64
	if _, err := fmt.Sscanf(box, "%g %g %g %g", &k[0], &k[1], &k[2], &k[3]); err != nil {
		return 0, nil, errors.New("the page has no scene to snap")
	}
	c := js.Global().Get("document").Call("getElementById", "gocanvas")
	observeObject().Call("snap", c, k[0], k[1], k[2], k[3], w, h)
	return at, p.Measures(), nil
}

// ObserveSnapsJSON reads back the snaps since the start.
func (inPageRack) ObserveSnapsJSON() ([]string, error) {
	a := observeObject().Call("snapsRead")
	out := make([]string, a.Length())
	for i := range out {
		out[i] = a.Index(i).String()
	}
	return out, nil
}

// ObserveStop takes the tap out and answers what it heard.
func (inPageRack) ObserveStop() (racklink.PageSound, error) {
	if !observeHeld {
		return racklink.PageSound{}, errors.New("no observation is running")
	}
	observeHeld = false
	defer mixRelease()
	played := observeVoices
	observeVoices, observeLogging = nil, false
	a := observeObject().Call("stop")
	point := observeTapAt
	kl, kr, kStart, kRate := observeTapUndo()
	if e := a.Get("err").String(); e != "" {
		return racklink.PageSound{}, errors.New("the page heard nothing: " + e)
	}
	bytesOf := func(u8 js.Value) []byte {
		b := make([]byte, u8.Get("length").Int())
		js.CopyBytesToGo(b, u8)
		return b
	}
	snd := racklink.PageSound{Rate: a.Get("rate").Int(), Start: a.Get("start").Float(), PCM: bytesOf(a.Get("pcm")), Played: played}
	for _, name := range []string{"keys", "drums"} {
		if u8 := a.Get(name); u8.Truthy() {
			if snd.Sources == nil {
				snd.Sources = map[string][]byte{}
			}
			snd.Sources[name] = bytesOf(u8)
		}
	}
	if point != audiosrc.BusPointNone {
		if len(kl) == 0 {
			return racklink.PageSound{}, errors.New("the page kept nothing of " + observeTapName(point) + ": it drew no frame while it listened (a hidden tab draws none)")
		}
		snd = observeKeptSound(snd, kl, kr, kStart, kRate)
	}
	return snd, nil
}

// observeTapName is point's name as listen.Taps has it.
func observeTapName(p audiosrc.BusPoint) string {
	for name, q := range observeTapPoints {
		if q == p {
			return name
		}
	}
	return "the point"
}

// observeKeptSound is snd with what the bus kept, l and r from the clock's
// sample start at rate, in place of the speakers, and the sources the
// worklet heard laid on the same samples. Sources at another rate are left
// out.
func observeKeptSound(snd racklink.PageSound, l, r []float32, start int64, rate int) racklink.PageSound {
	out := racklink.PageSound{Rate: rate, Start: float64(start) / float64(rate), PCM: make([]byte, 4*len(l)), Played: snd.Played}
	for i := range l {
		binary.LittleEndian.PutUint16(out.PCM[4*i:], uint16(pcm16(l[i])))   //nolint:gosec // two's complement
		binary.LittleEndian.PutUint16(out.PCM[4*i+2:], uint16(pcm16(r[i]))) //nolint:gosec // two's complement
	}
	if rate != snd.Rate || len(snd.Sources) == 0 {
		return out
	}
	off := int(math.Round((out.Start - snd.Start) * float64(rate)))
	out.Sources = map[string][]byte{}
	for name, src := range snd.Sources {
		b := make([]byte, 2*len(l))
		for i := range l {
			if j := i + off; j >= 0 && 2*j+1 < len(src) {
				b[2*i], b[2*i+1] = src[2*j], src[2*j+1]
			}
		}
		out.Sources[name] = b
	}
	return out
}

// pcm16 is v as a 16-bit sample, clipped.
func pcm16(v float32) int16 {
	v = max(-1, min(1, v))
	if v < 0 {
		return int16(math.Round(float64(v) * 32768))
	}
	return int16(math.Round(float64(v) * 32767))
}

// observeVoiceLogged logs a voice the notes started at audio time at, or
// could not start, while an observation runs.
func observeVoiceLogged(d notesched.Due, at float64, started bool, why string) {
	if !observeLogging {
		return
	}
	src := "keys"
	if d.Channel == notesched.DrumChannel {
		src = "drums"
	}
	observeVoices = append(observeVoices, listen.Played{Source: src, Key: d.Key, Velocity: d.Velocity, Channel: d.Channel + 1,
		Due: d.At, At: at, LateMS: math.Round((at-d.At)*1e6) / 1e3, Started: started, Why: why})
}

// observeVoiceStolen marks the latest voice of midi on the Keys, started
// by audio time at, as stolen then.
func observeVoiceStolen(midi int, at float64) {
	if !observeLogging {
		return
	}
	for i := len(observeVoices) - 1; i >= 0; i-- {
		p := &observeVoices[i]
		if p.Source == "keys" && p.Key == midi && p.Started && p.StolenAt == nil && p.At <= at {
			t := at
			p.StolenAt = &t
			p.Why = "stolen for another note at " + strconv.FormatFloat(at, 'f', 3, 64) + " s"
			return
		}
	}
}

// playNotesAt plays notes from audio clock time at, over the song, and
// reports whether the page has audio to play them on.
func (p *midiPlayer) playNotesAt(ns []notesched.Note, at float64) bool {
	if _, ok := p.clock(); !ok {
		return false
	}
	p.notesStart(ns, at)
	return true
}
