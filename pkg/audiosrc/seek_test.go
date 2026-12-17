package audiosrc

import (
	"math"
	"testing"
)

// A generator sought e samples in plays what its speaker's loop plays e
// samples after the node started.
func TestSeekPutsAGeneratorWhereItsLoopIs(t *testing.T) {
	for _, w := range []int{WaveSweep, WavePulse, WaveSine} {
		f := NewFuncGen()
		f.SetWave(OscX, w)
		f.SetAmp(OscX, 1)
		loop := StimLoop(w, f.SampleRate())
		const e = 100_000
		f.Seek(OscX, e)
		var out [OscCount]float64
		for k := range 50 {
			f.Next(&out)
			var want float64
			if loop != nil {
				want = float64(loop[(e+k)%len(loop)])
			} else {
				want = math.Sin(2 * math.Pi * f.Freq(OscX) * float64(e+k) / float64(f.SampleRate()))
			}
			if math.Abs(out[OscX]-want) > 1e-3 {
				t.Fatalf("wave %d, sample %d after the seek: %.4f, want %.4f", w, k, out[OscX], want)
			}
		}
	}
}
