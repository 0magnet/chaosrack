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

// Playing the beam costs about the same however many segments the figure has
// and however fast the beam goes, or a mesh takes longer to play than it lasts
// and the page never has a moment for anything else.
func TestTheBeamOfAMeshIsCheapToPlay(t *testing.T) {
	savedSpd := modelOut.speed
	defer func() { modelOut.speed = savedSpd }()
	modelOut.speed = 36
	const segments, chunks = 60000, 94
	var line []float32
	for i := range segments {
		a := float64(i) / 50
		line = append(line, float32(math.Cos(a)), float32(math.Sin(a)), float32(i)/segments, 0)
	}
	var p beamPath
	p.fromStrip(line, nil, 0, segments)
	placed := 0
	f := beamFrame{place: func(p [3]float32) [3]float64 {
		placed++
		return [3]float64{float64(p[0]), float64(p[1]), float64(p[2])}
	}}
	var v modelVoice
	var out [3][]float32
	for c := range out {
		out[c] = make([]float32, modelOutChunk)
	}
	for range chunks {
		v.beamRound(&out, modelOutChunk, 48000, &p, f)
	}
	if most := segments + 1 + 2*chunks*modelOutChunk; placed > most {
		t.Errorf("a second of it placed %d points, want no more than %d", placed, most)
	}
}

// A cell's own still solid is gone round as it was, until it is drawn anew.
func TestACellsStillSolidIsTracedOnce(t *testing.T) {
	i := max(grid.hand.cells.Cell(), 0)
	saved := stages.cells[i]
	defer func() { stages.cells[i] = saved }()
	s := &gridStage{model: "globe", run: NewGridModel("globe")}
	s.upload.stride, s.upload.verts, s.upload.indices = 3, []float32{0, 0, 0, 1, 0, 0, 1, 1, 0}, []uint16{0, 1, 1, 2, 2, 0}
	stages.cells[i] = s
	var v modelVoice
	var out [3][]float32
	for c := range out {
		out[c] = make([]float32, 64)
	}
	v.stageOut(&out, 64, 48000, "globe")
	if len(s.beam.pts) < 4 {
		t.Fatalf("%d points of the beam", len(s.beam.pts))
	}
	s.beam.pts[1][0] = 9
	v.stageOut(&out, 64, 48000, "globe")
	if s.beam.pts[1][0] != 9 {
		t.Error("it was made anew with nothing drawn")
	}
	s.traced = false
	v.stageOut(&out, 64, 48000, "globe")
	if s.beam.pts[1][0] == 9 {
		t.Error("it was not made anew once drawn")
	}
}
