package scene

import (
	"fmt"
	"math"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// SetCrossfadeDefault is how long a set's scenes cross when it does not
// say, in seconds, as render's --crossfade.
const SetCrossfadeDefault = 2.0

// SetPlaySeconds is how long a scene plays in a set, its fades counted in:
// each when given, else its loop, else its Plan's Seconds, else its track of
// trackSeconds.
func SetPlaySeconds(plan scenekit.Plan, source string, trackSeconds, each float64) (float64, error) {
	switch {
	case each > 0:
		return each, nil
	case plan.LoopSeconds > 0:
		return plan.LoopSeconds, nil
	case plan.Seconds > 0:
		return plan.Seconds, nil
	case trackSeconds > 0:
		return trackSeconds, nil
	}
	return 0, fmt.Errorf("how long does %s play? it is not a loop and carries no track: give the set a length for each", source)
}

// SetGains are the gains of the scene a crossfade leaves and the one it
// brings, x of the way through it: equal power, so the overlap is no
// quieter, as render's set crosses its sound.
func SetGains(x float64) (out, in float64) {
	x = min(max(x, 0), 1)
	return math.Cos(x * math.Pi / 2), math.Sin(x * math.Pi / 2)
}

// SetVoiceGain is the gain of a scene in a set at time t: rising through a
// crossfade in that starts at fadeIn and falling through one out that
// starts at fadeOut, each fade seconds long.
func SetVoiceGain(t, fadeIn, fadeOut, fade float64) float64 {
	if fade <= 0 {
		if t >= fadeOut {
			return 0
		}
		return 1
	}
	g := 1.0
	if x := (t - fadeIn) / fade; x < 1 {
		_, in := SetGains(x)
		g *= in
	}
	if x := (t - fadeOut) / fade; x > 0 {
		out, _ := SetGains(x)
		g *= out
	}
	return g
}
