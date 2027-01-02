//go:build js && wasm && !canvasonly

package attractor

import (
	_ "embed" // the script
	"slices"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/audiosrc"
	"github.com/0magnet/chaosrack/pkg/effectchain"
)

// The effects of pkg/effectchain on the page: its script in the audio thread,
// with the model and the Keys beside the sound, and the package itself on the
// rack's signal.

// effectChainScript is pkg/effectchain (go generate ./pkg/effectchain).
//
//go:embed effectchain.js
var effectChainScript string

// effectChainCore is the chain as a keysInsert has it. Its channels are the
// sound's two, the model's three and the Keys' two.
var effectChainCore = "(() => {\n" + effectChainScript + `
return class {
  constructor(o) {
    this.chain = NewChain(o.rate); this.sides = new Sides(); this.none = new Float32Array(0); this.settings = null;
  }
  set to(t) {
    if (!t) return;
    this.settings = this.settings || new Settings();
    this.settings.Knobs.set(t.knobs); this.settings.Chord.set(t.chord);
  }
  run(inL, inR, outL, outR, all) {
    outL.set(inL); outR.set(inR);
    if (!this.settings) return;
    for (let c = 0; c < 3; c++) this.sides.Model[c] = all[2 + c] || this.none;
    for (let c = 0; c < 2; c++) this.sides.Keys[c] = all[5 + c] || this.none;
    this.chain.Run(this.settings, this.sides, outL, outR);
  }
};
})()`

const effectChainChannels = 7

var effectChainKind = keysInsertKind{
	name: "chaosrack-effect-chain", core: effectChainCore, channels: effectChainChannels, options: effectChainOptions,
}

func effectChainOptions(rate float64) map[string]any { return map[string]any{"rate": rate} }

// effectChainTargets is s as the core takes it.
func effectChainTargets(s *effectchain.Settings) map[string]any {
	list := func(x []float64) js.Value {
		out := js.Global().Get("Float64Array").New(len(x))
		for i, v := range x {
			out.SetIndex(i, v)
		}
		return out
	}
	return map[string]any{"knobs": list(s.Knobs[:]), "chord": list(s.Chord[:])}
}

// effectChainInsert is the chain in a lane's way.
func effectChainInsert(s *effectchain.Settings) keysInsert {
	return keysInsert{
		kind: &effectChainKind, used: s.Up,
		targets: func(float64) map[string]any { return effectChainTargets(s) },
		beside: func(merger js.Value) (leave func()) {
			var model [3]js.Value
			for c, key := range modelOutKeysMix {
				model[c] = mixIn(key)
				model[c].Call("connect", merger, 0, 2+c)
			}
			played, keysSides := mixIn("ky"), merger.Get("context").Call("createChannelSplitter", 2)
			played.Call("connect", keysSides)
			for c := range 2 {
				keysSides.Call("connect", merger, c, 5+c)
			}
			return func() {
				for _, m := range model {
					m.Call("disconnect", merger)
				}
				played.Call("disconnect", keysSides)
			}
		},
	}
}

// effectChainSides are what the chain on the rack's signal listens to: a copy of
// the model of its own, and the Keys as they come back from the page's sound.
type effectChainSides struct {
	model  modelVoice
	signal [3][]float32
	keys   audiosrc.ReturnReader
	tap    audiosrc.Source
}

// next is the next n samples of them at rate samples a second.
func (s *effectChainSides) next(e *Effects, n, rate int) (out effectchain.Sides) {
	if e.ModelHeard() {
		s.model.render(&s.signal, n, float64(rate))
		out.Model = s.signal
	}
	switch heard := e.KeysHeard() && mixOut.ctx.Truthy(); {
	case heard && s.tap == nil:
		s.tap = audiosrc.NewTap(mixOut.ctx, mixIn("ky"))
	case !heard && s.tap != nil:
		s.close()
	}
	if s.tap != nil {
		out.Keys[0], out.Keys[1] = s.keys.Next(s.tap, n, rate)
	}
	return out
}

// close lets go of the Keys.
func (s *effectChainSides) close() {
	if s.tap != nil {
		s.tap.Close()
		s.tap = nil
	}
}

// knobValue is the number knob id of the bay sets, before the Mod matrix.
func (e *effectsRack) knobValue(id string) *float32 {
	if k := pictureKnob(id); k >= 0 {
		return &pictures.knobs[k]
	}
	if k := chainKnob(id); k >= 0 {
		return &e.chainKnobs[k]
	}
	if k := drawnSounds.numbers[id]; k != nil {
		return k
	}
	if k := broadcasts.numbers[id]; k != nil {
		return k
	}
	if k := videoScopes.routed(id); k != nil {
		return k
	}
	if k := reveals.knobs[id]; k != nil {
		return k
	}
	if k := insides.knobs[id]; k != nil {
		return k
	}
	if k := insides.own.value(id); k != nil {
		return k
	}
	if id == LooksDim {
		return &looks.out.dim
	}
	return fvf.knob(id)
}

// paramDefs are the knobs of r for the Mod matrix.
func (r EffectRoutes) paramDefs() []paramDef {
	out := make([]paramDef, len(r.Knobs))
	for i, k := range r.Knobs {
		out[i] = paramDef{ID: k.ID, Label: k.Label, Value: effects.knobValue(k.ID), Def: k.Def, Min: k.Min, Max: k.Max, Step: k.Step}
	}
	return out
}

// routed yields the knobs of r that a route turns now, each with what it reads.
func (r EffectRoutes) routed(yield func(id string, v float32) bool) {
	if !audioMod {
		return
	}
	for _, k := range r.Knobs {
		if m := pmod.params[k.ID]; m.channel != "" && m.level != 0 {
			if !yield(k.ID, ModTarget(*effects.knobValue(k.ID), m.level, pmod.signal(k.ID, m), k.Min, k.Max, k.Step, 0, false)) {
				return
			}
		}
	}
}

// picture reports whether r is of the effects on the video's picture.
func (r EffectRoutes) picture() bool { return pictureKnob(r.Switch) >= 0 || r.pictureRests() }

// up reports whether the effect of r is on.
func (r EffectRoutes) up() bool {
	if k := pictureKnob(r.Switch); k >= 0 {
		return pictures.knobs[k] > 0.5
	}
	if r.Switch == DrawnSoundPlay {
		return drawnSounds.on()
	}
	if r.pictureRests() {
		return slices.ContainsFunc(r.Rests, func(d *ControlDesc) bool { return pictures.knobs[pictureKnob(d.ID)] != float32(d.Def) })
	}
	if r.reveals() {
		return reveals.on()
	}
	if r.Rests != nil {
		return broadcasts.on
	}
	if r.On != "" {
		return r.UpWith(func(id string) string {
			if id == LooksOutput {
				return looks.choices[id]
			}
			return video.band
		})
	}
	if k := chainKnob(r.Switch); k >= 0 {
		return effects.chainKnobs[k] > 0.5
	}
	return !fvf.bypass
}

// effectsRoutesNow are effectsRoutes and the model inside's.
func effectsRoutesNow() []EffectRoutes {
	return append(slices.Clip(effectsRoutes), insides.own.routes)
}

// effectsParams are every knob of the bay a route can turn.
func effectsParams() (out []paramDef) {
	for _, r := range effectsRoutesNow() {
		out = append(out, r.paramDefs()...)
	}
	return out
}

// effectsDests are they while there is something for a route to turn: their
// effect is on, or a route to one of its knobs is there already.
func effectsDests() (out []paramDef) {
	for _, r := range effectsRoutesNow() {
		if r.up() || slices.ContainsFunc(r.Knobs, func(k ModelKnob) bool { m := pmod.params[k.ID]; return m.channel != "" && m.level != 0 }) {
			out = append(out, r.paramDefs()...)
		}
	}
	return out
}

// chainFollow has the chain take its knobs, as the Mod matrix has them, and the
// chord held on the Keys.
func (e *effectsRack) chainFollow() {
	was := *e.Chain
	for k, v := range e.chainKnobs {
		e.Chain.Knobs[k] = float64(v)
	}
	for _, r := range effectsRoutes {
		if chainKnob(r.Switch) >= 0 && r.up() {
			for id, v := range r.routed {
				e.Chain.Knobs[chainKnob(id)] = float64(v)
			}
		}
	}
	if e.ChordHeard() {
		held := keys.sounding()
		if len(keys.arp.held) > 0 {
			held = held[:0]
			for midi := range keys.arp.held {
				held = append(held, midi)
			}
		}
		e.ChordHear(held, perfNowMS()/1000)
	}
	if *e.Chain != was {
		e.update()
	}
	if on := e.ModelHeard(); on != e.modelOn || on && !son.active {
		e.modelOn = on
		son.sync()
	}
}

// chainPage is what module m of the chain's does.
func (e *effectsRack) chainPage(m *RackModule) modulePage {
	p := modulePage{turned: map[string]func(float64){}, picked: map[string]func(string){}, switched: map[string]func(bool){}}
	set := func(id string, v float64) {
		if k := chainKnob(id); k >= 0 {
			e.chainKnobs[k] = float32(v)
			e.chainFollow()
		}
	}
	for d := range m.Controls {
		turn := func(v float64) {
			if !d.OffApart || !d.OffValue(controlValue(v)) { // it fades as it was
				set(d.ID, v)
			}
		}
		p.turned[d.ID] = e.leadTurned(d, turn)
		p.picked[d.ID] = e.leadPicked(d, turn)
	}
	for _, s := range m.Switches {
		p.switched[s.ID] = e.nameSwitched(s.ID, func(on bool) {
			set(s.ID, parseOr0(switchValue(on)))
			if EffectsRouted(s.ID) {
				modMxDestsFollow()
			}
		})
	}
	return p
}
