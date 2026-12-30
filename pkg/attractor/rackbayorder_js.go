//go:build js && wasm && !canvasonly

package attractor

// Moving a bay by its screws: a click on either of a bay's top screws moves
// it up a place, on a bottom screw down one, and the top bay pushed up goes
// to the bottom, the bottom one pushed down to the top (bayorder.go). The
// order is kept in this browser, and packing applies it (arrangeUnits), so
// every address on a moved bay follows it.
//
// Only while the metalwork is drawn (Console ▸ Rack bay): without it the
// screws are not there to be seen, and a click on bare panel edge moving
// the rack would be a trap.

import (
	"slices"
	"syscall/js"
)

// bayOrderNow is the bays as packing last laid them out, by key, top first, and
// bayPacked where each was packed before the screws' order was applied.
var (
	bayOrderNow []string
	bayPacked   []int
)

// openingsPacked is the openings, or the racks in them, in the order they were packed.
// Packing them again in the order they stand would move the moved bays back.
func openingsPacked[T any](opens []T) []T {
	if len(opens) != len(bayPacked) {
		return opens
	}
	out := make([]T, len(opens))
	for i, at := range bayPacked {
		out[at] = opens[i]
	}
	return out
}

// sectsPacked is the modules els in the order they were packed in: that of the page,
// but for the bays somebody has moved. One in no opening comes last.
func sectsPacked(els js.Value) []js.Value {
	var out, stray []js.Value
	if slices.IsSorted(bayPacked) {
		for i := range els.Get("length").Int() {
			out = append(out, els.Index(i))
		}
		return out
	}
	for _, open := range openingsPacked(unitOpenings()) {
		in := open.Call("querySelectorAll", ".sect")
		for i := range in.Get("length").Int() {
			out = append(out, in.Index(i))
		}
	}
	for i := range els.Get("length").Int() {
		if m := els.Index(i); !m.Call("closest", "."+unitOpenCls).Truthy() {
			stray = append(stray, m)
		}
	}
	return append(out, stray...)
}

// arrangeUnits puts the packed bays, units, in the order the screws left.
func arrangeUnits(items []packItem, units [][]int) [][]int {
	v, _ := lsGet(BayOrderKey)
	units, bayOrderNow, bayPacked = bayUnitsArrange(items, units, bayOrderDecode(v))
	return units
}

// bayScrewsWired is set once the frame listens for its screws.
var bayScrewsWired bool

// wireBayScrews has the frame f move a bay when one of its screws is clicked.
func wireBayScrews(f js.Value) {
	if bayScrewsWired {
		return
	}
	bayScrewsWired = true
	f.Call("addEventListener", "click", js.FuncOf(func(_ js.Value, a []js.Value) any {
		t := a[0].Get("target")
		if !f.Get("classList").Call("contains", "with-bay").Bool() ||
			!t.Call("matches", "."+unitEarCls+" > i:not(.ear-mid)").Bool() {
			return nil
		}
		dir := 1 // a bottom screw
		if t.Equal(t.Get("parentNode").Get("firstElementChild")) {
			dir = -1
		}
		open := t.Call("closest", "."+unitClass).Call("querySelector", "."+unitOpenCls)
		i := slices.IndexFunc(unitOpenings(), func(o js.Value) bool { return o.Equal(open) })
		if i < 0 || i >= len(bayOrderNow) {
			return nil
		}
		moved := bayOrderNow[i]
		lsSet(BayOrderKey, BayOrderMoved(bayOrderNow, i, dir))
		relayoutUnits()
		layoutRackHandles()
		lastRack.sig = fastDOM().Call("rackSig").String()
		// The bay that moved, kept in view: it is where the hand is.
		if at := slices.Index(bayOrderNow, moved); at >= 0 {
			if opens := unitOpenings(); at < len(opens) {
				opens[at].Call("closest", "."+unitClass).Call("scrollIntoView", map[string]any{"block": "nearest"})
			}
		}
		return nil
	}))
}
