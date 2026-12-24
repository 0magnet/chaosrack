package rackhost

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/keysynth"
	loudness "github.com/0magnet/chaosrack/pkg/listen"
)

// feedTake is what the speakers get in sec seconds.
func feedTake(r *Rack, sec float64) (left, right []float32) {
	s := r.sound
	for range int(sec * sampleRate / loopBlock) {
		l, rt := make([]float32, loopBlock), make([]float32, loopBlock)
		s.mu.Lock()
		s.render(l, rt)
		s.mu.Unlock()
		left, right = append(left, l...), append(right, rt...)
	}
	return left, right
}

func feedSwitch(r *Rack, on bool, amount float64, p keysynth.Voicing) {
	s := r.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	p.Feed = amount
	s.feed.on, s.keys.p.Voicing = on, p
}

// Figures are heard through the synth with no key down, under the ceiling
// however the knobs are, and a switch off is silence.
func TestTheFigurePlaysThroughTheSynth(t *testing.T) {
	for _, model := range []string{"lorenz", "rossler", "chua"} {
		for _, p := range []keysynth.Voicing{{}, {Drive: 1, Fold: 1}, {Drive: 1, Vowel: 1, Mouth: 0.5}} {
			r := newRack(t)
			if err := r.ModelSelect(model); err != nil {
				t.Fatal(err)
			}
			set(t, r, "mo-spd", "12", "mo-lvl", "100", "keys-lvl", "100")
			feedSwitch(r, true, 1, p)
			if !r.sound.heard() {
				t.Errorf("%s: the speakers are not told of it", model)
			}
			l, rt := feedTake(r, 3)
			lufs, _ := loudness.Loudness(loudness.Capture{Rate: sampleRate, L: l, R: rt})
			t.Logf("%s, %+v: %.1f LUFS", model, p, lufs)
			if lufs > -16 || lufs < -60 {
				t.Errorf("%s, %+v is at %.1f LUFS", model, p, lufs)
			}
			for i := range l {
				if max(l[i], -l[i], rt[i], -rt[i]) > keysynth.FeedPeak+1e-6 {
					t.Fatalf("%s: a sample of %v and %v", model, l[i], rt[i])
				}
			}
			feedSwitch(r, false, 1, p)
			l, rt = feedTake(r, 0.5)
			for i := int(keysynth.FeedOff*sampleRate) + 1; i < len(l); i++ {
				if l[i] != 0 || rt[i] != 0 {
					t.Fatalf("%s sounds %d samples after it is off", model, i)
				}
			}
			if r.sound.heard() {
				t.Errorf("%s: the speakers are kept on by it", model)
			}
		}
	}
}
