package scene

import "math"

// The panel as a scene brings it up (scenekit.RackRise), the same in the page
// and in a render.

// The page's drawer: how deep it opens on a window as wide.
const (
	rackDrawerDepth = 560.0
	rackDrawerWidth = 1920.0
	// rackDrawerShare is the most of the height a render gives the panel.
	rackDrawerShare = 0.54
)

// RackPanelDepth is how many pixels of a frame w by h the panel covers once it
// is up.
func RackPanelDepth(w, h int) int {
	return int(math.Round(min(rackDrawerDepth/rackDrawerWidth*float64(w), rackDrawerShare*float64(h))))
}

// RackShade is how much of the panel's depth, from the bottom of the picture
// up, comes out of the dark while the panel is up as far as up: its rows light
// one after another as they rise, and all are lit when it is there.
func RackShade(up float64) float64 {
	up = min(max(up, 0), 1)
	return min(0.9*(1-up), up)
}
