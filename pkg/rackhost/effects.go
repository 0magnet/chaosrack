package rackhost

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/effectchain"
	"github.com/0magnet/chaosrack/pkg/looper"
)

// The Effects bay (attractor's effects.go) on this rack's sound. SOURCE at radio
// is a song of --music here, and a scene's sound is not on a native rack's Mixer.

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
	songs               *attractor.EffectsSound // the Radio's (songs.go)
	speakers, rack      *attractor.EffectsSound
	ways                []*attractor.EffectsSound // all of them
	l, r                []float32
	// sides are what some effects listen to: the model and the Keys as they are
	// before any effect.
	sides effectchain.Sides
}

func newEffectsBank() effectsBank {
	way := func() *attractor.EffectsSound { return attractor.NewEffectsSound(sampleRate) }
	b := effectsBank{Effects: attractor.NewEffects(), keys: way(), drums: way(), matrix: way(), songs: way(), speakers: way(), rack: way()}
	for i := range b.layers {
		b.layers[i] = way()
	}
	b.ways = append([]*attractor.EffectsSound{b.keys, b.drums, b.matrix, b.songs, b.speakers, b.rack}, b.layers[:]...)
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

// sidesTake keeps the model and the Keys of made, as far as an effect listens.
func (b *effectsBank) sidesTake(made []soundMade) {
	take := func(to *[]float32, heard bool, at func(m *soundMade) float64) {
		if !heard {
			*to = (*to)[:0]
			return
		}
		*to = grown(*to, len(made))
		for j := range made {
			(*to)[j] = float32(at(&made[j]))
		}
	}
	for c := range b.sides.Model {
		take(&b.sides.Model[c], b.ModelHeard(), func(m *soundMade) float64 { return m.v[srcModel+c] })
	}
	for c := range b.sides.Keys {
		take(&b.sides.Keys[c], b.KeysHeard(), func(m *soundMade) float64 { return m.keys[c] })
	}
	for _, way := range b.ways {
		way.Sides = b.sides
	}
}

// columns puts the instruments' columns through the effects.
func (b *effectsBank) columns(made []soundMade) {
	b.sidesTake(made)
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

// ringing reports whether an effect may still be heard with nothing coming in.
func (b *effectsBank) ringing() bool {
	if b.Heard() == 0 {
		return false
	}
	return slices.ContainsFunc(b.ways, func(way *attractor.EffectsSound) bool { return way != b.rack && way.Ringing(b.Effects) })
}

// effectsChord has the effects take the chord held on the Keys: the
// arpeggiator's keys while it has any.
func (s *sound) effectsChord() {
	if !s.effects.ChordHeard() {
		return
	}
	held := slices.Collect(maps.Keys(s.keys.arp.held))
	if len(held) == 0 {
		held = slices.Collect(maps.Keys(s.keys.lit()))
	}
	s.effects.ChordHear(held, s.keys.seconds(s.keys.clock))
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
	for c, x := range b.sides.Model {
		b.rack.Sides.Model[c] = x[max(0, len(x)-n):]
	}
	for c, x := range b.sides.Keys {
		b.rack.Sides.Keys[c] = x[max(0, len(x)-n):]
	}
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

// effectsSet puts control id of the bay into it, and is what else goes with it.
// Called with r.mu and the sound's lock held.
func (r *Rack) effectsSet(id string) (more [][2]string) {
	r.effectsTake(id)
	if id == attractor.WobbulatorRoute && r.value(id) == "1" {
		// The page asks its server to route the machine's sound. There is
		// nothing to ask here, so the switch stays down.
		return [][2]string{{id, "0"}}
	}
	return r.effectTurned(id)
}

// effectsTake has the sound as control id is, as a route has it.
func (r *Rack) effectsTake(id string) {
	if strings.HasPrefix(id, attractor.PictureEffectControls) || strings.HasPrefix(id, attractor.BroadcastControls) || attractor.DrawnSoundControl(id) {
		return // read as each picture is made or read (pictureeffects.go, drawnsound.go)
	}
	v := r.value(id)
	if attractor.EffectsKnob(id) {
		v = strconv.FormatFloat(r.number(id), 'g', -1, 64)
	}
	r.sound.effects.Take(id, v)
}

// effectTurned is what goes with control id, turned, where it is an effect's lead
// or its name (attractor.EffectPanel). Called with r.mu held.
func (r *Rack) effectTurned(id string) (more [][2]string) {
	return effectPairs(r.effectPanel.Turn(id, r.value(id), float64(r.sound.now().UnixNano())/1e9))
}

func effectPairs(sets []attractor.EffectSet) (out [][2]string) {
	for _, s := range sets {
		out = append(out, [2]string{s.ID, s.Value})
	}
	return out
}

// effectsPut sets controls as a hand would. Called with r.mu held.
func (r *Rack) effectsPut(sets []attractor.EffectSet) {
	for _, s := range sets {
		_ = r.set(s.ID, s.Value) //nolint:errcheck // a catalog of before has not all of them
	}
}

// effectsSourceName has SOURCE's display say that there is no sound of the
// machine to be had here, whatever the page of the catalog could do.
func (r *Rack) effectsSourceName() {
	i, ok := r.byID[attractor.EffectsSourceID]
	if !ok {
		return
	}
	c := &r.ctls[i]
	c.Labels = slices.Clone(c.Labels)
	for j, v := range c.Options {
		if t := attractor.EffectsSourceUnrouted()[v]; t != "" && j < len(c.Labels) {
			c.Labels[j] = t
		}
	}
}

// effectsDests are the effects' knobs as the Mod matrix has them, each effect's
// while it is on or a route to one of them is there. Called with r.mu held.
func (r *Rack) effectsDests() (out []attractor.ModelParam) {
	for _, e := range append(slices.Clip(attractor.EffectsRoutes()), attractor.InsideKnobRoutes(r.insideModel())) {
		if !e.UpWith(r.value) && !slices.ContainsFunc(e.Knobs, func(k attractor.ModelKnob) bool { return r.mod.routes[k.ID].on() }) {
			continue
		}
		for _, k := range e.Knobs {
			out = append(out, attractor.ModelParam{ID: k.ID, Label: k.Label})
		}
	}
	return out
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
