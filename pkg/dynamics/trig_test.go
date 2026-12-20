package dynamics

import (
	"math"
	"testing"
)

// sinFast and cosFast give math.Sin and math.Cos's own bits, so a flow that
// calls them integrates exactly as before.
func TestTrigFastIsMathBitForBit(t *testing.T) {
	check := func(x float64) {
		t.Helper()
		if s, want := sinFast(x), math.Sin(x); math.Float64bits(s) != math.Float64bits(want) {
			t.Fatalf("sinFast(%v) = %v, math.Sin %v", x, s, want)
		}
		if c, want := cosFast(x), math.Cos(x); math.Float64bits(c) != math.Float64bits(want) {
			t.Fatalf("cosFast(%v) = %v, math.Cos %v", x, c, want)
		}
	}
	for x := -2000.0; x <= 2000; x += 3.1e-3 {
		check(x)
		check(float64(float32(x)))
	}
	for _, x := range []float64{0, math.Copysign(0, -1), math.Pi, -math.Pi / 2, math.Pi / 4, 1 << 29, -(1 << 29), 1e300, math.Inf(1), math.Inf(-1), math.NaN(), math.SmallestNonzeroFloat64} {
		if math.IsNaN(x) {
			if !math.IsNaN(sinFast(x)) || !math.IsNaN(cosFast(x)) {
				t.Errorf("NaN gave %v %v", sinFast(x), cosFast(x))
			}
			continue
		}
		check(x)
	}
}
