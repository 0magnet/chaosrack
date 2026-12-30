//go:build js && wasm && !canvasonly

package attractor

import (
	"slices"
	"syscall/js"
	"testing"
)

// The page's script shows a cell of BankEveryPage on each page, and one of a page there alone.
func TestTheScriptShowsEveryPagesCells(t *testing.T) {
	grid := js.Global().Get("Function").New(`
		function cell(page, column) {
			return {style: {display: "", gridRowStart: "1", gridColumnStart: "" + column},
				classList: {contains: function () { return false; }},
				getAttribute: function () { return page; }};
		}
		return {children: [cell("-1", 1), cell("0", 2), cell("1", 2), cell(null, 3), cell("1", 3)],
			querySelectorAll: function () { return []; }};`).Invoke()
	cells := grid.Get("children")
	for page, want := range [][]bool{{true, true, false, true, false}, {true, false, true, false, true}} {
		var shown []bool
		for i := range cells.Length() {
			cells.Index(i).Get("style").Set("display", "")
		}
		fastDOM().Call("bankPage", grid, page, []any{101, 102, 103}, []any{}, true, "")
		for i := range cells.Length() {
			shown = append(shown, cells.Index(i).Get("style").Get("display").String() == "")
		}
		if !slices.Equal(shown, want) {
			t.Errorf("page %d shows %v, want %v", page, shown, want)
		}
	}
}
