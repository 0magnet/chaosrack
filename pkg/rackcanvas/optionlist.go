package rackcanvas

import (
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/0magnet/progterm/glterm"

	"github.com/0magnet/chaosrack/pkg/controlhand"
	"github.com/0magnet/chaosrack/pkg/dotmatrix"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// The list of what a selector can be set to, over the panel, as the page
// opens one from its display. It takes every key and press until an option
// is chosen or a press outside or Escape closes it. The panel stays put.

// optionRow is a line of the list: a heading, or an option.
type optionRow struct {
	option int // index into the control's options, or -1 for a heading
	text   string
	count  string // what the option's label says at its right
	y, h   int    // its place down the list, in device pixels
}

// optionList is the open list of a selector.
type optionList struct {
	id     string
	finger bool // rows a finger can hit
	rows   []optionRow
	total  int // the rows' height, in device pixels
	rect   image.Rectangle
	scroll float64
	// reveal is the option to bring into the middle once the list is laid
	// out, or -1.
	reveal int
	cursor int // the option the keys or the mouse are on, or -1

	// ink, ground and border are the colors of the display it opens from.
	ink, ground, border color.RGBA

	held      bool
	moved     bool
	caught    bool // the press stopped a moving list or came too soon, and chooses nothing
	from      float64
	scrollWas float64
	speed     float64 // device pixels a second the list runs on at
	lastY     float64
	lastAt    time.Time
	openedAt  time.Time

	drawn listShown
}

// listShown is what the list looked like when it was last drawn.
type listShown struct {
	rect           image.Rectangle
	scroll, cursor int
	value          string
	scale          float64
}

// The list's looks, in screen pixels.
const (
	listRowMouse    = 26
	listText        = 13 // of a name that the displays' font does not have all of
	listDot         = 2  // the pitch of the dots of the rest
	listPad         = 14
	listNarrowest   = 200
	listEdge        = 8
	listSpeedDecay  = 0.325 // seconds for a thrown list to lose most of its speed
	listSpeedLeast  = 20    // screen pixels a second at which it stops
	listThrowWithin = 80 * time.Millisecond
	// listDeafFor keeps the second of two quick taps from choosing.
	listDeafFor = 250 * time.Millisecond
)

// The colors of a list on a rack with no display to take them from.
var (
	colorListInk    = color.RGBA{R: 0xff, G: 0x3b, B: 0x30, A: 255}
	colorListGround = color.RGBA{R: 0x17, A: 255}
	colorListBorder = color.RGBA{R: 0x3a, A: 255}
)

// listFaint is how much of the ink a heading and a count have.
const listFaint = 0.6

// listOpen opens the list of selector i that kind says, at the present option.
func (c *Canvas) listOpen(i int, kind listKind) {
	ctl := &c.surf.Controls[i]
	if !ctl.IsSelect || len(ctl.Options) == 0 || !racktui.HandTakes(c.surf.Rack(), ctl.ID) {
		return
	}
	headings, at := c.optionHeadings(ctl.ID), max(slices.Index(ctl.Options, ctl.Value), 0)
	if len(headings) != len(ctl.Options) {
		kind = listAll
	}
	l := &optionList{id: ctl.ID, finger: c.finger, cursor: -1, reveal: at}
	l.ink, l.ground, l.border = c.listColors()
	last := ""
	for k, o := range ctl.Options {
		label := o
		if k < len(ctl.Labels) {
			label = ctl.Labels[k]
		}
		// The page pads a label to its count with no-break spaces.
		name, count, _ := strings.Cut(strings.TrimSpace(label), "\u00a0")
		row := optionRow{option: k, text: strings.TrimSpace(name), count: strings.Trim(count, " \u00a0")}
		starts := k < len(headings) && headings[k] != last
		if starts {
			last = headings[k]
		}
		switch kind {
		case listHeadings:
			if !starts && k > 0 {
				continue
			}
			if last != "" {
				row.text, row.count = last, ""
			}
			if headings[k] == headings[at] {
				row.option = at // which leaves it as it is
			}
		default:
			if starts {
				l.rows = append(l.rows, optionRow{option: -1, text: strings.ToUpper(last)})
			}
		}
		l.rows = append(l.rows, row)
	}
	l.openedAt = c.now()
	c.list = l
	c.listLayout(i)
}

// listClose closes the list and has the panel under it drawn again.
func (c *Canvas) listClose() {
	if c.list != nil {
		c.list = nil
		c.drawnView = viewKey{}
	}
}

// listChoose sets the list's control to option k and closes it.
func (c *Canvas) listChoose(k int) {
	i, ok := c.surf.Index(c.list.id)
	c.listClose()
	if ok && k >= 0 && k < len(c.surf.Controls[i].Options) {
		c.set(i, c.surf.Controls[i].Options[k])
	}
}

// listColors are those the rack's character displays are lit in now.
func (c *Canvas) listColors() (ink, ground, border color.RGBA) {
	if c.surf.Picture != nil {
		for _, it := range c.surf.Picture.Items {
			if it != nil && it.FontFace == "dmd" && it.Text != "" && it.TextGlow != nil && it.Ink != nil && it.Fill != nil && it.Border != nil {
				return rackpic.RGB(*it.Ink), rackpic.RGB(*it.Fill), rackpic.RGB(*it.Border)
			}
		}
	}
	return colorListInk, colorListGround, colorListBorder
}

// listWords is text of the list, in the characters of the rack's displays where their
// font has them all.
type listWords struct {
	text  string
	pitch float64   // of its dots, in device pixels
	face  *textFace // or what it is written in, where the font has not
}

func (c *Canvas) listWords(text string) listWords {
	w := listWords{text: text, pitch: max(1, math.Round(listDot*c.baseScale))}
	if strings.ContainsFunc(text, func(r rune) bool { return r != ' ' && !dotmatrix.Has(r) }) {
		w.face = c.faces.faceOf("b612", listText*c.baseScale, false)
	}
	return w
}

func (w listWords) width() int {
	if w.face != nil {
		return w.face.width(w.text)
	}
	return int(float64(dotmatrix.Width(utf8.RuneCountInString(w.text))) * w.pitch)
}

// draw writes the words from x on, in the middle of the row box.
func (w listWords) draw(c *Canvas, x int, box image.Rectangle, ink color.RGBA, unlit float64, clip image.Rectangle) {
	if w.face != nil {
		w.face.draw(c.Image, image.Pt(x, box.Min.Y+(box.Dy()-w.face.height())/2), ink, w.text, clip)
		return
	}
	y := float64(box.Min.Y) + math.Round((float64(box.Dy())-dotmatrix.Rows*w.pitch)/2)
	dark := color.RGBA{ink.R, ink.G, ink.B, uint8(math.Round(255 * unlit))}
	size := w.pitch * 0.8
	for i, r := range []rune(w.text) {
		g := dotmatrix.Glyph(r)
		for row := range dotmatrix.Rows {
			for col := range dotmatrix.Cols {
				px := float64(x) + (float64(i*(dotmatrix.Cols+dotmatrix.Gap)+col)+0.1)*w.pitch
				py, of := y+(float64(row)+0.1)*w.pitch, dark
				if g[row]&(1<<(dotmatrix.Cols-1-col)) != 0 {
					of = ink
				}
				if of.A > 0 {
					fillCover(c.Image, px, py, px+size, py+size, of, clip)
				}
			}
		}
	}
}

// listMixed is share of a over b.
func listMixed(a, b color.RGBA, share float64) color.RGBA {
	mix := func(x, y uint8) uint8 { return uint8(math.Round(float64(x)*share + float64(y)*(1-share))) }
	return color.RGBA{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), 255}
}

// listLayout places the list over the panel beside its control, inside the
// panel, and its rows down it.
func (c *Canvas) listLayout(i int) {
	l, bs := c.list, c.baseScale
	px := func(v float64) int { return int(math.Round(v * bs)) }
	rowH := px(listRowMouse)
	if l.finger {
		rowH = px(controlhand.FingerRowHeight)
	}
	wide, y := px(listNarrowest), 0
	for k := range l.rows {
		r := &l.rows[k]
		r.y, r.h = y, rowH
		w := c.listWords(r.text).width()
		if r.count != "" {
			w += px(2*listPad) + c.listWords(r.count).width()
		}
		wide = max(wide, w+px(2*listPad))
		y += r.h
	}
	l.total = y
	room := c.rack.Inset(px(listEdge))
	size := image.Pt(min(wide, room.Dx()), min(l.total+2, room.Dy()))
	near := c.controlRect(i)
	at := image.Pt((near.Min.X+near.Max.X-size.X)/2, (near.Min.Y+near.Max.Y-size.Y)/2)
	at.X = max(room.Min.X, min(room.Max.X-size.X, at.X))
	at.Y = max(room.Min.Y, min(room.Max.Y-size.Y, at.Y))
	l.rect = image.Rectangle{Min: at, Max: at.Add(size)}
	if l.reveal >= 0 {
		c.listReveal(l.reveal, true)
		l.reveal = -1
	}
	l.scroll = max(0, min(c.listScrollMost(), l.scroll))
}

// controlRect is control i's place in the image, in either look.
func (c *Canvas) controlRect(i int) image.Rectangle {
	if c.pageOn() {
		return c.pageControlRect(i)
	}
	for ci, cl := range c.surf.Layout.Cells {
		if c.surf.Shown(ci) == i {
			return c.toDevice(cl.Rect)
		}
	}
	return c.rack
}

func (c *Canvas) listScrollMost() float64 {
	return math.Max(0, float64(c.list.total-(c.list.rect.Dy()-2)))
}

// listReveal scrolls option k into view, into its middle if asked.
func (c *Canvas) listReveal(k int, middle bool) {
	l := c.list
	view := float64(l.rect.Dy() - 2)
	for _, r := range l.rows {
		if r.option != k {
			continue
		}
		top, bottom := float64(r.y), float64(r.y+r.h)
		switch {
		case middle:
			l.scroll = (top + bottom - view) / 2
		case top < l.scroll:
			l.scroll = top
		case bottom > l.scroll+view:
			l.scroll = bottom - view
		}
	}
	l.scroll = max(0, min(c.listScrollMost(), l.scroll))
}

// listOptionAt is the option at p of the image, or -1.
func (c *Canvas) listOptionAt(p image.Point) int {
	l := c.list
	if !p.In(l.rect) {
		return -1
	}
	y := p.Y - l.rect.Min.Y - 1 + int(l.scroll)
	for _, r := range l.rows {
		if y >= r.y && y < r.y+r.h {
			return r.option
		}
	}
	return -1
}

// listPointer is the pointer while the list is open.
func (c *Canvas) listPointer(e glterm.MouseEvent) {
	l := c.list
	p, y := image.Pt(int(e.X), int(e.Y)), float64(e.Y)
	tap := 3 * c.baseScale
	if c.finger {
		tap = controlhand.FingerTapMost * c.baseScale
	}
	switch {
	case e.Button == glterm.WheelUp || e.Button == glterm.WheelDown:
		d := float64(e.Scroll)
		if d == 0 {
			d = wheelNotch * c.baseScale
			if e.Button == glterm.WheelUp {
				d = -d
			}
		}
		l.scroll, l.speed = max(0, min(c.listScrollMost(), l.scroll+d)), 0
	case e.Action == glterm.Press:
		if !p.In(l.rect) {
			c.listClose()
			return
		}
		l.held, l.moved = true, false
		l.caught = l.speed != 0 || c.now().Sub(l.openedAt) < listDeafFor
		l.from, l.scrollWas, l.speed = y, l.scroll, 0
		l.lastY, l.lastAt = y, c.now()
	case e.Action == glterm.Move && l.held:
		if math.Abs(y-l.from) > tap {
			l.moved = true
		}
		if !l.moved {
			return
		}
		l.scroll = max(0, min(c.listScrollMost(), l.scrollWas-(y-l.from)))
		now := c.now()
		if dt := now.Sub(l.lastAt).Seconds(); dt > 0 {
			l.speed = 0.7*(l.lastY-y)/dt + 0.3*l.speed
			l.lastY, l.lastAt = y, now
		}
	case e.Action == glterm.Move:
		l.cursor = c.listOptionAt(p)
	case e.Action == glterm.Release && l.held:
		l.held = false
		if l.moved {
			if c.now().Sub(l.lastAt) > listThrowWithin {
				l.speed = 0 // it was held still before it was let go
			}
			l.lastAt = c.now()
			return
		}
		if k := c.listOptionAt(p); k >= 0 && !l.caught {
			c.listChoose(k)
		}
	}
}

// listKey is a key while the list is open.
func (c *Canvas) listKey(e glterm.KeyEvent) {
	l := c.list
	i, ok := c.surf.Index(l.id)
	if !ok || e.Key == glterm.KeyEscape {
		c.listClose()
		return
	}
	var options []int // the rows', headings left out
	for _, r := range l.rows {
		if r.option >= 0 {
			options = append(options, r.option)
		}
	}
	at := slices.Index(options, l.cursor)
	if at < 0 {
		at = max(slices.Index(options, slices.Index(c.surf.Controls[i].Options, c.surf.Controls[i].Value)), 0)
	}
	page := 1
	if len(l.rows) > 0 && l.rows[len(l.rows)-1].h > 0 {
		page = max(1, l.rect.Dy()/l.rows[len(l.rows)-1].h-1)
	}
	last := len(options) - 1
	switch e.Key {
	case glterm.KeyEnter:
		c.listChoose(options[at])
		return
	case glterm.KeyUp:
		at--
	case glterm.KeyDown:
		at++
	case glterm.KeyPageUp:
		at -= page
	case glterm.KeyPageDown:
		at += page
	case glterm.KeyHome:
		at = 0
	case glterm.KeyEnd:
		at = last
	default:
		return
	}
	l.cursor, l.speed = options[max(0, min(last, at))], 0
	c.listReveal(l.cursor, false)
}

// listRun moves a thrown list on to now.
func (c *Canvas) listRun(now time.Time) {
	l := c.list
	if l == nil || l.held || l.speed == 0 {
		return
	}
	dt := now.Sub(l.lastAt).Seconds()
	l.lastAt = now
	to := l.scroll + l.speed*dt
	l.scroll = max(0, min(c.listScrollMost(), to))
	l.speed *= math.Exp(-dt / listSpeedDecay)
	if l.scroll != to || math.Abs(l.speed) < listSpeedLeast*c.baseScale {
		l.speed = 0
	}
}

// listDraw draws the list over the panel if it or anything under it changed,
// and adds its place to the rectangles changed.
func (c *Canvas) listDraw(changed []image.Rectangle) []image.Rectangle {
	l := c.list
	if l == nil {
		return changed
	}
	i, ok := c.surf.Index(l.id)
	if !ok || !racktui.HandTakes(c.surf.Rack(), l.id) {
		c.listClose()
		return changed
	}
	if l.rect.Empty() || !l.rect.In(c.rack) || l.drawn.scale != c.baseScale {
		c.listLayout(i)
	}
	ctl := &c.surf.Controls[i]
	now := listShown{rect: l.rect, scroll: int(l.scroll), cursor: l.cursor, value: ctl.Value, scale: c.baseScale}
	if now == l.drawn && !rectsTouch(changed, l.rect) {
		return changed
	}
	if l.drawn.rect != l.rect && !l.drawn.rect.Empty() {
		c.drawnView = viewKey{} // it stood elsewhere: the panel shows there again
	}
	l.drawn = now
	c.listPaint(ctl)
	return append(changed, l.rect)
}

// listPaint paints the list.
func (c *Canvas) listPaint(ctl *racktui.Control) {
	l, bs := c.list, c.baseScale
	line := max(1, int(bs))
	pad := int(listPad * bs)
	faint := listMixed(l.ink, l.ground, listFaint)
	fill(c.Image, l.rect, l.ground)
	in := l.rect.Inset(line)
	for _, r := range l.rows {
		y := in.Min.Y + r.y - int(l.scroll)
		box := image.Rect(in.Min.X, y, in.Max.X, y+r.h)
		clip := box.Intersect(in)
		if clip.Empty() {
			continue
		}
		words := c.listWords(r.text)
		if r.option < 0 {
			words.draw(c, box.Min.X+pad, box, faint, dotMatrixDark, clip)
			fill(c.Image, image.Rect(box.Min.X, box.Max.Y-line, box.Max.X, box.Max.Y).Intersect(clip), l.ink)
			continue
		}
		ink, side, unlit := l.ink, faint, dotMatrixDark
		if ctl.Options[r.option] == ctl.Value { // dark on lit
			fill(c.Image, clip, l.ink)
			ink, side, unlit = l.ground, l.ground, 0
		}
		if r.option == l.cursor {
			frame(c.Image, box, line, l.ink, clip)
		}
		words.draw(c, box.Min.X+pad, box, ink, unlit, clip)
		if r.count != "" {
			count := c.listWords(r.count)
			count.draw(c, box.Max.X-pad-count.width(), box, side, unlit, clip)
		}
	}
	if l.total > in.Dy() {
		pos, length := barOf(int(l.scroll), in.Dy(), l.total, in.Dy())
		fill(c.Image, image.Rect(in.Max.X-int(4*bs), in.Min.Y+pos, in.Max.X, in.Min.Y+pos+length), faint)
	}
	frame(c.Image, l.rect, line, l.border, l.rect)
}

// listStatus is the status line while the list is open.
func (c *Canvas) listStatus() string {
	name := c.list.id
	if i, ok := c.surf.Index(name); ok {
		name = c.surf.Controls[i].Module + " · " + c.surf.Controls[i].Label
	}
	return name + ": choose one from the list, or press outside it or Escape to leave it as it was"
}

// Moving reports whether the picture changes by itself for now: a thrown
// list, or a turn about to be taken up.
func (c *Canvas) Moving() bool {
	return c.list != nil && !c.list.held && c.list.speed != 0 || c.fingerWaits() || !c.found.until.IsZero() ||
		c.editorWaits() || c.editorHolds()
}
