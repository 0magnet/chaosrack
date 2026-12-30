package rackcanvas

import (
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/0magnet/progterm/glterm"

	"github.com/0magnet/chaosrack/pkg/controlhand"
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
	listTextFinger  = 16
	listTextMouse   = 13
	listPad         = 14
	listNarrowest   = 200
	listEdge        = 8
	listSpeedDecay  = 0.325 // seconds for a thrown list to lose most of its speed
	listSpeedLeast  = 20    // screen pixels a second at which it stops
	listThrowWithin = 80 * time.Millisecond
	// listDeafFor keeps the second of two quick taps from choosing.
	listDeafFor = 250 * time.Millisecond
)

var (
	colorListBack    = color.RGBA{R: 0x0c, G: 0x0e, B: 0x12, A: 255}
	colorListEdge    = color.RGBA{R: 0x3a, A: 255}
	colorListChosen  = color.RGBA{R: 0x3a, A: 255}
	colorListInk     = color.RGBA{R: 0xff, G: 0x3b, B: 0x30, A: 255}
	colorListHeading = color.RGBA{R: 0xcc, G: 0xdd, B: 0xdd, A: 255}
	colorListLine    = color.RGBA{R: 0x1c, G: 0x20, B: 0x26, A: 255}
)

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
		case listUnder:
			if headings[k] != headings[at] {
				continue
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

// listFaces is the faces the rows and the headings are written in.
func (c *Canvas) listFaces() (row, heading *textFace) {
	px := listTextMouse
	if c.list.finger {
		px = listTextFinger
	}
	return c.faces.faceOf("b612", float64(px)*c.baseScale, false), c.faces.faceOf("chakra", float64(px)*0.8*c.baseScale, true)
}

// listLayout places the list over the panel beside its control, inside the
// panel, and its rows down it.
func (c *Canvas) listLayout(i int) {
	l, bs := c.list, c.baseScale
	face, headFace := c.listFaces()
	if face == nil || headFace == nil {
		return
	}
	px := func(v float64) int { return int(math.Round(v * bs)) }
	rowH := px(listRowMouse)
	if l.finger {
		rowH = px(controlhand.FingerRowHeight)
	}
	wide, y := px(listNarrowest), 0
	for k := range l.rows {
		r := &l.rows[k]
		r.y, r.h = y, rowH
		w := 0
		if r.option < 0 {
			r.h = rowH * 3 / 4
			w = headFace.width(r.text)
		} else if w = face.width(r.text); r.count != "" {
			w += px(2*listPad) + face.width(r.count)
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
	face, headFace := c.listFaces()
	if face == nil || headFace == nil {
		return
	}
	line := max(1, int(bs))
	pad := int(listPad * bs)
	fill(c.Image, l.rect, colorListBack)
	in := l.rect.Inset(line)
	for _, r := range l.rows {
		y := in.Min.Y + r.y - int(l.scroll)
		box := image.Rect(in.Min.X, y, in.Max.X, y+r.h)
		clip := box.Intersect(in)
		if clip.Empty() {
			continue
		}
		if r.option < 0 {
			headFace.draw(c.Image, image.Pt(box.Min.X+pad, box.Max.Y-headFace.height()-int(4*bs)), colorListHeading, r.text, clip)
			continue
		}
		if ctl.Options[r.option] == ctl.Value {
			fill(c.Image, clip, colorListChosen)
			fill(c.Image, image.Rect(box.Min.X, box.Min.Y, box.Min.X+int(4*bs), box.Max.Y).Intersect(clip), colorListInk)
		} else {
			fill(c.Image, image.Rect(box.Min.X, box.Max.Y-line, box.Max.X, box.Max.Y).Intersect(clip), colorListLine)
		}
		if r.option == l.cursor {
			frame(c.Image, box, line, colorListInk, clip)
		}
		ty := box.Min.Y + (r.h-face.height())/2
		face.draw(c.Image, image.Pt(box.Min.X+pad, ty), colorListInk, r.text, clip)
		if r.count != "" {
			face.draw(c.Image, image.Pt(box.Max.X-pad-face.width(r.count), ty), colorSilkscreen, r.count, clip)
		}
	}
	if l.total > in.Dy() {
		pos, length := barOf(int(l.scroll), in.Dy(), l.total, in.Dy())
		fill(c.Image, image.Rect(in.Max.X-int(4*bs), in.Min.Y+pos, in.Max.X, in.Min.Y+pos+length), colorListHeading)
	}
	frame(c.Image, l.rect, line, colorListEdge, l.rect)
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
	return c.list != nil && !c.list.held && c.list.speed != 0 || c.fingerWaits() || !c.found.until.IsZero()
}
