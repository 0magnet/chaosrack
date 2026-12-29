//go:build js && wasm && !canvasonly

package attractor

import (
	"github.com/0magnet/chaosrack/pkg/basin"
	"github.com/0magnet/chaosrack/pkg/cardwork"
	"github.com/0magnet/chaosrack/pkg/solidfractal"
)

// pageCard is the graphics card the page's maps and solids are counted on, where
// there is one.
var pageCard cardwork.Card

var (
	basinCard = basin.Card{Card: &pageCard}
	solidCard = solidfractal.Card{Card: &pageCard}
)

func basinPrepare(e *basin.Explorer) {
	if basinCard.Ready() {
		e.Atlas = basin.Atlas{Side: basin.CardSide, First: 16}
		e.Settler = basinCard.Settle
	}
}

func solidPrepare(s *solidfractal.Solid) {
	s.Again = true // a picture is in its texture before the next is painted
	if solidCard.Ready() {
		s.Side, s.SideCell = 720, 384
		s.Sight, s.SightSide = solidCard.Sight, solidCard.Side
	}
}
