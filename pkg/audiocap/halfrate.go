//go:build !js

package audiocap

import "math"

// halfRate makes a stream of half the rate, interleaved in channels. The
// sound server does it too, some 5 ms later: it asks its filter for a cycle at
// a time. This one is behind by half its taps, 0.5 ms at 48 kHz.
type halfRate struct {
	channels int
	taps     []float32
	past     []float32
	odd      int // the frame of the next output in past
}

// halfRateTaps are the filter's, a windowed sinc that passes 8 kHz of 48 and
// is 60 dB down from 14.5.
const halfRateTaps = 47

func newHalfRate(channels int) *halfRate {
	h := &halfRate{channels: channels, taps: make([]float32, halfRateTaps)}
	sum := 0.0
	w := make([]float64, halfRateTaps)
	for i := range w {
		x := float64(i - halfRateTaps/2)
		s := 0.5
		if x != 0 {
			s = math.Sin(math.Pi*x/2) / (math.Pi * x)
		}
		a := 2 * math.Pi * float64(i+1) / (halfRateTaps + 1)
		w[i] = s * (0.42 - 0.5*math.Cos(a) + 0.08*math.Cos(2*a))
		sum += w[i]
	}
	for i := range w {
		h.taps[i] = float32(w[i] / sum)
	}
	h.past = make([]float32, (halfRateTaps-1)*channels)
	return h
}

// next is p at half the rate, good until the next call.
func (h *halfRate) next(dst, p []float32) []float32 {
	h.past = append(h.past, p...)
	frames := len(h.past) / h.channels
	at := h.odd
	for ; at+halfRateTaps <= frames; at += 2 {
		for c := range h.channels {
			v := float32(0)
			for i, g := range h.taps {
				v += g * h.past[(at+i)*h.channels+c]
			}
			dst = append(dst, v)
		}
	}
	used := min(at, frames)
	h.odd = at - used
	h.past = h.past[:copy(h.past, h.past[used*h.channels:])]
	return dst
}
