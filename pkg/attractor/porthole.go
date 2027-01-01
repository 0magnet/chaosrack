package attractor

import "math"

// The porthole: lines that are kept and have a video's colors are a window on the video,
// which opens as they sweep, and has the video as it is now all over.

// PortholeOpen reports whether lines that are kept are one, with SRC at src.
func PortholeOpen(src int) bool { return src == gradientSourceCamera }

// PersistsInside reports whether TRAIL's persist and PERSIST's M keep the lines of the
// model inside on the picture, rather than what the picture is on, with shown on the screen.
func PersistsInside(shown string, inside bool) bool {
	return inside && (shown == modelVideo.Key || shown == modelVideoCube.Key)
}

// PersistKeep is how much of a picture is left after seconds: all with TRAIL on persist,
// and with PERSIST's M on so much that it is gone after its life.
func PersistKeep(trail, model bool, life, seconds float64) float64 {
	switch {
	case trail:
		return 1
	case model && life > 0:
		return math.Exp(-math.Log(50) * max(seconds, 0) / life)
	}
	return 0
}

// PortholeColor is what a place shows that the front half of the model lights by front and
// the back half by back, the back being the video's negative. All are from 0 to 1.
func PortholeColor(video [3]float64, front, back float64) (out [3]float64) {
	for i, v := range video {
		out[i] = v*front + (1-v)*back*(1-front)
	}
	return out
}
