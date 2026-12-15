package rackcanvas

import (
	"image"
	"image/color"
	"math"
	"os"

	"github.com/0magnet/chaosrack/pkg/rackphone"
)

// phoneState is the rack laid out for a phone (pkg/rackphone), as the page
// lays it out (pkg/attractor phone_js.go): tabs naming the modules, and one
// module as wide as the panel, which a swipe across changes.
type phoneState struct {
	choice rackphone.Choice
	on     bool
	cur    int     // the module shown
	scroll float64 // device pixels down the module
	// scrollAt is scroll when the press now held began.
	scrollAt float64
	// depth is the panel's depth, in Dp, the chrome was last asked for.
	depth float64
	// tabs and module are where the strip and the module are drawn.
	tabs, module image.Rectangle
	// offer is the ▯ button shown, on a screen auto lays out as a phone
	// with the rack chosen, and back where it is drawn.
	offer bool
	back  image.Rectangle
}

// phoneChoiceEnv chooses the layout for a native rack: auto, phone or rack.
const phoneChoiceEnv = "CHAOSRACK_PHONE"

func phoneStateNew() phoneState {
	return phoneState{choice: rackphone.ChoiceOf(os.Getenv(phoneChoiceEnv))}
}

// phoneDecide notes whether a window of size is laid out as a phone, and
// tells the chrome how deep to dock the panel for it.
func (c *Canvas) phoneDecide(size image.Point) {
	w, h := float64(size.X)/c.baseScale, float64(size.Y)/c.baseScale
	c.phone.on = len(c.surf.Layout.Modules) > 0 && rackphone.On(c.phone.choice, w, h)
	c.phone.offer = !c.phone.on && len(c.surf.Layout.Modules) > 0 && rackphone.On(rackphone.ChoiceAuto, w, h)
	if c.chrome == nil {
		return
	}
	depth := 0.0
	if c.phone.on {
		depth = rackphone.AreasOf(w, h).PanelHeight()
	}
	if depth != c.phone.depth {
		c.phone.depth = depth
		c.chrome.PhoneSet(depth)
	}
}

// phoneBox is the module shown, in the content's own units: the page's
// pixels in the page look, the surface's with its margin otherwise.
func (c *Canvas) phoneBox() (x, y, w, h float64) {
	mods := c.surf.Layout.Modules
	c.phone.cur = rackphone.Step(c.phone.cur, len(mods), 0)
	if c.pageOn() {
		if b, ok := c.surf.Page.ModuleBox(c.phone.cur); ok {
			return b[0], b[1], b[2], b[3]
		}
	}
	r := mods[c.phone.cur].Rect
	return float64(r.Min.X + margin), float64(r.Min.Y + margin), float64(r.Dx()), float64(r.Dy())
}

// phoneZoom is the zoom that makes the module shown as wide as a panel w
// device pixels.
func (c *Canvas) phoneZoom(w int) float64 {
	_, _, bw, _ := c.phoneBox()
	return rackphone.Fit(bw*c.baseScale, float64(w))
}

// phoneLayout lays the panel out for a phone, once layout has placed it:
// the tabs on top, the module under them, its view moved onto the module.
func (c *Canvas) phoneLayout(size image.Point) {
	bs := c.baseScale
	panel := c.rack.Union(c.status)
	if c.chrome == nil {
		a := rackphone.AreasOf(float64(size.X)/bs, float64(size.Y)/bs)
		c.scenePane = image.Rectangle{}
		if c.sceneOn {
			c.scenePane = image.Rect(0, 0, size.X, int(math.Round(a.Model.H*bs)))
		}
		panel = image.Rect(0, int(math.Round(a.Tabs.Y*bs)), size.X, size.Y)
	}
	tabsH := int(math.Round(rackphone.TabsHeight * bs))
	c.phone.tabs = image.Rect(panel.Min.X, panel.Min.Y, panel.Max.X, min(panel.Max.Y, panel.Min.Y+tabsH))
	c.rack = image.Rect(panel.Min.X, c.phone.tabs.Max.Y, panel.Max.X, panel.Max.Y)
	c.status = image.Rectangle{}
	c.panelCover = panel
	c.content = c.rack
	x, y, _, h := c.phoneBox()
	c.phone.scroll = max(0, min(c.phone.scroll, h*c.scale-float64(c.rack.Dy())))
	c.offset = [2]float64{x * c.scale, y*c.scale + c.phone.scroll}
	c.phone.module = image.Rect(c.rack.Min.X, c.rack.Min.Y, c.rack.Max.X,
		c.rack.Min.Y+int(math.Round(h*c.scale-c.phone.scroll))).Intersect(c.rack)
}

// phoneStep shows the module step on from the one shown.
func (c *Canvas) phoneStep(step int) {
	c.phone.cur = rackphone.Step(c.phone.cur, len(c.surf.Layout.Modules), step)
	c.phone.scroll = 0
}

// phoneButtonW is the width, in Dp, of the ▦ button at the strip's right
// end, which goes back to the rack, and phoneMargin the room at its left.
const (
	phoneButtonW = 40
	phoneMargin  = 4
)

// phoneTabPress acts on a press at x in the strip.
func (c *Canvas) phoneTabPress(x float64) {
	bw := phoneButtonW * c.baseScale
	t := c.phone.tabs
	left := phoneMargin * c.baseScale
	switch {
	case x >= float64(t.Max.X)-bw:
		c.phone.choice = rackphone.ChoiceRack
	default:
		n := len(c.surf.Layout.Modules)
		w := (float64(t.Dx())-bw)/c.baseScale - phoneMargin
		if i := rackphone.TabAt((x-float64(t.Min.X)-left)/c.baseScale, n, c.phone.cur, w); i >= 0 {
			c.phone.cur, c.phone.scroll = i, 0
		}
	}
	c.drawnView = viewKey{}
}

// The strip's colors, as the page's (phone_js.go).
var (
	colorPhoneStrip = color.RGBA{0x11, 0x11, 0x11, 0xff}
	colorPhoneTab   = color.RGBA{0x1b, 0x1f, 0x24, 0xff}
	colorPhoneCur   = color.RGBA{0x2a, 0x3a, 0x4a, 0xff}
	colorPhoneLine  = color.RGBA{0x44, 0x44, 0x44, 0xff}
	colorPhoneInk   = color.RGBA{0xcc, 0xcc, 0xcc, 0xff}
)

// phoneDraw blanks the panel round the module and draws the strip.
func (c *Canvas) phoneDraw() []image.Rectangle {
	img := c.Image
	for _, r := range rectRing(c.rack, c.phone.module) {
		fill(img, r, colorPhoneStrip)
	}
	t := c.phone.tabs
	fill(img, t, colorPhoneStrip)
	bs := c.baseScale
	bw := int(math.Round(phoneButtonW * bs))
	pad := int(math.Round(4 * bs))
	button := func(r image.Rectangle, back color.RGBA, label string) {
		r = r.Inset(pad / 2)
		fill(img, r, colorPhoneLine)
		fill(img, r.Inset(max(1, int(bs))), back)
		face := c.faces.faceAt(12*bs, false)
		at := image.Pt(r.Min.X+pad, r.Min.Y+(r.Dy()-int(12*bs))/2)
		face.draw(img, at, colorPhoneInk, label, r)
	}
	button(image.Rect(t.Max.X-bw, t.Min.Y, t.Max.X, t.Max.Y), colorPhoneTab, "▦")
	mods := c.surf.Layout.Modules
	left := int(math.Round(phoneMargin * bs))
	w := float64(t.Dx()-bw-left) / bs
	strip := image.Rect(t.Min.X+left, t.Min.Y, t.Max.X-bw, t.Max.Y)
	for i := range mods {
		x, tw := rackphone.TabsSpan(i, len(mods), c.phone.cur, w)
		r := image.Rect(strip.Min.X+int(math.Round(x*bs)), t.Min.Y, strip.Min.X+int(math.Round((x+tw)*bs)), t.Max.Y).Intersect(strip)
		if r.Empty() {
			continue
		}
		back := colorPhoneTab
		if i == c.phone.cur {
			back = colorPhoneCur
		}
		button(r, back, mods[i].Title)
	}
	return []image.Rectangle{c.rack, t}
}

// phoneClip is rs inside the module, none left empty: the rest of the
// panel shows only the module.
func phoneClip(rs []image.Rectangle, module image.Rectangle) []image.Rectangle {
	out := rs[:0]
	for _, r := range rs {
		if r = r.Intersect(module); !r.Empty() {
			out = append(out, r)
		}
	}
	return out
}

// phoneOfferDraw draws the ▯ button that brings the phone layout back, at
// the rack's top right, and says where it drew.
func (c *Canvas) phoneOfferDraw() []image.Rectangle {
	if !c.phone.offer {
		c.phone.back = image.Rectangle{}
		return nil
	}
	s := int(math.Round(phoneButtonW * c.baseScale))
	r := c.rack
	c.phone.back = image.Rect(r.Max.X-s-c.scrollbarWidth(), r.Min.Y, r.Max.X-c.scrollbarWidth(), r.Min.Y+s)
	b := c.phone.back.Inset(int(math.Round(4 * c.baseScale)))
	fill(c.Image, b, colorPhoneLine)
	fill(c.Image, b.Inset(max(1, int(c.baseScale))), colorPhoneTab)
	c.faces.faceAt(14*c.baseScale, false).draw(c.Image, image.Pt(b.Min.X+b.Dx()/4, b.Min.Y+b.Dy()/5), colorPhoneInk, "▯", b)
	return []image.Rectangle{c.phone.back}
}

// rectsTouch reports whether any of rs overlaps r.
func rectsTouch(rs []image.Rectangle, r image.Rectangle) bool {
	for _, x := range rs {
		if x.Overlaps(r) {
			return true
		}
	}
	return false
}
