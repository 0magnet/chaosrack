//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// The feedback patch on the page (keysynth/feed.go): Model Out's X and Y
// through the drive, the fold and the mouth and the guard, into the Mixer's
// KEYS.

// keysFeedCore is keysynth.FeedSound.Run.
const keysFeedCore = `class {
  constructor(o) {
    Object.assign(this, o); // on, off, mean, top, block, glide, loud, peak, clamp, clampBent, tone
    this.o = o; this.to = { feeding: false, amount: 0 };
    this.reset();
  }
  reset() {
    this.shaper = new (` + keysToneCore + `)(this.o.tone);
    this.open = 0; this.amount = 0; this.m = 0; this.p = 0; this.b = new Float64Array(4); this.ran = false;
  }
  within(x, most) { return x === x ? Math.min(Math.max(x, -most), most) : 0; }
  run(inL, inR, outL, outR) {
    const t = this.to, b = this.b;
    if (!t.feeding && this.open === 0) {
      if (this.ran) this.reset();
      outL.fill(0); outR.fill(0);
      return;
    }
    this.ran = true;
    if (this.open === 0) this.amount = t.amount;
    for (let i = 0; i < outL.length; i++) {
      const x = this.within(inL[i], this.clamp), y = this.within(inR[i], this.clamp);
      b[1] = x - b[0] + this.block * b[1]; b[0] = x;
      b[3] = y - b[2] + this.block * b[3]; b[2] = y;
      outL[i] = b[1]; outR[i] = b[3];
    }
    this.shaper.to = t;
    this.shaper.run(outL, outR, outL, outR);
    for (let i = 0; i < outL.length; i++) {
      const x = this.within(outL[i], this.clampBent), y = this.within(outR[i], this.clampBent);
      this.m = this.mean * this.m + (1 - this.mean) * (x * x + y * y);
      let g = this.loud / Math.max(Math.sqrt(this.m), this.loud);
      this.p = Math.max(g * Math.abs(x), g * Math.abs(y), this.top * this.p, this.peak);
      g *= this.peak / this.p;
      this.open = t.feeding ? Math.min(this.open + this.on, 1) : Math.max(this.open - this.off, 0);
      this.amount += (t.amount - this.amount) * this.glide;
      g *= this.open * this.amount;
      outL[i] = g * x; outR[i] = g * y;
    }
  }
}`

var keysFeedKind = keysInsertKind{name: "chaosrack-keys-feed", core: keysFeedCore, options: keysFeedOptions}

// keysFeedOptions is what the core is made with at rate samples a second.
func keysFeedOptions(rate float64) map[string]any {
	s := keysynth.FeedStepsAt(rate)
	loud, peak, clamp, clampBent := keysynth.FeedLimits()
	return map[string]any{
		"on": s.On, "off": s.Off, "mean": s.Mean, "top": s.Peak, "block": s.Block, "glide": s.Glide,
		"loud": loud, "peak": peak, "clamp": clamp, "clampBent": clampBent, "tone": keysToneOptions(rate),
	}
}

// keysFeedTargets is the switch and the knobs as the core takes them, FEED at
// amount.
func keysFeedTargets(on bool, amount float64, p keysynth.Voicing, rate float64) map[string]any {
	to := keysToneTargets(p, 1, rate)
	to["feeding"], to["amount"] = on, amount
	return to
}

// keysFeed is the patch: its switch, and once that has been on, the way.
type keysFeed struct {
	keysInsert
	on  bool
	out js.Value // which the switch closes beside the core, whatever that does
}

var feed keysFeed

// switchSet is the switch, on or off.
func (f *keysFeed) switchSet(on bool) {
	f.on = on
	if !f.out.Truthy() && (!on || !f.build()) {
		return
	}
	ctx := f.out.Get("context")
	g, now := f.out.Get("gain"), ctx.Get("currentTime").Float()
	g.Call("cancelScheduledValues", now)
	g.Call("setValueAtTime", 1, now)
	if !on {
		g.Call("linearRampToValueAtTime", 0, now+keysynth.FeedOff)
	}
	f.update()
	if on {
		son.sync()
		return
	}
	// Model Out stops once this has faded.
	var faded js.Func
	faded = js.FuncOf(func(js.Value, []js.Value) any {
		faded.Release()
		son.sync()
		return nil
	})
	js.Global().Call("setTimeout", faded, 20*1000*keysynth.FeedOff)
}

// build makes the way, which needs the page's sound.
func (f *keysFeed) build() bool {
	ctx := audioCtxRef()
	if !ctx.Truthy() {
		return false
	}
	mixEnsure(ctx)
	f.kind, f.alone = &keysFeedKind, true
	f.used = func() bool { return f.on }
	f.targets = func(rate float64) map[string]any {
		return keysFeedTargets(f.on, synth.Voicing.Feed*keys.levelKnob(), synth.Voicing, rate)
	}
	f.out = ctx.Call("createGain")
	f.out.Call("connect", mixIn("ky"))
	both := ctx.Call("createChannelMerger", 2)
	mixIn(modelOutKeysMix[0]).Call("connect", both, 0, 0)
	mixIn(modelOutKeysMix[1]).Call("connect", both, 0, 1)
	both.Call("connect", f.connect(ctx, f.out))
	return true
}
