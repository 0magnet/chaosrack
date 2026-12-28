//go:build js && wasm && !canvasonly

package attractor

import (
	_ "embed" // the script
	"maps"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/drawnsound"
	"github.com/0magnet/chaosrack/pkg/glctx"
)

// The Drawn sound on the page (moduledrawnsound.go): pkg/drawnsound's script in the
// audio thread, on the Mixer's SOUNDS column.

// drawnSoundCore is that script, and what it is told and tells.
//
//go:embed drawnsound.js
var drawnSoundCore string

const drawnSoundWorklet = `
registerProcessor("chaosrack-drawn-sound", class extends AudioWorkletProcessor {
	constructor() {
		super();
		this.core = new DrawnSoundCore(sampleRate, (m) => this.port.postMessage(m));
		this.port.onmessage = (e) => this.core.hear(e.data);
	}
	process(inputs, outputs) { return this.core.run(outputs[0][0], currentTime); }
});`

// drawnSoundNode calls ready with a node of the script src on ctx: a worklet, or on a page
// that is not on https, which has none, one on the page's thread.
var drawnSoundNode = videoJS("ctx, src, worklet, tell, ready", `
if (!ctx.audioWorklet || typeof AudioWorkletNode === "undefined") {
	const Core = new Function(src + "return DrawnSoundCore;")();
	const node = ctx.createScriptProcessor(2048, 1, 1), core = new Core(ctx.sampleRate, tell);
	node.onaudioprocess = (e) => { const out = e.outputBuffer.getChannelData(0); out.fill(0); core.run(out, e.playbackTime); };
	node.port = { postMessage(m) { core.hear(m); if (m.end) node.onaudioprocess = null; } };
	ready(node);
	return;
}
if (!ctx.chaosrackDrawnSound) {
	const url = URL.createObjectURL(new Blob([src, worklet], { type: "application/javascript" }));
	ctx.chaosrackDrawnSound = ctx.audioWorklet.addModule(url).finally(() => URL.revokeObjectURL(url));
}
ctx.chaosrackDrawnSound.then(() => {
	const node = new AudioWorkletNode(ctx, "chaosrack-drawn-sound", { numberOfInputs: 0, outputChannelCount: [1] });
	node.port.onmessage = (e) => tell(e.data);
	ready(node);
}).catch((e) => console.warn("chaosrack: no drawn sound:", e));`)

// drawnSoundRack is the module.
type drawnSoundRack struct {
	numbers map[string]*float32
	choices map[string]string

	ctx, node   js.Value // while it plays
	ready, told js.Func
	at, run     float64 // where it last said it was, and when
	when        float64
	movedAt     float64 // when it last was moved to the beat
	set         drawnsound.Settings

	take, pen  js.Value // the canvas that a picture is read from
	wide, high int
	score      *drawnsound.Score
	ink        drawnsound.Ink
	of         webcamShown
	lit        bool // of is of a picture, not of the test picture
	readAt     float64
	halved     bool // score is of half the size, as of a picture that moves
}

var drawnSounds = func() drawnSoundRack {
	out := drawnSoundRack{numbers: map[string]*float32{}, choices: map[string]string{}}
	for d := range moduleDrawnSound.Controls {
		if d.IsSelect {
			out.choices[d.ID] = d.SelectDef
			continue
		}
		v := float32(d.Def)
		out.numbers[d.ID] = &v
	}
	return out
}()

// page is what the module does.
func (s *drawnSoundRack) page() modulePage {
	out := modulePage{turned: map[string]func(float64){}, picked: map[string]func(string){}, frame: s.frame}
	for d := range moduleDrawnSound.Controls {
		if !d.IsSelect {
			out.turned[d.ID] = func(v float64) { *s.numbers[d.ID] = float32(v) }
			continue
		}
		out.picked[d.ID] = func(to string) {
			was := s.on()
			if s.choices[d.ID] = to; s.on() != was {
				modMxDestsFollow()
			}
			s.frame()
		}
	}
	return out
}

func (s *drawnSoundRack) on() bool { return DrawnSoundPlays(s.choices[DrawnSoundPlay]) }

// place is the place in the picture that is played, 0 to 1.
func (s *drawnSoundRack) place() (at float64, on bool) { return s.at, s.on() && s.node.Truthy() }

// frame has the player be as the module is, and follow the picture and the clock.
func (s *drawnSoundRack) frame() {
	if !s.on() {
		s.end()
		return
	}
	if !s.ctx.Truthy() {
		s.begin()
	}
	if !s.node.Truthy() {
		return
	}
	over := maps.Collect(drawnSoundRouting.routed)
	number := func(id string) float64 {
		if v, ok := over[id]; ok {
			return float64(v)
		}
		return offRound(float64(*s.numbers[id]))
	}
	choice := func(id string) string { return s.choices[id] }
	c := tm.clockNow(s.when)
	if set := DrawnSoundSettings(number, choice, c); set != s.set {
		s.set = set
		s.send(map[string]any{"set": map[string]any{
			"Motion": set.Motion, "Seconds": set.Seconds, "Position": set.Position,
			"Low": set.Low, "High": set.High, "Hertz": set.Hertz, "Level": set.Level,
		}})
	}
	// What it says for a while after it was moved is from before.
	if to, move := DrawnSoundOnBeat(s.choices[DrawnSoundPlay], s.set.Seconds, s.run, c); move && s.when > s.movedAt+0.1 {
		s.movedAt = s.ctx.Get("currentTime").Float()
		s.send(map[string]any{"by": to - s.run})
	}
	s.read(DrawnSoundInk(number, choice))
}

func (s *drawnSoundRack) send(m map[string]any) { s.node.Get("port").Call("postMessage", m) }

// begin makes the player on the page's sound.
func (s *drawnSoundRack) begin() {
	ctx := acquireAudioCtx("drawnsound")
	if !ctx.Truthy() {
		return
	}
	mixEnsure(ctx)
	s.ctx, s.when, s.movedAt = ctx, 0, 0
	if !s.told.Truthy() {
		s.told, s.ready = js.FuncOf(s.hear), js.FuncOf(s.join) // for as long as the page is open
	}
	drawnSoundNode(ctx, "\"use strict\";\n"+drawnsound.Script+drawnSoundCore, drawnSoundWorklet, s.told, s.ready)
}

// hear takes where the player says it is.
func (s *drawnSoundRack) hear(_ js.Value, args []js.Value) any {
	m := args[0]
	s.at, s.run, s.when = m.Get("at").Float(), m.Get("run").Float(), m.Get("when").Float()
	return nil
}

// join puts the player on the column.
func (s *drawnSoundRack) join(_ js.Value, args []js.Value) any {
	if !s.ctx.Truthy() || s.node.Truthy() { // off again by now
		drawnSoundEnd(args[0], 0)
		return nil
	}
	s.node, s.set, s.score = args[0], drawnsound.Settings{}, nil
	s.node.Call("connect", mixIn("fx"))
	return nil
}

// end has the player fade, and lets go of it.
func (s *drawnSoundRack) end() {
	if !s.ctx.Truthy() {
		return
	}
	if s.node.Truthy() {
		s.send(map[string]any{"set": map[string]any{"Motion": drawnsound.MotionOff}})
		drawnSoundEnd(s.node, 1000*drawnSoundFade)
	}
	s.ctx, s.node, s.score = js.Undefined(), js.Undefined(), nil
	var faded js.Func
	faded = js.FuncOf(func(js.Value, []js.Value) any {
		faded.Release()
		if !s.ctx.Truthy() {
			releaseAudioCtx("drawnsound")
		}
		return nil
	})
	js.Global().Call("setTimeout", faded, 1000*drawnSoundFade)
}

// drawnSoundFade is how long the player is let sound after it is off, in seconds.
const drawnSoundFade = 0.2

var drawnSoundEnd = videoJS("node, ms", `setTimeout(() => { node.port.postMessage({ end: true }); node.disconnect(); }, ms);`)

// read has the player go over to the picture on now, if it is another or is heard
// otherwise.
func (s *drawnSoundRack) read(ink drawnsound.Ink) {
	if s.score != nil && frameNowMs-s.readAt < 1000*DrawnSoundEvery {
		return
	}
	w, h := cam.size()
	lit := w > 0 && h > 0
	var shown webcamShown
	if lit {
		shown = cam.shown()
	}
	another := s.score == nil || !lit || !s.lit || !shown.stands(&s.of, s.readAt) || s.halved && !s.moves()
	if !another && ink == s.ink {
		return
	}
	if another {
		s.score = s.scoreNow(w, h, lit)
	}
	s.of, s.lit, s.ink, s.readAt = shown, lit, ink, frameNowMs
	heard := s.score.Heard(ink)
	s.send(map[string]any{"heard": map[string]any{
		"Wide": heard.Wide, "High": heard.High, "Levels": glctx.SliceToTypedArray(heard.Levels), "Loud": glctx.SliceToTypedArray(heard.Loud),
	}})
}

// scoreNow is the score of the picture, w by h, or of the test picture.
func (s *drawnSoundRack) scoreNow(w, h int, lit bool) *drawnsound.Score {
	if lit {
		k := min(1, drawnSoundReadWide/float64(w), drawnSoundReadHigh/float64(h))
		if s.halved = s.score != nil && s.lit && s.moves(); s.halved {
			k = min(1, drawnSoundReadWide/2/float64(w), drawnSoundReadHigh/2/float64(h))
		}
		wide, high := max(int(k*float64(w)), 1), max(int(k*float64(h)), 1)
		if !s.take.Truthy() {
			s.take = dom.Doc.Call("createElement", "canvas")
			s.pen = s.take.Call("getContext", "2d", map[string]any{"willReadFrequently": true})
		}
		if wide != s.wide || high != s.high {
			s.wide, s.high = wide, high
			s.take.Set("width", wide)
			s.take.Set("height", high)
		}
		if pix := slowScanRead(s.pen, pictures.of(&cam), w, h, wide, high); pix.Truthy() {
			got := make([]byte, 4*wide*high)
			js.CopyBytesToGo(got, pix)
			return drawnsound.ScoreOf(got, wide, high)
		}
		s.take, s.wide = js.Undefined(), 0 // it may not be read again
	}
	f := cam.testPicture()
	return drawnsound.ScoreOf(f.Pix, f.W, f.H)
}

// The most that is read of a picture, and half as much each way of one that moves.
const drawnSoundReadWide, drawnSoundReadHigh = 640, 480

// moves reports whether the picture has only just been another too.
func (s *drawnSoundRack) moves() bool { return frameNowMs-s.readAt < 3000*DrawnSoundEvery }
