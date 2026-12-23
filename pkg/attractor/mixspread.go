package attractor

// The Mixer's SPREAD: the Keys' voices dealt across RACK L, RACK R, MOD A and
// MOD B, one to each in turn (keysynth.SpreadDeal), in place of all of them
// on every row the Keys are pinned to. The speakers play the Keys whole
// either way.

// MixSpreadID is SPREAD's control, and MixSpreadKey its key in a link.
const (
	MixSpreadID  = "mixer-spread"
	MixSpreadKey = "ysp"
)

// MixSpreadNames are its positions.
var MixSpreadNames = []string{"off", "on"}

// mixSpreadRows are the rows the voices are dealt to, in turn.
var mixSpreadRows = [...]string{"rl", "rr", "ma", "mb"}

// MixPin is a pin of the Mixer, by its row and column, at a gain.
type MixPin struct {
	Row, Source string
	Gain        float32
}

// MixSpreadPins are the pins turning SPREAD sets: on, the Keys to all four
// rows and the capture off RACK, since it hears the speakers and with them
// the whole chord; off, as the rack starts.
func MixSpreadPins(on bool) []MixPin {
	keys, capture := float32(0), float32(1)
	if on {
		keys, capture = 1, 0
	}
	pins := []MixPin{{"rl", "cl", capture}, {"rr", "cr", capture}}
	for _, row := range mixSpreadRows {
		pins = append(pins, MixPin{row, "ky", keys})
	}
	return pins
}
