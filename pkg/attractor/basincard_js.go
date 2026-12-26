//go:build js && wasm && !canvasonly

package attractor

import "github.com/0magnet/chaosrack/pkg/basin"

// basinCard is the graphics card the page's Basins of Attraction run on, where
// there is one.
var basinCard basin.Card

func basinPrepare(e *basin.Explorer) {
	if basinCard.Ready() {
		e.Atlas = basin.Atlas{Side: basin.CardSide, First: 16}
		e.Settler = basinCard.Settle
	}
}
