package keysynth

import (
	"math"
	"testing"
)

const toneRate = 48000

// toned is a sine of hz at 0.8 through t for a second, once it has settled.
func toned(t Voicing, hz float64) []float32 {
	s := NewToneSound(toneRate)
	x, levels := make([]float32, 2*toneRate), make([]float64, 2*toneRate)
	for i := range x {
		x[i], levels[i] = float32(0.25*0.8*math.Sin(2*math.Pi*hz*float64(i)/toneRate)), 0.25
	}
	s.Run(t, levels, x, nil)
	return x[toneRate:]
}

// strayDB is how much of a second x is not at a multiple of hz, in decibels
// against all of it.
func strayDB(x []float32, hz int) float64 {
	n, all, tones := float64(len(x)), 0.0, 0.0
	for _, v := range x {
		all += float64(v) * float64(v)
	}
	for k := 0; k*hz < toneRate/2; k++ {
		var c, s float64
		for i, v := range x {
			sin, cos := math.Sincos(2 * math.Pi * float64(k*hz) * float64(i) / toneRate)
			c, s = c+float64(v)*cos, s+float64(v)*sin
		}
		p := 2 * (c*c + s*s) / n
		if k == 0 {
			p /= 2
		}
		tones += p
	}
	return 10 * math.Log10(max(all-tones, all*1e-14)/all)
}

// The synth's own sawtooth has 32 dB between its tones and what folds back at
// 1 kHz, and 28 at 2 kHz: the drive and the fold are cleaner than that.
func TestTheToneFoldsBackLessThanTheSawtoothDoes(t *testing.T) {
	for _, c := range []struct {
		hz   int
		most float64
	}{{263, -60}, {997, -40}, {2093, -28}} {
		for _, v := range []Voicing{{Drive: 0.5}, {Drive: 1}, {Fold: 0.5}, {Fold: 1}, {Drive: 1, Fold: 1}} {
			got := strayDB(toned(v, float64(c.hz)), c.hz)
			t.Logf("%d Hz, %+v: %.1f dB", c.hz, v, got)
			if got > c.most {
				t.Errorf("%d Hz, %+v: %.1f dB, want at most %.0f", c.hz, v, got, c.most)
			}
		}
	}
}

func TestTheToneAtRestChangesNoSample(t *testing.T) {
	x := toned(Voicing{}, 440)
	for i, v := range x {
		if v != float32(0.25*0.8*math.Sin(2*math.Pi*440*float64(i+toneRate)/toneRate)) {
			t.Fatalf("sample %d is changed", i)
		}
	}
}

// Turned from end to end and off again at once, it makes no step a loud sine
// bent as much does not have, and it is out of the way in a tenth of a second.
func TestTheToneKnobsMakeNoClick(t *testing.T) {
	s := NewToneSound(toneRate)
	const block, hz = 480, 110
	levels := make([]float64, block)
	for i := range levels {
		levels[i] = 1
	}
	last, step, n := 0.0, 0.0, 0
	run := func(v Voicing, blocks int) {
		for range blocks {
			x := make([]float32, block)
			for i := range x {
				x[i] = float32(0.8 * math.Sin(2*math.Pi*hz*float64(n)/toneRate))
				n++
			}
			s.Run(v, levels, x, nil)
			for _, y := range x {
				step, last = max(step, math.Abs(float64(y)-last)), float64(y)
			}
		}
	}
	run(Voicing{Drive: 0.6}, 50)
	steady := step
	step = 0
	run(Voicing{}, 20)
	if !s.Resting(Voicing{}) {
		t.Error("it is still at work a while after it was turned off")
	}
	run(Voicing{Drive: 0.6}, 50)
	if step > 1.2*steady {
		t.Errorf("turning it steps %.4f, steady it steps %.4f", step, steady)
	}
}

func BenchmarkTone(b *testing.B) {
	s := NewToneSound(toneRate)
	x, levels := make([]float32, toneRate), make([]float64, toneRate)
	for i := range x {
		x[i], levels[i] = float32(0.2*math.Sin(float64(i)*0.05)), 0.25
	}
	for b.Loop() { // a second of sound
		s.Run(Voicing{Drive: 0.5, Fold: 0.5}, levels, x, nil)
	}
}

// The mouth lets through what its vowel has and little of what lies between.
func TestTheMouthSingsItsVowel(t *testing.T) {
	level := func(mouth, hz float64) float64 {
		all := 0.0
		for _, v := range toned(Voicing{Vowel: 1, Mouth: mouth}, hz) {
			all += float64(v) * float64(v) / toneRate
		}
		return 10 * math.Log10(all/0.02) // against the sine without it
	}
	for i, v := range vowels {
		mouth := float64(i) / 2
		low, second := level(mouth, v[0].hz), level(mouth, v[1].hz)
		if between := level(mouth, math.Sqrt(v[0].hz*v[1].hz)); between > second || between > low-6 {
			t.Errorf("vowel %d: %.1f dB at its first, %.1f at its second and %.1f between", i, low, second, between)
		}
		if low < 6 || low > 10 {
			t.Errorf("vowel %d has %.1f dB at its first", i, low)
		}
	}
}

// A drive or a fold that comes on while a note sounds starts from the note, with
// no sample past what it ends at.
func TestTheToneComesOnWithoutASpike(t *testing.T) {
	for _, v := range []Voicing{{Drive: 0.25}, {Fold: 0.55}, {Drive: 0.5, Fold: 0.5}} {
		for start := range 100 {
			s := NewToneSound(toneRate)
			x, levels := make([]float32, 4800), make([]float64, 4800)
			for i := range x {
				x[i], levels[i] = float32(0.2*math.Sin(0.05*float64(i+start))), 0.25
			}
			s.Run(v, levels, x, nil)
			for i, y := range x {
				if math.Abs(float64(y)) > 0.3 {
					t.Fatalf("%+v begun at sample %d of a note at 0.2: sample %d is %v", v, start, i, y)
				}
			}
		}
	}
}
