// Package rackphone is the rack laid out for a phone held upright: the
// model on top, a strip of tabs naming the modules, and under it one
// module at a time as wide as the screen, which a swipe left or right
// changes. The page (pkg/attractor phone_js.go) and the Gio panel
// (pkg/rackcanvas phone.go, gio/giochrome) both lay themselves out from it.
package rackphone

import "math"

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

// AreasOf lays out a screen w by h.
func AreasOf(w, h float64) Areas {
	var a Areas
	top := math.Round(min(h-TabsHeight, max(ModelMin, h*ModelShare)))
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

// Fit is the scale that makes a module mw wide fill a width aw.
func Fit(mw, aw float64) float64 {
	if mw <= 0 || aw <= 0 {
		return 1
	}
	return min(ScaleMax, aw/mw)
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

// Step is module i moved by step among n, held at the ends.
func Step(i, n, step int) int {
	if n <= 0 {
		return 0
	}
	return max(0, min(n-1, i+step))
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
