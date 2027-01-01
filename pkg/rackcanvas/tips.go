package rackcanvas

import (
	"image"
)

// Tip is what a tooltip says and where, for a Chrome to show over the rack.
type Tip struct {
	// Text is the tooltip's words; empty hides it.
	Text string
	// At is the point it hangs from, in device pixels of the surface: the
	// pointer, or the field being typed in.
	At image.Point
	// Now shows it at once, where a hover waits as the browser's does.
	Now bool
}

// tipUpdate tells the chrome what the tooltip says now, when that changed.
// The page has no status line: what the rack's said goes in a tooltip.
func (c *Canvas) tipUpdate() {
	if c.chrome == nil {
		return
	}
	t := c.tipNow()
	if t == c.tipShown {
		return
	}
	c.tipShown = t
	c.chrome.TipShow(t)
}

// tipNow is the tooltip as things are: the field being typed in says how,
// an error says what went wrong, and otherwise the part under the pointer
// says what the page's title over it says.
func (c *Canvas) tipNow() Tip {
	if t, ok := c.touchHintTip(); ok {
		return t
	}
	switch {
	case c.list != nil || c.menu != nil:
		return Tip{}
	case c.editor != nil && c.pointerAt.In(c.editor.area):
		return c.editorTip()
	case c.edit != nil:
		r := c.editRect()
		if r.Empty() {
			r = image.Rectangle{Min: c.pointerAt, Max: c.pointerAt}
		}
		return Tip{Text: c.editStatus(), At: image.Pt(r.Min.X, r.Max.Y), Now: true}
	case c.rackErr() != "":
		return Tip{Text: "rack: " + c.rackErr(), At: c.pointerAt, Now: true}
	case c.drag.active || !c.pointerOver:
		return Tip{}
	}
	return Tip{Text: c.pageTitleAt(c.pointerAt), At: c.pointerAt}
}

// pageTitleAt is the title the page shows over the image's point p: the
// last item painted there that has one, as the browser shows the innermost
// element's.
func (c *Canvas) pageTitleAt(p image.Point) string {
	if !c.pageOn() || !p.In(c.content) {
		return ""
	}
	if p == c.titleAt && c.titleGen == c.surf.Picture.Gen {
		return c.title
	}
	x, y := c.deviceToPage(float64(p.X)+0.5, float64(p.Y)+0.5)
	title := ""
	pic := c.surf.Picture
	for _, i := range c.pageItemsIn(image.Rectangle{Min: p, Max: p.Add(image.Pt(1, 1))}) {
		it := pic.Items[i]
		if it == nil || it.Title == "" || x < it.X || x >= it.X+it.W || y < it.Y || y >= it.Y+it.H {
			continue
		}
		title = it.Title
	}
	c.titleAt, c.titleGen, c.title = p, pic.Gen, title
	return title
}
