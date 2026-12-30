package rackcanvas

import (
	"cmp"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"slices"
	"strings"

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
// top left, where a smaller one is a lamp.
const pageCapAtLeast = 14

// pageShaded reports whether it is a disc drawn as a knob's body or cap. A
// matrix's pin is as wide as a cap and is flat, so a small disc is shaded
// only when it is marked as a cap or has a knob body's color.
func pageShaded(it *rackpic.Item) bool {
	if it.Round == 0 || it.Fill == nil || it.W < pageCapAtLeast {
		return false
	}
	switch it.Mark {
	case "fine", "finenone", "stepknob":
		return true
	}
	return it.W >= pageKnobAtLeast || *it.Fill == pageKnobBody
}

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
	step         bool // a cell's step knob (stepKnobRound)
	// phaseX, phaseY are how far right and down of the sprite's middle the
	// disc's middle is, under a pixel (panelatlas.Round.Draw).
	phaseX, phaseY float64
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
	if pad := c.pageGlowPad(it); pad > 0 {
		r = r.Inset(-pad)
	}
	if it.TextTurn != nil {
		// A turning letter reaches past its box at other angles.
		r = r.Inset(-int(math.Ceil(0.3*max(it.W, it.H)*c.scale)) - 1)
	}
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

// pageReach is how far past its box, on the page, an item may be drawn: a glow,
// a shadow, a word too long for it.
func pageReach(it *rackpic.Item) float64 {
	reach := 16 + it.GlowBlur + 4*float64(len(it.Text))
	if it.TextTurn != nil {
		reach += 0.3 * max(it.W, it.H)
	}
	return reach
}

// pageItemsIn is the items that may touch the image's rectangle d, in the
// page's order.
func (c *Canvas) pageItemsIn(d image.Rectangle) []int {
	x0, y0 := c.deviceToPage(float64(d.Min.X), float64(d.Min.Y))
	x1, y1 := c.deviceToPage(float64(d.Max.X), float64(d.Max.Y))
	b0 := max(0, int(y0/pageBand)-1)
	b1 := min(len(c.page.bands)-1, int(y1/pageBand)+1)
	items := c.surf.Picture.Items
	var out []int
	for b := b0; b <= b1; b++ {
		for _, i := range c.page.bands[b] {
			it := items[i]
			if it == nil {
				continue
			}
			if reach := pageReach(it); it.X-reach < x1 && it.X+it.W+reach > x0 {
				out = append(out, i)
			}
		}
	}
	slices.SortFunc(out, func(i, j int) int {
		return cmp.Or(cmp.Compare(itemPlace(items, i), itemPlace(items, j)), i-j)
	})
	return slices.Compact(out)
}

// itemPlace is where in the page's order item i is painted.
func itemPlace(items []*rackpic.Item, i int) float64 {
	if i < len(items) && items[i] != nil && items[i].Place != 0 {
		return items[i].Place
	}
	return float64(i)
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
	// A pointer is drawn over the cap at its middle (panel.css .knob-ptr
	// z-index 3 over .knob-fine 2): held until an item that is not its cap comes.
	var pointers []int
	pointersDraw := func() {
		for _, p := range pointers {
			it := pic.Items[p]
			c.pageItemDraw(p, it, c.pageToDevice(it.X, it.Y, it.W, it.H), d)
		}
		pointers = pointers[:0]
	}
	for _, i := range c.pageItemsIn(d) {
		if c.behind > 0 && itemPlace(pic.Items, i) >= itemPlace(pic.Items, c.behind) {
			if back := pic.Items[c.behind]; back != nil && back.Fill != nil {
				fill(c.Image, d, rackpic.RGB(*back.Fill))
			}
			break
		}
		it := pic.Items[i]
		if it == nil {
			continue
		}
		if len(pointers) > 0 && !pageItemCap(it, pic.Items[pointers[0]]) {
			pointersDraw()
		}
		if c.sheet && it.Canvas != 0 {
			pointersDraw()
			holeCut(c.Image, c.pageToDevice(it.X, it.Y, it.W, it.H), d, it.CornerRadius*c.scale)
			continue
		}
		if p, ok := c.partOf[i]; ok {
			if r := c.partRect(&c.parts[p]); r.Overlaps(d) {
				c.drawPart(&c.parts[p], r, d)
			}
			continue
		}
		if r := c.pageItemRect(it); r.Inset(-c.pageShadowPad()).Overlaps(d) {
			if it.Pointer() {
				pointers = append(pointers, i)
				continue
			}
			if bareWord(it) {
				words = append(words, i)
				continue
			}
			c.pageItemDraw(i, it, c.pageToDevice(it.X, it.Y, it.W, it.H), d)
		}
	}
	pointersDraw()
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
	c.foundDraw(d)
}

// bareWord reports whether an item is only words: no box, border, ticks or
// pointer of its own.
func bareWord(it *rackpic.Item) bool {
	return it.Text != "" && it.Ink != nil && it.Fill == nil && it.Border == nil && it.Outline == nil && len(it.Ticks) == 0 && !it.Pointer() && it.Canvas == 0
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
// smallest when boxes nest, or -1. A selector's display is that selector's, and
// controls sharing a cell's box have a knob each (cellKnobControl).
func (c *Canvas) pageControlAt(x, y float64) int {
	if rack, ok := c.surf.Rack().(SelectorDisplays); ok {
		if id, ok := rack.SelectorDisplayAt(x, y); ok {
			if i, ok := c.surf.Index(id); ok {
				return i
			}
		}
	}
	best, area := -1, math.Inf(1)
	for id, b := range c.surf.Picture.Ctls {
		if x < b[0] || x >= b[0]+b[2] || y < b[1] || y >= b[1]+b[3] || b[2]*b[3] > area {
			continue
		}
		if i, ok := c.surf.Index(id); ok && (b[2]*b[3] < area || i < best) {
			best, area = i, b[2]*b[3]
		}
	}
	if best >= 0 {
		return c.cellKnobControl(best, x, y)
	}
	return best
}

// pageItemDraw paints one item at r of the image, inside clip, faded by its
// opacity into what is under it as the page fades it (rackpic.Item.Opacity).
func (c *Canvas) pageItemDraw(item int, it *rackpic.Item, r, clip image.Rectangle) {
	op := it.Opacity
	if op <= 0 || op >= 1 {
		c.pageItemDrawOpaque(item, it, r, clip)
		return
	}
	area := r.Inset(-c.pageShadowPad() - 1).Intersect(clip).Intersect(c.Image.Rect)
	if area.Empty() {
		return
	}
	under := image.NewRGBA(area)
	draw.Draw(under, area, c.Image, area.Min, draw.Src)
	c.pageItemDrawOpaque(item, it, r, clip)
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			c.Image.SetRGBA(x, y, mix(under.RGBAAt(x, y), c.Image.RGBAAt(x, y), op))
		}
	}
}

// pageItemDrawOpaque paints one item at r of the image, inside clip.
func (c *Canvas) pageItemDrawOpaque(item int, it *rackpic.Item, r, clip image.Rectangle) {
	if it.Pointer() {
		col := pointerInk
		if it.Fill != nil {
			col = rackpic.RGB(*it.Fill)
		}
		c.pagePointer(it, r, col, clip)
		return
	}
	if it.Turn != 0 && it.Fill != nil && it.Round == 0 {
		// A dial's tick: its bar, round-ended, turned about its middle.
		t := it.Turn * math.Pi / 180
		cx, cy := float64(r.Min.X+r.Max.X)/2, float64(r.Min.Y+r.Max.Y)/2
		w, h := it.W*c.scale, it.H*c.scale
		hl := max(0, h-w) / 2
		sx, sy := math.Sin(t), -math.Cos(t)
		bar(c.Image, cx-sx*hl, cy-sy*hl, cx+sx*hl, cy+sy*hl, max(1, w), rackpic.RGB(*it.Fill), clip)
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
	if strings.HasPrefix(it.Mark, "swatch ") && it.Fill != nil {
		c.pageColorInput(it, r, clip)
		return
	}
	styled := pageBoxStyled(it)
	if styled {
		c.pageBox(it, r, clip)
	}
	if it.Fill != nil && !styled {
		switch {
		case pageShaded(it):
			c.pageKnob(it, r, clip)
		case it.Round != 0:
			c.pageDisc(it, clip)
		default:
			fill(c.Image, r.Intersect(clip), rackpic.RGB(*it.Fill))
		}
	}
	if len(it.Veil) == 2 {
		veil := rackpic.RGB(int(it.Veil[0]))
		veil.A = uint8(math.Round(255 * it.Veil[1]))
		blend(c.Image, r.Intersect(clip).Intersect(c.Image.Rect), veil)
	}
	if it.Path != "" && len(it.PathBox) == 3 && it.Ink != nil {
		c.pagePath(it, clip)
	}
	if len(it.Stripes) > 0 {
		c.pageStripes(it, r, clip)
	}
	if len(it.Ticks) > 0 {
		c.pageTicks(it, r, clip)
	}
	if it.Border != nil && !styled && !pageShaded(it) {
		if it.Round != 0 {
			ring(c.Image, r, rackpic.RGB(*it.Border), clip)
		} else {
			frame(c.Image, r, 1, rackpic.RGB(*it.Border), clip)
		}
	}
	if len(it.Inlays) > 0 {
		c.pageInlays(it, r, clip)
	}
	if it.Outline != nil {
		wide := max(1, int(math.Round(c.scale)))
		frame(c.Image, r.Inset(-wide), wide, rackpic.RGB(*it.Outline), clip)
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

// pagePointer draws a knob's pointer as panel.css .knob-ptr does: a bar of
// --pw from the middle out to --plen, its box less --pg, at the item's angle,
// with a glow of --pg each side at 55% and its end faded over --pg.
func (c *Canvas) pagePointer(it *rackpic.Item, r image.Rectangle, col color.RGBA, clip image.Rectangle) {
	a := *it.Angle * math.Pi / 180
	cx, cy := float64(r.Min.X+r.Max.X)/2, float64(r.Min.Y+r.Max.Y)/2
	rad := float64(min(r.Dx(), r.Dy())) / 2
	sx, sy := math.Sin(a), -math.Cos(a)
	if it.RingOut > 0 {
		// A mini knob's dash (panel.css .miniknob .knob-ptr::before): 1.5px from
		// RingIn to RingOut of the radius.
		bar(c.Image, cx+sx*rad*it.RingIn, cy+sy*rad*it.RingIn, cx+sx*rad*it.RingOut, cy+sy*rad*it.RingOut, max(1, 1.5*c.scale), col, clip)
		return
	}
	if it.W < pointerStepKnobUnder {
		// A stepknob's bar (panel.css .stepknob>i): 1.5px from the middle to
		// 42% of the knob's height, no glow.
		bar(c.Image, cx, cy, cx+sx*rad*0.84, cy+sy*rad*0.84, max(1, 1.5*c.scale), col, clip)
		return
	}
	pw, pg := max(1, pointerWidth*c.scale), max(1, pointerGlow*c.scale)
	box := r.Intersect(clip).Intersect(c.Image.Rect)
	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			along, across := dx*sx+dy*sy, math.Abs(dx*sy-dy*sx)
			if along < 0 {
				continue
			}
			end := max(0, min(1, (rad-math.Hypot(dx, dy))/pg))
			core := max(0, min(1, pw/2-across+0.5))
			glow := 0.55 * max(0, min(1, 1-(across-pw/2)/pg))
			if v := max(core, glow) * end; v > 0 {
				blendPixel(c.Image, x, y, col, v)
			}
		}
	}
}

// The pointer's bar and glow widths in CSS pixels (panel.css .knob-ptr --pw, --pg).
const (
	pointerWidth = 2
	pointerGlow  = 3
)

// pointerStepKnobUnder is the widest a stepknob's pointer box is, in the
// picture's pixels: a stepknob is 15 CSS pixels, a .knob-ptr box at least 36.
const pointerStepKnobUnder = 25

// pageTicks draws the marks round a dial as the page's repeating conic
// gradients do (panel.css .angle-dial-ticks): a wedge Ticks[k][1] degrees
// wide every Ticks[k][0], the first layer on top, masked to the ring from
// RingIn to RingOut of the radius (Inner to the rim in an older catalog).
func (c *Canvas) pageTicks(it *rackpic.Item, r, clip image.Rectangle) {
	cx, cy := float64(r.Min.X+r.Max.X)/2, float64(r.Min.Y+r.Max.Y)/2
	rad := float64(min(r.Dx(), r.Dy())) / 2
	in, out := it.RingIn, it.RingOut
	if out <= 0 {
		in, out = it.Inner, 1
		if in <= 0 || in >= 1 {
			in = 0.7
		}
	}
	in, out = in*rad, out*rad
	box := image.Rect(int(cx-out-1), int(cy-out-1), int(cx+out+2), int(cy+out+2)).Intersect(r).Intersect(clip).Intersect(c.Image.Rect)
	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			rho := math.Hypot(dx, dy)
			ring := max(0, min(1, min(rho-in, out-rho)+0.5))
			if ring <= 0 {
				continue
			}
			deg := math.Atan2(dx, -dy) * 180 / math.Pi
			pxPerDeg := rho * math.Pi / 180
			for _, t := range it.Ticks {
				period, width := t[0], t[1]
				if period <= 0 {
					continue
				}
				m := math.Mod(deg+360, period)
				var cover float64
				if m < width {
					cover = min(1, min(m, width-m)*pxPerDeg+0.5)
				} else {
					cover = max(0, 0.5-min(m-width, period-m)*pxPerDeg)
				}
				if cover > 0 {
					blendPixel(c.Image, x, y, rackpic.RGB(int(t[2])), cover*ring)
					break
				}
			}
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
	k.step = it.Mark == "stepknob"
	// The sprite is centered on the knob, with its shadow round it, to an
	// eighth of a pixel: rounded to whole pixels, a knob stood half a pixel
	// left of the LEDs round it and covered them on that side.
	cx, cy := c.pageCenter(it)
	s := c.knobSpriteAt(k, it.W)
	at, px, py := spritePlace(cx, cy, s.Rect.Dx(), spritePhasesAt(c.scale))
	if px != 0 || py != 0 {
		k.phaseX, k.phaseY = px, py
		s = c.knobSpriteAt(k, it.W)
	}
	c.spriteDraw(s, at, clip)
}

// knobSpriteAt is k's sprite, d page pixels across, drawn once and kept.
func (c *Canvas) knobSpriteAt(k pageKnobKey, d float64) *image.RGBA {
	if s, ok := c.knobs[k]; ok {
		return s
	}
	round := knobRound
	switch {
	case k.step:
		round = stepKnobRound
	case k.cap:
		round = capRound
	}
	s, err := round(k, d, c.scale)
	if err != nil {
		s = knobSprite(k)
	}
	if c.knobs == nil {
		c.knobs = map[pageKnobKey]*image.RGBA{}
	}
	c.knobs[k] = s
	return s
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
	}.Draw(scale, k.phaseX, k.phaseY)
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
	return round.Draw(scale, k.phaseX, k.phaseY)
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

// pageItemCap reports whether item it is the cap at the middle of pointer
// p: a knob's fine cap (the capture marks .knob-fine "fine" or "finenone")
// inside its box, never a stack's inner knob, which the page puts over
// the ring's pointer and is about the same size.
func pageItemCap(it, p *rackpic.Item) bool {
	const slack = 0.5
	return (it.Mark == "fine" || it.Mark == "finenone") && it.Round != 0 && it.W <= 0.6*p.W &&
		it.X >= p.X-slack && it.Y >= p.Y-slack && it.X+it.W <= p.X+p.W+slack && it.Y+it.H <= p.Y+p.H+slack
}

// stepKnobRound is a cell's step knob as the page draws it (panel.css
// .stepknob), its shadows scaled from its 15 CSS pixels to d.
func stepKnobRound(k pageKnobKey, d, scale float64) (*image.RGBA, error) {
	u := d / 15
	round := panelatlas.Round{
		Diameter:        d,
		BackgroundImage: "radial-gradient(circle at 38% 32%, rgb(122, 130, 138), rgb(58, 65, 72) 55%, rgb(28, 33, 38))",
		BoxShadow: fmt.Sprintf("rgba(0, 0, 0, 0.8) 0px %gpx %gpx 0px, rgba(0, 0, 0, 0.6) 0px 0px 0px %gpx inset",
			u, 2*u, u),
	}
	return round.Draw(scale, k.phaseX, k.phaseY)
}

// pageColorInput draws a color input as Chrome does (html.css): its box,
// the color in its swatch inside the wrapper's padding of 4px by 2px, with
// a 1px #777 border round it.
func (c *Canvas) pageColorInput(it *rackpic.Item, r, clip image.Rectangle) {
	box := *it
	ground := 0x111111
	box.Fill = &ground
	c.pageBox(&box, r, clip)
	u := it.W / 34 * c.scale // the input is 34 CSS pixels wide (panel.css .pal-cell)
	x0, y0 := float64(r.Min.X)+3*u, float64(r.Min.Y)+5*u
	x1, y1 := float64(r.Max.X)-3*u, float64(r.Max.Y)-5*u
	edge := color.RGBA{0x77, 0x77, 0x77, 255}
	fillCover(c.Image, x0, y0, x1, y1, edge, clip)
	fillCover(c.Image, x0+u, y0+u, x1-u, y1-u, rackpic.RGB(*it.Fill), clip)
}
