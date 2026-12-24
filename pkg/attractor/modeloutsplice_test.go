package attractor

import (
	"math"
	"testing"
)

// A change of what Model Out plays has no step in it, and comes up to the new
// signal's level without going over it, however the blocks fall.
func TestModelOutChangesWithoutAStep(t *testing.T) {
	const rate = 48000.0
	var s ModelOutSplice
	var heard []float32
	play := func(of string, level float32, blocks int) {
		for range blocks {
			var out [3][]float32
			for c := range out {
				out[c] = make([]float32, 512)
				for i := range out[c] {
					out[c][i] = level
				}
			}
			s.Join(of, &out, 512, rate)
			heard = append(heard, out[0]...)
		}
	}
	play("lorenz", 0.6, 4)
	if heard[0] != 0.6 {
		t.Errorf("the first model begins at %v, want it as it is", heard[0])
	}
	play("B harmony", -0.6, 2) // changed again within the join
	play("C henon", 0.5, 20)
	step, most := 0.0, 0.0
	for i := 1; i < len(heard); i++ {
		step = max(step, math.Abs(float64(heard[i]-heard[i-1])))
		most = max(most, math.Abs(float64(heard[i])))
	}
	if step > 0.01 {
		t.Errorf("a change steps by %.3f from one sample to the next", step)
	}
	if most > 0.61 {
		t.Errorf("a change is louder than either: %.3f", most)
	}
	if got := heard[len(heard)-1]; got != 0.5 {
		t.Errorf("after the change it plays %v, want 0.5", got)
	}
}
