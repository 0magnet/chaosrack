package rackcanvas

import (
	"image"
	"image/color"
	"math"
	"strings"

	"github.com/0magnet/chaosrack/pkg/dotmatrix"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// The page's look beyond boxes and words, where the picture records it
// (rackpic.Item): the modules' plates shaded top to bottom with rounded
// corners and a lit top edge, the rule under a module's name, the text in
// the page's own faces, sizes and letter spacing, and the dot-matrix
// displays dot by dot.

// pageBoxStyled reports whether an item's box is drawn as the page styles
// it rather than as a plain fill and frame.
func pageBoxStyled(it *rackpic.Item) bool {
	return it.Round == 0 && (len(it.Gradient) == 2 || it.CornerRadius > 0 || it.Highlight != nil || it.BorderBottom != nil)
}

// pageBox paints an item's box at r inside clip: its border, its fill or
// gradient inside the border, its lit top edge and the rule under it, with
// the corners rounded.
func (c *Canvas) pageBox(it *rackpic.Item, r, clip image.Rectangle) {
	rad := it.CornerRadius * c.scale
	line := max(1, int(math.Round(c.scale)))
	inner, innerRad := r, rad
	if it.Border != nil {
		roundBox(c.Image, r, rad, func(float64) color.RGBA { return rackpic.RGB(*it.Border) }, clip)
		inner = r.Inset(line)
		innerRad = max(0, rad-float64(line))
	}
	switch {
	case len(it.Gradient) == 2:
		top, bottom := rackpic.RGB(it.Gradient[0]), rackpic.RGB(it.Gradient[1])
		roundBox(c.Image, inner, innerRad, func(t float64) color.RGBA { return mix(top, bottom, t) }, clip)
	case it.Fill != nil:
		col := rackpic.RGB(*it.Fill)
		roundBox(c.Image, inner, innerRad, func(float64) color.RGBA { return col }, clip)
	}
	if it.Highlight != nil {
		in := int(math.Ceil(innerRad))
		fill(c.Image, image.Rect(inner.Min.X+in, inner.Min.Y, inner.Max.X-in, inner.Min.Y+line).Intersect(clip), rackpic.RGB(*it.Highlight))
	}
	if it.BorderBottom != nil {
		fill(c.Image, image.Rect(r.Min.X, r.Max.Y-line, r.Max.X, r.Max.Y).Intersect(clip), rackpic.RGB(*it.BorderBottom))
	}
}

// roundBox fills r with its corners rounded by rad pixels, each row in the
// color at its share t of the way down, the corners' edges blended.
func roundBox(img *image.RGBA, r image.Rectangle, rad float64, at func(t float64) color.RGBA, clip image.Rectangle) {
	vis := r.Intersect(clip).Intersect(img.Rect)
	if vis.Empty() {
		return
	}
	rad = min(rad, float64(min(r.Dx(), r.Dy()))/2)
	h := float64(max(1, r.Dy()-1))
	for y := vis.Min.Y; y < vis.Max.Y; y++ {
		col := at(float64(y-r.Min.Y) / h)
		// How far into a corner's square this row is, from the corner's center.
		dy := 0.0
		if top := float64(y-r.Min.Y) + 0.5; top < rad {
			dy = rad - top
		} else if bot := float64(r.Max.Y-y) - 0.5; bot < rad {
			dy = rad - bot
		}
		if dy == 0 {
			fill(img, image.Rect(vis.Min.X, y, vis.Max.X, y+1), col)
			continue
		}
		for x := vis.Min.X; x < vis.Max.X; x++ {
			dx := 0.0
			if left := float64(x-r.Min.X) + 0.5; left < rad {
				dx = rad - left
			} else if right := float64(r.Max.X-x) - 0.5; right < rad {
				dx = rad - right
			}
			cover := 1.0
			if dx > 0 {
				cover = max(0, min(1, rad-math.Hypot(dx, dy)+0.5))
			}
			if cover <= 0 {
				continue
			}
			blend(img, image.Rect(x, y, x+1, y+1), color.RGBA{col.R, col.G, col.B, uint8(255 * cover)})
		}
	}
}

// mix is a and b mixed, t of the way to b.
func mix(a, b color.RGBA, t float64) color.RGBA {
	t = max(0, min(1, t))
	f := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t + 0.5) }
	return color.RGBA{f(a.R, b.R), f(a.G, b.G), f(a.B, b.B), 255}
}

// pageTextStyled writes an item's words in the page's own face for them,
// and reports whether the item names one.
func (c *Canvas) pageTextStyled(item int, it *rackpic.Item, text string, r, clip image.Rectangle) bool {
	if it.FontFace == "" || it.Ink == nil {
		return false
	}
	ink := rackpic.RGB(*it.Ink)
	if t := trimmed(text); t == "↺" || t == "↻" {
		c.pageTurnArrow(r, ink, t == "↻", clip)
		return true
	}
	if it.FontFace == "dmd" {
		c.dotMatrix(it, text, ink, r, clip)
		return true
	}
	if it.FontSize <= 0 {
		return false
	}
	f := c.faces.faceOf(it.FontFace, it.FontSize*c.scale, it.FontBold != 0)
	if f == nil {
		return false
	}
	spacing := it.LetterSpacing * c.scale
	runes := []rune(text)
	if it.Vertical != 0 || (len(runes) > 1 && it.H > 2.5*it.W) {
		pitch := min(float64(r.Dy())/float64(len(runes)), float64(f.height())+spacing)
		cx := (r.Min.X + r.Max.X) / 2
		for k, ch := range runes {
			s := string(ch)
			f.draw(c.Image, image.Pt(cx-f.width(s)/2, r.Min.Y+int(float64(k)*pitch)), ink, s, clip)
		}
		return true
	}
	text = trimmed(text)
	w := f.widthSpaced(text, spacing)
	pad := 0
	if it.Fill != nil || it.Border != nil {
		pad = int(math.Round(3 * c.scale)) // the displays' padding
	}
	x := r.Min.X + int(math.Round(it.PadLeft*c.scale))
	if from, ok := c.page.textFrom[item]; ok {
		x = c.pageToDevice(from, 0, 0, 0).Min.X
	}
	switch it.Align {
	case "c":
		x = r.Min.X + (r.Dx()-w)/2
	case "r":
		x = r.Max.X - w - pad
	}
	at := image.Pt(x, r.Min.Y+(r.Dy()-f.height())/2)
	if it.TextGlow != nil {
		g := rackpic.RGB(*it.TextGlow)
		g.A = 70
		for _, d := range []image.Point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			f.drawSpaced(c.Image, at.Add(d), g, text, clip, spacing)
		}
	}
	f.drawSpaced(c.Image, at, ink, text, clip, spacing)
	return true
}

// dotMatrixDark is how much of the ink a dot that is not lit shows, as the
// page's .dmd-off.
const dotMatrixDark = 0.07

// dotMatrix draws a dot-matrix display's words as the page does
// (pkg/dotmatrix): every dot of its characters there, the lit ones in ink
// and the rest faint, the characters left to right or one under another,
// the whole centered in r.
func (c *Canvas) dotMatrix(it *rackpic.Item, text string, ink color.RGBA, r, clip image.Rectangle) {
	pitch := it.DotPitch * c.scale
	n := it.DotChars
	runes := []rune(strings.TrimRight(text, " "))
	if n <= 0 {
		n = len(runes)
	}
	if pitch <= 0 || n <= 0 {
		return
	}
	vertical := it.Vertical != 0
	cols, rows := float64(dotmatrix.Width(n)), float64(dotmatrix.Rows)
	if vertical {
		cols, rows = dotmatrix.Cols, float64(dotmatrix.Height(n))
	}
	x0 := float64(r.Min.X+r.Max.X)/2 - cols*pitch/2
	y0 := float64(r.Min.Y+r.Max.Y)/2 - rows*pitch/2
	dark := color.RGBA{ink.R, ink.G, ink.B, uint8(math.Round(255 * dotMatrixDark))}
	size := max(1, int(math.Round(pitch*0.8)))
	for i := range n {
		var g [dotmatrix.Rows]uint8
		if i < len(runes) {
			g = dotmatrix.Glyph(runes[i])
		}
		cx, cy := float64(i*(dotmatrix.Cols+dotmatrix.Gap)), 0.0
		if vertical {
			cx, cy = 0, float64(i*(dotmatrix.Rows+dotmatrix.Gap))
		}
		for row := range dotmatrix.Rows {
			for col := range dotmatrix.Cols {
				px := int(math.Round(x0 + (cx+float64(col)+0.1)*pitch))
				py := int(math.Round(y0 + (cy+float64(row)+0.1)*pitch))
				dot := image.Rect(px, py, px+size, py+size).Intersect(clip)
				if g[row]&(1<<(dotmatrix.Cols-1-col)) != 0 {
					fill(c.Image, dot, ink)
				} else {
					fill(c.Image, dot, dark)
				}
			}
		}
	}
}

// pageTurnArrow draws ↺ (or ↻ when clockwise), which no face here has and
// the browser takes from a symbol font: an open circle with a head at the
// open end, centered in r.
func (c *Canvas) pageTurnArrow(r image.Rectangle, ink color.RGBA, clockwise bool, clip image.Rectangle) {
	rad := 0.32 * float64(min(r.Dx(), r.Dy()))
	if rad < 2 {
		return
	}
	cx, cy := float64(r.Min.X+r.Max.X)/2, float64(r.Min.Y+r.Max.Y)/2
	w := max(1, rad/3.5)
	// The gap is at the top right; the head points along the circle into it.
	gapFrom, gapTo := -math.Pi/2, -math.Pi/2+math.Pi/2.6
	box := image.Rect(int(cx-rad-w-1), int(cy-rad-w-1), int(cx+rad+w+2), int(cy+rad+w+2)).Intersect(clip).Intersect(c.Image.Rect)
	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			if clockwise {
				dx = -dx
			}
			a := math.Atan2(dy, dx)
			if a > gapFrom && a < gapTo {
				continue
			}
			cover := max(0, min(1, w/2-math.Abs(math.Hypot(dx, dy)-rad)+0.5))
			if cover > 0 {
				blend(c.Image, image.Rect(x, y, x+1, y+1), color.RGBA{ink.R, ink.G, ink.B, uint8(255 * cover)})
			}
		}
	}
	// The head: a triangle at the gap's far end, pointing back along the
	// circle (counterclockwise on screen).
	tip := gapTo
	px, py := cx+rad*math.Cos(tip), cy+rad*math.Sin(tip)
	size := w * 1.8
	ux, uy := -math.Sin(tip), math.Cos(tip) // along the circle, increasing angle
	nx, ny := math.Cos(tip), math.Sin(tip)  // outward
	if clockwise {
		px = 2*cx - px
		ux, nx = -ux, -nx
	}
	head := [3][2]float64{
		{px - ux*size, py - uy*size},
		{px + nx*size + ux*size*0.3, py + ny*size + uy*size*0.3},
		{px - nx*size + ux*size*0.3, py - ny*size + uy*size*0.3},
	}
	hb := image.Rect(int(px-2*size), int(py-2*size), int(px+2*size)+1, int(py+2*size)+1).Intersect(clip).Intersect(c.Image.Rect)
	for y := hb.Min.Y; y < hb.Max.Y; y++ {
		for x := hb.Min.X; x < hb.Max.X; x++ {
			if inTriangle(float64(x)+0.5, float64(y)+0.5, head) {
				fill(c.Image, image.Rect(x, y, x+1, y+1), ink)
			}
		}
	}
}

// inTriangle reports whether (x, y) is inside the triangle t.
func inTriangle(x, y float64, t [3][2]float64) bool {
	side := func(a, b [2]float64) float64 { return (b[0]-a[0])*(y-a[1]) - (b[1]-a[1])*(x-a[0]) }
	d1, d2, d3 := side(t[0], t[1]), side(t[1], t[2]), side(t[2], t[0])
	neg := d1 < 0 || d2 < 0 || d3 < 0
	pos := d1 > 0 || d2 > 0 || d3 > 0
	return !(neg && pos)
}
