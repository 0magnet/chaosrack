package rackhost

import (
	"image"
	"image/color"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/wander"
)

// Wander (pkg/wander): a chaotic flow as three slow voltages. They are three
// columns of the Mixer, three sources of the Mod matrix, and what the Synth
// bay's notes are moved by. Nothing is worked out until one of them is used.
type wanderBank struct {
	*wander.Player
	made [3][]float32 // a buffer's worth of the voltages
	on   bool         // they are made for the samples being made
	last time.Time    // when they were last made with the sound
	// block keeps the speakers from being held to one side.
	block [3]biquad
}

func newWanderBank() wanderBank {
	b := wanderBank{Player: wander.NewPlayer()}
	for c := range b.block {
		b.block[c] = newHighpassAt(attractor.WanderBlockHz, attractor.WanderBlockQ)
	}
	return b
}

// wanderSounds reports whether the sound uses the voltages: a pin of the
// Mixer's, or notes they move. Called with the sound's lock held.
func (s *sound) wanderSounds() bool {
	for c := range wander.Columns {
		if s.uses(srcW+c) || s.pins[0][srcW+c].At() != 0 || s.pins[1][srcW+c].At() != 0 {
			return true
		}
	}
	if s.keys.p.Swayed() {
		return true
	}
	for i := range s.loop.layers {
		if k := &s.loop.layers[i].keys; k.p.Swayed() && k.sounding() {
			return true
		}
	}
	return false
}

// wanderRender makes the voltages for the next n samples, for every bank of
// notes to read, if the sound uses them.
func (s *sound) wanderRender(n int) {
	w := &s.wander
	if w.on = s.wanderSounds(); w.on {
		w.Render(&w.made, n, sampleRate)
		w.last = s.now()
	}
	banks := [2 + len(s.loop.layers)]*keyBank{&s.keys, &s.mat.synth}
	for i := range s.loop.layers {
		banks[2+i] = &s.loop.layers[i].keys
	}
	for _, k := range banks {
		k.wander = nil
		if w.on {
			k.wander = &w.made
		}
	}
}

// wanderNext puts sample j of the voltages in v. It gives them as the speakers
// have them, and what the Mixer's pins send each speaker.
func (s *sound) wanderNext(j int, v *[nSources]float64) (heard [3]float64, left, right float64) {
	w := &s.wander
	if !w.on {
		return heard, 0, 0
	}
	for c := range heard {
		x := float64(w.made[c][j])
		v[srcW+c] = x
		heard[c] = w.block[c].next(x)
		left += heard[c] * s.spkNow[0][srcW+c]
		right += heard[c] * s.spkNow[1][srcW+c]
	}
	return heard, left, right
}

// wanderAt is the voltages at sample j of the buffer being made, zero while
// nothing makes them.
func (k *keyBank) wanderAt(j int) *[3]float64 {
	if k.wander == nil || !k.p.Swayed() {
		return &wanderStill
	}
	for c := range k.wander {
		k.wanderNow[c] = float64(k.wander[c][j])
	}
	return &k.wanderNow
}

var wanderStill [3]float64

// wanderLook is the voltages as they are heard now, or, with nothing using
// them, where they stand. Called with r.mu held.
func (r *Rack) wanderLook() [3]float64 {
	routed := false
	for _, m := range r.mod.routes {
		routed = routed || m.on() && wander.Column(m.channel) >= 0
	}
	s := r.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	w := &s.wander
	if !routed && !s.wanderSounds() {
		w.Rest()
		return w.Now()
	}
	s.leadSet()
	now := s.now()
	return w.Look(float64(now.UnixNano())/1e9, float64(s.rack.lead)/sampleRate, w.on && now.Sub(w.last) < speakersIdleAfter)
}

// wanderSet reads one of the module's controls. Called with r.mu and the
// sound's lock held.
func (r *Rack) wanderSet(id string) (more [][2]string) {
	w := &r.sound.wander
	switch id {
	case wander.ControlFlow:
		w.FlowSet(r.value(id))
	case wander.ControlRate:
		w.RateSet(wander.RateOfKnob(r.number(id)))
	case wander.ControlLoop:
		w.LoopSet(int(r.number(id)))
	case wander.ControlFreeze:
		w.FreezeSet(r.value(id) == "1")
	case wander.ControlRestart:
		if r.value(id) == "1" { // and not springing back
			w.Restart()
			return [][2]string{{id, "0"}}
		}
	}
	return nil
}

// swayDestSet reads the selector id if it is one of the voltages' into p.
func (r *Rack) swayDestSet(p *keysynth.Params, id string) bool {
	i := keysynth.SwayControl(id)
	if i < 0 || id != keysynth.SwayControls[i].Dest {
		return false
	}
	p.Sway[i].Dest = r.value(id)
	return true
}

// wanderFrame is the module's screen, w by h. Called with r.mu held.
func (r *Rack) wanderFrame(w, h int) *image.RGBA {
	r.wanderLook()
	s := r.sound
	s.mu.Lock()
	path, trail := s.wander.Shape(), s.wander.Trail()
	s.mu.Unlock()
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	fillRGBA(m, scopeDark, 1)
	put := func(p [2]float64) [2]float64 { return attractor.WanderPlace(p, float64(w), float64(h)) }
	line := func(ps [][2]float64, width, alpha float64) {
		pts := make([][2]float64, len(ps))
		for i, p := range ps {
			pts[i] = put(p)
		}
		strokePolyline(m, pts, width, wanderBeam, alpha)
	}
	k := attractor.WanderLineWidth(float64(h))
	line(path, k, attractor.WanderPathAlpha)
	for _, part := range attractor.WanderTrailParts(len(trail)) {
		line(trail[part.From:part.To], 1.6*k, part.Alpha)
	}
	at := put(trail[len(trail)-1])
	strokePolyline(m, [][2]float64{{at[0] - 0.1, at[1]}, {at[0] + 0.1, at[1]}}, 9*k, wanderBeam, 0.3)
	strokePolyline(m, [][2]float64{{at[0] - 0.1, at[1]}, {at[0] + 0.1, at[1]}}, 4.5*k, wanderSpot, 1)
	return m
}

var (
	wanderBeam = color.RGBA{attractor.WanderBeam[0], attractor.WanderBeam[1], attractor.WanderBeam[2], 255}
	wanderSpot = color.RGBA{230, 255, 240, 255}
)
