//go:build sceneplayer || canvasonly

package rackhost

import (
	"github.com/gdamore/tcell/v3"

	"github.com/0magnet/chaosrack/pkg/racktui"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// The canvas-only rack and the standalone scene player leave the shells and
// the desk out, with the shell libraries they bring: neither can run a
// shell. Each of those models is shellAbsent's screen there.

type shellView struct{}

func (r *Rack) shellOf(key string) *shellView {
	if key == "terminal" {
		return &r.websh
	}
	return &r.shell
}

func (sh *shellView) figure() *rasterview.Quad { return shellAbsent() }

type deskView struct{}

func newDesk() deskView { return deskView{} }

func (d *deskView) sync() {}

func (d *deskView) quads(string) []*rasterview.Quad { return []*rasterview.Quad{shellAbsent()} }

func (r *Rack) deskStyle() string { return "flat" }

// TypeKey types nothing: there is no shell to type into.
func (r *Rack) TypeKey(*tcell.EventKey) bool { return false }

// TextScene is never a terminal's cells.
func (r *Rack) TextScene(int, int) (cells []racktui.TextCell, cols, rows int, ok bool) {
	return nil, 0, 0, false
}
