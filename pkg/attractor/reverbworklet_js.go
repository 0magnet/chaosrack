//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// reverbWorklet is keysynth's reverb, a sample at a time as the native rack
// runs it. A convolver sounds the same, but its transforms land together and
// take the audio thread's time in bursts.
const reverbWorklet = `class ChaosrackReverb extends AudioWorkletProcessor {
	constructor(options) {
		super();
		this.o = options.processorOptions;
		this.sides = [this.side()];
		this.still = 0; this.ended = false;
		this.port.onmessage = () => { this.ended = true; };
		this.port.postMessage(0);
	}
	side() {
		const line = (n) => ({ buf: new Float64Array(n), at: 0, low: 0 });
		return { combs: this.o.combs.map(line), passes: this.o.passes.map(line) };
	}
	copied(s) {
		const line = (l) => ({ buf: l.buf.slice(), at: l.at, low: l.low });
		return { combs: s.combs.map(line), passes: s.passes.map(line) };
	}
	// run puts x, or silence, through side s into y, and is the most it held.
	run(s, x, y) {
		const { fed, damp, gain } = this.o, n = y.length;
		y.fill(0);
		for (let k = 0; k < s.combs.length; k++) {
			const c = s.combs[k], b = c.buf, f = fed[k];
			let at = c.at, low = c.low;
			for (let i = 0; i < n; i++) {
				const v = b[at];
				low = v * (1 - damp) + low * damp;
				b[at] = (x ? x[i] : 0) + low * f;
				if (++at === b.length) at = 0;
				y[i] += v;
			}
			c.at = at; c.low = low;
		}
		for (const p of s.passes) {
			const b = p.buf;
			let at = p.at;
			for (let i = 0; i < n; i++) {
				const v = b[at];
				b[at] = y[i] + v * 0.5;
				if (++at === b.length) at = 0;
				y[i] = v - y[i];
			}
			p.at = at;
		}
		let most = 0;
		for (let i = 0; i < n; i++) { y[i] *= gain; most = Math.max(most, Math.abs(y[i])); }
		return most;
	}
	process(inputs, outputs) {
		const x = inputs[0], [l, r] = outputs[0];
		if (this.ended) return false;
		if (x.length) this.still = 0;
		else if (this.still > ` + reverbStillBlocks + `) return true; // silent, as its outputs are
		if (x.length > 1 && this.sides.length < 2) this.sides.push(this.copied(this.sides[0]));
		let most = this.run(this.sides[0], x[0], l);
		if (this.sides.length > 1) most = Math.max(most, this.run(this.sides[1], x[1] || x[0], r));
		else r.set(l);
		this.still = most < 1e-6 && !x.length ? this.still + 1 : 0;
		if (this.still > ` + reverbStillBlocks + `) this.sides = [this.side()];
		return true;
	}
}
registerProcessor('chaosrack-reverb', ChaosrackReverb);`

// reverbStillBlocks is how many silent blocks mean that nothing is left in
// the lines: more than the longest of them holds.
const reverbStillBlocks = "60"

// reverbWorkletJS makes the reverb o on ctx and calls ready with its node
// once it runs. Where there are no worklets it never does.
const reverbWorkletJS = `
	if (!ctx.audioWorklet || typeof AudioWorkletNode === "undefined") return;
	if (!ctx.chaosrackReverb) {
		const url = URL.createObjectURL(new Blob([src], { type: "application/javascript" }));
		ctx.chaosrackReverb = ctx.audioWorklet.addModule(url).finally(() => URL.revokeObjectURL(url));
	}
	ctx.chaosrackReverb.then(() => {
		const node = new AudioWorkletNode(ctx, "chaosrack-reverb", { outputChannelCount: [2], processorOptions: o });
		node.port.onmessage = () => { node.port.onmessage = null; ready(node); };
	}).catch((e) => console.warn("chaosrack: the reverb stays a convolver:", e));`

// reverbOptions is the reverb of size seconds as the worklet takes it.
func reverbOptions(rate, size float64) map[string]any {
	l := keysynth.ReverbLinesOf(rate, size)
	list := func(n int, at func(int) any) []any {
		out := make([]any, n)
		for i := range out {
			out[i] = at(i)
		}
		return out
	}
	return map[string]any{
		"combs":  list(len(l.Combs), func(i int) any { return l.Combs[i] }),
		"fed":    list(len(l.Fed), func(i int) any { return l.Fed[i] }),
		"passes": list(len(l.Passes), func(i int) any { return l.Passes[i] }),
		"damp":   l.Damp, "gain": l.Gain,
	}
}

// reverbHandOver has the worklet take over from the convolver, which plays
// from the first note, and rings on with what it was sent until then.
func (r *synthRoom) reverbHandOver(ctx js.Value) {
	convolver, out := r.verb, r.verbOut
	var ready js.Func
	ready = js.FuncOf(func(_ js.Value, args []js.Value) any {
		ready.Release()
		node := args[0]
		if !r.verb.Equal(convolver) {
			node.Get("port").Call("postMessage", 0)
			return nil
		}
		node.Call("connect", out)
		if r.verbing {
			r.verbFed.Call("connect", node)
			r.verbFed.Call("disconnect", convolver)
		}
		r.verb = node
		return nil
	})
	js.Global().Get("Function").New("ctx", "src", "o", "ready", reverbWorkletJS).
		Invoke(ctx, reverbWorklet, reverbOptions(ctx.Get("sampleRate").Float(), r.size), ready)
}
