package winboxgio

import (
	"image"
	"math"

	"github.com/0magnet/gio/f32"
	"github.com/0magnet/gio/layout"
	"github.com/0magnet/gio/op/clip"
	"github.com/0magnet/gio/op/paint"

	"github.com/0magnet/winbox-go/wm"
)

// drawControl draws a title bar button's icon in white, sized and placed as
// winbox.css places its SVG backgrounds.
func drawControl(gtx layout.Context, p wm.Part, r image.Rectangle, scale float64) {
	c := f32.Pt(float32(r.Min.X+r.Max.X)/2, float32(r.Min.Y+r.Max.Y)/2)
	s := float32(scale)
	switch p {
	case wm.PartMin:
		// A 14px bar, 6px below the middle.
		w, h := 14*s, 1.75*s
		y := c.Y + 6*s
		fillRRect(gtx, frect(c.X-w/2, y-h/2, c.X+w/2, y+h/2), h/2)
	case wm.PartMax:
		// Two overlapping rounded squares, 17px across.
		u := 17 * s / 96
		o := f32.Pt(c.X-48*u, c.Y-48*u)
		at := func(x, y float32) f32.Point { return f32.Pt(o.X+x*u, o.Y+y*u) }
		var back clip.Path
		back.Begin(gtx.Ops)
		back.MoveTo(at(16, 72))
		back.LineTo(at(16, 20))
		back.QuadTo(at(16, 12), at(24, 12))
		back.LineTo(at(72, 12))
		strokePath(gtx, back.End(), 8*u)
		stroke := func(x0, y0, x1, y1 float32) {
			strokeRRect(gtx, frect(o.X+x0*u, o.Y+y0*u, o.X+x1*u, o.Y+y1*u), 10*u, 8*u)
		}
		stroke(32, 28, 88, 84)
	case wm.PartFull:
		// Four corner brackets, 16px across, stroke 2.5 in a 24 unit box.
		u := 16 * s / 24
		o := f32.Pt(c.X-12*u, c.Y-12*u)
		at := func(x, y float32) f32.Point { return f32.Pt(o.X+x*u, o.Y+y*u) }
		corners := [4][3][2]float32{
			{{8, 3}, {3, 3}, {3, 8}},
			{{16, 3}, {21, 3}, {21, 8}},
			{{21, 16}, {21, 21}, {16, 21}},
			{{3, 16}, {3, 21}, {8, 21}},
		}
		for _, k := range corners {
			var pth clip.Path
			pth.Begin(gtx.Ops)
			pth.MoveTo(at(k[0][0], k[0][1]))
			pth.LineTo(at(k[1][0], k[1][1]))
			pth.LineTo(at(k[2][0], k[2][1]))
			strokePath(gtx, pth.End(), 2.5*u)
		}
	case wm.PartClose:
		// An X, 15px across, 5px from the left of its slot.
		u := 15 * s / 18
		o := f32.Pt(float32(r.Min.X)+5*s, c.Y-7.5*s)
		at := func(x, y float32) f32.Point { return f32.Pt(o.X+(x+1)*u, o.Y+(y+1)*u) }
		for _, l := range [2][4]float32{{1, 1, 15, 15}, {15, 1, 1, 15}} {
			var pth clip.Path
			pth.Begin(gtx.Ops)
			pth.MoveTo(at(l[0], l[1]))
			pth.LineTo(at(l[2], l[3]))
			strokePath(gtx, pth.End(), 2*u)
		}
	case wm.PartDock:
		// A frame with a filled strip on its left: a window against an edge.
		w := 15 * s
		box := frect(c.X-w/2, c.Y-w/2, c.X+w/2, c.Y+w/2)
		strokeRRect(gtx, box, 2*s, 1.75*s)
		fillRRect(gtx, frect(box.x0, box.y0, box.x0+5*s, box.y1), 2*s)
	default:
	}
}

func strokePath(gtx layout.Context, p clip.PathSpec, width float32) {
	paint.FillShape(gtx.Ops, ColorTitle, clip.Stroke{Path: p, Width: width}.Op())
}

func fillRRect(gtx layout.Context, r rectF, radius float32) {
	rr := clip.RRect{Rect: rectInt(r), SE: int(radius), SW: int(radius), NE: int(radius), NW: int(radius)}
	paint.FillShape(gtx.Ops, ColorTitle, rr.Op(gtx.Ops))
}

func strokeRRect(gtx layout.Context, r rectF, radius, width float32) {
	rr := clip.RRect{Rect: rectInt(r), SE: int(radius), SW: int(radius), NE: int(radius), NW: int(radius)}
	paint.FillShape(gtx.Ops, ColorTitle, clip.Stroke{Path: rr.Path(gtx.Ops), Width: width}.Op())
}

type rectF struct{ x0, y0, x1, y1 float32 }

func frect(x0, y0, x1, y1 float32) rectF { return rectF{x0, y0, x1, y1} }

func rectInt(r rectF) image.Rectangle {
	return image.Rect(int(math.Round(float64(r.x0))), int(math.Round(float64(r.y0))),
		int(math.Round(float64(r.x1))), int(math.Round(float64(r.y1))))
}
