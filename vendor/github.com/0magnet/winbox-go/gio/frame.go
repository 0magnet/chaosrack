package winboxgio

import (
	"image"
	"image/color"

	"github.com/0magnet/gio/f32"
	"github.com/0magnet/gio/font"
	"github.com/0magnet/gio/io/event"
	"github.com/0magnet/gio/layout"
	"github.com/0magnet/gio/op/clip"
	"github.com/0magnet/gio/op/paint"
	"github.com/0magnet/gio/text"
	"github.com/0magnet/gio/widget/material"

	"github.com/0magnet/winbox-go/wm"
)

// The handle reach outside the frame, from winbox.css, for the blocker area.
const handleReach = 10

func (w *Window) layout(gtx layout.Context, scale float64) {
	f := w.Frame()
	fr := px(f, scale)
	if fr.Empty() {
		return
	}
	body := px(w.Body(), scale)
	if w.Min {
		body = image.Rectangle{}
	}
	// A see-through body leaves its area to what is drawn underneath.
	hole := image.Rectangle{}
	if w.BodySeeThrough {
		hole = body
	}

	// The window and its handles take every press over them, so nothing
	// underneath gets one.
	reach := int(handleReach*scale + 0.5)
	for _, r := range rectRing(fr.Inset(-reach), hole) {
		block := clip.Rect(r).Push(gtx.Ops)
		event.Op(gtx.Ops, w.Window)
		block.Pop()
	}

	if !w.Max && w.Docked() == wm.EdgeNone && !w.HasClass("no-shadow") {
		if hole.Empty() {
			drawShadow(gtx, fr, scale)
		} else {
			// Only outside the frame, so the shadow does not darken the body.
			big := fr.Inset(-int(40 * scale))
			for _, r := range rectRing(big, fr) {
				cl := clip.Rect(r).Push(gtx.Ops)
				drawShadow(gtx, fr, scale)
				cl.Pop()
			}
		}
	}
	for _, r := range rectRing(fr, hole) {
		cl := clip.Rect(r).Push(gtx.Ops)
		w.drawBackground(gtx, fr)
		cl.Pop()
	}

	if !body.Empty() {
		if hole.Empty() {
			paint.FillShape(gtx.Ops, w.BodyColor, clip.Rect(body).Op())
		}
		if w.Content != nil {
			cl := clip.Rect(body).Push(gtx.Ops)
			t := offset(gtx, body.Min)
			cgtx := gtx
			cgtx.Constraints = layout.Exact(body.Size())
			w.Content(cgtx)
			t.Pop()
			cl.Pop()
		}
	}

	if !w.HasClass("no-header") {
		w.drawHeader(gtx, scale)
	}
}

// rectRing is r less the hole inside it, as up to four rectangles, or r
// itself when the hole is empty.
func rectRing(r, hole image.Rectangle) []image.Rectangle {
	hole = hole.Intersect(r)
	if hole.Empty() {
		return []image.Rectangle{r}
	}
	out := make([]image.Rectangle, 0, 4)
	for _, p := range []image.Rectangle{
		image.Rect(r.Min.X, r.Min.Y, r.Max.X, hole.Min.Y),
		image.Rect(r.Min.X, hole.Max.Y, r.Max.X, r.Max.Y),
		image.Rect(r.Min.X, hole.Min.Y, hole.Min.X, hole.Max.Y),
		image.Rect(hole.Max.X, hole.Min.Y, r.Max.X, hole.Max.Y),
	} {
		if !p.Empty() {
			out = append(out, p)
		}
	}
	return out
}

// drawShadow approximates winbox.css's two soft drop shadows, which fall
// mostly below the window.
func drawShadow(gtx layout.Context, r image.Rectangle, scale float64) {
	const layers = 12
	for i := layers; i >= 1; i-- {
		spread := int(float64(i) * 1.5 * scale)
		dy := int(float64(i)*1.5*scale + 0.5)
		sr := r.Inset(-spread).Add(image.Pt(0, dy))
		a := uint8(5)
		paint.FillShape(gtx.Ops, color.NRGBA{A: a}, clip.UniformRRect(sr, spread).Op(gtx.Ops))
	}
}

func (w *Window) drawBackground(gtx layout.Context, r image.Rectangle) {
	if w.BackgroundEnd == (color.NRGBA{}) {
		paint.FillShape(gtx.Ops, w.Background, clip.Rect(r).Op())
		return
	}
	cl := clip.Rect(r).Push(gtx.Ops)
	paint.LinearGradientOp{
		Stop1:  f32.Pt(float32(r.Min.X), 0),
		Color1: w.Background,
		Stop2:  f32.Pt(float32(r.Max.X), 0),
		Color2: w.BackgroundEnd,
	}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	cl.Pop()
}

func (w *Window) drawHeader(gtx layout.Context, scale float64) {
	f := w.Frame()
	head := px(wm.Rect{X: f.X, Y: f.Y, W: f.W, H: w.Header}, scale)
	cl := clip.Rect(head).Push(gtx.Ops)
	defer cl.Pop()

	// Title: 14px Arial in white, 10px in, clipped short of the buttons.
	right := head.Max.X - int(float64(len(w.Controls()))*wm.ControlWidth*scale)
	right = w.drawHeaderButtons(gtx, head, right, scale)
	titleArea := image.Rect(head.Min.X+int(10*scale), head.Min.Y, right, head.Max.Y)
	if !titleArea.Empty() && w.Title != "" {
		size := w.TitleSize
		if size == 0 {
			size = 14
		}
		lbl := material.Label(w.desk.Theme, size, w.Title)
		lbl.Color = ColorTitle
		lbl.MaxLines = 1
		lbl.Truncator = "…"
		lbl.Font = font.Font{Typeface: "Go"}
		lbl.Alignment = text.Start
		t := offset(gtx, titleArea.Min)
		tc := clip.Rect{Max: titleArea.Size()}.Push(gtx.Ops)
		lgtx := gtx
		lgtx.Constraints = layout.Exact(titleArea.Size())
		layout.W.Layout(lgtx, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			return lbl.Layout(gtx)
		})
		tc.Pop()
		t.Pop()
	}

	for _, p := range w.Controls() {
		r := px(w.ControlRect(p), scale)
		drawControl(gtx, p, r, scale)
	}
}
