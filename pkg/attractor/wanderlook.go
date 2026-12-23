package attractor

import "github.com/0magnet/chaosrack/pkg/wander"

// Wander's screen (pkg/wander), as the page (wander_js.go) and a native rack
// both draw it: the whole path dimly, the beam's trail over it, and the beam.

const (
	// WanderBlockHz is the corner of the highpass before
	// the speakers, which a voltage that hardly moves would hold to one side.
	WanderBlockHz = 8
	// WanderBlockQ is its Q in decibels.
	WanderBlockQ = -3.01
	// WanderPathAlpha is how lit the path is.
	WanderPathAlpha = 0.16
	wanderMargin    = 0.09
	wanderParts     = 8
)

// WanderBeam is the beam's color.
var WanderBeam = [3]uint8{89, 224, 142}

// WanderPlace is where p, each coordinate -1 to 1 with y up, is on a screen w
// by h.
func WanderPlace(p [2]float64, w, h float64) [2]float64 {
	k := 0.5 - wanderMargin
	return [2]float64{w * (0.5 + k*p[0]), h * (0.5 - k*p[1])}
}

// WanderLineWidth is a line's width on a screen h high.
func WanderLineWidth(h float64) float64 { return max(h/150, 0.8) }

// WanderTrailPart is a stretch of the trail and how lit it is.
type WanderTrailPart struct {
	From, To int
	Alpha    float64
}

// WanderTrailParts cuts a trail of n places in stretches, the newest the
// brightest.
func WanderTrailParts(n int) []WanderTrailPart {
	var out []WanderTrailPart
	for i := range wanderParts {
		from, to := i*(n-1)/wanderParts, (i+1)*(n-1)/wanderParts
		if to > from {
			share := float64(i+1) / wanderParts
			out = append(out, WanderTrailPart{from, to + 1, 0.9 * share * share})
		}
	}
	return out
}

// IsWanderModSource reports whether a route's source is one of Wander's
// voltages. Like the model's, it has no spectrum, so the band EQ is skipped.
func IsWanderModSource(name string) bool { return wander.Column(name) >= 0 }

// WanderModValue is a voltage, -1 to 1, as a route takes its source, 0 to 1.
func WanderModValue(v float64) float32 { return float32(v+1) / 2 }
