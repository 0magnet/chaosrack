//go:build js && wasm && !canvasonly

package attractor

import (
	"slices"
	"testing"
)

// The source sweep steps through the audio-fed sources by their names.
func TestSweepColorSourcesAreTheAudioSources(t *testing.T) {
	want := []int{
		gradientSourceAudio, gradientSourceLevel, gradientSourceDB,
		gradientSourceCorr, gradientSourceSide, gradientSourceBalance,
		gradientSourcePosition, gradientSourceFlux, gradientSourcePitch,
	}
	if !slices.Equal(SweepColorSources, want) {
		t.Errorf("SweepColorSources = %v, want %v", SweepColorSources, want)
	}
}
