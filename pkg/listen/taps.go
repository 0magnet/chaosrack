package listen

import (
	"fmt"
	"strings"
)

// Tap is a point inside a rack an observation can hear instead of the
// speakers (pkg/rackmcp's listen, audio_capture and perform_observe), and
// what is there.
type Tap struct {
	Name string
	Says string
}

// TapSpeakers is what the speakers play, which an observation hears unless
// it asks for another point.
const TapSpeakers = "speakers"

// Taps are the points, the speakers first. A two-sided point is heard as
// stereo, its left and right; a one-sided one is the same on both.
var Taps = []Tap{
	{TapSpeakers, "what the speakers play (the default)"},
	{"rack", "RACK L and R, the rack's own signal that the meters, the audio models and the scopes read"},
	{"mod", "MOD A and B, the Mixer's sends to modulation"},
	{"capture", "CAP L and R, the audio coming in, whether or not the Mixer sends it anywhere"},
	{"gen1", "generator 1 alone, at its level"},
	{"gen2", "generator 2 alone, at its level"},
	{"gen3", "generator 3 alone, at its level"},
	{"gen4", "generator 4 alone, at its level"},
	{"model-x", "the model's x out"},
	{"model-y", "the model's y out"},
	{"model-z", "the model's z out"},
	{"keys", "the Keys"},
	{"drums", "the Drums, and the Matrix's drum steps"},
	{"matrix", "the Matrix's pads"},
	{"sounds", "SOUNDS: the games' blips and the models' own sounds"},
	{"scene", "a playing scene's sound, L and R"},
}

// TapNamed is the tap name says, the speakers for "" or "master", or an
// error that lists the names.
func TapNamed(name string) (string, error) {
	switch name {
	case "", "master":
		return TapSpeakers, nil
	}
	names := make([]string, len(Taps))
	for i, t := range Taps {
		if t.Name == name {
			return name, nil
		}
		names[i] = t.Name
	}
	return "", fmt.Errorf("source %q is not one of %s", name, strings.Join(names, ", "))
}

// TapsSaid is every tap's name and what it is, for a tool's description.
func TapsSaid() string {
	parts := make([]string, len(Taps))
	for i, t := range Taps {
		parts[i] = t.Name + " (" + t.Says + ")"
	}
	return strings.Join(parts, "; ")
}
