//go:build js && wasm && !canvasonly

package attractor

import (
	"github.com/0magnet/chaosrack/pkg/dom"
)

// handed reports whether the hand on the scene has the model inside (insidehand.go).
func (n *insideRack) handed() bool { return InsideHanded(run.selectedMode, n.on, n.layer) }

// innerKnobs reports whether the View and the bank have it.
func (n *insideRack) innerKnobs() bool { return InnerKnobs(run.selectedMode, n.on, n.layer, inputs.at) }

// handAt is where a page's x, y is on the scene, and the scene's size.
func handAt(x, y float64) (sx, sy, w, h float64) {
	left, top, w, h, ok := stageBox()
	if !ok {
		return x, y, 1, 1
	}
	return x - left, y - top, w, h
}

// handBegin starts a drag at x, y of the page, if the hand has the model inside.
func (n *insideRack) handBegin(x, y float64) bool {
	press, on := videoChannels.pressed(x, y)
	if !n.monitored && !n.handed() {
		return false
	}
	sx, sy, w, h := handAt(x, y)
	n.hand.Begin(n.handView(), sx, sy, w, h)
	if on {
		n.hand.Onto(press)
	}
	return true
}

// handMove is the drag come to x, y, which turns the model or, with moving, moves it.
func (n *insideRack) handMove(x, y float64, moving bool) bool {
	if !n.monitored && !n.handed() {
		return false
	}
	sx, sy, _, h := handAt(x, y)
	if moving {
		place := n.hand.Moved(n.handView(), n.model, n.outer(), sx, sy, h)
		setParamSlider(InsidePosX, place[0])
		setParamSlider(InsidePosY, place[1])
		return true
	}
	for i, deg := range n.hand.Turned(n.handView(), n.model, n.outer(), sx, sy) {
		setParamSlider(InsideAngles[i], deg)
	}
	return true
}

// handZoom zooms the model by delta, which is the view's zoom otherwise.
func (n *insideRack) handZoom(delta float64) bool {
	if !n.handed() {
		return false
	}
	slider := dom.Doc.Call("getElementById", InsideSize)
	if slider.Truthy() {
		setParamSlider(InsideSize, n.hand.Zoomed(dom.Num(slider), delta))
	}
	return true
}

// handView is the view as the knobs stand, with nothing a route of the Mod matrix adds.
func (n *insideRack) handView() InsideView {
	return InsideViewOf(func(id string) float64 {
		if at := n.knobs[id]; at != nil {
			return float64(*at)
		}
		return 0
	}, n.frame)
}
