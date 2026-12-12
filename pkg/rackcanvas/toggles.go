package rackcanvas

import (
	"image"
	"image/color"
	"math"

	"github.com/0magnet/chaosrack/pkg/controlsurface"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// A switch on the page is a checkbox drawn as a toggle (panel.css .sw): a
// track 36 by 19 CSS pixels, dark when off and green when on, and a thumb
// 16 by 15 in its ::before that sits at its left or slides to its right.
// The capture sees the track as it was and no thumb, so the native rack
// draws both from the switch's value.
const (
	toggleW, toggleH           = 36.0, 19.0
	toggleThumbW, toggleThumbH = 16.0, 15.0
	toggleThumbOff             = 1.0
	toggleThumbOn              = 18.0
)

// The toggle's colors as panel.css paints them, top to bottom, off and on.
var (
	toggleBorder      = color.RGBA{R: 0x07, G: 0x07, B: 0x07, A: 0xff}
	toggleTrackOff    = [2]color.RGBA{{R: 20, G: 20, B: 20, A: 0xff}, {R: 36, G: 36, B: 36, A: 0xff}}
	toggleTrackOn     = [2]color.RGBA{{R: 12, G: 58, B: 28, A: 0xff}, {R: 30, G: 125, B: 58, A: 0xff}}
	toggleThumbOffInk = [3]color.RGBA{{R: 239, G: 239, B: 239, A: 0xff}, {R: 180, G: 180, B: 180, A: 0xff}, {R: 124, G: 124, B: 124, A: 0xff}}
	toggleThumbOnInk  = [3]color.RGBA{{R: 242, G: 255, B: 244, A: 0xff}, {R: 200, G: 242, B: 210, A: 0xff}, {R: 132, G: 207, B: 149, A: 0xff}}
	toggleThumbEdge   = [2]color.RGBA{{R: 58, G: 58, B: 58, A: 0xff}, {R: 42, G: 106, B: 60, A: 0xff}}
)

// pageToggleFind finds each switch's track: the item in the switch's box
// shaded top to bottom and the toggle's shape.
func (c *Canvas) pageToggleFind() {
	c.page.toggles = map[int]int{}
	pic := c.surf.Picture
	for ci := range c.surf.Controls {
		ctl := &c.surf.Controls[ci]
		if !ctl.IsSwitch {
			continue
		}
		box, ok := pic.Ctls[ctl.ID]
		if !ok {
			continue
		}
		for i, it := range pic.Items {
			if it == nil || len(it.Gradient) != 2 || it.CornerRadius <= 0 || !toggleShaped(it) {
				continue
			}
			if it.X >= box[0]-1 && it.Y >= box[1]-1 && it.X+it.W <= box[0]+box[2]+1 && it.Y+it.H <= box[1]+box[3]+1 {
				c.page.toggles[i] = ci
			}
		}
	}
}

// toggleShaped reports whether an item has a toggle's track's shape, 36 by
// 19, at any size: the Console's switches are drawn at about half of it.
func toggleShaped(it *rackpic.Item) bool {
	return it.W >= 10 && math.Abs(it.H-it.W*toggleH/toggleW) < max(1, 0.06*it.H)
}

// pageToggleDamage is where the toggles whose switch changed since they
// were drawn are.
func (c *Canvas) pageToggleDamage() []image.Rectangle {
	var out []image.Rectangle
	for item, ci := range c.page.toggles {
		on := controlsurface.SwitchOn(&c.surf.Controls[ci])
		if drawn, ok := c.toggleOn[item]; ok && drawn != on {
			it := c.surf.Picture.Items[item]
			out = append(out, c.pageToDevice(it.X, it.Y, it.W, it.H).Inset(-1))
		}
	}
	return out
}

// pageToggle draws item's toggle at r for its switch's value, and reports
// whether the item is a toggle's track.
func (c *Canvas) pageToggle(item int, r, clip image.Rectangle) bool {
	ci, ok := c.page.toggles[item]
	if !ok {
		return false
	}
	on := controlsurface.SwitchOn(&c.surf.Controls[ci])
	if c.toggleOn == nil {
		c.toggleOn = map[int]bool{}
	}
	c.toggleOn[item] = on
	k := float64(r.Dx()) / toggleW // device pixels a CSS pixel of the toggle
	track, thumbInk, edge, x := toggleTrackOff, toggleThumbOffInk, toggleThumbEdge[0], toggleThumbOff
	if on {
		track, thumbInk, edge, x = toggleTrackOn, toggleThumbOnInk, toggleThumbEdge[1], toggleThumbOn
	}
	// A faded switch (rackpic.Item.Opacity) is mixed into the ground under it.
	faded := func(col color.RGBA) color.RGBA { return col }
	if op := c.surf.Picture.Items[item].Opacity; op > 0 && op < 1 {
		ground := c.Image.RGBAAt(r.Min.X, r.Min.Y)
		faded = func(col color.RGBA) color.RGBA { return mix(ground, col, op) }
	}
	rad := 4 * k
	roundBox(c.Image, r, rad, func(float64) color.RGBA { return faded(toggleBorder) }, clip)
	line := max(1, int(math.Round(k)))
	roundBox(c.Image, r.Inset(line), rad-k, func(t float64) color.RGBA { return faded(mix(track[0], track[1], t)) }, clip)
	th := image.Rect(r.Min.X+int(math.Round(x*k)), r.Min.Y+int(math.Round(toggleThumbOff*k)),
		r.Min.X+int(math.Round((x+toggleThumbW)*k)), r.Min.Y+int(math.Round((toggleThumbOff+toggleThumbH)*k)))
	roundBox(c.Image, th, 3*k, func(float64) color.RGBA { return faded(edge) }, clip)
	roundBox(c.Image, th.Inset(line), 3*k-k, func(t float64) color.RGBA {
		if t < 0.48 {
			return faded(mix(thumbInk[0], thumbInk[1], t/0.48))
		}
		return faded(mix(thumbInk[1], thumbInk[2], (t-0.48)/0.52))
	}, clip)
	return true
}
