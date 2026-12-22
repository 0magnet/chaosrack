//go:build js && wasm && !canvasonly

package attractor

// The spectrogram's controls: everything the original audioprism can be told,
// as knobs.
//
// It had none. The mode rendered whatever audioprism-go's package defaults
// happened to be and there was no way to ask it for anything else — not a
// window function, not a magnitude window, not even a transform size — while
// the original has offered all of it from the command line and the keyboard
// since its first release. A port that renders one fixed configuration is a
// screenshot of the thing it is a port of.
//
// The seven here are the original's seven: --dft-size, --overlap, --window,
// --colors, --magnitude-scale, --magnitude-min, --magnitude-max. Its remaining
// options are about a window and a canvas — width, height, orientation,
// fullscreen — which this panel already governs by other means.
//
// The knobs themselves, what they tell audioprism-go and the column pipeline
// are SpectroControls and SpectroFeed (spectrofeed.go), which a native rack
// runs too.

import (
	"github.com/0magnet/chaosrack/pkg/audiosrc"
)

var spectCtl = *NewSpectroControls()

// The last three are lookup tables from perceptually uniform maps, added
// upstream in audioprism-go. Appended rather than reordered: the knob
// position is persisted as an index.
//
// spectColNames is the colormap order the MAP ring and pkg/colormap's maps
// both follow. The spectrogram no longer has a knob of its own to label with
// it — it reads the ring — but the order is still the contract between the
// library's tables and ours, so it is named here where the library is
// imported.
var spectColNames = []string{"heat", "blue", "grayscale", "turbo", "viridis", "magma"}

// applySpectSettings applies the knobs (SpectroControls.Apply), and rebuilds
// the texture when the transform size has changed.
func (s *SpectroControls) applySpectSettings() {
	if s.Apply() {
		spect.resizeSpectrogram()
	}
}

// monoMode turns the knob into the fold the source applies.
func (s *SpectroControls) monoMode() audiosrc.MonoMode {
	switch pick(s.chanF, len(spectChanNames)) {
	case 1:
		return audiosrc.MonoLeft
	case 2:
		return audiosrc.MonoRight
	default:
		return audiosrc.MonoMix
	}
}

// applySpectChannel pushes the knob to the source. The source folds as frames
// arrive rather than on read, so this only has to happen when the knob moves —
// but it is cheap, and calling it per frame means there is no separate place
// that has to remember to.
func applySpectChannel() {
	type monoSetter interface{ SetMonoMode(audiosrc.MonoMode) }
	if s, ok := aud.ensureAudioSource().(monoSetter); ok {
		s.SetMonoMode(spectCtl.monoMode())
	}
}
