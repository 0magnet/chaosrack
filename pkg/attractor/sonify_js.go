//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/audiosrc"
	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/glctx"
)

// Model Out — the model as a signal generator, which is what it is: an
// attractor is a system of equations whose state x, y and z moves through
// time, and those three ARE its signals, the outputs an analog computer
// solving the same equations would have on three jacks. Model Out runs the
// equations at audio rate and puts the three on the rack's channels as MODEL
// X, Y and Z (rackbus_js.go), to be patched, heard, drawn on any scope and
// analyzed like any other source.
//
// The integrator is the model's own: the vector field the renderer draws
// (dynamics.FlowFor4, 4D equation modes included), its parameters live, its
// step the model's dt. So what plays is what the model is doing — chaos
// chirps and whooshes, a periodic window locks into a steady tone, a turned
// parameter is heard as the bifurcation it is. SPD is how fast the model
// runs: integrator steps per sample, in semitones, 0 being one step a sample
// and every 12 up twice as fast; the pitch is the system's own and SPD moves
// it in exact intervals. LVL is the output level.
//
// A model with a trail but no vector field (a parametric curve) is played
// by scanning its drawn trail, once round at 440 traces a second at SPD 0 —
// its shape is its waveform. A solid (polyhedra, the globe, the torus…) has no
// equations and no trail, and is played by the beam (beammode_js.go): its
// position going round the figure at SPD's speed. So is a figure while B is on.
//
// Each signal is centered and scaled to its own swing (fast attack, slow
// release), because an attractor's coordinates are arbitrary in offset and
// size: Lorenz's z lives around 25.

// modelOut is Model Out's two knobs, the bank positions modelOutParams
// declares.
var modelOut = struct{ speed, level float32 }{speed: -24, level: 60}

// modelOutParams are Model Out's controls as parameters, so the bank lays
// them out as the positions every model's controls are (rackcategory_js.go):
// shared by every model with a trajectory to play.
var modelOutParams = []paramDef{
	{"mo-spd", "spd", &modelOut.speed, -24, -48, 36, 1},
	{"mo-lvl", "lvl", &modelOut.level, 60, 0, 100, 1},
}

func init() {
	for _, p := range modelOutParams {
		quietParams[p.ID] = true // a sound, not the model: nothing to rebuild
	}
}

// modelSpeed is SPD as integrator steps per sample.
func modelSpeed() float64 { return math.Pow(2, float64(modelOut.speed)/12) }

// modelVoice is one running copy of the model as a signal: its integrator
// and how each output is scaled. Three play the one model, each with its own
// time, as the generators have their speaker copy and their analysis copy:
// the speakers', the rack signal's, and the scopes'.
type modelVoice struct {
	mode           string              // the model it was seeded for
	x, y, z, w     float64             // the state
	px, py, pz     float64             // the state a step ago, to interpolate between
	acc            float64             // fractional steps owed
	phase          float64             // scan: where along the trail, 0..1
	bw             beamWalker          // the beam: where on the figure (beammode_js.go)
	scale          audiosrc.ModelScale // each output centered and scaled to its swing
	hold           dynamics.HoldRun    // its place on the loop of a held flow
	pair           CoupledVoice        // the Coupled Pair's
	scr            [3][]float32
	renderedAt, rn float64 // the frame and length a window was last made for
	splice         ModelOutSplice
}

// render fills out[c][:n] with n samples of x, y and z at sample rate sr: the
// model of the Grid's cell in FOCUS, as it is set there, or the rack's.
func (v *modelVoice) render(out *[3][]float32, n int, sr float64) {
	c := &grid.hand.cells
	i, of := c.Cell(), run.selectedMode
	if grid.n() > 1 && i >= 0 && (c.Apart(i, of) || c.Figure(of, i)) {
		undo := grid.cellFigureApply(run.selectedMode, i)
		defer undo()
		of = GridCellName(i) + " " + c.Model(i, of)
	}
	v.play(out, n, sr, grid.modelHeard(), of)
	v.splice.Join(of, out, n, sr)
}

// play is render for mode, playing of.
func (v *modelVoice) play(out *[3][]float32, n int, sr float64, mode, of string) {
	for c := range out {
		if cap(out[c]) < n {
			out[c] = make([]float32, n)
		}
		out[c] = out[c][:n]
	}
	if mode == modelCoupledPair.Key {
		coupledVoiceRender(&v.pair, out, n, sr)
		return
	}
	if mode != run.selectedMode && !GridPathed(mode) {
		v.stageOut(out, n, sr, mode)
		return
	}
	if c, own := figureCycle(mode); own {
		v.phase = CyclePlay(out, c, v.phase, modelSpeed(), float64(modelOut.level)/100, sr)
		return
	}
	if beamSounds(mode) {
		v.beamOut(out, n, sr)
		return
	}
	if !isAttractorMode(mode) {
		for c := range out {
			clear(out[c])
		}
		return
	}
	sys, flow := dynamics.FlowSteered4(mode, &v.hold)
	if flow {
		v.flow(out, n, sys, mode, of)
	} else if !v.scan(out, n, sr) {
		for c := range out {
			clear(out[c])
		}
		return
	}
	v.scale.Scale(out, n, float64(modelOut.level)/100, sr)
}

// flow integrates the model's own equations, SPD steps a sample.
func (v *modelVoice) flow(out *[3][]float32, n int, sys dynamics.FlowSys4, mode, of string) {
	reseed := func() {
		ic := dynamics.InitCondFor(mode)
		v.x, v.y, v.z = float64(ic[0]), float64(ic[1]), float64(ic[2])
		if v.x == 0 && v.y == 0 && v.z == 0 {
			v.x = 0.1 // don't strand at a fixed point
		}
		v.w = sys.W()
		v.px, v.py, v.pz = v.x, v.y, v.z
		v.acc = 0
		v.scale.Reset() // an escaped orbit's swing is not the new one's
	}
	if v.mode != of {
		v.mode = of
		reseed()
		v.scale.Reset()
	}
	signals, mapped := dynamics.SignalsFor(mode)
	dt := sys.Dt()
	rate := modelSpeed()
	const lim = 1e5
	for i := range n {
		v.acc += rate
		for v.acc >= 1 {
			v.acc--
			v.px, v.py, v.pz = v.x, v.y, v.z
			if sys.Steer != nil {
				s := sys.StepAt([4]float64{v.x, v.y, v.z, v.w}, 0, dt)
				v.x, v.y, v.z, v.w = s[0], s[1], s[2], s[3]
			} else {
				dx, dy, dz, dw := sys.F(v.x, v.y, v.z, v.w)
				v.x += dt * dx
				v.y += dt * dy
				v.z += dt * dz
				v.w = sys.Rounded(v.w + dt*dw)
			}
			if !(math.Abs(v.x) < lim && math.Abs(v.y) < lim && math.Abs(v.z) < lim && math.Abs(v.w) < lim) {
				reseed()
			}
		}
		t := v.acc // between the previous state and this one
		x, y, z := v.px+(v.x-v.px)*t, v.py+(v.y-v.py)*t, v.pz+(v.z-v.pz)*t
		if mapped {
			s := signals(x, y, z)
			x, y, z = s[0], s[1], s[2]
		}
		out[0][i], out[1][i], out[2][i] = float32(x), float32(y), float32(z)
	}
}

// scan plays the drawn trail as one period of a waveform, for a model with
// no equations to run. False when there is no trail.
func (v *modelVoice) scan(out *[3][]float32, n int, sr float64) bool {
	return v.scanTrail(out, n, sr, sim.vertBuf, sim.steps)
}

// scanTrail is scan of the steps points in verts, x, y, z and age each.
func (v *modelVoice) scanTrail(out *[3][]float32, n int, sr float64, verts []float32, steps int) bool {
	if steps < 2 || len(verts) < steps*4 || sr <= 0 {
		return false
	}
	inc := 440 * modelSpeed() / sr
	for i := range n {
		v.phase += inc
		v.phase -= math.Floor(v.phase)
		f := v.phase * float64(steps-1)
		j := int(f)
		t := float32(f - float64(j))
		a, b := j*4, min(j+1, steps-1)*4
		for c := range 3 {
			out[c][i] = verts[a+c]*(1-t) + verts[b+c]*t
		}
	}
	return true
}

// beamOut plays the beam: where it is, sample by sample, going round the
// figure at SPD's speed, so the period is the circuit and a longer figure
// is a lower note. On a fixed scale at LVL and not ranged per channel as the
// equations are: X against Y has to keep the figure's proportions, or a
// scope fed the two would draw a different shape.
func (v *modelVoice) beamOut(out *[3][]float32, n int, sr float64) {
	v.beamRound(out, n, sr, &beam.path, beamFrameNow())
}

// beamRound is beamOut of path p, measured in frame f.
func (v *modelVoice) beamRound(out *[3][]float32, n int, sr float64, p *beamPath, f beamFrame) {
	ends := p.measured(f)
	step := beamSpeed() / sr
	g := float64(modelOut.level) / 100
	for i := range n {
		v.bw.advance(ends, step)
		at := v.bw.at(p, f)
		for c := range out {
			out[c][i] = float32(math.Max(-1, math.Min(1, at[c]*g)))
		}
	}
}

// The three copies of the model: the speakers', the rack signal's, and the
// scopes'.
var modelHeard, modelRack, modelShown modelVoice

// busModel is the bus's model (audiosrc.Bus.Model): the next stretch of the
// rack signal's copy, or for a display the scopes' copy, run on by as much as
// it is asked for, once a frame however many scopes look.
func busModel(dst *[3][]float32, n int, advance bool) {
	sr := float64(aud.rackBus().SampleRate())
	if advance {
		modelRack.render(dst, n, sr)
		return
	}
	v := &modelShown
	if v.renderedAt != frameNowMs || v.rn != float64(n) {
		v.renderedAt, v.rn = frameNowMs, float64(n)
		v.render(&v.scr, n, sr)
	}
	for c := range dst {
		copy(dst[c], v.scr[c])
	}
}

// sonifier is Model Out's speaker path: the speakers' copy of the model, its
// three outputs into the Mixer's MODEL X, Y and Z, which put them on the
// speakers their pins say. An AudioWorklet plays it from a queue the page
// keeps modelOutLead seconds ahead of the audio clock. A ScriptProcessor,
// the path for a browser with no worklet, is filled on the page's thread,
// and when a frame holds that thread past its buffer Chrome plays the
// buffer's old contents, 4096 samples back, heard as a snap.
type sonifier struct {
	// plays is what it plays and where, given at its start.
	plays   sonifierPlays
	node    js.Value
	split   js.Value
	fn      js.Func
	active  bool
	worklet bool
	starts  int     // counts the starts, so a worklet loaded after a stop is not used
	sent    float64 // the audio clock's frame the queue reaches, below zero before the first
	pumped  float64 // when the page last filled the queue, in ms
	gapMS   float64 // the longest the page went without filling it lately, in ms
	stats   js.Value
	scr     [3][]float32
}

// sonifierPlays is what a sonifier plays: render makes the samples, into is
// where each of the three goes, and stats the page's global that says how its
// queue does. With hold, a queue run dry stands where it was rather than
// falling silent, as a voltage must, and least is the shortest lead, in seconds.
type sonifierPlays struct {
	render func(out *[3][]float32, n int, rate float64)
	into   func(ctx js.Value, c int) js.Value
	stats  string
	hold   bool
	least  float64
}

var son sonifier

// modelOutKeysMix are the Mixer's columns for the model's x, y and z.
var modelOutKeysMix = [3]string{"mx", "my", "mz"}

// The worklet's queue: how far ahead of the audio clock it is kept, the most
// it holds before the oldest go, and the samples a post carries, which is
// also how often the worklet asks for more.
const (
	modelOutLead      = 0.05
	modelOutLeadMost  = 1.0
	modelOutQueueMost = modelOutLeadMost + 0.4
	modelOutChunk     = 512
)

// modelOutWorkletName is the registered processor's name.
const modelOutWorkletName = "chaosrack-model-out"

// modelOutWorkletSource is the processor: the posted chunks played in order
// on three channels, faded out over 64 samples when the queue runs dry and
// back in when it fills, so a late chunk is a dip and not a click; every chunk's
// worth played a message back saying how much is queued, which is what
// makes the page post more. With hold it comes in over 20 ms and then stands at
// its last sample when dry.
const modelOutWorkletSource = `
class ChaosrackModelOut extends AudioWorkletProcessor {
  constructor(opts) {
    super();
    const o = (opts && opts.processorOptions) || {};
    this.hold = !!o.hold; this.step = o.hold ? 1 / 960 : 1 / 64;
    this.most = o.most || 24000; this.every = o.every || 512;
    this.q = []; this.off = 0; this.queued = 0; this.since = 0; this.dry = 0;
    this.last = [0, 0, 0]; this.fade = 0;
    this.port.onmessage = (e) => {
      const d = e.data;
      if (d === 'clear') { this.q = []; this.off = 0; this.queued = 0; return; }
      this.q.push(d); this.queued += d.x.length;
      while (this.queued > this.most && this.q.length > 1) {
        this.queued -= this.q[0].x.length - this.off;
        this.q.shift(); this.off = 0;
      }
    };
  }
  process(inputs, outputs) {
    const out = outputs[0], n = out[0].length, step = this.step;
    for (let k = 0; k < n; k++) {
      if (this.q.length === 0) {
        if (!this.hold) this.fade = Math.max(0, this.fade - step);
        for (let c = 0; c < out.length; c++) out[c][k] = c < 3 ? this.last[c] * this.fade : 0;
        this.dry++;
        continue;
      }
      this.fade = Math.min(1, this.fade + step);
      const f = this.q[0], ch = [f.x, f.y, f.z];
      for (let c = 0; c < out.length && c < 3; c++) { this.last[c] = ch[c][this.off]; out[c][k] = this.last[c] * this.fade; }
      this.off++; this.queued--;
      if (this.off === f.x.length) { this.q.shift(); this.off = 0; }
    }
    this.since += n;
    if (this.since >= this.every) {
      this.since = 0;
      this.port.postMessage({queued: this.queued, dry: this.dry});
    }
    return true;
  }
}
registerProcessor('` + modelOutWorkletName + `', ChaosrackModelOut);
`

// modelOutModule is the worklet's module, loading or loaded, and the context
// it was added to: a context takes a processor's name only once.
var modelOutModule struct{ ctx, loaded js.Value }

// modelOutModuleOn is the promise of the worklet's module on ctx.
func modelOutModuleOn(ctx js.Value) js.Value {
	if !modelOutModule.ctx.Equal(ctx) || !modelOutModule.loaded.Truthy() {
		blob := js.Global().Get("Blob").New([]any{modelOutWorkletSource}, map[string]any{"type": "application/javascript"})
		url := js.Global().Get("URL").Call("createObjectURL", blob)
		modelOutModule.ctx, modelOutModule.loaded = ctx, ctx.Get("audioWorklet").Call("addModule", url)
	}
	return modelOutModule.loaded
}

// modelIsHeard reports whether any of the model's outputs reaches a speaker:
// pinned to one on the Mixer, on a model that has a signal.
func modelIsHeard() bool {
	if !hasModelOut(grid.modelHeard()) {
		return false
	}
	for _, k := range modelOutKeysMix {
		if mixOnSpeakers(mixSrcIndex(k)) {
			return true
		}
	}
	return false
}

// sync starts the speaker path while the model is heard and stops it when
// it is not. Called whenever a pin or the model changes.
func (so *sonifier) sync() {
	if modelIsHeard() || (feed.on || effects.ModelHeard()) && hasModelOut(grid.modelHeard()) {
		so.start(sonifierPlays{
			render: modelHeard.render, stats: "chaosrackModelOut", least: modelOutLead,
			into: func(_ js.Value, c int) js.Value { return mixIn(modelOutKeysMix[c]) },
		})
	} else {
		so.stop()
	}
}

// process is the ScriptProcessor callback (in Go, on the main thread, so
// the trail and the parameters need no synchronization).
func (so *sonifier) process(_ js.Value, args []js.Value) any {
	out := args[0].Get("outputBuffer")
	n := out.Get("length").Int()
	so.plays.render(&so.scr, n, out.Get("sampleRate").Float())
	for c := range so.scr {
		sonifyWrite(out.Call("getChannelData", c), so.scr[c])
	}
	return nil
}

// sonifyWrite copies a []float32 into a WebAudio channel-data Float32Array
// without allocating intermediate typed arrays.
func sonifyWrite(dst js.Value, src []float32) {
	u8 := js.Global().Get("Uint8Array").New(dst.Get("buffer"), dst.Get("byteOffset"), len(src)*4)
	js.CopyBytesToJS(u8, glctx.Bytes(src))
}

func (so *sonifier) start(plays sonifierPlays) {
	if so.active {
		return
	}
	ctx := mixAcquire()
	if !ctx.Truthy() {
		return
	}
	so.active, so.plays = true, plays
	so.starts++
	so.split = ctx.Call("createChannelSplitter", 3)
	for c := range 3 {
		so.split.Call("connect", plays.into(ctx, c), c)
	}
	if !ctx.Get("audioWorklet").Truthy() || !js.Global().Get("AudioWorkletNode").Truthy() {
		so.scriptStart(ctx)
		return
	}
	starts := so.starts
	var ok, fail js.Func
	settled := func() bool {
		ok.Release()
		fail.Release()
		return so.active && so.starts == starts
	}
	ok = js.FuncOf(func(js.Value, []js.Value) any {
		if settled() {
			so.workletStart(ctx)
		}
		return nil
	})
	fail = js.FuncOf(func(js.Value, []js.Value) any {
		if settled() {
			so.scriptStart(ctx)
		}
		return nil
	})
	modelOutModuleOn(ctx).Call("then", ok, fail)
}

// scriptStart plays Model Out through a ScriptProcessor.
func (so *sonifier) scriptStart(ctx js.Value) {
	so.node = ctx.Call("createScriptProcessor", 2048, 0, 3)
	so.node.Call("connect", so.split)
	so.fn = dom.FuncOf(so.process)
	so.node.Set("onaudioprocess", so.fn)
}

// workletStart plays Model Out through the worklet, its queue filled at once.
func (so *sonifier) workletStart(ctx js.Value) {
	rate := ctx.Get("sampleRate").Float()
	so.node = js.Global().Get("AudioWorkletNode").New(ctx, modelOutWorkletName, map[string]any{
		"numberOfInputs":     0,
		"numberOfOutputs":    1,
		"outputChannelCount": []any{3},
		"processorOptions":   map[string]any{"most": int(modelOutQueueMost * rate), "every": modelOutChunk, "hold": so.plays.hold},
	})
	so.node.Call("connect", so.split)
	so.worklet, so.sent, so.pumped, so.gapMS = true, -1, 0, 0
	so.stats = js.Global().Get("Object").New()
	js.Global().Set(so.plays.stats, so.stats)
	so.fn = dom.FuncOf(func(_ js.Value, args []js.Value) any {
		d := args[0].Get("data")
		so.stats.Set("queued", d.Get("queued"))
		so.stats.Set("dry", d.Get("dry"))
		so.pump()
		return nil
	})
	so.node.Get("port").Set("onmessage", so.fn)
	so.pump()
}

// pump posts the worklet the samples that keep its queue modelOutLead
// seconds ahead of the audio clock. What a stall left unplayed is gone: the
// queue starts again at the clock, and the model carries on from where it
// was, with no step.
func (so *sonifier) pump() {
	if !so.worklet || !so.node.Truthy() {
		return
	}
	ctx := so.node.Get("context")
	rate := ctx.Get("sampleRate").Float()
	now := ctx.Get("currentTime").Float() * rate
	so.sent = max(so.sent, now)
	port := so.node.Get("port")
	lead := so.lead()
	for so.sent < now+lead*rate {
		so.plays.render(&so.scr, modelOutChunk, rate)
		msg := js.Global().Get("Object").New()
		bufs := make([]any, 0, 3)
		for c, k := range []string{"x", "y", "z"} {
			a := js.Global().Get("Float32Array").New(modelOutChunk)
			sonifyWrite(a, so.scr[c])
			msg.Set(k, a)
			bufs = append(bufs, a.Get("buffer"))
		}
		port.Call("postMessage", msg, bufs)
		so.sent += modelOutChunk
	}
	so.stats.Set("sent", so.sent)
	so.stats.Set("lead", lead)
}

func (so *sonifier) stop() {
	if !so.active {
		return
	}
	if so.node.Truthy() {
		if so.worklet {
			so.node.Get("port").Set("onmessage", js.Null())
			so.node.Get("port").Call("postMessage", "clear")
		} else {
			so.node.Set("onaudioprocess", js.Null())
		}
		so.node.Call("disconnect")
	}
	so.split.Call("disconnect")
	so.node, so.split = js.Undefined(), js.Undefined()
	if so.fn.Truthy() {
		so.fn.Release()
		so.fn = js.Func{}
	}
	so.active, so.worklet = false, false
	mixRelease()
}

// sonifyFreqFromSlider maps a semitone slider (A0-anchored, the generators')
// to hertz.
func sonifyFreqFromSlider(v float64) float64 { return FreqFromKnob(v) }

// sonifySliderFromFreq is the inverse, for typed LED entry.
func sonifySliderFromFreq(hz float64) float64 {
	if hz <= 0 {
		return genKnobLo
	}
	v := knobFromFreq(hz)
	if v < genKnobLo {
		v = genKnobLo
	} else if v > float64(genSemitones) {
		v = float64(genSemitones)
	}
	// keep sub-semitone precision from typed Hz
	return math.Round(v*100) / 100
}

// modelOutKeys are the link keys of modelOutParams, in order.
var modelOutKeys = []string{"ov", "ol"}

// applyModelOutKey sets the Model Out knob a link key names, and reports
// whether it named one.
func applyModelOutKey(key, val string) bool {
	for i, k := range modelOutKeys {
		if k != key {
			continue
		}
		if el := dom.Doc.Call("getElementById", modelOutParams[i].ID); el.Truthy() {
			el.Set("value", val)
			dom.Fire(el, "input")
		}
		return true
	}
	return false
}

// lead is how far ahead of the audio clock the queue is kept: modelOutLead,
// or more when the page has lately gone longer than that without filling
// it. The page fills it on its own thread, and a frame of 250 ms emptied a
// 0.2 s queue, heard as regular gaps. The longest gap counts down 50 ms a
// second, so the lead comes back once the frames are light.
func (so *sonifier) lead() float64 {
	now := perfNowMS()
	if so.pumped > 0 {
		so.gapMS = max(now-so.pumped, so.gapMS-0.05*(now-so.pumped))
	}
	so.pumped = now
	return min(max(so.plays.least, 1.5*so.gapMS/1000+0.02), modelOutLeadMost)
}

// measuresAdd adds modelout/lead_ms, how far the queue reaches past the
// audio clock now: what Model Out trails the model by, before the
// context's own output latency.
func (so *sonifier) measuresAdd(out map[string]float64) {
	if !so.worklet || !so.node.Truthy() || so.sent < 0 {
		return
	}
	ctx := so.node.Get("context")
	rate := ctx.Get("sampleRate").Float()
	out["modelout/lead_ms"] = max(0, so.sent-ctx.Get("currentTime").Float()*rate) / rate * 1000
}
