package rackcanvas

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"slices"

	"github.com/0magnet/chaosrack/pkg/panelatlas"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// The page look: the panel drawn as the page draws it. The page's picture
// (pkg/rackpic) says where every box, disc, word, tick and pointer of the
// panel is, and they are painted where it says, scaled to the window as the
// page scales its panel. The cell look (controlsurface's layout and the
// atlas dials) stays a key away, L.

// pageBand is how tall, in the page's pixels, a band of the item index is.
const pageBand = 64

// pageKnobAtLeast is how wide, in the page's pixels, a disc is before it is
// drawn as a knob, shaded, rather than flat as a lamp or a ring's dot.
const pageKnobAtLeast = 30

// pageCapAtLeast is how wide a disc is before it is shaded as a small knob's
// body or a knob's fine cap (panel.css .stepknob, .knob-fine), lit from the
// top left, where a smaller one is a lamp or a pin.
const pageCapAtLeast = 14

// pageIndex is the picture's items by band of the page, so a frame draws
// only the items over what it redraws.
type pageIndex struct {
	pic   *rackpic.Picture
	count int
	bands [][]int
	// textFrom is where on the page a word starts that the page prints
	// after a part its element holds first (a switch before its label).
	textFrom map[int]float64
	// toggles are the switches' tracks, by item, and their controls
	// (pageToggleFind): the page slides a thumb along one and lights it.
	toggles map[int]int
}

// pageTextAfter is how many items on a word's element's own parts are
// looked through, and the gap the page leaves after them.
const (
	pageTextAfter = 12
	pageTextGap   = 5
)

// pageKnobKey is a shaded disc's sprite: its size and colors.
type pageKnobKey struct {
	w, h         int
	scale        float64
	fill, border int
	cap          bool // a small disc, shaded as a cap (capRound)
}

// pageOn reports whether the canvas draws the page's picture.
func (c *Canvas) pageOn() bool {
	p := c.surf.Picture
	return c.pageLook && p != nil && p.W > 0 && len(p.Items) > 0
}

// pageToDevice is a box of the page in the image's pixels.
func (c *Canvas) pageToDevice(x, y, w, h float64) image.Rectangle {
	f := func(v, o float64, at int) int { return at + int(math.Round(v*c.scale-o)) }
	return image.Rect(f(x, c.offset[0], c.rack.Min.X), f(y, c.offset[1], c.rack.Min.Y),
		f(x+w, c.offset[0], c.rack.Min.X), f(y+h, c.offset[1], c.rack.Min.Y))
}

// deviceToPage is the image's point x, y on the page.
func (c *Canvas) deviceToPage(x, y float64) (float64, float64) {
	return (x - float64(c.rack.Min.X) + c.offset[0]) / c.scale, (y - float64(c.rack.Min.Y) + c.offset[1]) / c.scale
}

// pageItemRect is where an item is drawn in the image, its words allowed
// past its box, as the page lets a word overflow.
func (c *Canvas) pageItemRect(it *rackpic.Item) image.Rectangle {
	r := c.pageToDevice(it.X, it.Y, it.W, it.H)
	if it.Text != "" && it.Vertical == 0 {
		slack := int(float64(len(it.Text)) * 4 * c.scale)
		r.Min.X -= slack
		r.Max.X += slack
	}
	return r
}

// pageIndexBuild indexes the picture's items by band, when the picture is
// new.
func (c *Canvas) pageIndexBuild() {
	pic := c.surf.Picture
	if c.page.pic == pic && c.page.count == len(pic.Items) {
		return
	}
	n := int(math.Ceil(pic.H/pageBand)) + 1
	c.page = pageIndex{pic: pic, count: len(pic.Items), bands: make([][]int, n), textFrom: map[int]float64{}}
	defer c.pageToggleFind()
	for i, it := range pic.Items {
		c.pageIndexAdd(i, it)
		if x, ok := textStart(pic.Items, i); ok {
			c.page.textFrom[i] = x
		}
	}
}

// textStart is where a left-aligned word of item i starts when the items
// after it, inside its box, start at its left edge: the page prints an
// element's own text after the parts it holds first.
func textStart(items []*rackpic.Item, i int) (float64, bool) {
	it := items[i]
	if it == nil || it.Text == "" || it.Align != "" || it.Vertical != 0 {
		return 0, false
	}
	x, moved := it.X, false
	for j := i + 1; j < min(len(items), i+1+pageTextAfter); j++ {
		in := items[j]
		if in == nil || in.TitleOnly() {
			continue
		}
		if in.X < it.X-1 || in.X+in.W > it.X+it.W+1 || in.Y < it.Y-1 || in.Y+in.H > it.Y+it.H+1 {
			break
		}
		if in.X <= x+2 {
			x, moved = in.X+in.W+pageTextGap, true
		}
	}
	return x, moved
}

// pageIndexAdd files item i in the bands it covers.
func (c *Canvas) pageIndexAdd(i int, it *rackpic.Item) {
	if it == nil {
		return
	}
	b0 := max(0, int(it.Y/pageBand))
	b1 := min(len(c.page.bands)-1, int((it.Y+it.H)/pageBand))
	for b := b0; b <= b1; b++ {
		if k := len(c.page.bands[b]); k == 0 || c.page.bands[b][k-1] != i {
			c.page.bands[b] = append(c.page.bands[b], i)
		}
	}
}

// pageItemsIn is the items that may touch the image's rectangle d, in the
// page's order.
func (c *Canvas) pageItemsIn(d image.Rectangle) []int {
	_, y0 := c.deviceToPage(0, float64(d.Min.Y))
	_, y1 := c.deviceToPage(0, float64(d.Max.Y))
	b0 := max(0, int(y0/pageBand)-1)
	b1 := min(len(c.page.bands)-1, int(y1/pageBand)+1)
	var out []int
	for b := b0; b <= b1; b++ {
		out = append(out, c.page.bands[b]...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// pageChangedRects is where the picture's changed items are in the image.
func (c *Canvas) pageChangedRects(items []int) []image.Rectangle {
	pic := c.surf.Picture
	var out []image.Rectangle
	for _, i := range items {
		if i < 0 || i >= len(pic.Items) || pic.Items[i] == nil {
			continue
		}
		c.pageIndexAdd(i, pic.Items[i])
		out = append(out, c.pageItemRect(pic.Items[i]).Inset(-1))
	}
	return out
}

// pageRepaint draws everything of the page inside d, in the page's order:
// the items, the parts among them, then the bare words over them all, the
// control under the pointer and the text being typed. The words go last
// because rackhost puts a bank's items after the rest, its plate after the
// module's name over it, where the page has the name on top.
func (c *Canvas) pageRepaint(d image.Rectangle) {
	d = d.Intersect(c.content)
	if d.Empty() {
		return
	}
	// In a window the panel is see-through, as the page's: black where no
	// module is.
	ground := colorBackground
	if c.chrome != nil {
		ground = colorScene
	}
	fill(c.Image, d, ground)
	pic := c.surf.Picture
	var words []int
	for _, i := range c.pageItemsIn(d) {
		it := pic.Items[i]
		if it == nil {
			continue
		}
		if p, ok := c.partOf[i]; ok {
			if r := c.partRect(&c.parts[p]); r.Overlaps(d) {
				c.drawPart(&c.parts[p], r, d)
			}
			continue
		}
		if r := c.pageItemRect(it); r.Inset(-c.pageShadowPad()).Overlaps(d) {
			if bareWord(it) {
				words = append(words, i)
				continue
			}
			c.pageItemDraw(i, it, c.pageToDevice(it.X, it.Y, it.W, it.H), d)
		}
	}
	for _, i := range words {
		it := pic.Items[i]
		c.pageItemDraw(i, it, c.pageToDevice(it.X, it.Y, it.W, it.H), d)
	}
	if r := c.pageHoverRect(); r.Overlaps(d) {
		frame(c.Image, r, max(1, int(c.scale)), colorHover, d)
	}
	if c.dragTurning() && c.chrome == nil {
		if r := c.pageControlRect(c.drag.control); r.Overlaps(d) {
			frame(c.Image, r, max(1, int(c.scale)), colorActive, d)
		}
	}
	if c.edit != nil {
		if r := c.editRect(); r.Overlaps(d) {
			c.drawEdit(r, d)
		}
	}
}

// bareWord reports whether an item is only words: no box, border, ticks or
// pointer of its own.
func bareWord(it *rackpic.Item) bool {
	return it.Text != "" && it.Ink != nil && it.Fill == nil && it.Border == nil && len(it.Ticks) == 0 && !it.Pointer() && it.Canvas == 0
}

// pageControlRect is control i's box in the image, outset a pixel, or empty.
func (c *Canvas) pageControlRect(i int) image.Rectangle {
	if i < 0 || i >= len(c.surf.Controls) {
		return image.Rectangle{}
	}
	b, ok := c.surf.Picture.Ctls[c.surf.Controls[i].ID]
	if !ok {
		return image.Rectangle{}
	}
	return c.pageToDevice(b[0], b[1], b[2], b[3]).Inset(-1)
}

// pageHoverRect is the outline of the control under the pointer. In a
// window, as the page, there is none.
func (c *Canvas) pageHoverRect() image.Rectangle {
	if c.drag.active || c.chrome != nil {
		return image.Rectangle{}
	}
	return c.pageControlRect(c.hoverControl)
}

// pageControlAt is the control whose box on the page holds x, y, the
// smallest when boxes nest, or -1.
func (c *Canvas) pageControlAt(x, y float64) int {
	best, area := -1, math.Inf(1)
	for id, b := range c.surf.Picture.Ctls {
		if x < b[0] || x >= b[0]+b[2] || y < b[1] || y >= b[1]+b[3] || b[2]*b[3] >= area {
			continue
		}
		if i, ok := c.surf.Index(id); ok {
			best, area = i, b[2]*b[3]
		}
	}
	return best
}

// pageItemDraw paints one item at r of the image, inside clip.
func (c *Canvas) pageItemDraw(item int, it *rackpic.Item, r, clip image.Rectangle) {
	if it.Pointer() {
		col := pointerInk
		if it.Fill != nil {
			col = rackpic.RGB(*it.Fill)
		}
		c.pagePointer(it, r, col, clip)
		return
	}
	if it.Canvas != 0 {
		fill(c.Image, r.Intersect(clip), colorScreenDark)
		return
	}
	if len(it.Conic) >= 5 && it.RingOut > 0 {
		c.pageConicRing(it, r, clip)
		return
	}
	if c.pageToggle(item, r, clip) {
		return
	}
	styled := pageBoxStyled(it)
	if styled {
		c.pageBox(it, r, clip)
	}
	if it.Fill != nil && !styled {
		switch {
		case it.Round != 0 && it.W >= pageCapAtLeast:
			c.pageKnob(it, r, clip)
		case it.Round != 0:
			disc(c.Image, r, rackpic.RGB(*it.Fill), clip)
		default:
			fill(c.Image, r.Intersect(clip), rackpic.RGB(*it.Fill))
		}
	}
	if len(it.Ticks) > 0 {
		c.pageTicks(it, r, clip)
	}
	if it.Border != nil && !styled && !(it.Round != 0 && it.Fill != nil && it.W >= pageCapAtLeast) {
		if it.Round != 0 {
			ring(c.Image, r, rackpic.RGB(*it.Border), clip)
		} else {
			frame(c.Image, r, 1, rackpic.RGB(*it.Border), clip)
		}
	}
	if (it.Text == "↺" || it.Text == "↻") && it.Ink != nil {
		c.pageResetArrow(it, r, clip)
		return
	}
	if (it.Text != "" || it.FontFace == "dmd") && it.Ink != nil {
		c.pageText(item, it, r, clip)
	}
}

// pageText writes an item's words: a display's in its segments, a legend
// printed down the P-unit one letter under another, the rest in the
// panel's font, aligned as the page aligns them.
func (c *Canvas) pageText(item int, it *rackpic.Item, r, clip image.Rectangle) {
	if c.pageTextStyled(item, it, it.Text, r, clip) {
		return
	}
	ink := rackpic.RGB(*it.Ink)
	runes := []rune(it.Text)
	// A word in a box much taller than wide is one the page writes down,
	// upright (panel.css .plabel, .lad-lbl). Older catalogs mark only the
	// dot-matrix legends Vertical.
	if it.Vertical != 0 || (len(runes) > 1 && it.H > 2.5*it.W) {
		pitch := float64(r.Dy()) / float64(max(1, len(runes)))
		px := min(float64(r.Dx())*1.1, pitch*1.15, 13*c.scale)
		f := c.faces.faceAt(px, true)
		if f == nil {
			return
		}
		pitch = min(pitch, float64(f.height()))
		cx := (r.Min.X + r.Max.X) / 2
		for k, ch := range runes {
			s := string(ch)
			f.draw(c.Image, image.Pt(cx-f.width(s)/2, r.Min.Y+int(float64(k)*pitch)), ink, s, clip)
		}
		return
	}
	if it.Fill != nil && *it.Fill == timingBack {
		fill(c.Image, r.Intersect(clip), rackpic.RGB(*it.Fill))
		c.drawDisplayText(r, trimmed(it.Text), ink, clip)
		return
	}
	f := c.faces.faceAt(max(5, min(float64(r.Dy())*0.85, 13*c.scale)), false)
	if f == nil {
		return
	}
	text := trimmed(it.Text)
	w := f.width(text)
	x := r.Min.X + int(math.Round(it.PadLeft*c.scale))
	if from, ok := c.page.textFrom[item]; ok {
		x = c.pageToDevice(from, 0, 0, 0).Min.X
	}
	switch it.Align {
	case "c":
		x = r.Min.X + (r.Dx()-w)/2
	case "r":
		x = r.Max.X - w
	}
	f.draw(c.Image, image.Pt(x, r.Min.Y+(r.Dy()-f.height())/2), ink, text, clip)
}

// trimmed is s without the spaces the page pads a monospaced display with.
func trimmed(s string) string {
	a, b := 0, len(s)
	for a < b && s[a] == ' ' {
		a++
	}
	for b > a && s[b-1] == ' ' {
		b--
	}
	return s[a:b]
}

// pagePointer draws a knob's pointer: a bar from near its middle out
// toward the rim, at the item's angle.
func (c *Canvas) pagePointer(it *rackpic.Item, r image.Rectangle, col color.RGBA, clip image.Rectangle) {
	a := *it.Angle * math.Pi / 180
	cx, cy := float64(r.Min.X+r.Max.X)/2, float64(r.Min.Y+r.Max.Y)/2
	rad := float64(min(r.Dx(), r.Dy())) / 2
	w := max(1.5, rad*0.09)
	sx, sy := math.Sin(a), -math.Cos(a)
	bar(c.Image, cx+sx*rad*0.12, cy+sy*rad*0.12, cx+sx*rad*0.9, cy+sy*rad*0.9, w, col, clip)
}

// pageTicks draws the marks round a dial.
func (c *Canvas) pageTicks(it *rackpic.Item, r, clip image.Rectangle) {
	cx, cy := float64(r.Min.X+r.Max.X)/2, float64(r.Min.Y+r.Max.Y)/2
	rad := float64(min(r.Dx(), r.Dy())) / 2
	in := it.Inner
	if in <= 0 || in >= 1 {
		in = 0.7
	}
	for k := len(it.Ticks) - 1; k >= 0; k-- {
		period, width, col := it.Ticks[k][0], it.Ticks[k][1], rackpic.RGB(int(it.Ticks[k][2]))
		if period <= 0 {
			continue
		}
		w := max(1, width*c.scale)
		for deg := 0.0; deg < 360-1e-9; deg += period {
			a := deg * math.Pi / 180
			sx, sy := math.Sin(a), -math.Cos(a)
			bar(c.Image, cx+sx*rad*in, cy+sy*rad*in, cx+sx*rad, cy+sy*rad, w, col, clip)
		}
	}
}

// pageKnob draws a knob's body: the item's disc, lit from above as the
// page's knob face is, drawn once a size and color and then copied.
func (c *Canvas) pageKnob(it *rackpic.Item, r, clip image.Rectangle) {
	k := pageKnobKey{w: r.Dx(), h: r.Dy(), fill: *it.Fill, border: -1}
	if it.Border != nil {
		k.border = *it.Border
	}
	if k.w <= 0 || k.h <= 0 {
		return
	}
	k.scale = c.scale
	// A small disc that is not a knob's body color is a cap: a stepknob's
	// body or a knob's fine disc.
	k.cap = it.W < pageKnobAtLeast && k.fill != pageKnobBody
	s, ok := c.knobs[k]
	if !ok {
		var err error
		round := knobRound
		if k.cap {
			round = capRound
		}
		if s, err = round(k, it.W, c.scale); err != nil {
			s = knobSprite(k)
		}
		if c.knobs == nil {
			c.knobs = map[pageKnobKey]*image.RGBA{}
		}
		c.knobs[k] = s
	}
	// The sprite is centered on the knob, with its shadow round it.
	at := image.Pt(floorHalf(r.Min.X+r.Max.X-s.Rect.Dx()), floorHalf(r.Min.Y+r.Max.Y-s.Rect.Dy()))
	vis := s.Rect.Add(at).Intersect(clip).Intersect(c.Image.Rect)
	if vis.Empty() {
		return
	}
	draw.Draw(c.Image, vis, s, vis.Min.Sub(at), draw.Over)
}

// knobRound is a knob's body as the page's style paints it (panel.css
// .knob): a radial gradient lit from the top left, through the body's
// color at 68%, a 2px border and its shadows, d page pixels across.
func knobRound(k pageKnobKey, d, scale float64) (*image.RGBA, error) {
	body := rackpic.RGB(k.fill)
	lit := func(v uint8) int { return int(v) + (255-int(v))*39/100 }
	dark := func(v uint8) int { return int(v) * 59 / 100 }
	border := "rgb(17, 17, 17)"
	if k.border >= 0 {
		b := rackpic.RGB(k.border)
		border = fmt.Sprintf("rgb(%d, %d, %d)", b.R, b.G, b.B)
	}
	return panelatlas.Round{
		Diameter:    d,
		Border:      2,
		BorderColor: border,
		BackgroundImage: fmt.Sprintf("radial-gradient(circle at 35%% 28%%, rgb(%d, %d, %d), rgb(%d, %d, %d) 68%%, rgb(%d, %d, %d))",
			lit(body.R), lit(body.G), lit(body.B), body.R, body.G, body.B, dark(body.R), dark(body.G), dark(body.B)),
		BoxShadow: "rgb(0, 0, 0) 0px 1px 2px 0px, rgb(154, 154, 154) 0px 1px 1px 0px inset, rgb(0, 0, 0) 0px -2px 3px 0px inset",
	}.Draw(scale, 0, 0)
}

// pageKnobBody is the page's knob body color (panel.css .knob), which a
// small knob shares.
const pageKnobBody = 0x3a3a3a

// capRound is a small disc as the page shades its stepknobs and fine
// caps (panel.css .stepknob, .knob-fine): a radial gradient lit from the
// top left into the body's color, a hairline border when it has one, and
// a lit inner edge, d page pixels across.
func capRound(k pageKnobKey, d, scale float64) (*image.RGBA, error) {
	body := rackpic.RGB(k.fill)
	lit := func(v uint8) int { return int(v) + (255-int(v))*45/100 }
	dark := func(v uint8) int { return int(v) * 50 / 100 }
	round := panelatlas.Round{
		Diameter: d,
		BackgroundImage: fmt.Sprintf("radial-gradient(circle at 36%% 30%%, rgb(%d, %d, %d), rgb(%d, %d, %d) 62%%, rgb(%d, %d, %d))",
			lit(body.R), lit(body.G), lit(body.B), body.R, body.G, body.B, dark(body.R), dark(body.G), dark(body.B)),
		BoxShadow: "rgb(184, 184, 184) 0px 1px 1px 0px inset, rgb(0, 0, 0) 0px 1px 1px 0px",
	}
	if k.border >= 0 {
		b := rackpic.RGB(k.border)
		round.Border, round.BorderColor = 1, fmt.Sprintf("rgb(%d, %d, %d)", b.R, b.G, b.B)
	}
	return round.Draw(scale, 0, 0)
}

// knobSprite is a shaded disc filling k.w by k.h, its edge blended.
func knobSprite(k pageKnobKey) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, k.w, k.h))
	base := rackpic.RGB(k.fill)
	edge := color.RGBA{A: 255}
	if k.border >= 0 {
		edge = rackpic.RGB(k.border)
	}
	rx, ry := float64(k.w)/2, float64(k.h)/2
	rad := min(rx, ry)
	for y := range k.h {
		dy := (float64(y) + 0.5 - ry) / ry
		for x := range k.w {
			dx := (float64(x) + 0.5 - rx) / rx
			d := math.Sqrt(dx*dx + dy*dy)
			in := (1 - d) * rad
			if in <= -0.5 {
				continue
			}
			// Light from above and a little left; a rim darker toward the
			// edge, as a turned knob's face catches it.
			light := 1.0 + 0.45*(-dy*0.8-dx*0.3) - 0.25*d*d
			col := shade(base, light)
			if in < 1.2 {
				col = edge
			}
			a := 1.0
			if in < 0.5 {
				a = in + 0.5
			}
			o := img.PixOffset(x, y)
			img.Pix[o] = uint8(float64(col.R) * a)
			img.Pix[o+1] = uint8(float64(col.G) * a)
			img.Pix[o+2] = uint8(float64(col.B) * a)
			img.Pix[o+3] = uint8(255 * a)
		}
	}
	return img
}

// shade is c lighter or darker by k.
func shade(c color.RGBA, k float64) color.RGBA {
	f := func(v uint8) uint8 { return uint8(max(0, min(255, float64(v)*k+(k-1)*24))) }
	return color.RGBA{f(c.R), f(c.G), f(c.B), 255}
}

// ring outlines the ellipse inscribed in r, a pixel wide, inside clip.
func ring(img *image.RGBA, r image.Rectangle, c color.RGBA, clip image.Rectangle) {
	vis := r.Intersect(clip).Intersect(img.Rect)
	cx, cy := float64(r.Min.X+r.Max.X)/2, float64(r.Min.Y+r.Max.Y)/2
	rx, ry := float64(r.Dx())/2, float64(r.Dy())/2
	if rx <= 0 || ry <= 0 {
		return
	}
	for y := vis.Min.Y; y < vis.Max.Y; y++ {
		dy := (float64(y) + 0.5 - cy) / ry
		for x := vis.Min.X; x < vis.Max.X; x++ {
			dx := (float64(x) + 0.5 - cx) / rx
			off := math.Abs(1-math.Sqrt(dx*dx+dy*dy)) * min(rx, ry)
			if off >= 1 {
				continue
			}
			blend(img, image.Rect(x, y, x+1, y+1), color.RGBA{c.R, c.G, c.B, uint8(float64(c.A) * (1 - off))})
		}
	}
}

// bar draws a line w pixels wide from x0, y0 to x1, y1 in c, its sides
// blended, inside clip.
func bar(img *image.RGBA, x0, y0, x1, y1, w float64, c color.RGBA, clip image.Rectangle) {
	pad := w/2 + 1
	box := image.Rect(int(math.Floor(min(x0, x1)-pad)), int(math.Floor(min(y0, y1)-pad)),
		int(math.Ceil(max(x0, x1)+pad)), int(math.Ceil(max(y0, y1)+pad)))
	vis := box.Intersect(clip).Intersect(img.Rect)
	if vis.Empty() {
		return
	}
	vx, vy := x1-x0, y1-y0
	l2 := vx*vx + vy*vy
	for y := vis.Min.Y; y < vis.Max.Y; y++ {
		for x := vis.Min.X; x < vis.Max.X; x++ {
			px, py := float64(x)+0.5-x0, float64(y)+0.5-y0
			t := 0.0
			if l2 > 0 {
				t = max(0, min(1, (px*vx+py*vy)/l2))
			}
			ex, ey := px-t*vx, py-t*vy
			off := math.Sqrt(ex*ex+ey*ey) - w/2
			if off >= 0.5 {
				continue
			}
			a := c.A
			if off > -0.5 {
				a = uint8(float64(a) * (0.5 - off))
			}
			blend(img, image.Rect(x, y, x+1, y+1), color.RGBA{c.R, c.G, c.B, a})
		}
	}
}

// pointerInk is a pointer drawn without a color of its own.
var pointerInk = color.RGBA{R: 230, G: 233, B: 236, A: 255}

// pageWheelKnobAtLeast is how wide, in the page's pixels, a disc is before
// the wheel over it turns a knob: the fine knobs beside the readouts too,
// not the LEDs of a ring.
const pageWheelKnobAtLeast = 12

// pageKnobAt reports whether x, y of the page is on a knob's body, which
// takes the wheel on the page where the rest of the panel scrolls.
func (c *Canvas) pageKnobAt(x, y float64) bool { return c.pageKnobItem(x, y) >= 0 }

// pageKnobItem is the knob body at x, y of the page, or -1.
func (c *Canvas) pageKnobItem(x, y float64) int {
	b := int(y / pageBand)
	if b < 0 || b >= len(c.page.bands) {
		return -1
	}
	pic := c.surf.Picture
	for _, i := range c.page.bands[b] {
		it := pic.Items[i]
		if it == nil || it.Round == 0 || it.Fill == nil || it.W < pageWheelKnobAtLeast || it.Pointer() {
			continue
		}
		dx, dy := (x-it.X)/it.W-0.5, (y-it.Y)/it.H-0.5
		if dx*dx+dy*dy <= 0.25 {
			return i
		}
	}
	return -1
}

// pageShadowPad is how far past its box an item may paint, in the image's
// pixels: a knob's shadow and the blended edge of a ring.
func (c *Canvas) pageShadowPad() int { return int(math.Ceil(4*c.scale)) + 1 }

// floorHalf is v/2 rounded down, so a sprite half off the top of the image
// is placed as it is with all of it in view.
func floorHalf(v int) int { return v >> 1 }
