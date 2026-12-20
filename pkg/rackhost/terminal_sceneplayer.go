//go:build sceneplayer

package rackhost

import (
	"image"

	"github.com/gdamore/tcell/v3"

	"github.com/0magnet/chaosrack/pkg/racktui"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// The standalone scene player's build (cmd/chaosrack-player, with the
// sceneplayer tag) leaves the terminal models out: the shells, the desk and
// the terminal demos, and the shell, JavaScript and terminal libraries
// they bring. There each draws a blank screen. The page and native keep
// them (desk.go, hostterm.go, termanim.go, textscene.go, vterm.go).

type animView struct{}

func (a *animView) close() {}

func (r *Rack) animFigure() *rasterview.Quad { return terminalBlank() }

type shellView struct{}

func (r *Rack) shellOf(key string) *shellView {
	if key == "terminal" {
		return &r.websh
	}
	return &r.shell
}

func (sh *shellView) figure() *rasterview.Quad { return terminalBlank() }

type deskView struct{}

func newDesk() deskView { return deskView{} }

func (d *deskView) sync() {}

func (d *deskView) quads(string) []*rasterview.Quad { return nil }

func (r *Rack) deskStyle() string { return "flat" }

// TypeKey types nothing: there is no terminal to type into.
func (r *Rack) TypeKey(*tcell.EventKey) bool { return false }

// TextScene is never a terminal's cells.
func (r *Rack) TextScene(int, int) (cells []racktui.TextCell, cols, rows int, ok bool) {
	return nil, 0, 0, false
}

// terminalBlank is a terminal's screen with nothing on it.
func terminalBlank() *rasterview.Quad {
	h := texHalf
	return &rasterview.Quad{
		Pic: image.NewRGBA(image.Rect(0, 0, 4, 3)),
		BL:  [3]float64{-h * 4 / 3, -h, 0}, BR: [3]float64{h * 4 / 3, -h, 0}, TL: [3]float64{-h * 4 / 3, h, 0},
	}
}
