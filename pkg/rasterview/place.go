package rasterview

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/colormap"
)

// Place is how far up its map the gradient colors a point that is at t of what the
// color follows, 0 to 1, as MAP's window, the shift, the drift and the reverse have it.
// Round the hues, which have no ends, it is 0 at red and 1 half way round.
func (g Gradient) Place(t float32) float32 {
	at := g.index(clamp01(t))
	if g.Colors == 4 {
		at -= float32(math.Floor(float64(at)))
		return 1 - float32(math.Abs(float64(2*at-1)))
	}
	return clamp01(at)
}

// index is where on its map t is: a turn round the hues, or a place from 0 to 1.
func (g Gradient) index(t float32) float32 {
	if g.Reverse {
		t = 1 - t
	}
	// The palette's turn with time: kept going one way along the figure
	// whichever way the map runs, and folded at the ends (pkg/colormap).
	if g.Colors == 4 {
		drift := g.Drift
		if g.Reverse {
			drift = -drift
		}
		return t*g.Freq + g.Phase + g.Shift + drift
	}
	if g.Colors >= 5 {
		t *= g.Freq // the colormap's window, folded below
	}
	t += g.Shift
	if g.Drift != 0 || g.Shift != 0 || g.Colors >= 5 {
		t = colormap.DriftIndex(t, g.Drift, g.Reverse)
	}
	return t
}
