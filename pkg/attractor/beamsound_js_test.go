//go:build !canvasonly

package attractor

import (
	"math"
	"testing"
)

// The beam's sound has the circuit as its period: a unit square drawn at a
// given speed repeats every perimeter/speed seconds, and X and Y keep the
// square's proportions (a fixed scale, not one per channel).
func TestTheBeamSoundsItsCircuit(t *testing.T) {
	saved, savedSpd, savedLvl := beam.path, modelOut.speed, modelOut.level
	defer func() { beam.path, modelOut.speed, modelOut.level = saved, savedSpd, savedLvl }()
	beam.path = beamPath{}
	beam.path.fromStrip([]float32{-0.5, -0.5, 0, 0, 0.5, -0.5, 0, 0, 0.5, 0.5, 0, 0, -0.5, 0.5, 0, 0, -0.5, -0.5, 0, 0}, nil, 0, 5)
	modelOut.speed, modelOut.level = 0, 100
	const sr = 48000.0
	period := 4 / beamSpeed() * sr // samples round a perimeter of 4
	var v modelVoice
	var out [3][]float32
	n := int(math.Ceil(period * 3))
	for c := range out {
		out[c] = make([]float32, n)
	}
	v.beamOut(&out, n, sr)
	lo, hi := float32(1), float32(-1)
	for i := range n {
		lo, hi = min(lo, out[0][i], out[1][i]), max(hi, out[0][i], out[1][i])
		if j := i + int(math.Round(period)); j < n && math.Abs(float64(out[0][j]-out[0][i])) > 0.05 {
			t.Fatalf("x at %d is %v and one circuit later %v: period %v samples", i, out[0][i], out[0][j], period)
		}
	}
	if math.Abs(float64(lo)+0.5) > 0.01 || math.Abs(float64(hi)-0.5) > 0.01 {
		t.Errorf("swing %v..%v, want the square's ±0.5", lo, hi)
	}
}

// A figure with a waveform of its own sounds as that until the beam draws it,
// and carries on from one buffer into the next.
func TestFigureCyclesSound(t *testing.T) {
	savedMode, savedSpd, savedLvl := run.selectedMode, modelOut.speed, modelOut.level
	defer func() { run.selectedMode, modelOut.speed, modelOut.level = savedMode, savedSpd, savedLvl }()
	run.selectedMode, modelOut.speed, modelOut.level = "elliptic", -24, 100
	const sr = 44000.0 // 400 samples to a round, at 110 Hz
	var v modelVoice
	var out [3][]float32
	var all, other []float32
	for range 8 {
		v.render(&out, 100, sr)
		all, other = append(all, out[0]...), append(other, out[1]...)
	}
	high := float32(0)
	for i := range 400 {
		high = max(high, all[i], other[i])
		if d := math.Abs(float64(all[i] - all[i+400])); d > 1e-3 {
			t.Fatalf("sample %d and one round later differ by %v", i, d)
		}
		if d := math.Abs(float64(all[i] - all[i+1])); d > 0.05 {
			t.Fatalf("a step of %v at %d", d, i)
		}
	}
	if high < 0.9*float32(cycleLevel(NewSoundFigure("elliptic").(CycledFigure).Cycle())) {
		t.Errorf("it reaches %v at full level", high)
	}
}
