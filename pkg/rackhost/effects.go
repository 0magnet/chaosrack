package rackhost

import (
	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/looper"
)

// The Effects bay (attractor's effects.go) on this rack's sound. A native rack
// has no radio and no scene's sound on its Mixer, so SOURCE at either changes
// nothing.

// soundMade is one sample of every column, before the pins.
type soundMade struct {
	v      [nSources]float64
	keys   [2]float64
	layers [looper.LayersMost][2]float64
}

// effectsBank is the bay's sound: a way through the effects for each source
// that can have one.
type effectsBank struct {
	*attractor.Effects
	keys, drums, matrix *attractor.EffectsSound
	layers              [looper.LayersMost]*attractor.EffectsSound
	speakers, rack      *attractor.EffectsSound
	l, r                []float32
}

func newEffectsBank() effectsBank {
	way := func() *attractor.EffectsSound { return attractor.NewEffectsSound(sampleRate) }
	b := effectsBank{Effects: attractor.NewEffects(), keys: way(), drums: way(), matrix: way(), speakers: way(), rack: way()}
	for i := range b.layers {
		b.layers[i] = way()
	}
	return b
}

// through puts one column of made, which at has the left and the right of,
// through way, while SOURCE is on source.
func (b *effectsBank) through(way *attractor.EffectsSound, source string, made []soundMade, at func(m *soundMade) (l, r *float64)) {
	on := b.On(source)
	if way.Resting(on) {
		way.Run(b.Effects, on, nil, nil)
		return
	}
	b.l, b.r = grown(b.l, len(made)), grown(b.r, len(made))
	for j := range made {
		l, r := at(&made[j])
		b.l[j], b.r[j] = float32(*l), float32(*r)
	}
	way.Run(b.Effects, on, b.l, b.r)
	for j := range made {
		l, r := at(&made[j])
		*l, *r = float64(b.l[j]), float64(b.r[j])
	}
}

// columns puts the instruments' columns through the effects.
func (b *effectsBank) columns(made []soundMade) {
	b.through(b.keys, attractor.EffectsKeys, made, func(m *soundMade) (l, r *float64) { return &m.keys[0], &m.keys[1] })
	if !b.keys.Resting(b.On(attractor.EffectsKeys)) {
		for j := range made {
			made[j].v[srcKY] = (made[j].keys[0] + made[j].keys[1]) / 2
		}
	}
	b.through(b.drums, attractor.EffectsDrums, made, func(m *soundMade) (l, r *float64) { return &m.v[srcDR], &m.v[srcDR] })
	b.through(b.matrix, attractor.EffectsMatrix, made, func(m *soundMade) (l, r *float64) { return &m.v[srcTM], &m.v[srcTM] })
	on := b.On(attractor.EffectsLooper)
	for i, way := range b.layers {
		b.through(way, attractor.EffectsLooper, made, func(m *soundMade) (l, r *float64) { return &m.layers[i][0], &m.layers[i][1] })
		if !way.Resting(on) {
			for j := range made {
				made[j].v[srcL1+i] = (made[j].layers[i][0] + made[j].layers[i][1]) / 2
			}
		}
	}
}

// looping reports whether the layers are heard through the effects, which may
// ring on once they have stopped.
func (b *effectsBank) looping() bool {
	on := b.On(attractor.EffectsLooper)
	for _, way := range b.layers {
		if !way.Resting(on) {
			return true
		}
	}
	return false
}

// ringing reports whether an echo or a reverb may still be heard.
func (b *effectsBank) ringing() bool {
	if b.Heard() == 0 {
		return false
	}
	on := false
	for _, way := range append([]*attractor.EffectsSound{b.keys, b.drums, b.matrix, b.speakers}, b.layers[:]...) {
		on = on || way.Ringing(b.Effects)
	}
	return on
}

// whole puts the speakers' left and right, and the last of the rack's signal
// made beside them, through the effects.
func (b *effectsBank) whole(left, right []float32, rack *rackBus) {
	on := b.On(attractor.EffectsAll)
	b.speakers.Run(b.Effects, on, left, right)
	if b.rack.Resting(on) || !rack.on() || rack.ring[0] == nil {
		b.rack.Run(b.Effects, on, nil, nil)
		return
	}
	n := min(len(left), busRing)
	b.l, b.r = grown(b.l, n), grown(b.r, n)
	from := rack.at - n + busRing
	for j := range n {
		b.l[j], b.r[j] = rack.ring[0][(from+j)%busRing], rack.ring[1][(from+j)%busRing]
	}
	b.rack.Run(b.Effects, on, b.l, b.r)
	for j := range n {
		rack.ring[0][(from+j)%busRing], rack.ring[1][(from+j)%busRing] = b.l[j], b.r[j]
	}
}

// effectsSet puts control id of the bay into it. Called with r.mu and the
// sound's lock held.
func (r *Rack) effectsSet(id string) (more [][2]string) {
	b := &r.sound.effects
	on := r.value(id) == "1"
	switch id {
	case attractor.EffectsSourceID:
		b.Source = r.value(id)
	case attractor.EffectsBypassID:
		b.Bypass = on
	case attractor.WobbulatorSwitch:
		b.Wob.SetBypass(!on)
	case attractor.WobbulatorRoute:
		// The page asks its server to route the machine's sound. There is
		// nothing to ask here, so the switch stays down.
		if on {
			more = append(more, [2]string{id, "0"})
		}
	default:
		b.Set(id, r.number(id))
	}
	return more
}

// wobbulatorDests are the wobbulator's knobs as the Mod matrix has them,
// while FX is on or a route to one is there. Called with r.mu held.
func (r *Rack) wobbulatorDests() []attractor.ModelParam {
	ps := attractor.WobbulatorParams()
	if r.value(attractor.WobbulatorSwitch) == "1" {
		return ps
	}
	for _, p := range ps {
		if r.mod.routes[p.ID].on() {
			return ps
		}
	}
	return nil
}

// wobbulatorKnob reports whether id is a knob a route can turn.
func wobbulatorKnob(id string) bool {
	for _, p := range attractor.WobbulatorParams() {
		if p.ID == id {
			return true
		}
	}
	return false
}

// modelNamed is what model key is called now, with the switch on that makes
// it what it was, and the one the last such name had on off again.
func (r *Rack) modelNamed(key string) (now string, err error) {
	now, on := attractor.ModelNow(key)
	r.mu.Lock()
	was := r.modelSwitchOn
	r.modelSwitchOn = on
	r.mu.Unlock()
	if was != "" && was != on {
		err = r.Set(was, "0")
	}
	if on != "" && err == nil {
		err = r.Set(on, "1")
	}
	return now, err
}
