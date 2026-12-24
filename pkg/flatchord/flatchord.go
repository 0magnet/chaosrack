// Package flatchord is a chord of the first harmonics of one note, all equally
// strong, each added or taken away. How loud it is from moment to moment hangs
// on the choice of the signs alone.
package flatchord

import (
	"math"
	"math/bits"
	"math/cmplx"
)

const (
	// CountMin is the least number of harmonics.
	CountMin = 2
	// CountMax is the most.
	CountMax = 64
)

// Signs are the choice for each harmonic, from the lowest at bit 0: a bit that
// is set takes its harmonic away.
type Signs uint64

// SignsPlain adds every harmonic.
const SignsPlain Signs = 0

// SignsFlat are for count harmonics the flattest choice we found.
func SignsFlat(count int) Signs { return signsFlat[min(max(count, CountMin), CountMax)-CountMin] }

// SignsShapiro are H. Shapiro's and W. Rudin's: a harmonic is taken away where
// its place written in twos, counted from 0, has two ones side by side an odd
// number of times.
func SignsShapiro(count int) (s Signs) {
	for k := range count {
		if bits.OnesCount(uint(k&(k>>1)))%2 == 1 {
			s |= 1 << k
		}
	}
	return s
}

// SignsRandom are throw number pick of a coin for each harmonic.
func SignsRandom(count, pick int) Signs {
	// The mixing of SplitMix64 (S. Vigna, https://prng.di.unimi.it/splitmix64.c).
	z := uint64(pick) * 0x9e3779b97f4a7c15 //nolint:gosec // any bits will do
	z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
	z = (z ^ z>>27) * 0x94d049bb133111eb
	z ^= z >> 31
	return Signs(z) & (1<<(count-1)<<1 - 1)
}

// Around is the sum at places steps evenly round one cycle: its real part is
// the sound, and how far from 0 it is how loud the chord is at that moment.
func (s Signs) Around(count, steps int) []complex128 {
	out := make([]complex128, steps)
	for i := range out {
		step := cmplx.Rect(1, 2*math.Pi*float64(i)/float64(steps))
		sum := complex128(0)
		for k := count - 1; k >= 0; k-- { // Horner's rule
			sign := complex(1, 0)
			if s>>k&1 == 1 {
				sign = -1
			}
			sum = sum*step + sign
		}
		out[i] = sum * step
	}
	return out
}

// Swing is how quiet and how loud the chord gets, 1 being its mean power.
func (s Signs) Swing(count int) (low, high float64) {
	low = math.Inf(1)
	for _, v := range s.Around(count, 32*count) {
		low, high = min(low, cmplx.Abs(v)), max(high, cmplx.Abs(v))
	}
	mean := math.Sqrt(float64(count))
	return low / mean, high / mean
}
