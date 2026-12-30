// Package rackphone is the rack laid out for a phone held upright: the
// model on top, a strip of tabs naming the modules, and under it one
// module at a time as wide as the screen, which a swipe left or right
// changes. The page (pkg/attractor phone_js.go) and the Gio panel
// (pkg/rackcanvas phone.go, gio/giochrome) both lay themselves out from it.
package rackphone

import (
	"math"
	"strconv"
)

// Choice is how the layout is chosen: by the screen's shape, or always
// one or the other.
type Choice string

// The choices, as the page keeps them in localStorage under ChoiceKey.
const (
	ChoiceAuto  Choice = "auto"
	ChoicePhone Choice = "phone"
	ChoiceRack  Choice = "rack"
)

// ChoiceKey is where the page keeps the choice, beside the dock's.
const ChoiceKey = "wasmstuff-phone"

// ChoiceOf reads a kept choice; anything else is ChoiceAuto.
func ChoiceOf(s string) Choice {
	switch c := Choice(s); c {
	case ChoicePhone, ChoiceRack:
		return c
	}
	return ChoiceAuto
}

// NarrowMax is the widest screen, in CSS pixels or Dp, that auto lays out
// as a phone. The rack's narrowest module row is wider than this.
const NarrowMax = 600

// On reports whether a screen w by h CSS pixels is laid out as a phone:
// one that is narrow and upright, unless the choice says otherwise.
func On(c Choice, w, h float64) bool {
	switch c {
	case ChoicePhone:
		return true
	case ChoiceRack:
		return false
	}
	return w > 0 && w <= NarrowMax && h > w
}

// Rect is a box in CSS pixels or Dp.
type Rect struct{ X, Y, W, H float64 }

// Areas are where the parts go.
type Areas struct {
	// Model is the model's view.
	Model Rect
	// Tabs is the strip of module names, and Module the module under it.
	Tabs, Module Rect
}

// The model takes ModelShare of the screen's height, at least ModelMin;
// the tab strip is TabsHeight deep, enough for a finger.
const (
	ModelShare = 0.38
	ModelMin   = 120
	TabsHeight = 40
)

// AreasOf lays out a screen w by h, the model on top when model is true,
// or the tabs and the module filling the screen when it is hidden.
func AreasOf(w, h float64, model bool) Areas {
	var a Areas
	top := 0.0
	if model {
		top = math.Round(min(h-TabsHeight, max(ModelMin, h*ModelShare)))
	}
	a.Model = Rect{0, 0, w, top}
	a.Tabs = Rect{0, top, w, TabsHeight}
	a.Module = Rect{0, top + TabsHeight, w, max(0, h-top-TabsHeight)}
	return a
}

// PanelHeight is how deep the panel docked at the bottom is: the tabs and
// the module.
func (a Areas) PanelHeight() float64 { return a.Tabs.H + a.Module.H }

// ScaleMax is the most a module is magnified to fill the width.
const ScaleMax = 3

// SlotMin is the least width, in CSS pixels or Dp, a module's slot is
// shown at: its knobs then stay about 44 wide, big enough for a finger.
// A module too wide for that is shown a few slots at a time, in pages.
const SlotMin = 110

// Pages is how a module is shown in a width: at Scale, one page of Width
// (the module's own units) at a time, page p starting Starts[p] in.
type Pages struct {
	Scale  float64
	Width  float64
	Starts []float64
}

// PagesOf shows a module mw wide of slots slots in a width aw: the whole
// module made as wide as aw when its slots are no narrower than SlotMin
// so, else as many whole slots a page as fit at SlotMin. The last page
// ends at the module's end, overlapping the one before.
func PagesOf(mw float64, slots int, aw float64) Pages {
	if mw <= 0 || aw <= 0 {
		return Pages{Scale: 1, Width: max(mw, 0), Starts: []float64{0}}
	}
	slots = max(slots, 1)
	per := max(1, int(aw/SlotMin))
	if slots <= per {
		return Pages{Scale: min(ScaleMax, aw/mw), Width: mw, Starts: []float64{0}}
	}
	pitch := mw / float64(slots)
	p := Pages{Scale: aw / (float64(per) * pitch), Width: float64(per) * pitch}
	for s := 0; ; s += per {
		if s+per >= slots {
			p.Starts = append(p.Starts, mw-p.Width)
			break
		}
		p.Starts = append(p.Starts, float64(s)*pitch)
	}
	return p
}

// PageAt is the first page that shows x, in the module's own units.
func (p Pages) PageAt(x float64) int {
	for i, start := range p.Starts {
		if x < start+p.Width {
			return i
		}
	}
	return len(p.Starts) - 1
}

// Spot is the page of a module shown.
type Spot struct{ Module, Page int }

// Step is the spot step pages on from s among n modules, pages(i) of them
// in module i: past a module's last page to the next one's first, and
// back from a first page to the one before's last; held at the ends.
func Step(s Spot, n int, pages func(int) int, step int) Spot {
	if n <= 0 {
		return Spot{}
	}
	s.Module = max(0, min(n-1, s.Module))
	s.Page = max(0, min(pages(s.Module)-1, s.Page))
	for ; step > 0; step-- {
		switch {
		case s.Page+1 < pages(s.Module):
			s.Page++
		case s.Module+1 < n:
			s.Module, s.Page = s.Module+1, 0
		}
	}
	for ; step < 0; step++ {
		switch {
		case s.Page > 0:
			s.Page--
		case s.Module > 0:
			s.Module--
			s.Page = max(0, pages(s.Module)-1)
		}
	}
	return s
}

// TabTitle is module title's tab, with the page shown, 1 of pages, when
// it has more than one.
func TabTitle(title string, page, pages int) string {
	if pages <= 1 {
		return title
	}
	return title + " " + strconv.Itoa(page+1) + "/" + strconv.Itoa(pages)
}

// SwipeMin is how far, in CSS pixels or Dp, a finger moves across for a
// swipe, and SwipeSlope how much more across than down.
const (
	SwipeMin   = 48
	SwipeSlope = 1.5
)

// Swipe is the step a drag by dx, dy makes: 1 to the next module (a swipe
// to the left), -1 to the one before, 0 for no swipe.
func Swipe(dx, dy float64) int {
	if math.Abs(dx) < SwipeMin || math.Abs(dx) < SwipeSlope*math.Abs(dy) {
		return 0
	}
	if dx < 0 {
		return 1
	}
	return -1
}

// TabsSpan is where tab i of n is in a strip w wide, scrolled so the
// current tab cur shows: its x and width. A tab is at least TabMin wide,
// so a strip of many scrolls.
func TabsSpan(i, n, cur int, w float64) (x, tw float64) {
	if n <= 0 {
		return 0, 0
	}
	tw = max(TabMin, w/float64(n))
	shift := 0.0
	if total := tw * float64(n); total > w {
		shift = min(total-w, max(0, (float64(cur)+0.5)*tw-w/2))
	}
	return float64(i)*tw - shift, tw
}

// TabMin is a tab's least width.
const TabMin = 96

// TabAt is the tab at x in a strip w wide of n tabs with cur current, or -1.
func TabAt(x float64, n, cur int, w float64) int {
	for i := range n {
		tx, tw := TabsSpan(i, n, cur, w)
		if x >= tx && x < tx+tw {
			return i
		}
	}
	return -1
}

// ModelButton is the label of the strip's button that hides the model and
// shows it again, beside the ▦ button.
const ModelButton = "◐"

// ModelButtonTitle is that button's tip, the model shown or not.
func ModelButtonTitle(shown bool) string {
	if shown {
		return "hide the model: the module takes the whole screen"
	}
	return "show the model again"
}

// ButtonsWidth is the room, in CSS pixels or Dp, the strip's two buttons
// take at its right end.
const ButtonsWidth = 80
