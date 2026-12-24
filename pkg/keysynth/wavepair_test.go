package keysynth

import (
	"math"
	"testing"
)

// naive is shape at phase x, as an oscillator makes it, its own steps uncut.
func naive(shape string, x float64) float64 {
	x -= math.Floor(x)
	switch shape {
	case "triangle":
		return 2 / math.Pi * math.Asin(math.Sin(2*math.Pi*x))
	case "square":
		if x < 0.5 {
			return 1
		}
		return -1
	case "sawtooth":
		return 2*x - 1
	}
	return math.Sin(2 * math.Pi * x)
}

// A cycle is the wave gone round ratio times and begun again, but for its
// offset: compared by its mean square, and at places away from its steps.
func TestTheCycleIsTheWaveRestarted(t *testing.T) {
	var made WaveTables
	for _, shape := range []string{"sine", "triangle", "square", "sawtooth"} {
		for _, ratio := range []float64{1, 1.5, 2, 2.996, 7.3} {
			cycle := made.Cycle(shape, ratio, wavePairMost)
			const n = 20000
			mean := 0.0
			for i := range n {
				mean += naive(shape, ratio*(float64(i)+0.5)/n) / n
			}
			off := 0.0
			for i := range n {
				ph := (float64(i) + 0.5) / n
				d := WaveCycleAt(cycle, ph) - (naive(shape, ratio*ph) - mean)
				off += d * d / n
			}
			// What the harmonics cut off had: 2/(π²·harmonics) for each step of 2.
			steps := 2*ratio + 1
			if most := math.Sqrt(steps*2/(math.Pi*math.Pi*wavePairMost)) + 0.002; math.Sqrt(off) > most {
				t.Errorf("%s at %v is %.3f off, want at most %.3f", shape, ratio, math.Sqrt(off), most)
			}
		}
	}
}

func TestSyncIsOffForWhatHasNoCycle(t *testing.T) {
	p := ParamsOfState("syn-sync=12&syn-ring=1&syn-det2=0")
	if p.SyncRatio() != 2 || p.RingPeak() == 0 || p.Waves(100)[1].Hz != 100 {
		t.Error("an octave up is not twice round")
	}
	for _, shape := range []string{"organ", "noise", ShapeOutline} {
		p.Shape = shape
		if p.SyncRatio() != 0 || p.RingPeak() != 0 {
			t.Errorf("%s is synced", shape)
		}
	}
}

func BenchmarkWaveCycle(b *testing.B) {
	for b.Loop() {
		new(WaveTables).Cycle("triangle", 7.3, 512)
	}
}
