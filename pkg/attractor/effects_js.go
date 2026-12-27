//go:build js && wasm && !canvasonly

package attractor

import (
	"slices"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/effectchain"
)

// The Effects bay in the page's sound. Each source SOURCE can name has a gain
// in its way, all the way up at rest. While an effect is up a lane stands
// beside it: the source taken before that gain, through the effects, and back
// in after it. No lane is fed by what one gives.
//
// "system" is the capture on its way back out (replay_js.go), which "all" has in
// it too: "both" is that with the machine routed here.
//
// "all" is what the speakers play, the station with it, just before the
// limiter, and the rack's own signal, which the bus puts through the same
// effects in Go (rackSignal). What the models read is taken off before that
// lane, so it is in there once.

// effectsRack is the bay on the page.
type effectsRack struct {
	*Effects
	lanes  []*effectsLane
	laneOf string // the source they are for, "" with none
	// station is the stream playing: it, the gains it goes to the speakers and
	// to the capture by, and what the capture has.
	station struct{ media, out, captured, capture js.Value }
	sound   *EffectsSound // the rack's signal
	sides   effectChainSides
	// chainKnobs are the chain's knobs and switches as they stand, before the
	// Mod matrix.
	chainKnobs [effectchain.KnobCount]float32
	modelOn    bool // whether an effect has the model played
	panel      *EffectPanel
	route      sourceRoute
}

var effects = func() effectsRack {
	e := effectsRack{Effects: NewEffects(), panel: NewEffectPanel()}
	for k, v := range e.Chain.Knobs {
		e.chainKnobs[k] = float32(v)
	}
	return e
}()

// effectsColumns are the Mixer's columns each source is, one list a lane.
var effectsColumns = map[string][][]string{
	EffectsKeys:   {{"ky"}},
	EffectsDrums:  {{"dr"}},
	EffectsMatrix: {{"tm"}},
	EffectsLooper: {{"l1"}, {"l2"}, {"l3"}, {"l4"}},
	EffectsScene:  {{"scl", "scr"}},
	EffectsRadio:  {nil},
	EffectsAll:    {nil},
	EffectsSystem: {nil},
	EffectsBoth:   {nil},
}

// effectsTakes reports whether the bay can take the Mixer's column key.
func effectsTakes(key string) bool {
	for _, lanes := range effectsColumns {
		for _, keys := range lanes {
			if slices.Contains(keys, key) {
				return true
			}
		}
	}
	return false
}

// effectsLane is one sound on its way through the effects.
type effectsLane struct {
	source    string
	keys      []string
	into, wet js.Value
	held      keysInsert // what comes in, without what is no sound
	sides     js.Value   // what the scene's two columns go in and out by
	// media is the station feeding it, and capture what then hears it.
	media, capture js.Value
	wob            keysInsert
	tone           keysTone
	room           synthRoom
	chain          keysInsert
}

// effectsLaneOver is how long after a lane is turned down it is taken away,
// in seconds.
const effectsLaneOver = 0.3

// update has the sound go as the bay is set.
func (e *effectsRack) update() {
	e.rackSignal()
	if !mixOut.ctx.Truthy() {
		return
	}
	heard := e.Heard()
	silent := e.Source == EffectsRadio && !e.station.media.Truthy() || e.Source == EffectsSystem && !fvf.routed
	if len(e.lanes) > 0 && (heard == 0 || silent || e.laneOf != e.Source) {
		for _, l := range e.lanes {
			l.over()
		}
		e.lanes, e.laneOf = nil, ""
	}
	if heard > 0 && e.laneOf == "" && !silent {
		for _, keys := range effectsColumns[e.Source] {
			e.lanes = append(e.lanes, e.laneMake(e.Source, keys))
		}
		e.laneOf = e.Source
	}
	for _, l := range e.lanes {
		l.stationSet(e.station.media, e.station.capture)
		l.wob.update()
		l.tone.update()
		l.room.update()
		l.chain.update()
		gainSet(l.wet, heard*e.Level)
	}
	e.drySet()
}

// drySet turns each source's own way down by as much as the effects have it.
func (e *effectsRack) drySet() {
	left := func(source ...string) float64 {
		if len(e.lanes) > 0 && slices.Contains(source, e.laneOf) {
			return 1 - e.Heard()
		}
		return 1
	}
	for source, lanes := range effectsColumns {
		for _, keys := range lanes {
			for _, k := range keys {
				gainSet(mixOut.dry[mixSrcIndex(k)], left(source))
			}
		}
	}
	gainSet(mixOut.spkDry, left(EffectsAll, EffectsBoth))
	gainSet(mixOut.replayDry, left(EffectsSystem))
	if e.station.media.Truthy() {
		gainSet(e.station.out, left(EffectsAll, EffectsBoth, EffectsRadio))
		gainSet(e.station.captured, left(EffectsRadio))
	}
}

// stationJoin has media, whatever plays it, heard and drawn, and answers what
// the capture is to read and how it is let go of (audiosrc.MicOptions.Way).
func (e *effectsRack) stationJoin(media js.Value) (capture js.Value, leave func()) {
	ctx, s := media.Get("context"), &e.station
	s.media, s.out, s.captured, s.capture = media, ctx.Call("createGain"), ctx.Call("createGain"), ctx.Call("createGain")
	media.Call("connect", s.out)
	media.Call("connect", s.captured)
	s.out.Call("connect", speakers.into(ctx))
	s.captured.Call("connect", s.capture)
	mine := *s
	e.update()
	return s.capture, func() {
		media.Call("disconnect")
		mine.out.Call("disconnect")
		if s.media.Equal(media) {
			s.media, s.out, s.captured, s.capture = js.Undefined(), js.Undefined(), js.Undefined(), js.Undefined()
			e.update()
		}
	}
}

// rackSignal has the bus put the rack's signal through the effects while they
// are on everything.
func (e *effectsRack) rackSignal() {
	b := aud.rackBus()
	if e.On(EffectsAll) == 0 || b.Effect != nil {
		return // once it is there it takes itself away
	}
	b.Effect = func(l, r []float32) {
		if rate := float64(b.SampleRate()); e.sound == nil || e.sound.rate != rate {
			e.sound = NewEffectsSound(rate)
		}
		on := e.On(EffectsAll)
		e.sound.Sides = e.sides.next(e.Effects, len(l), b.SampleRate())
		e.sound.Run(e.Effects, on, l, r)
		if e.sound.Resting(on) {
			e.sound, b.Effect = nil, nil
			e.sides.close()
		}
	}
}

// laneMake is a lane for source, silent, with what the bay is set to in it.
func (e *effectsRack) laneMake(source string, keys []string) *effectsLane {
	ctx := mixOut.ctx
	gain := func() js.Value {
		g := ctx.Call("createGain")
		g.Set("channelCount", 2)
		g.Set("channelCountMode", "explicit")
		return g
	}
	l := &effectsLane{source: source, keys: keys, into: gain(), wet: gain()}
	l.wob = keysInsert{kind: &wobbulatorKind, used: func() bool { return !e.Wob.Bypassed() }, targets: e.Wob.targets}
	toned := gain()
	l.held = effectsInputInsert(source)
	l.into.Call("connect", l.held.connect(ctx, l.wob.connect(ctx, toned)))
	l.tone.sound, l.room.sound = &e.Sound, &e.Sound
	l.room.fades = true
	l.chain = effectChainInsert(e.Chain)
	l.tone.join(ctx, toned, l.chain.connect(ctx, l.wet), &l.room, 1)
	gainSet(l.wet, 0)
	l.join(ctx)
	return l
}

// join puts the lane's ends where its source is.
func (l *effectsLane) join(ctx js.Value) {
	switch {
	case l.source == EffectsAll || l.source == EffectsBoth:
		mixOut.spk.Call("connect", l.into)
		mixOut.replay.Call("connect", l.into)
		l.wet.Call("connect", mixOut.play)
	case l.source == EffectsSystem:
		mixOut.replay.Call("connect", l.into)
		l.wet.Call("connect", mixOut.play)
	case l.source == EffectsRadio:
		l.wet.Call("connect", mixOut.play)
	case len(l.keys) == 2:
		l.sides = ctx.Call("createChannelMerger", 2)
		back := ctx.Call("createChannelSplitter", 2)
		l.sides.Call("connect", l.into)
		l.wet.Call("connect", back)
		for c, k := range l.keys {
			mixIn(k).Call("connect", l.sides, 0, c)
			back.Call("connect", mixOut.sides[mixSrcIndex(k)], c)
		}
	default:
		mixIn(l.keys[0]).Call("connect", l.into)
		l.wet.Call("connect", mixOut.sides[mixSrcIndex(l.keys[0])])
	}
}

// stationSet has a lane that takes the station take media, and be in capture.
func (l *effectsLane) stationSet(media, capture js.Value) {
	if l.source != EffectsAll && l.source != EffectsBoth && l.source != EffectsRadio || l.media.Equal(media) {
		return
	}
	if l.capture.Truthy() {
		l.wet.Call("disconnect", l.capture)
	}
	l.media, l.capture = media, js.Undefined()
	if !media.Truthy() {
		return
	}
	media.Call("connect", l.into)
	if l.source == EffectsRadio {
		l.capture = capture
		l.wet.Call("connect", capture)
	}
}

// over fades the lane out and takes it away.
func (l *effectsLane) over() {
	gainSet(l.wet, 0)
	var done js.Func
	done = js.FuncOf(func(js.Value, []js.Value) any {
		done.Release()
		switch {
		case l.source == EffectsAll || l.source == EffectsBoth:
			mixOut.spk.Call("disconnect", l.into)
			mixOut.replay.Call("disconnect", l.into)
		case l.source == EffectsSystem:
			mixOut.replay.Call("disconnect", l.into)
		case l.sides.Truthy():
			for _, k := range l.keys {
				mixIn(k).Call("disconnect", l.sides)
			}
		case len(l.keys) == 1:
			mixIn(l.keys[0]).Call("disconnect", l.into)
		}
		if l.media.Truthy() && l.media.Equal(effects.station.media) {
			l.media.Call("disconnect", l.into) // one gone is disconnected whole
		}
		l.wet.Call("disconnect")
		l.held.end()
		l.wob.end()
		l.tone.end()
		l.room.end()
		l.chain.end()
		return nil
	})
	js.Global().Call("setTimeout", done, 1000*effectsLaneOver)
}
