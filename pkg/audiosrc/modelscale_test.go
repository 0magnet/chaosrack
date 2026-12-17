package audiosrc

import (
	"math"
	"testing"
)

// An orbit that escapes and comes back is heard at full level within half a
// second, not after many seconds of near silence, and the escape itself,
// huge or not a number, is not followed.
func TestModelOutComesBackAfterAnEscape(t *testing.T) {
	const rate, n = 48000.0, 512
	var m ModelScale
	var out [3][]float32
	for c := range out {
		out[c] = make([]float32, n)
	}
	at := 0
	run := func(sec float64, f func(i int) float32) (peak float64) {
		for range int(sec*rate) / n {
			for c := range out {
				for i := range out[c] {
					out[c][i] = f(at + i)
				}
			}
			at += n
			m.Scale(&out, n, 1, rate)
			for _, v := range out[0] {
				if math.IsNaN(float64(v)) {
					t.Fatal("a NaN reached the output")
				}
				peak = math.Max(peak, math.Abs(float64(v)))
			}
		}
		return peak
	}
	orbit := func(i int) float32 { return float32(10 * math.Sin(2*math.Pi*220*float64(i)/rate)) }
	run(1, orbit)
	run(0.5, func(i int) float32 { return float32(3000 * math.Sin(2*math.Pi*220*float64(i)/rate)) })
	run(0.1, func(int) float32 { return float32(math.NaN()) })
	run(0.1, func(int) float32 { return 1e9 })
	run(0.5, orbit)
	if p := run(0.5, orbit); p < 0.7 {
		t.Errorf("a second after the orbit came back it peaks at %.3f", p)
	}
}
