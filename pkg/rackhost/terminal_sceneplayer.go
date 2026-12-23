//go:build sceneplayer

package rackhost

import (
	"image"

	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// The standalone scene player's build (cmd/chaosrack-player, with the
// sceneplayer tag) leaves the terminal demos out too, and the terminal
// libraries they bring (shell_none.go has the shells).

type animView struct{}

func (a *animView) close() {}

func (r *Rack) animFigure() *rasterview.Quad { return shellAbsent() }

// shellAbsent is a terminal's screen with nothing on it.
func shellAbsent() *rasterview.Quad {
	h := texHalf
	return &rasterview.Quad{
		Pic: image.NewRGBA(image.Rect(0, 0, 4, 3)),
		BL:  [3]float64{-h * 4 / 3, -h, 0}, BR: [3]float64{h * 4 / 3, -h, 0}, TL: [3]float64{-h * 4 / 3, h, 0},
	}
}
