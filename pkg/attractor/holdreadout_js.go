//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// holdShown is what the HOLD displays say.
var holdShown = map[string]string{"hold-led": "free"}

// holdShow writes the displays that say what a flow's HOLD is doing, for the
// run of mode on screen: whether it is on its loop, and how hard the nudges
// push. Called with the frame's constants in force, modulation and all.
func holdShow(mode string) {
	if !pclock.due || !dynamics.HoldKnown(mode) || !holdSaid(mode) {
		return
	}
	at := holdAt(mode)
	if paths.now != nil {
		at = paths.now.state
	}
	if swarm.on && len(swarm.s.P) > 0 {
		p := swarm.s.P[0]
		at = [4]float64{p[0], p[1], p[2]}
	}
	state, nudge := dynamics.HoldTexts(mode, at)
	for id, text := range map[string]string{"hold-led": state, "hold-nudge": nudge} {
		if holdShown[id] != text {
			holdShown[id] = text
			setDotText(dom.Doc.Call("getElementById", id), text)
		}
	}
}

// holdSaid reports whether the pass being drawn is the one the displays are
// about: a cell of the Grid in focus with a path of its own, or the frame's
// first.
func holdSaid(mode string) bool {
	if i := grid.hand.cells.Cell(); i >= 0 {
		if own, _ := grid.cellPaths(mode, grid.n()); own[i] {
			return viewPass == i
		}
	}
	return passFirst
}

// holdAt is the state of the trail's run of mode.
func holdAt(mode string) [4]float64 {
	if mode == "hyperrossler" { // its trail is kept in single precision, with a fourth state
		return [4]float64{float64(sim.x), float64(sim.y), float64(sim.z), float64(dynamics.HyperW)}
	}
	v := [4]float64{sim.x64, sim.y64, sim.z64}
	if sys, ok := dynamics.FlowFor4(mode); ok {
		v[3] = sys.W()
	}
	return v
}

// markRefusedHold disables cell when it is the HOLD or LOOP of a flow that
// cannot be held. The cell's tooltip says why (constantHelp).
func markRefusedHold(cell js.Value, id string) {
	mode, ok := dynamics.SteerParam(id)
	if !ok || dynamics.HoldRefusal(mode) == "" {
		return
	}
	cell.Get("classList").Call("add", "cell-off")
	cell.Get("classList").Call("add", "cell-refused")
	ins := cell.Call("querySelectorAll", "input,button")
	for i := range ins.Length() {
		ins.Index(i).Set("disabled", true)
	}
}
