package attractor

import (
	"math"
	"testing"
)

// noteWave is n samples of MIDI key with harmonics falling as 1/k, as a
// string's do, the kth scaled by tilt^k.
func noteWave(key float64, rate, n int, tilt float64) []float32 {
	hz := 440 * math.Pow(2, (key-69)/12)
	x := make([]float32, n)
	for k := 1; k <= 6; k++ {
		if hz*float64(k) > float64(rate)/2 {
			break
		}
		amp := 0.3 * math.Pow(tilt, float64(k)) / float64(k)
		for i := range x {
			x[i] += float32(amp * math.Sin(2*math.Pi*hz*float64(k*i)/float64(rate)))
		}
	}
	return x
}

// classOff is how far, in semitones and round the octave, slot v is from the
// pitch class of key.
func classOff(v float32, key float64) float64 {
	d := math.Mod(float64(v)*12-key+120, 12)
	return min(d, 12-d)
}

// A note is its pitch class whatever the octave, the timbre, the sample rate
// or the length of the window.
func TestTheNoteSourceReadsTheNote(t *testing.T) {
	out := make([]float32, audioColorLUTSize)
	for _, rate := range []int{12000, 24000, 48000} {
		for key := 38; key <= 90; key++ {
			for _, tilt := range []float64{0.5, 1, 1.3} {
				var p notePitch
				p.fill(noteWave(float64(key), rate, rate*85/1000, tilt), rate, out)
				for i, v := range out {
					if d := classOff(v, float64(key)); d > 0.35 {
						t.Fatalf("%d Hz, key %d, tilt %.1f: slot %d is %.2f semitones off", rate, key, tilt, i, d)
					}
				}
			}
		}
	}
}

// Two notes along one trail are two colors, in order.
func TestTheNoteSourceFollowsTheTrail(t *testing.T) {
	const rate = 48000
	x := append(noteWave(60, rate, rate/5, 1), noteWave(67, rate, rate/5, 1)...)
	out := make([]float32, audioColorLUTSize)
	var p notePitch
	p.fill(x, rate, out)
	if d := classOff(out[2], 60); d > 0.35 {
		t.Errorf("the start is %.2f semitones from C", d)
	}
	if d := classOff(out[len(out)-3], 67); d > 0.35 {
		t.Errorf("the end is %.2f semitones from G", d)
	}
}

// Noise and silence hold the note before them, and are the middle of the
// ramp when there has been none.
func TestTheNoteSourceHolds(t *testing.T) {
	const rate = 48000
	out := make([]float32, audioColorLUTSize)
	noise := make([]float32, rate/10)
	seed := uint32(1)
	for i := range noise {
		seed = seed*1664525 + 1013904223
		noise[i] = float32(int32(seed)) / (1 << 32) //nolint:gosec // a noise generator's wrap
	}
	var p notePitch
	p.fill(noise, rate, out)
	if out[0] != 0.5 {
		t.Errorf("noise with no note before it reads %.2f", out[0])
	}
	p.fill(noteWave(64, rate, rate/10, 1), rate, out)
	p.fill(noise, rate, out)
	if d := classOff(out[5], 64); d > 0.35 {
		t.Errorf("noise after E is %.2f semitones from it", d)
	}
	p.fill(make([]float32, rate/10), rate, out)
	if d := classOff(out[5], 64); d > 0.35 {
		t.Errorf("silence after E is %.2f semitones from it", d)
	}
	p.fill(nil, rate, out) // nothing at all is no crash
}

func BenchmarkNoteSource(b *testing.B) {
	x := noteWave(57, 48000, 48000*85/1000, 1)
	out := make([]float32, audioColorLUTSize)
	var p notePitch
	for b.Loop() {
		p.fill(x, 48000, out)
	}
}
