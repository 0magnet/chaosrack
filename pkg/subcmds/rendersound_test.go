package subcmds

import (
	"math"
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// An animation's frames are each their own moment, though a model draws them
// all on one surface or path.
func TestSoundFigureFramesDiffer(t *testing.T) {
	note := make([]float32, renderSampleRate)
	for i := len(note) / 3; i < len(note); i++ {
		hz := 261.63
		if i > 2*len(note)/3 {
			hz = 392
		}
		note[i] = float32(0.3 * math.Sin(2*math.Pi*hz*float64(i)/renderSampleRate))
	}
	for _, key := range attractor.SoundFigures {
		if key == "flame" {
			continue // it stands still, whatever is heard
		}
		if key == "string" {
			continue // at rest until a hand plays it
		}
		figure := attractor.NewSoundFigure(key)
		if key == "vibration" {
			figure.Set("vibration-follow", 1) // off, it rings in the mode its knobs say
		}
		figs := soundFigureFrames(figure, note, note, 3, len(note))
		for i := 1; i < len(figs); i++ {
			if slices.Equal(figs[i].Points, figs[i-1].Points) && slices.Equal(figs[i].Lights, figs[i-1].Lights) {
				t.Errorf("%s: frame %d is frame %d again", key, i, i-1)
			}
		}
	}
}
