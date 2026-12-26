//go:build js && wasm && !canvasonly

package audiosrc

import (
	"strconv"
	"syscall/js"
)

// LimiterWorklet is Limiter as an AudioWorkletProcessor, chaosrack-limiter.
var LimiterWorklet = `class ChaosrackLimiter extends AudioWorkletProcessor {
	constructor() {
		super();
		this.peak = 0; this.left = 0;
		this.hold = Math.trunc(` + limiterNumber(limiterHold) + ` * sampleRate);
		this.fall = Math.exp(-1 / (` + limiterNumber(limiterFall) + ` * sampleRate));
	}
	process(inputs, outputs) {
		const top = ` + limiterNumber(LimiterTop) + `, inp = inputs[0], [ol, or] = outputs[0];
		if (!inp.length) return true;
		const il = inp[0], ir = inp.length > 1 ? inp[1] : il;
		for (let i = 0; i < il.length; i++) {
			const x = Math.max(Math.abs(il[i]), Math.abs(ir[i]));
			if (!(x <= ` + limiterNumber(limiterInputMost) + `)) { ol[i] = or[i] = 0; continue; }
			if (x >= this.peak) { this.peak = x; this.left = this.hold; }
			else if (this.left > 0) this.left--;
			else if ((this.peak *= this.fall) < ` + limiterNumber(limiterQuiet) + `) this.peak = 0;
			const g = this.peak > top ? top / this.peak : 1;
			ol[i] = il[i] * g; or[i] = ir[i] * g;
		}
		return true;
	}
}
registerProcessor('chaosrack-limiter', ChaosrackLimiter);`

func limiterNumber(v float64) string { return strconv.FormatFloat(v, 'g', -1, 64) }

// limiterJoinJS puts the limiter in out's place before the destination once
// the browser has it. Where it has no worklets, as on a page that is not
// secure, the sound goes on straight to the speakers.
const limiterJoinJS = `
	if (!ctx.audioWorklet || typeof AudioWorkletNode === "undefined") return;
	const url = URL.createObjectURL(new Blob([src], { type: "application/javascript" }));
	ctx.audioWorklet.addModule(url).then(() => {
		const node = new AudioWorkletNode(ctx, "chaosrack-limiter", {
			numberOfInputs: 1, numberOfOutputs: 1, outputChannelCount: [2], channelCount: 2, channelCountMode: "explicit" });
		node.onprocessorerror = () => { from.disconnect(node); from.connect(out); };
		node.connect(out);
		from.connect(node);
		from.disconnect(out);
	}).catch((e) => console.warn("chaosrack: no limiter:", e)).finally(() => URL.revokeObjectURL(url));`

// LimiterJoin has the limiter between from and out, two nodes of ctx that are
// connected.
func LimiterJoin(ctx, from, out js.Value) {
	js.Global().Get("Function").New("ctx", "from", "out", "src", limiterJoinJS).Invoke(ctx, from, out, LimiterWorklet)
}
