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
		c.pageResetArrow(it, r, clip)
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
		if it.LetterPitch > 0 {
			pitch = it.LetterPitch * c.scale
		}
		cx := (r.Min.X + r.Max.X) / 2
		for k, ch := range runes {
			s := string(ch)
			f.draw(c.Image, image.Pt(cx-f.width(s)/2, r.Min.Y+int(math.Round((float64(k)+0.5)*pitch-float64(f.height())/2))), ink, s, clip)
		}
		return true
	}
	text = trimmed(text)
	w := f.widthSpaced(text, spacing)
	if it.TextTurn != nil && math.Abs(*it.TextTurn) > 0.05 {
		cx, cy := c.pageCenter(it)
		textTurned(c.Image, f, text, ink, cx, cy, *it.TextTurn, spacing, clip)
		return true
	}
	pad := 0
	if it.Fill != nil || it.Border != nil {
		pad = int(math.Round(3 * c.scale)) // the displays' padding
	}
	// Where the box is to a fraction of a pixel, so a centered word is
	// rounded once, not with its box.
	cx, cy := c.pageCenter(it)
	hw := it.W * c.scale / 2
	if r != c.pageToDevice(it.X, it.Y, it.W, it.H) {
		cx, cy, hw = float64(r.Min.X+r.Max.X)/2, float64(r.Min.Y+r.Max.Y)/2, float64(r.Dx())/2
	}
	x := r.Min.X + int(math.Round(it.PadLeft*c.scale))
	if from, ok := c.page.textFrom[item]; ok {
		x = c.pageToDevice(from, 0, 0, 0).Min.X
	}
	switch it.Align {
	case "c":
		x = int(math.Round(cx - float64(w)/2))
	case "r":
		right := 3 * c.scale * float64(min(pad, 1))
		if it.PadRight > 0 {
			right = it.PadRight * c.scale
		}
		x = int(math.Round(cx + hw - float64(w) - right))
	}
	at := image.Pt(x, int(math.Round(cy-float64(f.height())/2)))
	if it.TextGlow != nil {
		c.textGlow(f, at, rackpic.RGB(*it.TextGlow), text, clip, spacing)
	}
	if it.TextStroke > 0 {
		textStroke(c.Image, f, at, ink, text, clip, spacing, it.TextStroke*c.scale)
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
	// Centered where the box is to a fraction of a pixel, as the page's SVG is.
	mx, my := c.pageCenter(it)
	if r != c.pageToDevice(it.X, it.Y, it.W, it.H) {
		mx, my = float64(r.Min.X+r.Max.X)/2, float64(r.Min.Y+r.Max.Y)/2
	}
	x0 := mx - cols*pitch/2
	y0 := my - rows*pitch/2
	dark := color.RGBA{ink.R, ink.G, ink.B, uint8(math.Round(255 * dotMatrixDark))}
	size := pitch * 0.8
	// The lit dots' glow (panel.css .dmd-on drop-shadow 0 0 0.6px), in the
	// SVG's dot units.
	glow, glowOn := color.RGBA{}, it.TextGlow != nil
	if glowOn {
		glow = rackpic.RGB(*it.TextGlow)
	}
	sigma := dotMatrixGlow * pitch
	for pass := range 2 {
		if pass == 0 && !glowOn {
			continue
		}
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
					px := x0 + (cx+float64(col)+0.1)*pitch
					py := y0 + (cy+float64(row)+0.1)*pitch
					lit := g[row]&(1<<(dotmatrix.Cols-1-col)) != 0
					switch {
					case pass == 0 && lit:
						glowSquare(c.Image, px, py, px+size, py+size, sigma, glow, clip)
					case pass == 1 && lit:
						fillCover(c.Image, px, py, px+size, py+size, ink, clip)
					case pass == 1:
						fillCover(c.Image, px, py, px+size, py+size, dark, clip)
					}
				}
			}
		}
	}
}

// dotMatrixGlow is the lit dots' glow's deviation, in dots.
const dotMatrixGlow = 0.3

// glowSquare lays c over the square x0..x1, y0..y1 blurred by a Gaussian of
// deviation sigma, as a drop shadow under it.
func glowSquare(img *image.RGBA, x0, y0, x1, y1, sigma float64, c color.RGBA, clip image.Rectangle) {
	if sigma <= 0 {
		return
	}
	reach := 3 * sigma
	box := image.Rect(int(math.Floor(x0-reach)), int(math.Floor(y0-reach)), int(math.Ceil(x1+reach)), int(math.Ceil(y1+reach))).Intersect(clip).Intersect(img.Rect)
	cover := func(a, b, v float64) float64 {
		k := 1 / (sigma * math.Sqrt2)
		return 0.5 * (math.Erf((b-v)*k) - math.Erf((a-v)*k))
	}
	for y := box.Min.Y; y < box.Max.Y; y++ {
		cy := cover(y0, y1, float64(y)+0.5)
		for x := box.Min.X; x < box.Max.X; x++ {
			if v := cy * cover(x0, x1, float64(x)+0.5); v > 0.004 {
				blendPixel(img, x, y, c, min(1, v))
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

// pageResetArrow draws a reset button's ↺ or ↻ as the page shows it. B612
// Mono has no arrows, so the browser falls back to DejaVu Sans Mono's: an
// open circle about 0.28 of the font size across its radius, its gap at the
// top, with a right-angled head at the end it turns to.
func (c *Canvas) pageResetArrow(it *rackpic.Item, r, clip image.Rectangle) {
	ink := rackpic.RGB(*it.Ink)
	fs := it.FontSize * c.scale
	if fs <= 0 {
		fs = float64(r.Dy())
	}
	rad, w := 0.28*fs, max(0.9, 0.08*fs)
	cx, cy := float64(r.Min.X+r.Max.X)/2, float64(r.Min.Y+r.Max.Y)/2-0.07*fs
	mirror := 1.0 // ↺ turns anticlockwise and ends at the right
	if it.Text == "↻" {
		mirror = -1
	}
	at := func(deg float64) (x, y float64) {
		a := deg * math.Pi / 180
		return cx + mirror*rad*math.Cos(a), cy - rad*math.Sin(a)
	}
	const from, to, steps = 142.0, 440.0, 24
	x0, y0 := at(from)
	for i := 1; i <= steps; i++ {
		x1, y1 := at(from + (to-from)*float64(i)/steps)
		bar(c.Image, x0, y0, x1, y1, w, ink, clip)
		x0, y0 = x1, y1
	}
	head := 0.27 * fs
	bar(c.Image, x0, y0, x0+mirror*head, y0, w, ink, clip)
	bar(c.Image, x0, y0, x0, y0+head, w, ink, clip)
}

// pageConicRing draws a color dial: the item's conic gradient between its
// ring's inner and outer edge, angles clockwise from the top as CSS turns
// them, the edges blended over a pixel.
func (c *Canvas) pageConicRing(it *rackpic.Item, r, clip image.Rectangle) {
	vis := r.Intersect(clip).Intersect(c.Image.Rect)
	if vis.Empty() {
		return
	}
	cx, cy := float64(r.Min.X+r.Max.X)/2, float64(r.Min.Y+r.Max.Y)/2
	rad := float64(min(r.Dx(), r.Dy())) / 2
	in, out := it.RingIn*rad, it.RingOut*rad
	from := it.Conic[0]
	stops := it.Conic[1:]
	for y := vis.Min.Y; y < vis.Max.Y; y++ {
		for x := vis.Min.X; x < vis.Max.X; x++ {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			d := math.Hypot(dx, dy)
			cover := min(1, max(0, d-in+0.5), max(0, out-d+0.5))
			if cover <= 0 {
				continue
			}
			deg := math.Mod(math.Atan2(dx, -dy)*180/math.Pi-from+720, 360)
			col, ok := conicAt(stops, deg)
			if !ok {
				continue
			}
			blendPixel(c.Image, x, y, col, cover)
		}
	}
}

// conicAt is a conic gradient's color at deg, from stops as [color, deg,
// ...]; ok is false where it is clear.
func conicAt(stops []float64, deg float64) (color.RGBA, bool) {
	n := len(stops) / 2
	for i := 0; i+1 < n; i++ {
		a, da, b, db := stops[2*i], stops[2*i+1], stops[2*i+2], stops[2*i+3]
		if deg < da || deg > db {
			continue
		}
		if a < 0 || b < 0 {
			return color.RGBA{}, false
		}
		t := 0.0
		if db > da {
			t = (deg - da) / (db - da)
		}
		return mix(rackpic.RGB(int(a)), rackpic.RGB(int(b)), t), true
	}
	return color.RGBA{}, false
}

// blendPixel lays c over the image's pixel at x, y by cover.
func blendPixel(img *image.RGBA, x, y int, c color.RGBA, cover float64) {
	o := img.RGBAAt(x, y)
	f := func(a, b uint8) uint8 { return uint8(float64(a) + (float64(b)-float64(a))*cover + 0.5) }
	img.SetRGBA(x, y, color.RGBA{f(o.R, c.R), f(o.G, c.G), f(o.B, c.B), 255})
}

// textGlowBlur is the LED readouts' glow (panel.css .numin text-shadow 0 0
// 4px): a blur of 4 CSS pixels, a Gaussian of 2 pixels' deviation (CSS
// Backgrounds 3 §7.2), its color laid on at the blurred shape's coverage.
const textGlowBlur = 2.0

// textGlow lays text's glow under where it is drawn: its shape blurred, in
// glow's color, as the browser draws a text-shadow.
func (c *Canvas) textGlow(f *textFace, at image.Point, glow color.RGBA, text string, clip image.Rectangle, spacing float64) {
	sigma := textGlowBlur * c.scale
	rad := int(math.Ceil(3 * sigma))
	w := f.widthSpaced(text, spacing)
	box := image.Rect(at.X-rad, at.Y-rad, at.X+w+rad, at.Y+f.height()+rad)
	mask := image.NewRGBA(box)
	f.drawSpaced(mask, at, color.RGBA{A: 255, R: 255, G: 255, B: 255}, text, box, spacing)
	a := make([]float64, box.Dx()*box.Dy())
	for y := range box.Dy() {
		for x := range box.Dx() {
			a[y*box.Dx()+x] = float64(mask.Pix[y*mask.Stride+4*x+3]) / 255
		}
	}
	gaussBlur(a, box.Dx(), box.Dy(), sigma)
	vis := box.Intersect(clip).Intersect(c.Image.Rect)
	for y := vis.Min.Y; y < vis.Max.Y; y++ {
		for x := vis.Min.X; x < vis.Max.X; x++ {
			if v := a[(y-box.Min.Y)*box.Dx()+x-box.Min.X]; v > 0.004 {
				blendPixel(c.Image, x, y, glow, min(1, v))
			}
		}
	}
}

// gaussBlur blurs a, w by h, by a Gaussian of deviation sigma pixels, along
// rows then columns.
func gaussBlur(a []float64, w, h int, sigma float64) {
	if sigma <= 0 {
		return
	}
	rad := int(math.Ceil(3 * sigma))
	kernel := make([]float64, 2*rad+1)
	sum := 0.0
	for i := range kernel {
		d := float64(i - rad)
		kernel[i] = math.Exp(-d * d / (2 * sigma * sigma))
		sum += kernel[i]
	}
	for i := range kernel {
		kernel[i] /= sum
	}
	tmp := make([]float64, max(w, h))
	pass := func(n int, at func(i int) int) {
		for i := range n {
			tmp[i] = a[at(i)]
		}
		for i := range n {
			v := 0.0
			for k, kv := range kernel {
				if j := i + k - rad; j >= 0 && j < n {
					v += tmp[j] * kv
				}
			}
			a[at(i)] = v
		}
	}
	for y := range h {
		pass(w, func(i int) int { return y*w + i })
	}
	for x := range w {
		pass(h, func(i int) int { return i*w + x })
	}
}

// textStroke thickens text by w device pixels as -webkit-text-stroke does,
// with faint copies a pixel to each side, half of w on each.
func textStroke(dst *image.RGBA, f *textFace, at image.Point, ink color.RGBA, text string, clip image.Rectangle, spacing, w float64) {
	a := min(1, w/2)
	faint := color.RGBA{uint8(float64(ink.R) * a), uint8(float64(ink.G) * a), uint8(float64(ink.B) * a), uint8(float64(ink.A) * a)}
	for _, d := range []image.Point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		f.drawSpaced(dst, at.Add(d), faint, text, clip, spacing)
	}
}

// textTurned writes text centered on cx, cy and turned deg degrees
// clockwise about there, as the page turns a letter on a knob's cap with
// its pointer: drawn upright, then sampled turned.
func textTurned(dst *image.RGBA, f *textFace, text string, ink color.RGBA, cx, cy, deg, spacing float64, clip image.Rectangle) {
	tw, th := f.widthSpaced(text, spacing), f.height()
	if tw <= 0 || th <= 0 {
		return
	}
	src := image.NewRGBA(image.Rect(0, 0, tw, th))
	f.drawSpaced(src, image.Point{}, ink, text, src.Rect, spacing)
	sin, cos := math.Sincos(deg * math.Pi / 180)
	reach := math.Hypot(float64(tw), float64(th))/2 + 1
	box := image.Rect(int(math.Floor(cx-reach)), int(math.Floor(cy-reach)), int(math.Ceil(cx+reach)), int(math.Ceil(cy+reach))).Intersect(clip).Intersect(dst.Rect)
	at := func(x, y int) [4]float64 {
		if x < 0 || y < 0 || x >= tw || y >= th {
			return [4]float64{}
		}
		p := src.Pix[y*src.Stride+4*x:]
		return [4]float64{float64(p[0]), float64(p[1]), float64(p[2]), float64(p[3])}
	}
	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			sx := cos*dx + sin*dy + float64(tw)/2 - 0.5
			sy := -sin*dx + cos*dy + float64(th)/2 - 0.5
			x0, y0 := int(math.Floor(sx)), int(math.Floor(sy))
			fx, fy := sx-float64(x0), sy-float64(y0)
			a, b, c, d := at(x0, y0), at(x0+1, y0), at(x0, y0+1), at(x0+1, y0+1)
			var s [4]float64
			for k := range s {
				s[k] = (a[k]*(1-fx)+b[k]*fx)*(1-fy) + (c[k]*(1-fx)+d[k]*fx)*fy
			}
			if s[3] < 0.5 {
				continue
			}
			p := dst.Pix[(y-dst.Rect.Min.Y)*dst.Stride+4*(x-dst.Rect.Min.X):]
			keep := 1 - s[3]/255
			for k := range 4 {
				p[k] = uint8(min(255, s[k]+float64(p[k])*keep+0.5))
			}
		}
	}
}

// pageInlays paints the boxes laid in the item at r.
func (c *Canvas) pageInlays(it *rackpic.Item, r, clip image.Rectangle) {
	for in := it.Inlays; len(in) >= 6; in = in[6:] {
		x, y, w, h := in[0]*c.scale, in[1]*c.scale, in[2]*c.scale, in[3]*c.scale
		ink := int(in[5])
		if in[4] != 0 {
			c.pageDisc(&rackpic.Item{X: it.X + in[0], Y: it.Y + in[1], W: in[2], H: in[3], Fill: &ink}, clip)
			continue
		}
		at := func(v float64) int { return int(math.Round(v)) }
		box := image.Rect(r.Min.X+at(x), r.Min.Y+at(y), r.Min.X+at(x+w), r.Min.Y+at(y+h))
		fill(c.Image, box.Intersect(clip), rackpic.RGB(ink))
	}
}
