//go:build js && wasm && !canvasonly

package attractor

import "github.com/0magnet/chaosrack/pkg/keysynth"

// wobbulatorCore is FVFProcessor.Process, on left and right.
const wobbulatorCore = `class {
  constructor(o) {
    Object.assign(this, o); // rate, glide, floor, ceil
    this.to = null; this.amount = 0;
    this.sides = [0, 1].map(() => ({ last: false, since: 0, f: 0, phase: 0, sub: 0 }));
  }
  run(inL, inR, outL, outR) {
    const t = this.to;
    if (!t || (t.off && this.amount === 0)) { outL.set(inL); outR.set(inR); return; }
    const from = this.amount;
    this.side(this.sides[0], from, inL, outL);
    this.amount = this.side(this.sides[1], from, inR, outR);
  }
  side(s, amount, x, y) {
    const t = this.to, to = t.off ? 0 : t.mix, duty = Math.min(Math.max(t.duty, 0.001), 0.5);
    for (let i = 0; i < y.length; i++) {
      amount += (to - amount) * this.glide;
      if (Math.abs(to - amount) < 1e-6) amount = to;
      const v = x[i], pos = v >= 0;
      s.since++;
      if (pos && !s.last && s.since > 1) {
        const f = this.rate / s.since;
        if (f >= this.floor && f <= this.ceil) s.f += t.glide * (f - s.f);
        s.since = 0;
      }
      s.last = pos;
      const hz = Math.min(Math.max(t.gain * s.f + t.offset, t.fMin), t.fMax);
      s.phase += hz / this.rate; s.phase -= Math.floor(s.phase);
      s.sub += hz / 2 / this.rate; s.sub -= Math.floor(s.sub);
      const high = t.wave === 1 ? s.phase < duty : t.wave === 2 ? s.sub < 0.5 : s.phase < 0.5;
      const wet = high ? v : t.mod === 1 ? 0 : -v;
      y[i] = v + amount * (wet - v);
    }
    return amount;
  }
}`

var wobbulatorKind = keysInsertKind{name: "chaosrack-wobbulator", core: wobbulatorCore, options: wobbulatorOptions}

// wobbulatorOptions is what the core is made with at rate samples a second.
func wobbulatorOptions(rate float64) map[string]any {
	return map[string]any{"rate": rate, "glide": keysynth.LevelGlideShare(rate, keysynth.LevelGlideSeconds),
		"floor": fvfPitchFloor, "ceil": fvfPitchCeil}
}

// targets is the knobs as the core takes them.
func (w *Wobbulator) targets(float64) map[string]any {
	return map[string]any{"off": w.bypass, "mix": w.mix, "duty": w.duty, "glide": w.glide, "gain": w.gain,
		"offset": w.offset, "fMin": w.fMin, "fMax": w.fMax, "wave": w.wave, "mod": w.mod}
}
