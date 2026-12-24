package attractor

import "github.com/0magnet/chaosrack/pkg/keysynth"

// VoiceCurveScreen is the id of the Voice module's screen.
const VoiceCurveScreen = "voice-curve"

// VoiceCurveLine is one line on it, in its own pixels.
type VoiceCurveLine struct {
	Points       [][2]float64
	Width, Alpha float64
}

// VoiceCurveLines is what the screen shows, w by h: the axes, and the level
// that comes out of the drive and the fold for each that goes in, from a full
// note's lowest to its highest.
func VoiceCurveLines(t keysynth.Voicing, w, h float64) []VoiceCurveLine {
	const most = 1.15 // the levels at the edges
	put := func(x, y float64) [2]float64 { return [2]float64{(x/most + 1) / 2 * w, (1 - y/most) / 2 * h} }
	thin := WanderLineWidth(h)
	curve := make([][2]float64, int(w)+1)
	for i := range curve {
		x := (2*float64(i)/w - 1) * most
		curve[i] = put(x, t.Curve(x))
	}
	return []VoiceCurveLine{
		{[][2]float64{put(-most, 0), put(most, 0)}, thin, 0.25},
		{[][2]float64{put(0, -most), put(0, most)}, thin, 0.25},
		{curve, 1.6 * thin, 1},
	}
}
