//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// The Synth bay's stereo on the page (keysynth.Stereo), as the native rack's
// (rackhost/keystereo.go). The fan is a panner on each note. The chorus and
// the pan are keysynth.StereoSound's steps in an AudioWorklet, since a
// DelayNode reads between its samples in a straight line, which dulls the
// copy and adds to it as it moves. None of it is made until its knob is up.

// keysStereoCore is the class both ends below run: keysynth.StereoSound.Run,
// on left and right.
const keysStereoCore = `
class ChaosrackStereoCore {
  constructor(o) {
    Object.assign(this, o); // rate, late, reach, taps, phases, sinc, glide
    this.line = new Float64Array(this.reach + 1);
    this.at = 0; this.filled = 0;
    this.wet = 0; this.drift = 0; this.swing = 0; this.chorusPh = 0; this.panPh = 0;
    this.to = { wet: 0, chorusRate: 0, drift: 0, swing: 0, panRate: 0 };
  }
  toward(x, to) {
    x += (to - x) * this.glide;
    return Math.abs(to - x) < 1e-7 ? to : x;
  }
  read(late) {
    const n = this.line.length, taps = this.taps, whole = Math.floor(late);
    const ph = (late - whole) * this.phases, row = Math.floor(ph), f = ph - row;
    let i = this.at - whole + taps / 2 - 1, y = 0;
    i = ((i % n) + n) % n;
    for (let k = 0, a = row * taps, b = a + taps; k < taps; k++) {
      const c = this.sinc[a + k];
      y += (c + (this.sinc[b + k] - c) * f) * this.line[i];
      if (--i < 0) i = n - 1;
    }
    return y;
  }
  run(inL, inR, outL, outR) {
    const t = this.to, n = this.line.length, turn = 2 * Math.PI;
    if (t.wet === 0 && t.swing === 0 && this.wet === 0 && this.swing === 0) {
      outL.set(inL); outR.set(inR); this.filled = 0;
      return;
    }
    if (this.filled === 0) this.drift = t.drift;
    for (let i = 0; i < outL.length; i++) {
      let m = (inL[i] + inR[i]) / 2, d = (inL[i] - inR[i]) / 2, wet = 0;
      this.line[this.at] = m;
      if (this.filled >= this.reach) wet = t.wet; else this.filled++;
      this.wet = this.toward(this.wet, wet);
      this.drift = this.toward(this.drift, t.drift);
      this.swing = this.toward(this.swing, t.swing);
      if (this.wet !== 0) {
        const gain = 1 / Math.sqrt(Math.sqrt(1 + this.wet * this.wet));
        d = gain * (d + this.wet * this.read(this.late + this.drift * Math.sin(turn * this.chorusPh)));
        m *= gain;
      }
      if (this.swing !== 0) {
        const a = this.swing * Math.sin(turn * this.panPh), cs = Math.cos(a), sn = Math.sin(a), was = m;
        m = cs * was - sn * d; d = sn * was + cs * d;
      }
      outL[i] = m + d; outR[i] = m - d;
      if (++this.at === n) this.at = 0;
      this.chorusPh = (this.chorusPh + t.chorusRate / this.rate) % 1;
      this.panPh = (this.panPh + t.panRate / this.rate) % 1;
    }
  }
}
`

const keysStereoWorkletName = "chaosrack-keys-stereo"

// keysStereoWorkletSource is the processor. It says when it first runs, and
// passes its input on until the knobs' values come.
const keysStereoWorkletSource = keysStereoCore + `
class ChaosrackKeysStereo extends AudioWorkletProcessor {
  constructor(opts) {
    super();
    this.core = new ChaosrackStereoCore(opts.processorOptions);
    this.silence = new Float32Array(128); this.told = false;
    this.port.onmessage = (e) => { this.core.to = e.data; };
  }
  process(inputs, outputs) {
    const x = inputs[0], y = outputs[0], n = y[0].length;
    if (this.silence.length !== n) this.silence = new Float32Array(n);
    this.core.run(x[0] || this.silence, x[1] || x[0] || this.silence, y[0], y[1]);
    if (!this.told) { this.told = true; this.port.postMessage(1); }
    return true;
  }
}
registerProcessor('` + keysStereoWorkletName + `', ChaosrackKeysStereo);
`

// keysStereoScript is the same on the page's thread, for a page with no
// worklet, which is one not on https or this machine.
const keysStereoScript = keysStereoCore + `
const node = ctx.createScriptProcessor(1024, 2, 2), core = new ChaosrackStereoCore(o);
node.onaudioprocess = (e) => {
  const x = e.inputBuffer, y = e.outputBuffer;
  core.run(x.getChannelData(0), x.getChannelData(1), y.getChannelData(0), y.getChannelData(1));
};
node.port = { postMessage(p) { core.to = p; } };
return node;
`

// keysStereo is where the Keys' notes and room go on their way to the Mixer:
// straight on, and once the chorus or the pan has been up, through them.
type keysStereo struct {
	sound               *keysynth.Params // whose it is, the Synth bay's when nil
	in, direct, through js.Value
	node                js.Value
	asked               bool
	// fan is FAN as every note's panner has it, and fanOut where they meet.
	fan, fanOut js.Value
}

// connect makes the way from in, which it answers, to to.
func (s *keysStereo) connect(ctx, to js.Value) js.Value {
	s.in, s.direct, s.through = ctx.Call("createGain"), ctx.Call("createGain"), ctx.Call("createGain")
	s.through.Get("gain").Set("value", 0)
	s.in.Call("connect", s.direct)
	s.direct.Call("connect", to)
	s.through.Call("connect", to)
	s.update()
	return s.in
}

// keysStereoOptions is what the core is made with at rate samples a second.
func keysStereoOptions(rate float64) map[string]any {
	return map[string]any{
		"rate": rate, "late": keysynth.StereoChorusSeconds * rate, "reach": keysynth.StereoReach(rate),
		"taps": keysynth.StereoTaps, "phases": keysynth.StereoPhases, "sinc": float32ArrayOf(keysynth.StereoSinc()),
		"glide": keysynth.StereoGlideStep(rate),
	}
}

// keysStereoTargets is the knobs as the core takes them.
func keysStereoTargets(p keysynth.Stereo, rate float64) map[string]any {
	return map[string]any{
		"wet": p.Chorus * keysynth.StereoChorusWet, "chorusRate": p.ChorusRate, "drift": p.ChorusDrift() * rate,
		"swing": p.PanSwing(), "panRate": p.PanRate,
	}
}

// amounts is what the chorus, the pan and the fan are set to.
func (s *keysStereo) amounts() keysynth.Stereo {
	if s.sound != nil {
		return s.sound.Stereo
	}
	return synth.Stereo
}

// update gives the chorus and the pan the knobs' values, and makes them the
// first time either is up.
func (s *keysStereo) update() {
	if !s.in.Truthy() {
		return
	}
	ctx := s.in.Get("context")
	rate := ctx.Get("sampleRate").Float()
	if s.node.Truthy() {
		s.node.Get("port").Call("postMessage", keysStereoTargets(s.amounts(), rate))
		return
	}
	if s.asked || !s.amounts().Moving() {
		return
	}
	s.asked = true
	if !ctx.Get("audioWorklet").Truthy() || !js.Global().Get("AudioWorkletNode").Truthy() {
		s.scriptStart(ctx, rate)
		return
	}
	blob := js.Global().Get("Blob").New([]any{keysStereoWorkletSource}, map[string]any{"type": "application/javascript"})
	url := js.Global().Get("URL").Call("createObjectURL", blob)
	var ok, fail js.Func
	settled := func(start func()) js.Func {
		return js.FuncOf(func(js.Value, []js.Value) any {
			ok.Release()
			fail.Release()
			start()
			return nil
		})
	}
	ok = settled(func() { s.workletStart(ctx, rate) })
	fail = settled(func() { s.scriptStart(ctx, rate) })
	ctx.Get("audioWorklet").Call("addModule", url).Call("then", ok, fail)
}

// workletStart puts the worklet beside the way straight on, and has the
// sound go through it once it runs.
func (s *keysStereo) workletStart(ctx js.Value, rate float64) {
	node := js.Global().Get("AudioWorkletNode").New(ctx, keysStereoWorkletName, map[string]any{
		"numberOfInputs": 1, "numberOfOutputs": 1, "outputChannelCount": []any{2},
		"channelCount": 2, "channelCountMode": "explicit", "processorOptions": keysStereoOptions(rate),
	})
	var ready js.Func
	ready = js.FuncOf(func(js.Value, []js.Value) any {
		ready.Release()
		node.Get("port").Set("onmessage", js.Null())
		s.goThrough(ctx, node)
		return nil
	})
	node.Get("port").Set("onmessage", ready)
	s.in.Call("connect", node)
	node.Call("connect", s.through)
}

// scriptStart is workletStart on the page's thread.
func (s *keysStereo) scriptStart(ctx js.Value, rate float64) {
	node := js.Global().Get("Function").New("ctx", "o", keysStereoScript).Invoke(ctx, keysStereoOptions(rate))
	s.in.Call("connect", node)
	node.Call("connect", s.through)
	s.goThrough(ctx, node)
}

// keysStereoCross is how long the sound takes to change ways, in seconds.
// The two are the same sample for sample then, the amounts still being 0.
const keysStereoCross = 0.01

// goThrough has the sound go through node, now running, and node follow the
// knobs.
func (s *keysStereo) goThrough(ctx, node js.Value) {
	t := ctx.Get("currentTime").Float() + keysStereoCross
	for _, w := range []struct {
		way      js.Value
		from, to float64
	}{{s.direct, 1, 0}, {s.through, 0, 1}} {
		g := w.way.Get("gain")
		g.Call("setValueAtTime", w.from, t)
		g.Call("linearRampToValueAtTime", w.to, t+keysStereoCross)
	}
	s.node = node
	s.update()
}

// fanOffset is FAN as a StereoPannerNode's pan, whose half turn from one
// speaker to the other runs from -1 to 1.
func fanOffset(p keysynth.Stereo) float64 { return p.Fan * keysynth.StereoFanAngle * 4 / math.Pi }

// fanUpdate gives the fan its knob's value, and the notes sounding their
// panners the first time it is up.
func (k *keyboard) fanUpdate() {
	if !k.ctx.Truthy() || !k.master.Truthy() {
		return
	}
	s := &k.stereo
	if synth.Stereo.Fan > 0 {
		s.fanBuild(k.ctx, k.master, 0)
		for _, v := range k.notes {
			v.fanJoin(k.ctx, k.master, s)
		}
	}
	if s.fan.Truthy() {
		s.fan.Get("offset").Call("setTargetAtTime", fanOffset(synth.Stereo), k.ctx.Get("currentTime"), keysynth.StereoGlide)
	}
	s.update() // the pan swings less with the fan open
}

// fanBuild makes the fan, open as far as offset, for the notes that go to
// master.
func (s *keysStereo) fanBuild(ctx, master js.Value, offset float64) {
	if s.fan.Truthy() {
		return
	}
	s.fan = ctx.Call("createConstantSource")
	s.fan.Get("offset").Set("value", offset)
	s.fan.Call("start")
	// A panner leaves a note in the middle 3 dB down on each side.
	s.fanOut = ctx.Call("createGain")
	s.fanOut.Get("gain").Set("value", math.Sqrt2)
	s.fanOut.Call("connect", master)
}

// keyFanMove is a note's place in the fan from audio time at.
type keyFanMove struct{ at, place float64 }

// fanJoin has the note go through a panner of its own.
func (v *keyVoice) fanJoin(ctx, master js.Value, s *keysStereo) {
	if v.fanPlace.Truthy() || v.end <= ctx.Get("currentTime").Float() {
		return // it has a panner, or has stopped and is off already
	}

	v.fanPlace = ctx.Call("createGain")
	var place js.Value
	if v.sided {
		place = fanTurn(ctx, v.out, s.fanOut)
	} else {
		pan := ctx.Call("createStereoPanner")
		pan.Call("connect", s.fanOut)
		v.out.Call("connect", pan)
		place = pan.Get("pan")
	}
	for i, m := range v.fanMoves {
		v.fanMove(m, i == 0)
	}
	s.fan.Call("connect", v.fanPlace)
	v.fanPlace.Call("connect", place)
	v.mods = append(v.mods, swayWire{s.fan, v.fanPlace}) // swayLeave lets go of it
	v.out.Call("disconnect", master)
}

// fanMove has the panner go to m, or start there. The fan's left is 1 and a
// panner's -1.
func (v *keyVoice) fanMove(m keyFanMove, first bool) {
	g := v.fanPlace.Get("gain")
	if first {
		g.Set("value", -m.place)
		return
	}
	g.Call("setTargetAtTime", -m.place, m.at, keysynth.StereoGlide)
}

// fanDeal gives the notes held at audio time t, the arpeggiator's keys among
// them, their places in the fan.
func (k *keyboard) fanDeal(ctx js.Value, t float64) {
	var also []int
	for m := range k.arp.held {
		also = append(also, m)
	}
	k.stereo.fanDeal(ctx, &k.voicePool, t, also)
}

// fanDeal gives pool k's notes held at audio time t their places in the fan,
// among the notes also held with them.
func (s *keysStereo) fanDeal(ctx js.Value, k *voicePool, t float64, also []int) {
	var held []*keyVoice
	var midis []int
	for _, v := range k.notes {
		if v.heldAt(t) {
			held = append(held, v)
			midis = append(midis, v.midi)
		}
	}
	midis = append(midis, also...)
	now := ctx.Get("currentTime").Float()
	open := s.amounts().Fan > 0
	if open {
		s.fanBuild(ctx, k.master, fanOffset(s.amounts()))
	}
	for i, place := range keysynth.FanPlaces(midis)[:len(held)] {
		v, m := held[i], keyFanMove{t, place}
		for len(v.fanMoves) > 1 && v.fanMoves[1].at <= now {
			v.fanMoves = v.fanMoves[1:] // been and gone
		}
		v.fanMoves = append(v.fanMoves, m)
		if v.fanPlace.Truthy() {
			v.fanMove(m, false)
		} else if open {
			v.fanJoin(ctx, k.master, s)
		}
	}
}

// synthPairCell is the cell of two knobs on one shaft, the outer's value
// over it and the inner's under it, with one reset.
func synthPairCell(row js.Value, p synthPair) {
	cell, top, stack := synthCell(row, p.outer.id, p.outer.label, p.outer.help)
	outer, outerLED := p.outer.build()
	inner, innerLED := p.inner.build()
	top.Call("appendChild", outerLED)
	cell.Call("insertBefore", outer, top.Get("nextSibling"))
	knob := makeKnob(outer, outerLED, false, false, true)
	knob.Get("classList").Call("add", "syn-pair")
	small := makeKnob(inner, innerLED, true, false, false)
	small.Get("classList").Call("add", "knob-inner")
	// The inner knob is its range's part, as Fore is Zoom's (main.go).
	small.Call("appendChild", inner)
	small.Call("setAttribute", "data-ctl-part", "")
	knob.Call("appendChild", small)
	stack.Call("appendChild", knob)
	under := dom.Doc.Call("createElement", "span")
	under.Set("className", "syn-rate")
	name := dom.Doc.Call("createElement", "span")
	name.Set("className", "btn-lbl")
	name.Set("textContent", p.inner.label)
	under.Call("append", name, innerLED)
	cell.Call("appendChild", under)
	p.outer.adopt("rst-" + p.outer.id)
	p.inner.adopt("rst-" + p.outer.id)
}

// keysStereoUpdate has the chorus and the pan follow their knobs.
func keysStereoUpdate(float64) { keys.stereo.update() }
