package rackcanvas

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"strings"

	"github.com/0magnet/chaosrack/pkg/controlsurface"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// The page's own parts, drawn over the cells where the page has them: the
// screens (the scopes' tubes, the monitors), the displays the meters write
// (pkg/rackhost meters.go), the Keys module's keyboard, the Matrix's pads
// and tabs, and the buttons beside them. Each is an item of the page's
// picture, placed on the surface by the surface's PageMap.

// Actor is a rack that takes a hand on the parts of its picture that are no
// control: a click on a pad, a press, glide and release on the keys.
// *rackhost.Rack is one.
type Actor interface {
	Act(gen int, x, y float64, kind string, delta float64) error
}

// Screener is a rack that draws its panel's screens. *rackhost.Rack is one.
type Screener interface {
	Canvases(gen int, want []rackpic.CanvasWant) (map[int]*rackpic.Image, error)
}

// ScreenHolder is a rack with a screen that a hand works on: a press there, and the
// drag after it, are the rack's while ScreenHeld says so. *rackhost.Rack is one.
type ScreenHolder interface {
	ScreenHeld(item int) bool
}

// Prompter is a rack that asks for a text control to be filled once.
// *rackhost.Rack is one.
type Prompter interface {
	Prompt() (id, ask string, ok bool)
}

// partKind is how a part is drawn.
type partKind int

const (
	partScreen  partKind = iota // a canvas the rack draws (Screener)
	partDisplay                 // a seven-segment display, "led ID"
	partFace                    // a box with its text: a key, a pad, a button
)

// part is one item of the picture on the surface.
type part struct {
	item   int
	kind   partKind
	module int
	box    [4]float64 // x, y, w, h in surface pixels
	press  bool       // a click on it is the rack's (Actor)
	key    bool       // a key of the keyboard, or a screen, held while pressed
	timing string     // a Timing display's label: the window writes it
}

// markDrawn says which marks are parts, and whether a click acts on each.
var markDrawn = map[string]bool{
	"led": false, "mro": false, "beat": false,
	"btn": true, "pad": true, "key": true, "tab": true, "clear": true, "set": true,
}

// partsBuild finds the parts in the picture and where each is on the
// surface.
func (c *Canvas) partsBuild() {
	c.parts = c.parts[:0]
	clear(c.partOf)
	if c.parts == nil {
		c.parts = []part{}
	}
	pic := c.surf.Picture
	if pic == nil {
		return
	}
	for i, it := range pic.Items {
		if it == nil {
			continue
		}
		p := part{item: i, kind: partFace}
		kind, _, _ := strings.Cut(it.Mark, " ")
		switch press, ok := markDrawn[kind]; {
		case it.Canvas != 0:
			p.kind, p.key = partScreen, true
		case !ok:
			continue
		case kind == "led":
			p.kind = partDisplay
		default:
			p.press, p.key = press, kind == "key"
		}
		box, mod, ok := c.partBox(it)
		if !ok {
			continue
		}
		p.box, p.module = box, mod
		c.partOf[i] = len(c.parts)
		c.parts = append(c.parts, p)
	}
	c.partsPage = c.pageOn()
	c.timingFind()
	for item := range c.screens {
		if _, ok := c.partOf[item]; !ok {
			delete(c.screens, item)
		}
	}
}

// partBox is where an item is as a part: on the page in the page look,
// where the page has it, with no module; on the surface in its module in the
// cell look.
func (c *Canvas) partBox(it *rackpic.Item) ([4]float64, int, bool) {
	if c.pageOn() {
		return [4]float64{it.X, it.Y, it.W, it.H}, -1, true
	}
	return c.surf.Page.BoxToSurface([4]float64{it.X, it.Y, it.W, it.H})
}

// partRect is a part's place in the image.
func (c *Canvas) partRect(p *part) image.Rectangle {
	if c.partsPage {
		return c.pageToDevice(p.box[0], p.box[1], p.box[2], p.box[3])
	}
	f := func(v, o float64, at int) int { return at + int(math.Round((v+margin)*c.scale-o)) }
	return image.Rect(f(p.box[0], c.offset[0], c.rack.Min.X), f(p.box[1], c.offset[1], c.rack.Min.Y),
		f(p.box[0]+p.box[2], c.offset[0], c.rack.Min.X), f(p.box[1]+p.box[3], c.offset[1], c.rack.Min.Y))
}

// partAt is the part a click at x, y of the image acts on, the smallest
// pressable one there, or -1.
func (c *Canvas) partAt(x, y float64) int {
	at := image.Pt(int(x), int(y))
	best, area := -1, 0
	holder, holds := c.actor.(ScreenHolder)
	for i := range c.parts {
		p := &c.parts[i]
		if !p.press && !(p.kind == partScreen && holds) {
			continue
		}
		r := c.partRect(p)
		if !at.In(r) || p.kind == partScreen && !holder.ScreenHeld(p.item) {
			continue
		}
		if a := r.Dx() * r.Dy(); best < 0 || a < area {
			best, area = i, a
		}
	}
	return best
}

// pagePoint is the image's point x, y on the page, in part p's module.
func (c *Canvas) pagePoint(p *part, x, y float64) (float64, float64) {
	if c.partsPage {
		return c.deviceToPage(x, y)
	}
	sx := (x-float64(c.rack.Min.X)+c.offset[0])/c.scale - margin
	sy := (y-float64(c.rack.Min.Y)+c.offset[1])/c.scale - margin
	return c.surf.Page.ToPage(p.module, sx, sy)
}

// act hands the rack a hand on part p at x, y of the image.
func (c *Canvas) act(p *part, x, y float64, kind string) {
	if c.actor == nil {
		return
	}
	px, py := c.pagePoint(p, x, y)
	if kind == "click" && !p.key {
		// The item's middle, so rounding cannot put the click beside it.
		it := c.surf.Picture.Items[p.item]
		px, py = it.X+it.W/2, it.Y+it.H/2
	}
	if err := c.actor.Act(c.surf.Picture.Gen, px, py, kind, 0); err != nil {
		c.errText = err.Error()
	}
}

// ScreenWants is the screens in view, each at its size in the image.
func (c *Canvas) ScreenWants() []rackpic.CanvasWant {
	var out []rackpic.CanvasWant
	for i := range c.parts {
		p := &c.parts[i]
		if p.kind != partScreen {
			continue
		}
		r := c.partRect(p)
		if !r.Overlaps(c.content) || r.Dx() < 4 || r.Dy() < 4 {
			continue
		}
		out = append(out, rackpic.CanvasWant{Index: p.item, W: r.Dx(), H: r.Dy()})
	}
	return out
}

// ScreensTake are new pictures of the screens, by item: each one that
// differs from the last is drawn at the next frame.
func (c *Canvas) ScreensTake(imgs map[int]*rackpic.Image) {
	for item, m := range imgs {
		pi, ok := c.partOf[item]
		if !ok || m == nil || m.W <= 0 || m.H <= 0 || len(m.Px) < 3*m.W*m.H {
			continue
		}
		if old := c.screens[item]; old != nil && old.Rect.Dx() == m.W && old.Rect.Dy() == m.H && sameRGB(old, m.Px) {
			continue
		}
		c.screens[item] = imageOfSceneInto(c.screens[item], m)
		c.damage = append(c.damage, c.partRect(&c.parts[pi]))
	}
}

// sameRGB reports whether img holds the RGB pixels px.
func sameRGB(img *image.RGBA, px []byte) bool {
	n := img.Rect.Dx() * img.Rect.Dy()
	for i := range n {
		if !bytes.Equal(img.Pix[4*i:4*i+3], px[3*i:3*i+3]) {
			return false
		}
	}
	return true
}

// The page's display colors where an item does not say (panel.css .led).
var (
	colorDisplayInk  = color.RGBA{R: 0xff, G: 0x3b, B: 0x30, A: 255}
	colorDisplayBack = color.RGBA{R: 0x17, A: 255}
	colorScreenDark  = color.RGBA{R: 4, G: 10, B: 8, A: 255}
)

// drawPart draws part p at r of the image, inside clip.
func (c *Canvas) drawPart(p *part, r, clip image.Rectangle) {
	if it := c.surf.Picture.Items[p.item]; it != nil && c.partsPage && (p.kind == partFace || p.kind != partScreen && it.FontFace != "") {
		// In the page look a part is drawn as the page draws it: a key or a
		// button shaded as its box, a display printed in the page's face for it:
		// the dot matrix's dots or DSEG7, aligned as the page has it, and a
		// word may run past its box as the page lets it.
		if p.timing != "" {
			shown := *it
			shown.Text = c.timingText(p.timing)
			it = &shown
		}
		c.pageItemDraw(p.item, it, r, clip.Intersect(c.content))
		return
	}
	clip = clip.Intersect(r).Intersect(c.content)
	if p.module >= 0 && p.module < len(c.surf.Layout.Modules) {
		clip = clip.Intersect(c.toDevice(c.surf.Layout.Modules[p.module].Rect).Inset(max(1, int(c.scale))))
	}
	if clip.Empty() {
		return
	}
	it := c.surf.Picture.Items[p.item]
	if it == nil {
		return
	}
	switch p.kind {
	case partScreen:
		if m := c.screens[p.item]; m != nil {
			scaleNearest(c.Image, r, m, clip)
		} else {
			fill(c.Image, clip, colorScreenDark)
		}
		if it.Border != nil && c.pageOn() {
			frame(c.Image, r, max(1, int(math.Round(c.scale))), rackpic.RGB(*it.Border), clip)
		}
	case partDisplay:
		back, ink := colorDisplayBack, colorDisplayInk
		if it.Fill != nil {
			back = rackpic.RGB(*it.Fill)
		}
		if it.Ink != nil {
			ink = rackpic.RGB(*it.Ink)
		}
		fill(c.Image, clip, back)
		if it.Border != nil {
			frame(c.Image, r, 1, rackpic.RGB(*it.Border), clip)
		}
		text := it.Text
		if p.timing != "" {
			text = c.timingText(p.timing)
		}
		c.drawDisplayText(r, text, ink, clip)
	default:
		c.drawFace(it, r, clip)
	}
}

// drawFace draws an item as the page's element is: its fill, square or
// round, its border and its text.
func (c *Canvas) drawFace(it *rackpic.Item, r, clip image.Rectangle) {
	if it.Fill != nil {
		if it.Round != 0 {
			disc(c.Image, r, rackpic.RGB(*it.Fill), clip)
		} else {
			fill(c.Image, r.Intersect(clip), rackpic.RGB(*it.Fill))
		}
	}
	if it.Border != nil && it.Round == 0 {
		frame(c.Image, r, 1, rackpic.RGB(*it.Border), clip)
	}
	if it.Text == "" {
		return
	}
	ink := colorSilkscreen
	if it.Ink != nil {
		ink = rackpic.RGB(*it.Ink)
	}
	f := c.faces.faceAt(min(float64(r.Dy())*0.8, 11*c.scale), false)
	if f == nil {
		return
	}
	w := f.width(it.Text)
	x := r.Min.X + int(2*c.scale)
	switch it.Align {
	case "c":
		x = r.Min.X + (r.Dx()-w)/2
	case "r":
		x = r.Max.X - w - int(2*c.scale)
	}
	y := r.Min.Y + (r.Dy()-f.height())/2
	f.draw(c.Image, image.Pt(x, y), ink, it.Text, clip)
}

// drawDisplayText writes a display's text right-aligned in r, in seven
// segments as the page's DSEG7 font draws it, or in the panel's font when
// it has letters seven segments cannot make.
func (c *Canvas) drawDisplayText(r image.Rectangle, s string, ink color.RGBA, clip image.Rectangle) {
	padX, padY := max(1, int(3*c.scale)), max(1, r.Dy()/6)
	inner := image.Rect(r.Min.X+padX, r.Min.Y+padY, r.Max.X-padX, r.Max.Y-padY)
	if inner.Empty() || strings.TrimSpace(s) == "" {
		return
	}
	if segmentsFit(s) {
		segmentsDraw(c.Image, inner, s, ink, clip)
		return
	}
	f := c.faces.faceAt(min(float64(r.Dy())*0.75, 11*c.scale), true)
	if f == nil {
		return
	}
	w := f.width(s)
	f.draw(c.Image, image.Pt(inner.Max.X-w, r.Min.Y+(r.Dy()-f.height())/2), ink, s, clip)
}

// rectsMerge joins the rectangles that overlap, and drops what is outside
// bounds, so a frame draws each place once.
func rectsMerge(rs []image.Rectangle, bounds image.Rectangle) []image.Rectangle {
	out := rs[:0]
	for _, r := range rs {
		r = r.Intersect(bounds)
		if r.Empty() {
			continue
		}
		out = append(out, r)
	}
	for merged := true; merged; {
		merged = false
		for i := 0; i < len(out); i++ {
			for j := i + 1; j < len(out); j++ {
				if out[i].Overlaps(out[j]) {
					out[i] = out[i].Union(out[j])
					out = append(out[:j], out[j+1:]...)
					merged = true
					j--
				}
			}
		}
	}
	return out
}

// SoundErrer is a rack that says why its sound or its capture is off, as
// MIC does when the microphone is refused. *rackhost.Rack is one.
type SoundErrer interface {
	SoundErr() error
}

// soundErrTake reads why the rack's sound is off, and reports whether that
// changed.
func (c *Canvas) soundErrTake(rack controlsurface.Rack) bool {
	s, ok := rack.(SoundErrer)
	if !ok {
		return false
	}
	text := ""
	if err := s.SoundErr(); err != nil {
		text = err.Error()
	}
	changed := text != c.soundErrText
	c.soundErrText = text
	return changed
}

// rackErr is what the rack last said went wrong: a refused set, or why its
// sound is off.
func (c *Canvas) rackErr() string {
	if c.errText != "" {
		return c.errText
	}
	return c.soundErrText
}
