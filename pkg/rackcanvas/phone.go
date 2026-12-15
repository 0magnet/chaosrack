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
	spot   rackphone.Spot // the module shown, and its page
	scroll float64        // device pixels down the module
	// modelHidden gives the model's room to the module.
	modelHidden bool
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
		depth = rackphone.AreasOf(w, h, !c.phone.modelHidden).PanelHeight()
	}
	if depth != c.phone.depth {
		c.phone.depth = depth
		c.chrome.PhoneSet(depth)
	}
}

// phoneModuleBox is module i, in the content's own units: the page's
// pixels in the page look, the surface's with its margin otherwise.
func (c *Canvas) phoneModuleBox(i int) (x, y, w, h float64) {
	if c.pageOn() {
		if b, ok := c.surf.Page.ModuleBox(i); ok {
			return b[0], b[1], b[2], b[3]
		}
	}
	r := c.surf.Layout.Modules[i].Rect
	return float64(r.Min.X + margin), float64(r.Min.Y + margin), float64(r.Dx()), float64(r.Dy())
}

// phonePages is how module i is shown in a panel w device pixels wide
// (rackphone.PagesOf), in the content's own units.
func (c *Canvas) phonePages(i, w int) rackphone.Pages {
	_, _, bw, _ := c.phoneModuleBox(i)
	return rackphone.PagesOf(bw, c.surf.Layout.Modules[i].Slots, float64(w)/c.baseScale)
}

// phonePanelWidth is how wide, in device pixels, the module is shown.
func (c *Canvas) phonePanelWidth() int {
	if c.rack.Dx() > 0 {
		return c.rack.Dx()
	}
	return c.phone.tabs.Dx()
}

// phoneSpot holds the spot shown inside the modules and their pages, for
// a panel w device pixels wide, moved step pages on.
func (c *Canvas) phoneSpot(w, step int) {
	n := len(c.surf.Layout.Modules)
	c.phone.spot = rackphone.Step(c.phone.spot, n, func(i int) int { return len(c.phonePages(i, w).Starts) }, step)
}

// phoneBox is the page of the module shown, in the content's own units.
func (c *Canvas) phoneBox(w int) (x, y, pw, h float64) {
	c.phoneSpot(w, 0)
	x, y, _, h = c.phoneModuleBox(c.phone.spot.Module)
	p := c.phonePages(c.phone.spot.Module, w)
	return x + p.Starts[c.phone.spot.Page], y, p.Width, h
}

// phoneZoom is the zoom that makes the page shown as wide as a panel w
// device pixels.
func (c *Canvas) phoneZoom(w int) float64 {
	c.phoneSpot(w, 0)
	return c.phonePages(c.phone.spot.Module, w).Scale
}

// phoneLayout lays the panel out for a phone, once layout has placed it:
// the tabs on top, the module under them, its view moved onto the page
// shown.
func (c *Canvas) phoneLayout(size image.Point) {
	bs := c.baseScale
	panel := c.rack.Union(c.status)
	if c.chrome == nil {
		a := rackphone.AreasOf(float64(size.X)/bs, float64(size.Y)/bs, !c.phone.modelHidden)
		c.scenePane = image.Rectangle{}
		if c.sceneOn && a.Model.H > 0 {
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
	x, y, pw, h := c.phoneBox(c.rack.Dx())
	c.phone.scroll = max(0, min(c.phone.scroll, h*c.scale-float64(c.rack.Dy())))
	c.offset = [2]float64{x * c.scale, y*c.scale + c.phone.scroll}
	c.phone.module = image.Rect(c.rack.Min.X, c.rack.Min.Y, c.rack.Min.X+int(math.Round(pw*c.scale)),
		c.rack.Min.Y+int(math.Round(h*c.scale-c.phone.scroll))).Intersect(c.rack)
}

// phoneStep shows the page step on from the one shown, through the
// modules' pages in turn.
func (c *Canvas) phoneStep(step int) {
	c.phoneSpot(c.phonePanelWidth(), step)
	c.phone.scroll = 0
}

// phoneMargin is the room, in Dp, at the strip's left; its two buttons
// take rackphone.ButtonsWidth at its right, the model's then the ▦.
const phoneMargin = 4

// phoneTabPress acts on a press at x in the strip.
func (c *Canvas) phoneTabPress(x float64) {
	bw := rackphone.ButtonsWidth * c.baseScale
	t := c.phone.tabs
	left := phoneMargin * c.baseScale
	switch {
	case x >= float64(t.Max.X)-bw/2:
		c.phone.choice = rackphone.ChoiceRack
	case x >= float64(t.Max.X)-bw:
		c.phone.modelHidden = !c.phone.modelHidden
	default:
		n := len(c.surf.Layout.Modules)
		w := (float64(t.Dx())-bw)/c.baseScale - phoneMargin
		if i := rackphone.TabAt((x-float64(t.Min.X)-left)/c.baseScale, n, c.phone.spot.Module, w); i >= 0 {
			c.phone.spot, c.phone.scroll = rackphone.Spot{Module: i}, 0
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
	bw := int(math.Round(rackphone.ButtonsWidth * bs))
	pad := int(math.Round(4 * bs))
	button := func(r image.Rectangle, back color.RGBA, label string) {
		r = r.Inset(pad / 2)
		fill(img, r, colorPhoneLine)
		fill(img, r.Inset(max(1, int(bs))), back)
		face := c.faces.faceAt(12*bs, false)
		at := image.Pt(r.Min.X+pad, r.Min.Y+(r.Dy()-int(12*bs))/2)
		face.draw(img, at, colorPhoneInk, label, r)
	}
	modelBtn := image.Rect(t.Max.X-bw, t.Min.Y, t.Max.X-bw/2, t.Max.Y)
	rackBtn := image.Rect(t.Max.X-bw/2, t.Min.Y, t.Max.X, t.Max.Y)
	button(modelBtn, colorPhoneTab, "")
	button(rackBtn, colorPhoneTab, "")
	phoneIconHalf(img, modelBtn.Inset(pad*2), colorPhoneInk)
	phoneIconGrid(img, rackBtn.Inset(pad*2), colorPhoneInk)
	mods := c.surf.Layout.Modules
	left := int(math.Round(phoneMargin * bs))
	w := float64(t.Dx()-bw-left) / bs
	strip := image.Rect(t.Min.X+left, t.Min.Y, t.Max.X-bw, t.Max.Y)
	cur := c.phone.spot.Module
	for i := range mods {
		x, tw := rackphone.TabsSpan(i, len(mods), cur, w)
		r := image.Rect(strip.Min.X+int(math.Round(x*bs)), t.Min.Y, strip.Min.X+int(math.Round((x+tw)*bs)), t.Max.Y).Intersect(strip)
		if r.Empty() {
			continue
		}
		back, title := colorPhoneTab, mods[i].Title
		if i == cur {
			back = colorPhoneCur
			title = rackphone.TabTitle(title, c.phone.spot.Page, len(c.phonePages(i, c.phonePanelWidth()).Starts))
		}
		button(r, back, title)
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
	s := int(math.Round(rackphone.ButtonsWidth / 2 * c.baseScale))
	r := c.rack
	c.phone.back = image.Rect(r.Max.X-s-c.scrollbarWidth(), r.Min.Y, r.Max.X-c.scrollbarWidth(), r.Min.Y+s)
	b := c.phone.back.Inset(int(math.Round(4 * c.baseScale)))
	fill(c.Image, b, colorPhoneLine)
	fill(c.Image, b.Inset(max(1, int(c.baseScale))), colorPhoneTab)
	in := b.Inset(b.Dx() / 4)
	phoneIconFrame(c.Image, image.Rect(in.Min.X+in.Dx()/5, in.Min.Y, in.Max.X-in.Dx()/5, in.Max.Y), colorPhoneInk, max(1, int(c.baseScale)))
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

// The strip's icons are drawn, not set in type: the panel's faces have no
// ◐, ▦ or ▯. Each is centered in r, as square as r allows.

// phoneIconSquare is the largest square centered in r.
func phoneIconSquare(r image.Rectangle) image.Rectangle {
	s := min(r.Dx(), r.Dy())
	x, y := r.Min.X+(r.Dx()-s)/2, r.Min.Y+(r.Dy()-s)/2
	return image.Rect(x, y, x+s, y+s)
}

// phoneIconHalf is ◐: a ring with its left half filled.
func phoneIconHalf(img *image.RGBA, r image.Rectangle, ink color.RGBA) {
	sq := phoneIconSquare(r)
	c := float64(sq.Dx()) / 2
	line := max(1, c/6)
	for y := sq.Min.Y; y < sq.Max.Y; y++ {
		for x := sq.Min.X; x < sq.Max.X; x++ {
			dx, dy := float64(x-sq.Min.X)+0.5-c, float64(y-sq.Min.Y)+0.5-c
			d := math.Hypot(dx, dy)
			if d <= c && (d >= c-line || dx < 0) {
				img.SetRGBA(x, y, ink)
			}
		}
	}
}

// phoneIconGrid is ▦: a square of three by three cells.
func phoneIconGrid(img *image.RGBA, r image.Rectangle, ink color.RGBA) {
	sq := phoneIconSquare(r)
	cell := sq.Dx() / 3
	gap := max(1, cell/4)
	for i := range 3 {
		for j := range 3 {
			x, y := sq.Min.X+i*cell, sq.Min.Y+j*cell
			fill(img, image.Rect(x, y, x+cell-gap, y+cell-gap), ink)
		}
	}
}

// phoneIconFrame is ▯: r's outline, line pixels wide.
func phoneIconFrame(img *image.RGBA, r image.Rectangle, ink color.RGBA, line int) {
	fill(img, r, ink)
	fill(img, r.Inset(line), colorPhoneTab)
}
