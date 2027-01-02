//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
)

// The page's half of the rack's inputs (inputselect.go).

// inputRack is the knob, at the channel it stands at or -1.
type inputRack struct {
	at    int
	quiet bool // it follows, and turns nothing itself
}

var inputs = inputRack{at: -1}

// mount puts the knob under the Monitor's screen.
func (r *inputRack) mount() {
	grid := dom.Doc.Call("getElementById", "input-bank")
	if !grid.Truthy() {
		return
	}
	modulePage{picked: map[string]func(string){InputSelect: r.picked}}.standardCell(grid, &inputControl)
	grid.Call("appendChild", moduleEl("div", unitPlaceCls, doc("empty-place-control")))
	wireTrios()
	syncTriosIn(grid, ".trio")
}

func (r *inputRack) picked(value string) {
	was := r.at
	if r.at = InputAt(value); r.at == was {
		return
	}
	if !r.quiet {
		layer := InsideLayerOuter
		if r.at >= 0 {
			videoChannels.choose(r.at)
			layer = InsideLayerInner
		}
		setSelect(InsideLayer, layer)
	}
	syncBankCells()
}

// follow has the knob stand at channel at, or on the scene, with nothing else turned.
func (r *inputRack) follow(at int) {
	if at == r.at {
		return
	}
	r.quiet = true
	defer func() { r.quiet = false }()
	setSelect(InputSelect, InputText(at))
}

// linked is what a link says of it: at an input the knobs are its model's.
func (r *inputRack) linked(at int) {
	r.follow(at)
	if at >= 0 {
		setSelect(InsideLayer, InsideLayerInner)
	}
}

// channelAsked is the bay going to channel at, which the knob goes to as well.
func (r *inputRack) channelAsked(at int) {
	if r.at >= 0 {
		r.follow(at)
	}
}

// layerPicked is LAYER turned: on outer the knobs are the scene's.
func (r *inputRack) layerPicked(layer string) {
	if layer == InsideLayerOuter {
		r.follow(-1)
	}
}

// drawOn fits the input's picture in ctx, wide by high, and reports whether one is chosen.
func (r *inputRack) drawOn(ctx js.Value, wide, high float64) bool {
	if r.at < 0 {
		return false
	}
	if media := videoChannels.media(r.at); media.Truthy() {
		videoChannelPaint(ctx, media, 0, 0, wide, high, true)
	}
	return true
}
