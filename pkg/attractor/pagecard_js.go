//go:build js && wasm && !canvasonly

package attractor

import (
	"github.com/0magnet/chaosrack/pkg/basin"
	"github.com/0magnet/chaosrack/pkg/cardwork"
)

// pageCard is the graphics card the page's maps are counted on, where
// there is one.
var pageCard cardwork.Card

var (
	basinCard = basin.Card{Card: &pageCard}
)

func basinPrepare(e *basin.Explorer) {
	if basinCard.Ready() {
		e.Atlas = basin.Atlas{Side: basin.CardSide, First: 16}
		e.Settler = basinCard.Settle
	}
}
