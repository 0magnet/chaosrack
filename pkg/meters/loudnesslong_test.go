package meters

import (
	"math"
	"math/rand"
	"slices"
	"testing"
)

// loudnessExact is the integrated loudness and the range of 100 ms blocks,
// every window kept and sorted.
func loudnessExact(blocks []float64) (integrated, lra float64) {
	windows := func(per int) (out []float64) {
		for i := 0; i+per <= len(blocks); i++ {
			var s float64
			for _, b := range blocks[i : i+per] {
				s += b
			}
			if s /= float64(per); loudnessOf(s) > absGateLUFS {
				out = append(out, s)
			}
		}
		return out
	}
	mean := func(xs []float64) float64 {
		var s float64
		for _, x := range xs {
			s += x
		}
		return s / float64(len(xs))
	}
	above := func(xs []float64, gate float64) (out []float64) {
		for _, x := range xs {
			if loudnessOf(x) > loudnessOf(mean(xs))+gate {
				out = append(out, x)
			}
		}
		return out
	}
	st := above(windows(shortMS/stepMS), lraRelGateLU)
	slices.Sort(st)
	at := func(p float64) float64 {
		x := p * float64(len(st)-1)
		i := min(int(x), len(st)-2)
		return loudnessOf(st[i]) + (x-float64(i))*(loudnessOf(st[i+1])-loudnessOf(st[i]))
	}
	return loudnessOf(mean(above(windows(blockMS/stepMS), relGateLU))), at(0.95) - at(0.10)
}

// A long measurement costs what a short one does, and reads as one that kept
// every block would.
func TestALongMeasurementKeepsItsSize(t *testing.T) {
	const sr = 8000
	m := NewLoudnessMeter(sr)
	block := make([]float32, sr*stepMS/1000)
	for k := range block {
		block[k] = float32(0.2 * math.Sin(float64(k)*0.4))
	}
	for range 60 * 1000 / stepMS {
		m.Add(block, block)
	}
	if n := testing.AllocsPerRun(100, func() { m.Add(block, block); m.Result() }); n != 0 {
		t.Errorf("a minute in, a block and a reading allocate %g times", n)
	}
}

// What is counted into bins reads as what is kept whole, for programs that
// wander across both gates, silence included.
func TestTheCountsReadAsTheBlocksDo(t *testing.T) {
	for seed := range int64(20) {
		rng := rand.New(rand.NewSource(seed)) //nolint:gosec // G404: the same programs each run
		m := NewLoudnessMeter(48000)
		var blocks []float64
		level, spread := -20.0, 0.2+rng.Float64()*3
		for range 3000 {
			level = min(max(level+rng.NormFloat64()*spread, -90), 0)
			ms := math.Pow(10, level/10)
			blocks = append(blocks, ms)
			m.blockAdd(ms)
		}
		r := m.Result()
		integrated, lra := loudnessExact(blocks)
		if math.Abs(r.Integrated-integrated) > 0.01 || math.Abs(r.LRA-lra) > 0.03 {
			t.Errorf("program %d reads %.3f LUFS and %.3f LU, want %.3f and %.3f", seed, r.Integrated, r.LRA, integrated, lra)
		}
	}
}
