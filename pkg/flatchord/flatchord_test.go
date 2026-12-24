package flatchord

import (
	"math"
	"math/cmplx"
	"testing"
)

// The choices kept are choices for their count, and as flat as the page says:
// the loudness stays between a third and one and a half times its mean, and gets
// nowhere near as high as the plain chord's, which is the root of the count.
func TestFlatSignsAreFlat(t *testing.T) {
	for count := CountMin; count <= CountMax; count++ {
		s := SignsFlat(count)
		if count < 64 && s>>count != 0 {
			t.Errorf("%d: signs %x for more harmonics than there are", count, s)
		}
		low, high := s.Swing(count)
		if count >= 7 && (low < 0.3 || high > 1.49) {
			t.Errorf("%d harmonics swing from %v to %v", count, low, high)
		}
		if _, plain := SignsPlain.Swing(count); math.Abs(plain-math.Sqrt(float64(count))) > 1e-9 {
			t.Errorf("%d plain harmonics get to %v", count, plain)
		}
	}
}

// Every choice of signs has the same power.
func TestSignsKeepThePower(t *testing.T) {
	for _, count := range []int{2, 13, 36, 64} {
		for _, s := range []Signs{SignsPlain, SignsFlat(count), SignsShapiro(count), SignsRandom(count, 1), SignsRandom(count, 7)} {
			sum := 0.0
			around := s.Around(count, 256)
			for _, v := range around {
				sum += real(v)*real(v) + imag(v)*imag(v)
			}
			if power := sum / 256; math.Abs(power-float64(count)) > 1e-9 {
				t.Errorf("%d harmonics by %x have the power %v", count, s, power)
			}
		}
	}
}

// Around is the sum it says, a harmonic at a time.
func TestAroundIsTheSum(t *testing.T) {
	const count, steps = 9, 40
	s := SignsFlat(count)
	for i, got := range s.Around(count, steps) {
		want := complex128(0)
		for k := range count {
			term := cmplx.Rect(1, 2*math.Pi*float64(i*(k+1))/steps)
			if s>>k&1 == 1 {
				term = -term
			}
			want += term
		}
		if cmplx.Abs(got-want) > 1e-12 {
			t.Fatalf("place %d is %v, want %v", i, got, want)
		}
	}
}

// Shapiro's signs begin + + + - + + - +, and at 2, 4, 8 up to 64 harmonics
// never pass the root of 2 times the mean, which is a theorem.
func TestShapiroSigns(t *testing.T) {
	if s := SignsShapiro(8); s != 1<<3|1<<6 {
		t.Errorf("they begin %b", s)
	}
	for count := 2; count <= 64; count *= 2 {
		if _, high := SignsShapiro(count).Swing(count); high > math.Sqrt2+1e-9 {
			t.Errorf("%d harmonics get to %v", count, high)
		}
	}
}

// The coin's throws differ from each other, and spike higher than the flat
// choice.
func TestRandomSignsSpike(t *testing.T) {
	seen := map[Signs]bool{}
	_, flat := SignsFlat(36).Swing(36)
	higher := 0
	for pick := 1; pick <= PickMax; pick++ {
		s := SignsRandom(36, pick)
		if seen[s] || s>>36 != 0 {
			t.Errorf("throw %d is %x", pick, s)
		}
		seen[s] = true
		if _, high := s.Swing(36); high > 1.2*flat {
			higher++
		}
	}
	if higher < PickMax*3/4 {
		t.Errorf("only %d of %d throws spike", higher, PickMax)
	}
}
