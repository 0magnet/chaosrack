package keysynth

import (
	"math"
	"testing"
)

const roomRate = 48000

// click is n samples with one at the start.
func click(n int) []float32 {
	out := make([]float32, n)
	out[0] = 1
	return out
}

// The echo comes back at its time and again as loud as the feedback says.
func TestRoomEcho(t *testing.T) {
	r := Room{Echo: 0.8, Time: 0.1, Feedback: 0.5}
	out := click(roomRate / 2)
	NewRoomSound(roomRate).Add(r, out)
	for i, want := range []float64{1, 0.8, 0.4, 0.2} {
		if got := float64(out[i*4800]); math.Abs(got-want) > 1e-6 {
			t.Errorf("at %d00 ms the click is %v, want %v", i, got, want)
		}
	}
}

// The reverb has the power of what goes in, and falls 60 dB over SIZE.
func TestRoomReverb(t *testing.T) {
	for _, size := range []float64{0.5, 2} {
		ir := ReverbImpulse(roomRate, size)
		power := func(from, to float64) (sum float64) {
			for _, x := range ir[int(from*size*roomRate):int(to*size*roomRate)] {
				sum += float64(x) * float64(x)
			}
			return sum
		}
		if p := power(0, 1); math.Abs(p-1) > 1e-3 {
			t.Errorf("size %v: the reverb's power is %v, want 1", size, p)
		}
		fall := 10 * math.Log10(power(0.1, 0.2)/power(0.7, 0.8))
		if fall < 30 || fall > 48 { // 36 dB, and the damping takes the highs sooner
			t.Errorf("size %v: it falls %.1f dB over 0.6 of its size, want about 36", size, fall)
		}
	}
}

// Both off leave the notes as they are, and nothing rings.
func TestRoomOff(t *testing.T) {
	s := NewRoomSound(roomRate)
	r := Room{Time: 0.3, Feedback: 0.4, Size: 2}
	out := click(100)
	s.Add(r, out)
	if out[0] != 1 || out[50] != 0 || s.Ringing(r) {
		t.Error("a room that is off is heard")
	}
	r.Echo = 1
	s.Add(r, out)
	if !s.Ringing(r) {
		t.Error("the echo of a click does not ring")
	}
	for range 60 {
		s.Add(r, make([]float32, roomRate/10))
	}
	if s.Ringing(r) {
		t.Error("the echo rings for ever")
	}
}
