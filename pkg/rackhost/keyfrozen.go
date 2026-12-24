package rackhost

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// SHP's frozen position: a moment of the rack's signal, played by the Keys
// (attractor.FrozenSound), as the page's keysfrozen_js.go.

// frozenNext is wave oscillator o's next sample of the frozen sound at hz.
func (v *keyVoice) frozenNext(o *waveOsc, hz float64) float64 {
	f := v.frozen
	if f == nil {
		return 0
	}
	x := f.At(o.ph)
	o.ph = math.Mod(o.ph+hz/f.Hz*float64(f.Rate)/sampleRate, float64(len(f.Loop)))
	return x
}

// frozenShape reports whether SHP is at frozen, where FREEZE is a sound's.
func (r *Rack) frozenShape() bool {
	return r.value(attractor.OutlineShapeID) == keysynth.ShapeFrozen
}

// frozenPress is a press of FREEZE there: it takes the newest moment of the
// rack's sound, or lets go of the one there is. Called with r.mu held.
func (r *Rack) frozenPress() error {
	var f *attractor.FrozenSound
	var err error
	if r.sound.keys.frozen == nil {
		l, rt := r.sound.window(int(attractor.FrozenHeardSeconds * sampleRate))
		f, err = attractor.FrozenSoundOf(l, rt, sampleRate)
	}
	s := r.sound
	s.mu.Lock()
	s.outlineErr = err
	for _, k := range s.keyBanks() {
		k.frozen = f
	}
	s.mu.Unlock()
	if f != nil && r.number("syn-wave") == 0 && r.number("syn-wav2") == 0 {
		if err := r.set("syn-preset", keysynth.ShapeFrozen); err != nil {
			return err
		}
	}
	return r.freezeShow()
}

// freezeShow has the FREEZE switch say whether there is a frozen sound, or at
// SHP's other positions a frozen outline. Called with r.mu held.
func (r *Rack) freezeShow() error {
	on := "0"
	if r.frozenShape() && r.sound.keys.frozen != nil || !r.frozenShape() && r.value(attractor.OutlineFrozenID) != "" {
		on = "1"
	}
	r.outlineQuiet = true
	defer func() { r.outlineQuiet = false }()
	return r.set(attractor.OutlineFreezeID, on)
}

// keyBanks are all that play the Synth bay: the Keys, the Matrix's pads and
// the Looper's layers. Called with the sound's lock held.
func (s *sound) keyBanks() []*keyBank {
	banks := []*keyBank{&s.keys, &s.mat.synth}
	for i := range s.loop.layers {
		banks = append(banks, &s.loop.layers[i].keys)
	}
	return banks
}
