package attractor

import (
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/testpattern"
)

// What the Video bay's channels have on, as a link and both racks have it.

// VideoChannelSources is what is on each channel: a model's key, videoChannelTest and
// the number of a pattern, or "" for what no link says.
type VideoChannelSources [VideoChannels]string

const videoChannelTest = "TEST"

// VideoChannelsStart is what the channels have on as they are first seen on the faces.
var VideoChannelsStart = VideoChannelSources{"globe", "lorenz", "torus", "halvorsen", "aizawa", "thomas"}

// VideoChannelsText is channel at, from 0, at the knobs and what is on them, for a link.
func VideoChannelsText(at int, on VideoChannelSources) string {
	most := VideoCubeSides // as many as links have always had
	for i, source := range on {
		if source != "" {
			most = max(most, i+1)
		}
	}
	return strconv.Itoa(at+1) + "." + strings.Join(on[:most], ",")
}

// VideoChannelsRead is VideoChannelsText back. What it does not know is "".
func VideoChannelsRead(text string) (at int, on VideoChannelSources, ok bool) {
	first, rest, _ := strings.Cut(text, ".")
	at, err := strconv.Atoi(first)
	if err != nil || at < 1 || at > VideoChannels {
		return 0, on, false
	}
	models := InsideModels("")
	names := strings.Split(rest, ",")
	for i := range on {
		if i >= len(names) {
			break
		}
		if _, test := VideoChannelPattern(names[i]); test || slices.Contains(models, names[i]) {
			on[i] = names[i]
		}
	}
	return at - 1, on, true
}

// VideoChannelPatternText is test pattern p among the sources.
func VideoChannelPatternText(p testpattern.Pattern) string {
	return videoChannelTest + strconv.Itoa(int(p)+1)
}

// VideoChannelPattern is the test pattern that a source is, and whether it is one.
func VideoChannelPattern(source string) (testpattern.Pattern, bool) {
	number, test := strings.CutPrefix(source, videoChannelTest)
	n, err := strconv.Atoi(number)
	if !test || err != nil || n < 1 || n > int(testpattern.Count) {
		return 0, false
	}
	return testpattern.Pattern(n - 1), true
}
