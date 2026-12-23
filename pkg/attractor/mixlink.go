package attractor

import (
	"strconv"
	"strings"
)

// LinkMixer is the Mixer's key in a link: every pin that differs from the
// rack as it starts, as row.source, with :gain when the gain is not 1 —
// rr.g2:-0.5 — and a pin taken away as gain 0.
const LinkMixer = "mx"

// mixPinMax is the most a pin's gain can be either way.
const mixPinMax = 1

// MixLinkPins are the pins a link's Mixer value names, without what is not a
// pin.
func MixLinkPins(v string) []MixPin {
	var pins []MixPin
	for p := range strings.SplitSeq(v, ",") {
		name, gain, given := strings.Cut(p, ":")
		row, source, ok := strings.Cut(name, ".")
		if !ok {
			continue
		}
		g := 1.0
		if given {
			f, err := strconv.ParseFloat(gain, 32)
			if err != nil || f != f {
				continue
			}
			g = max(-mixPinMax, min(mixPinMax, f))
		}
		pins = append(pins, MixPin{row, source, float32(g)})
	}
	return pins
}
