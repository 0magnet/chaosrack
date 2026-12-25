//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// The Voice module's drive, fold and vowels on the page: keysynth.ToneSound's steps in
// an AudioWorklet, on an instrument's notes before their room.

// keysToneCore is keysynth.ToneSound.Run, on left and right.
const keysToneCore = `class {
  constructor(o) {
    Object.assign(this, o); // glide, near, far, knee, least, breath
    this.to = { bends: 0, drive: 0, fold: 0, level: 0, vowel: 0 };
    this.vowel = 0; this.coefs = new Float64Array(12); this.mouths = [this.mouth(), this.mouth()];
    this.bent = 0; this.drive = 0; this.fold = 0; this.level = -1;
    this.sides = [0, 1].map(() => this.side());
  }
  mouth() { return { y: new Float64Array(8), x1: 0, x2: 0 }; }
  side() {
    const half = (coef) => ({ coef, x: new Float64Array(8), y: new Float64Array(8) });
    return { up: half(this.near), up2: half(this.far), down2: half(this.far), down: half(this.near), dx: 0, da: 0, fx: 0, fa: 0 };
  }
  toward(x, to) {
    x += (to - x) * this.glide;
    return Math.abs(to - x) < 1e-7 ? to : x;
  }
  chains(h, a, b) {
    const c = h.coef, x = h.x, y = h.y;
    for (let i = 0; i < c.length; i += 2) {
      let z = (a - y[i]) * c[i] + x[i];
      x[i] = a; y[i] = z; a = z;
      z = (b - y[i + 1]) * c[i + 1] + x[i + 1];
      x[i + 1] = b; y[i + 1] = z; b = z;
    }
    this.a = a; this.b = b;
  }
  down(gain) { return this.knee / Math.tanh(gain * this.knee); }
  bend(c, x) {
    if (this.drive > this.least) {
      const u = this.drive * x, m = Math.abs(u), area = m + Math.log1p(Math.exp(-2 * m)) - Math.LN2, d = u - c.dx;
      x = (Math.abs(d) < 1e-5 ? Math.tanh(u - d / 2) : (area - c.da) / d) * this.driveDown;
      c.dx = u; c.da = area;
    }
    if (this.fold > this.least) {
      const u = this.fold * x, area = 1 - Math.cos(u), d = u - c.fx;
      x = (Math.abs(d) < 1e-5 ? Math.sin(u - d / 2) : (area - c.fa) / d) * this.foldDown;
      c.fx = u; c.fa = area;
    }
    return x;
  }
  pair(c, x) {
    this.chains(c.up2, x, x);
    const b = this.b, first = this.bend(c, this.a);
    this.chains(c.down2, this.bend(c, b), first);
    return (this.a + this.b) / 2;
  }
  next(c, x) {
    this.chains(c.up, x, x);
    const b = this.b, first = this.pair(c, this.a);
    this.chains(c.down, this.pair(c, b), first);
    return x + this.bent * ((this.a + this.b) / 2 - x);
  }
  say(m, x) {
    const c = this.coefs, y = m.y, d = x - m.x2;
    m.x2 = m.x1; m.x1 = x;
    let sum = 0;
    for (let n = 0; n < 4; n++) {
      const z = c[3 * n] * d + c[3 * n + 1] * y[2 * n] + c[3 * n + 2] * y[2 * n + 1];
      y[2 * n + 1] = y[2 * n]; y[2 * n] = z; sum += z;
    }
    return x + this.vowel * (sum - (1 + this.breath) * x);
  }
  run(inL, inR, outL, outR) {
    this.shape(inL, inR, outL, outR);
    const t = this.to, c = this.coefs;
    if (!t.vowel && this.vowel === 0) {
      if (this.said) { this.mouths = [this.mouth(), this.mouth()]; this.said = false; }
      return;
    }
    this.said = true;
    if (this.vowel === 0) c.set(t.coefs);
    for (let i = 0; i < outL.length; i++) {
      for (let k = 0; k < 12; k++) c[k] += (t.coefs[k] - c[k]) * this.glide;
      this.vowel = this.toward(this.vowel, t.vowel);
      outL[i] = this.say(this.mouths[0], outL[i]);
      outR[i] = this.say(this.mouths[1], outR[i]);
    }
  }
  shape(inL, inR, outL, outR) {
    const t = this.to;
    if (this.level < 0) this.level = t.level;
    if (!t.bends && this.bent === 0) {
      outL.set(inL); outR.set(inR); this.level = t.level;
      if (this.ran) { this.sides = this.sides.map(() => this.side()); this.ran = false; }
      return;
    }
    this.ran = true;
    if (this.bent === 0) { this.level = t.level; this.drive = t.drive; this.fold = t.fold; this.driveDown = this.down(t.drive); this.foldDown = this.down(t.fold); }
    for (let i = 0; i < outL.length; i++) {
      if (this.drive !== t.drive) this.driveDown = this.down(this.drive = this.toward(this.drive, t.drive));
      if (this.fold !== t.fold) this.foldDown = this.down(this.fold = this.toward(this.fold, t.fold));
      this.bent = this.toward(this.bent, t.bends);
      this.level = this.toward(this.level, t.level);
      const level = Math.max(this.level, this.least), l = inL[i], r = inR[i];
      outL[i] = level * this.next(this.sides[0], l / level);
      outR[i] = level * this.next(this.sides[1], r / level);
    }
  }
}`

var keysToneKind = keysInsertKind{name: "chaosrack-keys-tone", core: keysToneCore, options: keysToneOptions}

// keysToneOptions is what the core is made with at rate samples a second.
func keysToneOptions(rate float64) map[string]any {
	near, far := keysynth.ToneHalves()
	list := func(x []float64) (out []any) {
		for _, v := range x {
			out = append(out, v)
		}
		return out
	}
	return map[string]any{
		"glide": keysynth.LevelGlideShare(rate, keysynth.ToneGlide), "near": list(near), "far": list(far),
		"knee": keysynth.ToneKnee, "least": keysynth.ToneLeast, "breath": keysynth.VowelBreath,
	}
}

// keysToneTargets is the knobs as the core takes them, for notes turned down
// to level.
func keysToneTargets(p keysynth.Voicing, level, rate float64) map[string]any {
	drive, fold := p.Gains()
	bends := 0
	if p.Bends() {
		bends = 1
	}
	var coefs []any
	for _, c := range p.VowelCoefs(rate) {
		coefs = append(coefs, c[0], c[1], c[2])
	}
	return map[string]any{"bends": bends, "drive": drive, "fold": fold, "level": level, "vowel": p.Vowel, "coefs": coefs}
}

// keysTone is the drive, the fold and the vowel of one instrument.
type keysTone struct {
	keysInsert
	sound *keysynth.Params // whose they are, the Synth bay's when nil
	level float64          // what its notes are turned down to on their way in
}

func (t *keysTone) amounts() keysynth.Voicing {
	if t.sound != nil {
		return t.sound.Voicing
	}
	return synth.Voicing
}

// join has the notes on master, turned down there to level, go through the
// tone to to, where room hears them.
func (t *keysTone) join(ctx, master, to js.Value, room *synthRoom, level float64) {
	t.kind, t.level = &keysToneKind, level
	t.used = func() bool { return t.amounts().Shapes() }
	t.targets = func(rate float64) map[string]any { return keysToneTargets(t.amounts(), t.level, rate) }
	out := ctx.Call("createGain")
	out.Call("connect", to)
	room.connect(out, to)
	master.Call("connect", t.connect(ctx, out))
}

// levelSet has the tone know that its notes are turned down to level.
func (t *keysTone) levelSet(level float64) {
	if t.level != level {
		t.level = level
		t.update()
	}
}

// keysToneUpdate has the Keys, the Matrix and the feedback patch follow the
// knobs.
func keysToneUpdate(float64) {
	keys.tone.update()
	tm.tone.update()
	feed.update()
}
