package winboxgio

import (
	"image"
	"image/color"

	"github.com/0magnet/gio/font"
	"github.com/0magnet/gio/layout"
	"github.com/0magnet/gio/op"
	"github.com/0magnet/gio/op/clip"
	"github.com/0magnet/gio/op/paint"
	"github.com/0magnet/gio/unit"
	"github.com/0magnet/gio/widget/material"

	"github.com/0magnet/winbox-go/wm"
)

// HeaderButton is a word or a symbol in a window's title bar, left of the
// standard buttons, as a page adds its own controls to a winbox header. One
// with no OnPress is a label.
type HeaderButton struct {
	Label string
	// Size is the text's size; 0 means 13.
	Size unit.Sp
	// Spacing is extra space after each letter, in Dp.
	Spacing float64
	// Icon, when set, draws a standard button's icon (wm.PartMax for two
	// squares, and so on) in place of Label, scaled to the title bar.
	Icon wm.Part
	// Draw, when set, draws a picture of the page's own in place of Label or
	// Icon, as wide as an icon. at is the button's place on the desktop, in
	// pixels, so the page also learns where the button is.
	Draw func(gtx layout.Context, at image.Rectangle)
	// Faint draws the text at three quarters, as a label beside buttons.
	Faint bool
	// Lit, when it reports true, draws the button on a lighter ground, as
	// the one in force of a set.
	Lit     func() bool
	OnPress func()

	at wm.Rect // where it was drawn last, in Dp
}

// colorButtonLit is the ground of a lit header button.
var colorButtonLit = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x40}

// headerButtonPad is the room either side of a button's text, in Dp.
const headerButtonPad = 4.0

// headerButtonGap is the room between two buttons, in Dp.
const headerButtonGap = 6.0

// headerButtonAt is the button of the window w under x, y in Dp, or nil.
func (w *Window) headerButtonAt(x, y float64) *HeaderButton {
	for i := range w.HeaderButtons {
		b := &w.HeaderButtons[i]
		if b.OnPress != nil && b.at.Contains(x, y) {
			return b
		}
	}
	return nil
}

// drawHeaderButtons draws the buttons right to left from right, the left
// edge of the standard buttons, and returns the left edge they reach, in
// pixels.
func (w *Window) drawHeaderButtons(gtx layout.Context, head image.Rectangle, right int, scale float64) int {
	var scratch op.Ops
	for i := len(w.HeaderButtons) - 1; i >= 0; i-- {
		b := &w.HeaderButtons[i]
		b.at = wm.Rect{}
		lbl := w.headerLabel(b, "")
		pad := int(headerButtonPad*scale + 0.5)
		gap := int(b.Spacing*scale + 0.5)
		width := 0
		if b.Icon != wm.PartNone || b.Draw != nil {
			width = int(float64(w.Header)*0.6*scale + 0.5)
		}
		for _, ch := range b.Label {
			lbl.Text = string(ch)
			width += textWidth(gtx, &scratch, lbl) + gap
		}
		if i < len(w.HeaderButtons)-1 {
			right -= int(headerButtonGap*scale + 0.5)
		}
		r := image.Rect(right-width-2*pad, head.Min.Y, right, head.Max.Y)
		if r.Min.X < head.Min.X {
			continue
		}
		if b.Lit != nil && b.Lit() {
			in := r.Inset(int(2 * scale))
			paint.FillShape(gtx.Ops, colorButtonLit, clip.UniformRRect(in, int(3*scale)).Op(gtx.Ops))
		}
		if b.Icon != wm.PartNone || b.Draw != nil {
			if b.Draw != nil {
				b.Draw(gtx, r)
			} else {
				drawControl(gtx, b.Icon, r, scale*w.Header/defaultHeader)
			}
			b.at = wm.Rect{X: float64(r.Min.X) / scale, Y: float64(r.Min.Y) / scale, W: float64(r.Dx()) / scale, H: float64(r.Dy()) / scale}
			right = r.Min.X
			continue
		}
		x := r.Min.X + pad
		for _, ch := range b.Label {
			lbl.Text = string(ch)
			x += textAt(gtx, lbl, image.Rect(x, r.Min.Y, r.Max.X, r.Max.Y)) + gap
		}
		b.at = wm.Rect{X: float64(r.Min.X) / scale, Y: float64(r.Min.Y) / scale, W: float64(r.Dx()) / scale, H: float64(r.Dy()) / scale}
		right = r.Min.X
	}
	return right
}

// headerLabel is the label b is drawn with.
func (w *Window) headerLabel(b *HeaderButton, s string) material.LabelStyle {
	size := b.Size
	if size == 0 {
		size = 13
	}
	lbl := material.Label(w.desk.Theme, size, s)
	lbl.Color = ColorTitle
	if b.Faint {
		lbl.Color.A = 0xbf
	}
	lbl.MaxLines = 1
	lbl.Font = font.Font{Typeface: "Go"}
	return lbl
}

// textWidth is how wide lbl lays out, measured into scratch.
func textWidth(gtx layout.Context, scratch *op.Ops, lbl material.LabelStyle) int {
	scratch.Reset()
	mgtx := gtx
	mgtx.Ops = scratch
	mgtx.Constraints = layout.Constraints{Max: image.Pt(1<<20, 1<<20)}
	return lbl.Layout(mgtx).Size.X
}

// textAt draws lbl at the left of r and in the middle of its height, and
// returns its width.
func textAt(gtx layout.Context, lbl material.LabelStyle, r image.Rectangle) int {
	t := offset(gtx, r.Min)
	defer t.Pop()
	lgtx := gtx
	lgtx.Constraints = layout.Exact(r.Size())
	var width int
	layout.W.Layout(lgtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = image.Point{}
		d := lbl.Layout(gtx)
		width = d.Size.X
		return d
	})
	return width
}

// defaultHeader is winbox.css's title bar height, which the icons are
// drawn for.
const defaultHeader = 35.0
