package rackhost

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/drumkit"

	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/looper"
	"github.com/0magnet/chaosrack/pkg/rhythm"
)

// The Looper (pkg/looper): what is played on the Keys and the Drums, kept in
// layers and played again. Every layer has a bank of notes and of drums of
// its own, with the sound the Keys had when it was begun, and a column of its
// own on the Mixer.

// loopLayer is what plays one layer.
type loopLayer struct {
	keys  keyBank
	drums drumBank
	voice string  // what keys is set to
	level float64 // the knob, 0 to 1
	mute  bool
	gain  float64 // the two as the level glides there
	on    bool    // it sounds in the buffer being made
	mid   []float32
	hits  []float32
	heard rackBus                     // the layer alone, while a figure watches it
	view  map[string]*soundFigureView // the figures that watched it, by model
	scope stereoView
}

// loopBank is the Looper's sound.
type loopBank struct {
	loop   looper.Loop
	layers [looper.LayersMost]loopLayer
	due    []looper.Due
	watch  int // the samples a figure's last look at a layer still keeps
	// looping and watching are whether a layer sounds and whether a figure
	// draws one, in the samples being made.
	looping, watching bool
	// hand is the layer the Keys are played into, whose figure is of them
	// too, or -1.
	hand int
}

// loopWatchSamples is how long the layers' own sound is kept after a figure
// looked at it.
const loopWatchSamples = 2 * sampleRate

// watched reports whether a figure draws a layer, as the next n samples are
// made.
func (b *loopBank) watched(n int) bool {
	b.watch = max(b.watch-n, 0)
	return b.watch > 0
}

// loopRender makes the next n samples of the layers, if any sounds.
func (s *sound) loopRender(n int) {
	b := s.loop
	b.looping, b.watching = b.sounding(), b.watched(n)
	b.hand = b.loop.Taking(s.player.now())
	if !b.looping {
		return
	}
	for i := range b.layers {
		b.layers[i].render(&s.drums, n)
	}
}

// loopNext puts sample j of each layer in v and layers. k is the glide of
// their levels.
func (s *sound) loopNext(j int, k float64, v *[nSources]float64, layers *[looper.LayersMost][2]float64) {
	b := s.loop
	if !b.looping {
		return
	}
	for i := range layers {
		l, r := b.layers[i].at(j, k)
		layers[i], v[srcL1+i] = [2]float64{l, r}, (l+r)/2
	}
}

// loopWatched keeps a sample of each layer for the figures that draw one, ky
// being the Keys, with the layer they are played into.
func (s *sound) loopWatched(ky [2]float64, layers *[looper.LayersMost][2]float64) {
	b := s.loop
	if !b.watching {
		return
	}
	for i := range layers {
		l, r := layers[i][0], layers[i][1]
		if i == b.hand {
			l, r = l+ky[0], r+ky[1]
		}
		b.layers[i].heard.keep(float32(l), float32(r))
	}
}

// loopHeard is layer i's own sound, kept from the first look on. Called with
// the sound's lock held.
func (s *sound) loopHeard(i int) *rackBus {
	s.leadSet()
	s.loop.watch = loopWatchSamples
	b := &s.loop.layers[i].heard
	b.lead = s.rack.lead
	return b
}

// cellWindow is the newest n samples of what the cell being planned draws: a
// layer of the Looper's, or the rack's signal. Called with r.mu held.
func (r *Rack) cellWindow(n int) (left, right []float32) {
	if r.cellLayer == 0 {
		return r.sound.window(n)
	}
	r.sound.mu.Lock()
	defer r.sound.mu.Unlock()
	return r.sound.loopHeard(r.cellLayer - 1).window(n)
}

// loopFigure is model key drawn from layer i of the Looper alone, or nil for
// a model that is not drawn from sound. Called with r.mu held and cellOver
// set.
func (r *Rack) loopFigure(key string, i int) *attractor.Figure {
	if !attractor.LoopSweepable(key) {
		return nil
	}
	r.cellLayer = i + 1
	defer func() { r.cellLayer = 0 }()
	la := &r.sound.loop.layers[i]
	var f attractor.Figure
	switch key {
	case "stereo":
		if la.scope.scope == nil {
			la.scope.scope = attractor.NewStereoScope()
		}
		f, _, _ = r.stereoFigureOf(&la.scope)
	case "takens", "polar":
		f, _, _ = r.audioFigure(key)
	default:
		if la.view == nil {
			la.view = map[string]*soundFigureView{}
		}
		v := la.view[key]
		if v == nil {
			v = &soundFigureView{fig: attractor.NewSoundFigure(key)}
			la.view[key] = v
		}
		f, _ = r.soundFigureOf(key, v, func() [4][]float32 {
			r.sound.mu.Lock()
			defer r.sound.mu.Unlock()
			l, rt, next := r.sound.loopHeard(i).since(v.read[0])
			v.read[0] = next
			return [4][]float32{l, rt, make([]float32, len(l)), make([]float32, len(l))}
		})
	}
	return &f
}

func newLoopBank() *loopBank {
	b := &loopBank{}
	for i := range b.layers {
		b.layers[i] = loopLayer{keys: newKeyBank(), level: looper.LevelDefault / 100, gain: looper.LevelDefault / 100}
	}
	return b
}

// loopWire has the loop hear the Keys.
func (s *sound) loopWire() {
	s.loop = newLoopBank()
	s.loop.loop.Voice = func() string { return keysynth.Voice(s.keys.p, s.keys.lvl) }
	s.keys.struck = func(midi, at int, vel float64, dur int) {
		t := s.player.now() + float64(at-s.keys.clock)/sampleRate
		if dur < 0 {
			s.loop.loop.Strike(midi, keysynth.VelocityOf(vel), t)
			return
		}
		s.loop.loop.Pass(midi, keysynth.VelocityOf(vel), t, float64(dur)/sampleRate)
	}
	s.keys.letGo = func(midi int) { s.loop.loop.Release(midi, s.player.now()) }
}

// drumStruck strikes the Drums, for a hand or for a song, and has the loop
// hear it.
func (s *sound) drumStruck(note, vel, wait int, hand bool) bool {
	ok := s.drums.hit(note, vel, wait)
	if ok {
		s.loop.loop.Hit(note, vel, s.player.now()+float64(wait)/sampleRate, hand)
	}
	return ok
}

// beatNow is where the Matrix's clock is, at time now, and whether anything
// is lit for it to play.
func (m *matrix) beatNow(now float64) (looper.Beat, bool) {
	if !m.ticking() {
		return looper.Beat{}, false
	}
	if pads, drums := m.lit(); !m.clock && !pads && !drums {
		return looper.Beat{}, false
	}
	step := m.stepSeconds()
	return looper.Beat{
		At:    now + max(m.until, 0)/sampleRate - float64(m.columns%rhythm.GridPerBeat)*step,
		Count: m.columns / rhythm.GridPerBeat, Seconds: step * rhythm.GridPerBeat,
		PerBar: looper.PerBar(m.steps, m.beats),
	}, true
}

// loopDue starts the layers' notes of the next n samples. Called with the
// sound's lock held, before the player's clock moves past them.
func (s *sound) loopDue(n int) {
	b := s.loop
	now := s.player.now()
	s.loopClock(now)
	b.due = b.loop.Due(now, now+float64(n)/sampleRate, b.due[:0])
	for _, d := range b.due {
		la := &b.layers[d.Layer]
		wait := max(int(math.Round((d.At-now)*sampleRate)), 0)
		if d.Note.Drum {
			la.drums.p = s.drums.p
			la.drums.hit(int(d.Note.Key), int(d.Note.Velocity), wait)
			continue
		}
		if v := b.loop.Layer(d.Layer).Voice; v != la.voice {
			la.voiceSet(v)
		}
		la.keys.play(int(d.Note.Key), int(d.Note.Velocity), wait, int(math.Round(d.Dur*sampleRate)))
	}
}

// loopClock tells the loop where the Matrix is and how late the speakers are.
func (s *sound) loopClock(now float64) {
	l := &s.loop.loop
	if s.mat.restarted {
		s.mat.restarted = false
		l.DrumsStopped()
	}
	if beat, on := s.mat.beatNow(now); on {
		l.Drums(beat)
	} else {
		l.DrumsStopped()
	}
	s.leadSet()
	l.Lag = min(float64(s.heardLead)/sampleRate, looper.LagMost)
}

// voiceSet gives the layer's notes from now on the sound voice.
func (la *loopLayer) voiceSet(voice string) {
	la.voice = voice
	la.keys.p, la.keys.lvl = keysynth.ParamsOfVoice(voice)
	la.keys.retune()
}

// quiet lets go of everything the layer sounds and is about to.
func (la *loopLayer) quiet() {
	k := &la.keys
	live := k.voices[:0]
	for _, v := range k.voices {
		if v.wait > 0 {
			continue
		}
		v.strikes = nil
		v.release()
		live = append(live, v)
	}
	clear(k.voices[len(live):])
	k.voices = live
	hits := la.drums.hits[:0]
	for _, h := range la.drums.hits {
		if h.wait > 0 {
			continue
		}
		h.cut = h.n
		hits = append(hits, h)
	}
	la.drums.hits = hits
}

// render makes the layer's next n samples. The kit is the Drums bay's.
func (la *loopLayer) render(kit *drumBank, n int) {
	keysOn, drumsOn := la.keys.sounding(), len(la.drums.hits) > 0
	la.on = keysOn || drumsOn
	if !la.on {
		return
	}
	la.mid, la.hits = grown(la.mid, n), grown(la.hits, n)
	clear(la.mid)
	clear(la.hits)
	if keysOn {
		la.keys.render(la.mid, n)
	}
	if drumsOn {
		la.drums.p = kit.p
		la.drums.render(la.hits, n)
	}
}

// at is the layer's sample j of the buffer made last, left and right, at its
// level.
func (la *loopLayer) at(j int, glide float64) (l, r float64) {
	to := la.level
	if la.mute {
		to = 0
	}
	la.gain += (to - la.gain) * glide
	if !la.on {
		return 0, 0
	}
	l, r = la.keys.stereo.at(float64(la.mid[j]), j)
	d := float64(la.hits[j])
	return (l + d) * la.gain, (r + d) * la.gain
}

// sounding reports whether the loop needs the clock to run, or a layer still
// rings.
func (b *loopBank) sounding() bool {
	if s := b.loop.State(); s != looper.Empty && s != looper.Stopped {
		return true
	}
	for i := range b.layers {
		if b.layers[i].keys.sounding() || len(b.layers[i].drums.hits) > 0 {
			return true
		}
	}
	return false
}

// loopSet takes one of the Looper's controls. Called with r.mu and the
// sound's lock held.
func (r *Rack) loopSet(id string) (more [][2]string) {
	s := r.sound
	b := s.loop
	if i, ok := looper.LayerOf(id, looper.ControlLevel); ok {
		b.layers[i].level = r.number(id) / 100
		return nil
	}
	if i, ok := looper.LayerOf(id, looper.ControlMute); ok {
		b.layers[i].mute = r.value(id) == "1"
		return nil
	}
	if id == looper.ControlSnap {
		b.loop.Snap = int(r.number(id))
		return nil
	}
	if r.value(id) != "1" {
		return nil // a press springing back
	}
	s.loopPress(id)
	return [][2]string{{id, "0"}}
}

// loopPress presses the button id. Called with the sound's lock held.
func (s *sound) loopPress(id string) {
	b, now := s.loop, s.player.now()
	s.loopClock(now)
	switch id {
	case looper.ControlPress:
		s.touched = true
		b.loop.Press(now)
	case looper.ControlUndo:
		b.loop.Undo()
	case looper.ControlStop:
		b.loop.Stop(now)
	case looper.ControlClear:
		b.loop.Clear()
	default:
		if i, ok := looper.LayerOf(id, looper.ControlVoice); ok {
			b.loop.VoiceSet(i, b.loop.Voice())
		}
	}
	for i := range b.layers {
		if i >= b.loop.Layers() || !b.loop.Sounding() {
			b.layers[i].quiet()
		}
	}
}

// loopKit has the layers' drums rendered again with the Drums bay's.
func (s *sound) loopKit() {
	for i := range s.loop.layers {
		s.loop.layers[i].drums = drumBank{p: drumkit.Default(), cache: s.drums.cache}
	}
}
