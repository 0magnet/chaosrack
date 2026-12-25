package attractor

import (
	"image/color"
	"math"
	"testing"

	sg "github.com/0magnet/audioprism-go/pkg/spectrogram"
)

// A sound has the same columns, as many a second and with its tone in the same
// row, at whatever rate it comes: audioprism's.
func TestTheSpectrogramIsTheSameAtAnyRate(t *testing.T) {
	const seconds, hz = 2, 3000
	for _, sr := range []int{sg.SampleRate, 44100, 48000} {
		ctl := NewSpectroControls()
		ctl.Apply()
		var f SpectroFeed
		f.Reset(SpectroSize())
		x := make([]float32, seconds*sr)
		for i := range x {
			x[i] = float32(math.Sin(2 * math.Pi * hz * float64(i) / float64(sr)))
		}
		f.Add(x, sr)
		f.Step(ctl, func(mag float64) color.Color { return color.Gray{Y: uint8(min(mag, 255))} })
		if got, want := len(f.queue), seconds*sg.SampleRate/sg.StepSize; got < want-1 || got > want {
			t.Errorf("at %d there are %d columns, want about %d", sr, got, want)
		}
		col, peak := f.queue[len(f.queue)/2], 0
		for y := range len(col) / 4 {
			if col[4*y] > col[4*peak] {
				peak = y
			}
		}
		if want := hz * sg.FFTSize / sg.SampleRate; peak < want-1 || peak > want+1 {
			t.Errorf("at %d the tone is in row %d, want %d", sr, peak, want)
		}
	}
}
