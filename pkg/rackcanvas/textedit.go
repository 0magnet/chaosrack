package rackcanvas

import (
	"image"
	"image/color"

	"github.com/0magnet/progterm/glterm"

	"github.com/0magnet/chaosrack/pkg/controlsurface"
)

// Text a hand types into a control: an equation, a banner, a path. A click
// on a text control opens a field over its cell, as the page's input is;
// Enter sets the text, Escape leaves it as it was, and while it is open
// every key is the text's. A rack that asks for text (Prompter) opens the
// field itself, on its cell or, for a control with none, on the status line.

// textEdit is a text control being typed into.
type textEdit struct {
	control int    // index into the surface's controls
	cell    int    // its cell, or -1 to type on the status line
	ask     string // what the rack asked, if it did
	buf     []rune
	opened  string // the text it opened with
	caret   int
	drawn   image.Rectangle // where the field was drawn last
	// page is the control's box on the page, where onPage says the field
	// is over it, in the page look.
	page   [4]float64
	onPage bool
}

// The field's colors: the page's text inputs (panel.css .numin).
var (
	colorEditBack  = color.RGBA{R: 8, G: 10, B: 12, A: 255}
	colorEditInk   = color.RGBA{R: 230, G: 232, B: 236, A: 255}
	colorEditCaret = color.RGBA{R: 255, G: 59, B: 48, A: 255}
)

// editWidest is how many slots wide the field grows for a long text.
const editWidest = 8

// ReadoutTyper is a rack whose displays write some controls in units of their
// own, as ZOOM in degrees: what one shows for a value, and the value of what is
// typed there. *rackhost.Rack is one.
type ReadoutTyper interface {
	ReadoutShown(id, value string) string
	ReadoutTyped(id, text string) string
}

// editOpen opens text control i for typing, on cell (or -1), saying ask.
func (c *Canvas) editOpen(i, cell int, ask string) {
	if i < 0 || i >= len(c.surf.Controls) {
		return
	}
	c.editClose()
	text := c.surf.Controls[i].Value
	if rack, ok := c.surf.Rack().(ReadoutTyper); ok {
		text = rack.ReadoutShown(c.surf.Controls[i].ID, text)
	}
	buf := []rune(text)
	c.edit = &textEdit{control: i, cell: cell, ask: ask, buf: buf, opened: text, caret: len(buf)}
	c.editDamage()
}

// EditOpenID opens control id for typing, as the rack asked with ask: on
// its cell if it has one.
func (c *Canvas) EditOpenID(id, ask string) {
	i, ok := c.surf.Index(id)
	if !ok {
		return
	}
	if b, on := c.surf.Picture.Ctls[id]; on && c.pageOn() {
		c.editOpen(i, -1, ask)
		c.edit.page, c.edit.onPage = b, true
		c.editDamage()
		return
	}
	cell := -1
	for ci, cl := range c.surf.Layout.Cells {
		if cl.Kind == controlsurface.CellDial && c.surf.Shown(ci) == i {
			cell = ci
		}
	}
	c.editOpen(i, cell, ask)
}

// editClose closes the field without setting anything.
func (c *Canvas) editClose() {
	if c.edit == nil {
		return
	}
	c.damage = append(c.damage, c.edit.drawn)
	c.edit = nil
}

// editDamage asks for the field to be drawn again where it was and is.
func (c *Canvas) editDamage() {
	if c.edit == nil {
		return
	}
	c.damage = append(c.damage, c.edit.drawn, c.editRect())
}

// editRect is where the field is in the image: over its cell's readout, as
// wide as its text needs up to editWidest slots. A field with no cell is
// typed on the status line, which is drawn whole.
func (c *Canvas) editRect() image.Rectangle {
	e := c.edit
	if e != nil && e.onPage {
		// Over the control's box, as tall as a readout, as wide as the text
		// needs and at least the box.
		b := e.page
		h := min(b[3], 22)
		r := c.pageToDevice(b[0], b[1]+(b[3]-h)/2, b[2], h)
		f := c.faces.faceAt(12*c.scale, false)
		want := f.width(string(e.buf)) + int(10*c.scale)
		r.Max.X = max(r.Max.X, r.Min.X+min(want, c.content.Dx()/2))
		return r
	}
	if e == nil || e.cell < 0 || e.cell >= len(c.surf.Layout.Cells) {
		return image.Rectangle{}
	}
	cr := c.surf.Layout.Cells[e.cell].Rect
	r := c.toDevice(image.Rect(cr.Min.X, cr.Min.Y+14, cr.Max.X, cr.Min.Y+34))
	f := c.faces.faceAt(12*c.scale, false)
	want := f.width(string(e.buf)) + int(10*c.scale)
	widest := int(float64(editWidest*controlsurface.SlotWidth) * c.scale)
	r.Max.X = max(r.Max.X, r.Min.X+min(want, widest))
	return r
}

// drawEdit draws the field at r, inside clip: its text, scrolled to keep
// the caret in view, and the caret.
func (c *Canvas) drawEdit(r, clip image.Rectangle) {
	e := c.edit
	e.drawn = r
	clip = clip.Intersect(r)
	fill(c.Image, clip, colorEditBack)
	frame(c.Image, r, max(1, int(c.scale)), colorActive, clip)
	f := c.faces.faceAt(12*c.scale, false)
	pad := int(4 * c.scale)
	before := f.width(string(e.buf[:e.caret]))
	shift := max(0, before-(r.Dx()-2*pad))
	at := image.Pt(r.Min.X+pad-shift, r.Min.Y+(r.Dy()-f.height())/2)
	inner := r.Inset(max(1, int(c.scale)))
	f.draw(c.Image, at, colorEditInk, string(e.buf), clip.Intersect(inner))
	x := at.X + before
	fill(c.Image, image.Rect(x, r.Min.Y+int(3*c.scale), x+max(1, int(c.scale)), r.Max.Y-int(3*c.scale)).Intersect(clip), colorEditCaret)
}

// editKey is a key while the field is open.
func (c *Canvas) editKey(k glterm.KeyEvent) {
	e := c.edit
	switch k.Key {
	case glterm.KeyEscape:
		c.editClose()
		return
	case glterm.KeyEnter:
		i, text := e.control, string(e.buf)
		c.editClose()
		if text == e.opened {
			return
		}
		if rack, ok := c.surf.Rack().(ReadoutTyper); ok {
			text = rack.ReadoutTyped(c.surf.Controls[i].ID, text)
		}
		c.set(i, text)
		return
	case glterm.KeyBackspace:
		if e.caret > 0 {
			e.buf = append(e.buf[:e.caret-1], e.buf[e.caret:]...)
			e.caret--
		}
	case glterm.KeyDelete:
		if e.caret < len(e.buf) {
			e.buf = append(e.buf[:e.caret], e.buf[e.caret+1:]...)
		}
	case glterm.KeyLeft:
		e.caret = max(0, e.caret-1)
	case glterm.KeyRight:
		e.caret = min(len(e.buf), e.caret+1)
	case glterm.KeyHome:
		e.caret = 0
	case glterm.KeyEnd:
		e.caret = len(e.buf)
	case glterm.KeyNone:
		if k.Mods&(glterm.Ctrl|glterm.Alt|glterm.Meta) != 0 || k.Rune < ' ' {
			return
		}
		e.buf = append(e.buf[:e.caret], append([]rune{k.Rune}, e.buf[e.caret:]...)...)
		e.caret++
	default:
		return
	}
	c.editDamage()
}

// editStatus is the status line while the field is open.
func (c *Canvas) editStatus() string {
	e := c.edit
	ctl := &c.surf.Controls[e.control]
	ask := e.ask
	if ask == "" {
		ask = ctl.Module + " · " + ctl.Label
	}
	if e.cell < 0 && !e.onPage {
		text := string(e.buf)
		return ask + ": " + text[:len(string(e.buf[:e.caret]))] + "_" + text[len(string(e.buf[:e.caret])):] + "   Enter sets it, Escape leaves it"
	}
	return ask + ": Enter sets it, Escape leaves it as it was   " + ctl.ID
}

// editOpenHovered opens the field on the control under the pointer, with
// its value, so a number can be typed into a knob as into the page's
// readout (its .numin input). A switch has no value to type.
func (c *Canvas) editOpenHovered() {
	if !c.pointerOver {
		return
	}
	i, cell := c.hoverControl, -1
	if !c.pageOn() && i < 0 && c.hover >= 0 && c.surf.Layout.Cells[c.hover].Kind == controlsurface.CellDial {
		i, cell = c.surf.Shown(c.hover), c.hover
	}
	if i < 0 || i >= len(c.surf.Controls) || c.surf.Controls[i].IsSwitch {
		return
	}
	c.editOpen(i, cell, "")
	if b, ok := c.surf.Picture.Ctls[c.surf.Controls[i].ID]; ok && c.pageOn() {
		c.edit.page, c.edit.onPage = b, true
		c.editDamage()
	}
}
