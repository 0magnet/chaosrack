package subcmds

import (
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// An animation's frames are each their own moment, though a model draws them
// all on one surface.
func TestSoundFigureFramesDiffer(t *testing.T) {
	for _, key := range []string{"padic", "bands", "unitdist"} {
		silence := make([]float32, renderSampleRate)
		figs := soundFigureFrames(attractor.NewSoundFigure(key), silence, silence, 3, len(silence))
		for i := 1; i < len(figs); i++ {
			if slices.Equal(figs[i].Surface.Verts, figs[i-1].Surface.Verts) {
				t.Errorf("%s: frame %d is frame %d again", key, i, i-1)
			}
		}
	}
}
