//go:build js && wasm && !canvasonly

package attractor

import (
	"strconv"
	"syscall/js"
)

// keysInsertKind is one kind of thing an instrument's sound can go through in
// the audio thread: the JavaScript class core that does it, with run(inL, inR,
// outL, outR) and to, what the knobs say, and what one is made with. With
// channels the sound is the first two of that many, and run is given them all.
type keysInsertKind struct {
	name, core string
	channels   int
	options    func(rate float64) map[string]any

	// loaded is the promise of the kind's worklet on ctx, which takes a name
	// only once.
	ctx, loaded js.Value
}

// worklet is the processor. It says when it first runs, and passes its input
// on until the knobs' values come. Sent 0 it ends.
func (k *keysInsertKind) worklet() string {
	return "const Core = " + k.core + `
registerProcessor('` + k.name + `', class extends AudioWorkletProcessor {
  constructor(opts) {
    super();
    this.core = new Core(opts.processorOptions);
    this.silence = new Float32Array(128); this.told = false;
    this.port.onmessage = (e) => { if (e.data === 0) this.over = true; else this.core.to = e.data; };
  }
  process(inputs, outputs) {
    const x = inputs[0], y = outputs[0], n = y[0].length;
    if (this.silence.length !== n) this.silence = new Float32Array(n);
    this.core.run(x[0] || this.silence, x[1] || x[0] || this.silence, y[0], y[1], x);
    if (!this.told) { this.told = true; this.port.postMessage(1); }
    return !this.over;
  }
});
`
}

// script is the same on the page's thread, for a page with no worklet, which
// is one not on https or this machine.
func (k *keysInsertKind) script() string {
	return "const Core = " + k.core + `
const node = ctx.createScriptProcessor(1024, ` + strconv.Itoa(k.inputs()) + `, 2), core = new Core(o);
node.onaudioprocess = (e) => {
  const x = Array.from({ length: e.inputBuffer.numberOfChannels }, (_, c) => e.inputBuffer.getChannelData(c)), y = e.outputBuffer;
  core.run(x[0], x[1], y.getChannelData(0), y.getChannelData(1), x);
};
node.port = { postMessage(p) { if (p === 0) node.onaudioprocess = null; else core.to = p; } };
return node;
`
}

// inputs is how many channels the node takes.
func (k *keysInsertKind) inputs() int { return max(k.channels, 2) }

// keysInsert is one of a kind in an instrument's way: the sound goes straight
// on, and once a knob of it has been up, through it.
type keysInsert struct {
	kind                *keysInsertKind
	used                func() bool // whether a knob is up
	targets             func(rate float64) map[string]any
	in, direct, through js.Value
	node                js.Value
	asked               bool
	alone               bool // the sound is heard through it or not at all
	over                bool // ended
	// beside puts what the core hears beside the sound into merger, from its
	// third input on, and answers how it is taken out again.
	beside func(merger js.Value) (leave func())
	leave  func()
}

// connect makes the way from in, which it answers, to to.
func (s *keysInsert) connect(ctx, to js.Value) js.Value {
	s.in, s.direct, s.through = ctx.Call("createGain"), ctx.Call("createGain"), ctx.Call("createGain")
	s.through.Get("gain").Set("value", 0)
	if s.beside != nil {
		s.in.Set("channelCount", 2) // so that there is a right to split off
		s.in.Set("channelCountMode", "explicit")
	}
	s.in.Call("connect", s.direct)
	if !s.alone {
		s.direct.Call("connect", to)
	}
	s.through.Call("connect", to)
	s.update()
	return s.in
}

// update gives the node the knobs' values, and makes it the first time one is
// up.
func (s *keysInsert) update() {
	if !s.in.Truthy() {
		return
	}
	ctx := s.in.Get("context")
	rate := ctx.Get("sampleRate").Float()
	if s.node.Truthy() {
		s.node.Get("port").Call("postMessage", s.targets(rate))
		return
	}
	if s.asked || !s.used() {
		return
	}
	s.asked = true
	k := s.kind
	if !ctx.Get("audioWorklet").Truthy() || !js.Global().Get("AudioWorkletNode").Truthy() {
		s.scriptStart(ctx, rate)
		return
	}
	if !k.ctx.Equal(ctx) {
		blob := js.Global().Get("Blob").New([]any{k.worklet()}, map[string]any{"type": "application/javascript"})
		url := js.Global().Get("URL").Call("createObjectURL", blob)
		k.ctx, k.loaded = ctx, ctx.Get("audioWorklet").Call("addModule", url)
	}
	var ok, fail js.Func
	settled := func(start func(ctx js.Value, rate float64)) js.Func {
		return js.FuncOf(func(js.Value, []js.Value) any {
			ok.Release()
			fail.Release()
			start(ctx, rate)
			return nil
		})
	}
	ok, fail = settled(s.workletStart), settled(s.scriptStart)
	k.loaded.Call("then", ok, fail)
}

// end lets go of the insert, for a way that is no longer used.
func (s *keysInsert) end() {
	s.over = true
	if s.node.Truthy() {
		s.node.Get("port").Call("postMessage", 0)
		s.node.Call("disconnect")
	}
	if s.leave != nil {
		s.leave()
		s.leave = nil
	}
	if s.in.Truthy() {
		s.in.Call("disconnect")
	}
	s.in, s.node = js.Undefined(), js.Undefined()
}

// join has the sound go into node, with what is beside it.
func (s *keysInsert) join(ctx, node js.Value) {
	if s.beside == nil {
		s.in.Call("connect", node)
		return
	}
	sides := ctx.Call("createChannelSplitter", 2)
	merger := ctx.Call("createChannelMerger", s.kind.inputs())
	s.in.Call("connect", sides)
	sides.Call("connect", merger, 0, 0)
	sides.Call("connect", merger, 1, 1)
	s.leave = s.beside(merger)
	merger.Call("connect", node)
}

// workletStart puts the worklet beside the way straight on, and has the
// sound go through it once it runs.
func (s *keysInsert) workletStart(ctx js.Value, rate float64) {
	if s.over {
		return
	}
	node := js.Global().Get("AudioWorkletNode").New(ctx, s.kind.name, map[string]any{
		"numberOfInputs": 1, "numberOfOutputs": 1, "outputChannelCount": []any{2},
		"channelCount": s.kind.inputs(), "channelCountMode": "explicit", "processorOptions": s.kind.options(rate),
	})
	if s.kind.channels > 0 {
		node.Set("channelInterpretation", "discrete")
	}
	var ready js.Func
	ready = js.FuncOf(func(js.Value, []js.Value) any {
		ready.Release()
		node.Get("port").Set("onmessage", js.Null())
		s.goThrough(ctx, node)
		return nil
	})
	node.Get("port").Set("onmessage", ready)
	s.join(ctx, node)
	node.Call("connect", s.through)
}

// scriptStart is workletStart on the page's thread.
func (s *keysInsert) scriptStart(ctx js.Value, rate float64) {
	if s.over {
		return
	}
	node := js.Global().Get("Function").New("ctx", "o", s.kind.script()).Invoke(ctx, s.kind.options(rate))
	s.join(ctx, node)
	node.Call("connect", s.through)
	s.goThrough(ctx, node)
}

// keysInsertCross is how long the sound takes to change ways, in seconds.
// The two are the same sample for sample then, the amounts still being 0.
const keysInsertCross = 0.01

// goThrough has the sound go through node, now running, and node follow the
// knobs once it does: before, the two ways would differ as they change over.
func (s *keysInsert) goThrough(ctx, node js.Value) {
	ended := func() bool {
		if s.over {
			node.Get("port").Call("postMessage", 0)
			node.Call("disconnect")
		}
		return s.over
	}
	if ended() {
		return
	}
	t := ctx.Get("currentTime").Float() + keysInsertCross
	for _, w := range []struct {
		way      js.Value
		from, to float64
	}{{s.direct, 1, 0}, {s.through, 0, 1}} {
		g := w.way.Get("gain")
		g.Call("setValueAtTime", w.from, t)
		g.Call("linearRampToValueAtTime", w.to, t+keysInsertCross)
	}
	var follow js.Func
	follow = js.FuncOf(func(js.Value, []js.Value) any {
		follow.Release()
		if !ended() {
			s.node = node
			s.update()
		}
		return nil
	})
	js.Global().Call("setTimeout", follow, 3000*keysInsertCross)
}
