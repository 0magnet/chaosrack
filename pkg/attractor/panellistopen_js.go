//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
)

// The lists of the panel's selectors. Each is a select's (ledPick), whose own list the
// browser is kept from opening: it can be styled in full (appearance: base-select) only
// from Chrome 135 and Safari 27 on, caniuse.com/mdn-css_properties_appearance_base-select_single_dropdown.
// The rack's is in the characters of the display it opens from. panelListShow draws it: on
// a canvas on the hybrid page (panellist_js.go), and else in the page (optionlist_js.go).

// panelListSel is a select of the panel.
const panelListSel = rackFrameSel + " select"

// panelListOptions is what a list has.
type panelListOptions struct {
	labels   []string
	headings []string // the heading each option is under, or nil for none
	chosen   int      // the option in use, or -1
	near     js.Value // the box the list opens by
}

// wirePanelLists has a press on a select of the panel, or a key that opens a list, open
// it here.
func wirePanelLists() {
	listen := func(name string, fn func(e js.Value)) {
		dom.Doc.Call("addEventListener", name, js.FuncOf(func(_ js.Value, a []js.Value) any {
			fn(a[0])
			return nil
		}), map[string]any{"capture": true, "passive": false})
	}
	listen("mousedown", func(e js.Value) {
		if pick := touchClosest(e.Get("target"), panelListSel); pick.Truthy() && e.Get("button").Int() == 0 {
			e.Call("preventDefault")
			panelListOf(pick, false)
		}
	})
	listen("keydown", func(e js.Value) {
		pick, key := touchClosest(e.Get("target"), panelListSel), e.Get("key").String()
		arrow := key == "ArrowDown" || key == "ArrowUp"
		if pick.Truthy() && (key == "Enter" || key == " " || key == "F4" || arrow && e.Get("altKey").Bool()) {
			e.Call("preventDefault")
			e.Call("stopPropagation")
			panelListOf(pick, false)
		}
	})
	var downX, downY float64
	listen("touchstart", func(e js.Value) {
		t := e.Get("changedTouches").Index(0)
		downX, downY = t.Get("clientX").Float(), t.Get("clientY").Float()
	})
	listen("touchend", func(e js.Value) {
		pick, t := touchClosest(e.Get("target"), panelListSel), e.Get("changedTouches").Index(0)
		if !pick.Truthy() || e.Get("defaultPrevented").Bool() || !e.Get("cancelable").Bool() || e.Get("touches").Length() > 0 {
			return
		}
		// No mousedown after it: that would open the browser's list.
		e.Call("preventDefault")
		if math.Hypot(t.Get("clientX").Float()-downX, t.Get("clientY").Float()-downY) <= touchTapMost {
			panelListOf(pick, true)
		}
	})
}

// panelListOf opens pick's list, with rows for a finger or for the mouse.
func panelListOf(pick js.Value, finger bool) {
	options := pick.Get("options")
	if panelListUp() || options.Length() == 0 || pick.Get("disabled").Bool() {
		return
	}
	list := panelListOptions{chosen: pick.Get("selectedIndex").Int(), near: pick.Call("getBoundingClientRect")}
	grouped := false
	for i := range options.Length() {
		o, heading := options.Index(i), ""
		if p := o.Get("parentElement"); p.Get("tagName").String() == "OPTGROUP" {
			heading, grouped = p.Get("label").String(), true
		}
		list.labels = append(list.labels, o.Get("label").String())
		list.headings = append(list.headings, heading)
	}
	if !grouped {
		list.headings = nil
	}
	panelListShow(pick, list, finger)
}

// panelListChosen has pick at option, as the browser's list would.
func panelListChosen(pick js.Value, option int) {
	if option >= 0 {
		pick.Set("selectedIndex", option)
		dom.Fire(pick, "input")
		dom.Fire(pick, "change")
	}
}

// optionParts are an option's label and the count at its right, which the page parts with
// no-break spaces.
func optionParts(label string) (name, count string) {
	name, count, _ = strings.Cut(strings.TrimSpace(label), "\u00a0")
	return strings.TrimSpace(name), strings.Trim(count, " \u00a0")
}
