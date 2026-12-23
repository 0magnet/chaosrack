//go:build js && wasm && !canvasonly

package attractor

import (
	"slices"
	"testing"
)

// The source sweep of the Stereo Embedding, which every source colors, steps
// through the audio-fed sources by their names, in the order it always had,
// and then the note, the axes and the trail.
func TestSweepColorSourcesAreTheAudioSources(t *testing.T) {
	want := []int{
		gradientSourceAudio, gradientSourceLevel, gradientSourceDB,
		gradientSourceCorr, gradientSourceSide, gradientSourceBalance,
		gradientSourcePosition, gradientSourceFlux, gradientSourcePitch,
		gradientSourceNote, 0, 1, 2, 3,
	}
	if got := SweepColorSources("stereo"); !slices.Equal(got, want) {
		t.Errorf("SweepColorSources(stereo) = %v, want %v", got, want)
	}
}
