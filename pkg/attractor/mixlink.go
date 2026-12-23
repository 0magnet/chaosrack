package attractor

import (
	"math"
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

// MixGainText says a pin's gain in words: "all of it", "50% of it", "50% of
// it, upside down" or "off".
func MixGainText(gain float64) string {
	share := strconv.FormatFloat(math.Abs(gain)*100, 'f', 0, 64) + "% of it"
	switch {
	case gain == 0:
		return "off"
	case math.Abs(gain) == 1:
		share = "all of it"
	}
	if gain < 0 {
		return share + ", upside down"
	}
	return share
}
