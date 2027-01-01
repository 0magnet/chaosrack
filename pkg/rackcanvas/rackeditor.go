package rackcanvas

import (
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/progterm/glterm"

	"github.com/0magnet/chaosrack/pkg/rackedit"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// The rack editor of the window: a small window over the rack and the model with the whole
// rack in it, to put the bays in order, put some away and keep the setup by a name. The
// page's is pkg/attractor rackeditor.js, and this looks and works as it does. The menu
// that opens it is in rackmenu.go.

// RackEdited is a rack whose bays can be put otherwise. *rackhost.Rack is one.
type RackEdited interface {
	// RackEdit does what (rackedit) to the bay or setup key, and says how the rack stands.
	RackEdit(what, key, to string) rackedit.State
	// RackEditPicture is the panel with every module on it, where the plates say.
	RackEditPicture() *rackpic.Picture
	// RackBayAt is the bay at x, y of the panel's picture, or "".
	RackBayAt(x, y float64) string
	// RackBayPlace is where the bay key stands there, and how high it is.
	RackBayPlace(key string) (y, h float64, ok bool)
}

// The editor's measures, in screen pixels, the page's.
const (
	editorHead     = 36
	editorBar      = 42 // with the setups in one row
	editorPad      = 10
	editorNames    = 150 // beside the bays
	editorRack     = 130 // the rack's least width as it opens, and its most
	editorRackMost = 420
	editorWide     = 260 // the window's least size
	editorHigh     = 180
	editorAwayHead = 30
	editorButton   = 26
	editorSmall    = 18 // a bay's buttons
	editorText     = 12
	editorNameWide = 110
	editorNameMost = 32
	editorDragFrom = 5
	editorGrip     = 14
	editorEdge     = 34 // from the top or the end, where a bay that is carried scrolls
)

// The editor's colors, the page's (rackeditor.js CSS).
var (
	colorEditorGround = color.RGBA{R: 0x12, G: 0x17, B: 0x1c, A: 255}
	colorEditorHead   = color.RGBA{R: 0x1a, G: 0x21, B: 0x27, A: 255}
	colorEditorFrame  = color.RGBA{R: 0x4a, G: 0x58, B: 0x64, A: 255}
	colorEditorLine   = color.RGBA{R: 0x3b, G: 0x47, B: 0x51, A: 255}
	colorEditorButton = color.RGBA{R: 0x20, G: 0x27, B: 0x2d, A: 255}
	colorEditorHover  = color.RGBA{R: 0x2b, G: 0x35, B: 0x3d, A: 255}
	colorEditorMain   = color.RGBA{R: 0x31, G: 0x50, B: 0x6b, A: 255}
	colorEditorInk    = color.RGBA{R: 0xcf, G: 0xd6, B: 0xdd, A: 255}
	colorEditorFaint  = color.RGBA{R: 0x8f, G: 0xa0, B: 0xae, A: 255}
	colorEditorMark   = color.RGBA{R: 0xff, G: 0xb4, A: 255}
	colorEditorGone   = color.RGBA{R: 0x12, G: 0x17, B: 0x1c, A: 140}
	colorEditorField  = color.RGBA{R: 0x0b, G: 0x0f, B: 0x12, A: 255}
)

// editorDone closes the editor.
const editorDone = "done"

// editorButtonAt is something to press in the editor: a button, or one of a bay's.
type editorButtonAt struct {
	rect      image.Rectangle
	text, tip string
	what, key string
	on, main  bool
	fixed     bool // over the bays, where nothing scrolls
}

// editorCopy is the text of the button that is two sheets, one over the other.
const editorCopy = "copy"

// editorTile is a bay in the editor: its picture and what is said beside it.
type editorTile struct {
	bay     rackedit.Bay
	rect    image.Rectangle
	pic     image.Rectangle
	caption image.Rectangle
}

// editorHand is what a press in the editor holds.
type editorHand int

const (
	editorHandNone editorHand = iota
	editorHandButton
	editorHandBay
	editorHandPan
	editorHandMove
	editorHandSize
)

// rackEditor is the editor while it is open.
type rackEditor struct {
	overlay
	rack    RackEdited
	state   rackedit.State
	view    image.Rectangle // where the bays are, of area
	buttons []editorButtonAt
	tiles   []editorTile
	shelf   image.Rectangle // where a bay let go is put away
	field   image.Rectangle
	scroll  int
	total   int // how high the bays are
	name    []rune
	typing  bool // the keys are the name's

	sheet      *Sheet
	sheetScale float64
	plates     map[string]*image.RGBA // each bay as it was painted, at sheetScale
	pics       map[string]*image.RGBA // and at the size of its tile

	pointer  image.Point
	hand     editorHand
	pressed  string // the bay held
	button   int
	pressAt  image.Point
	scrollAt int
	areaAt   image.Rectangle
	dragging bool
}

// rackEdited is the rack, if its bays can be put otherwise.
func (c *Canvas) rackEdited() (RackEdited, bool) {
	e, ok := c.surf.Rack().(RackEdited)
	return e, ok && c.pageOn()
}

// RackEditorOpen opens the editor, and reports whether this rack has one.
func (c *Canvas) RackEditorOpen() bool {
	rack, ok := c.rackEdited()
	if !ok {
		return false
	}
	if c.editor != nil {
		return true
	}
	st := rack.RackEdit(rackedit.Open, "", "")
	if len(st.Bays) == 0 {
		return false
	}
	c.editor = &rackEditor{rack: rack, state: st, typing: true, plates: map[string]*image.RGBA{}, pics: map[string]*image.RGBA{}}
	c.drag = dragState{}
	return true
}

func (c *Canvas) editorClose() {
	c.editor = nil
	c.overlayGone()
}

// editorAct does what to key, as the button that says so.
func (c *Canvas) editorAct(what, key, to string) {
	e := c.editor
	switch what {
	case editorDone:
		c.editorClose()
		return
	case rackedit.Save:
		if key = strings.TrimSpace(string(e.name)); key == "" {
			return
		}
		e.name = nil
	}
	c.editorTake(e.rack.RackEdit(what, key, to))
}

// editorTake is how the rack stands now.
func (c *Canvas) editorTake(st rackedit.State) {
	e := c.editor
	for _, b := range st.Bays {
		if was, ok := e.state.Bay(b.Key); !ok || !slices.Equal(was.Modules, b.Modules) {
			delete(e.plates, b.Key)
			delete(e.pics, b.Key)
		}
	}
	e.state, e.stale = st, true
}

// editorTakes reports whether the editor has a pointer event, and not what is under it.
func (c *Canvas) editorTakes(ev glterm.MouseEvent) bool {
	e := c.editor
	if e == nil {
		return false
	}
	if e.hand != editorHandNone || c.pointerAt.In(e.area) && len(c.held) == 0 {
		return true
	}
	e.stale = e.stale || e.pointer.In(e.area) || e.typing && ev.Action == glterm.Press
	e.pointer = c.pointerAt
	if ev.Action == glterm.Press && ev.Button != glterm.WheelUp && ev.Button != glterm.WheelDown {
		e.typing = false
	}
	return false
}

// editorPointer is the pointer on the editor.
func (c *Canvas) editorPointer(ev glterm.MouseEvent) {
	e := c.editor
	p := image.Pt(int(ev.X), int(ev.Y))
	e.pointer, e.stale = p, true
	switch {
	case ev.Button == glterm.WheelUp || ev.Button == glterm.WheelDown:
		e.scroll += wheelDistance(ev, c.baseScale)
	case ev.Action == glterm.Press:
		c.touched = true
		c.held[int(ev.Button)] = true
		if ev.Button == glterm.ButtonLeft {
			c.editorPress(p)
		}
	case ev.Action == glterm.Move:
		c.editorMove(p)
	case ev.Action == glterm.Release:
		delete(c.held, int(ev.Button))
		if ev.Button == glterm.ButtonLeft {
			c.editorLift(p)
		}
	}
}

// wheelDistance is how far a turn of the wheel scrolls, down.
func wheelDistance(ev glterm.MouseEvent, scale float64) int {
	d := float64(ev.Scroll)
	if d == 0 {
		d = wheelNotch * scale
		if ev.Button == glterm.WheelUp {
			d = -d
		}
	}
	return int(math.Round(d))
}

func (c *Canvas) editorPress(p image.Point) {
	e := c.editor
	e.pressAt, e.scrollAt, e.areaAt = p, e.scroll, e.area
	e.typing = p.In(e.field)
	grip := int(editorGrip * e.scale)
	i := e.tileAt(p)
	switch {
	case e.buttonAt(p) >= 0:
		e.hand, e.button = editorHandButton, e.buttonAt(p)
	case p.X >= e.area.Max.X-grip && p.Y >= e.area.Max.Y-grip:
		e.hand = editorHandSize
	case p.Y < e.area.Min.Y+int(editorHead*e.scale):
		e.hand = editorHandMove
	case i >= 0 && (!c.finger || p.In(e.tiles[i].caption)):
		e.hand, e.pressed = editorHandBay, e.tiles[i].bay.Key
	default:
		e.hand = editorHandPan
	}
}

func (c *Canvas) editorMove(p image.Point) {
	e := c.editor
	d := p.Sub(e.pressAt)
	switch e.hand {
	case editorHandPan:
		e.scroll = e.scrollAt - d.Y
	case editorHandBay:
		e.dragging = e.dragging || math.Hypot(float64(d.X), float64(d.Y)) >= editorDragFrom*c.baseScale
	case editorHandMove:
		c.editorPlaceAt(e.areaAt.Add(d))
	case editorHandSize:
		r := e.areaAt
		r.Max = r.Max.Add(d)
		c.editorPlaceAt(r)
	}
}

func (c *Canvas) editorLift(p image.Point) {
	e := c.editor
	hand, key, dragged := e.hand, e.pressed, e.dragging
	e.hand, e.pressed, e.dragging = editorHandNone, "", false
	switch {
	case hand == editorHandButton && e.buttonAt(p) == e.button:
		b := e.buttons[e.button]
		c.editorAct(b.what, b.key, "")
	case hand == editorHandBay && dragged:
		c.editorDrop(key, p)
	case hand == editorHandBay:
		c.editorShow(key)
	}
}

// editorShow has the rack behind show the bay key.
func (c *Canvas) editorShow(key string) {
	if y, h, ok := c.editor.rack.RackBayPlace(key); ok && !c.phone.on {
		at := c.pageToDevice(0, y, 1, h)
		c.offset[1] += float64((at.Min.Y+at.Max.Y)/2 - (c.rack.Min.Y+c.rack.Max.Y)/2)
	}
}

// editorPlaceAt puts the editor at r, no smaller than can be used and with its title in
// the window.
func (c *Canvas) editorPlaceAt(r image.Rectangle) {
	e, in := c.editor, c.Image.Rect
	px := func(v float64) int { return int(v * c.baseScale) }
	w := min(max(r.Dx(), px(editorWide)), in.Dx())
	h := min(max(r.Dy(), px(editorHigh)), in.Dy())
	at := image.Pt(min(max(r.Min.X, px(60)-w), in.Max.X-px(60)), min(max(r.Min.Y, 0), in.Max.Y-px(editorHead)))
	if r = (image.Rectangle{Min: at, Max: at.Add(image.Pt(w, h))}); r != e.area {
		if !e.area.Empty() {
			c.overlayGone()
		}
		e.area, e.stale = r, true
	}
}

// editorPlaceFirst puts it where it opens: at the right, as wide as shows the whole rack
// if that can be read.
func (c *Canvas) editorPlaceFirst() {
	e, in, bs := c.editor, c.Image.Rect, c.baseScale
	unitW, unitH := e.baySize()
	n := float64(max(1, len(e.state.Shown())))
	high := float64(in.Dy())*0.96/bs - editorHead - editorBar - 2*editorPad
	rack := min(max(unitW*(high/n-1)/unitH, editorRack), editorRackMost)
	w := rack + editorNames + 2*editorPad
	h := editorHead + editorBar + 2*editorPad + n*(rack*unitH/unitW+1) + 2
	if len(e.state.Gone()) > 0 {
		h += editorAwayHead + float64(len(e.state.Gone()))*(rack*unitH/unitW+6)
	}
	h = min(h, float64(in.Dy())*0.96/bs)
	size := image.Pt(int(w*bs), int(h*bs))
	room := in.Dx() - size.X
	x := room - min(int(24*bs), room/2)
	c.editorPlaceAt(image.Rectangle{Min: image.Pt(x, (in.Dy()-size.Y)/2), Max: image.Pt(x+size.X, (in.Dy()-size.Y)/2+size.Y)})
}

// editorDrop lets the bay key go at p.
func (c *Canvas) editorDrop(key string, p image.Point) {
	e := c.editor
	away, before, _, ok := e.dropAt(key, p)
	if !ok {
		return
	}
	if away {
		c.editorAct(rackedit.Away, key, "")
		return
	}
	was, _ := e.state.Bay(key)
	if before != key {
		c.editorAct(rackedit.Put, key, before)
	}
	if was.Away {
		c.editorAct(rackedit.Back, key, "")
	}
}

// dropAt is where the bay key let go at p goes: away, or before another one ("" for the
// last place), and where the mark for that is.
func (e *rackEditor) dropAt(key string, p image.Point) (away bool, before string, mark image.Rectangle, ok bool) {
	if !e.shelf.Empty() && p.Y >= e.shelf.Min.Y {
		return true, "", e.shelf, true
	}
	thick := max(1, int(2*e.scale))
	line := func(r image.Rectangle, y int) image.Rectangle { return image.Rect(r.Min.X, y-thick, r.Max.X, y+thick) }
	for _, b := range e.state.Shown() {
		t := e.tileOf(b.Key)
		if b.Key == key || t == nil {
			continue
		}
		if p.Y < (t.pic.Min.Y+t.pic.Max.Y)/2 {
			return false, b.Key, line(t.pic, t.pic.Min.Y), true
		}
		mark, ok = line(t.pic, t.pic.Max.Y), true
	}
	return false, "", mark, ok
}

func (e *rackEditor) tileOf(key string) *editorTile {
	for i := range e.tiles {
		if e.tiles[i].bay.Key == key {
			return &e.tiles[i]
		}
	}
	return nil
}

func (e *rackEditor) tileAt(p image.Point) int {
	if !p.In(e.view) {
		return -1
	}
	return slices.IndexFunc(e.tiles, func(t editorTile) bool { return p.In(t.rect) })
}

func (e *rackEditor) buttonAt(p image.Point) int {
	return slices.IndexFunc(e.buttons, func(b editorButtonAt) bool { return p.In(b.rect) && b.fixed != p.In(e.view) })
}

// editorKey is a key while the name of a setup is typed, which Enter keeps the rack under.
func (c *Canvas) editorKey(k glterm.KeyEvent) {
	e := c.editor
	e.stale = true
	page := int(float64(e.view.Dy()) * 0.8)
	switch k.Key {
	case glterm.KeyEscape:
		c.editorClose()
	case glterm.KeyEnter:
		c.editorAct(rackedit.Save, "", "")
	case glterm.KeyBackspace:
		e.name = e.name[:max(0, len(e.name)-1)]
	case glterm.KeyPageUp:
		e.scroll -= page
	case glterm.KeyPageDown:
		e.scroll += page
	case glterm.KeyNone:
		if k.Mods&(glterm.Ctrl|glterm.Alt|glterm.Meta) == 0 && k.Rune >= ' ' && len(e.name) < editorNameMost {
			e.name = append(e.name, k.Rune)
		}
	}
}

// editorDraw brings the editor's picture up to date.
func (c *Canvas) editorDraw() {
	e := c.editor
	if e.area.Empty() || e.scale != c.baseScale {
		e.scale = c.baseScale
		c.editorPlaceFirst()
	} else {
		c.editorPlaceAt(e.area) // the window may be smaller now
	}
	if c.editorPlatePaint() {
		e.stale = true
	}
	if c.editor == nil {
		return
	}
	if e.dragging { // at an end of the bays they move on
		switch y := e.pointer.Y; {
		case y < e.view.Min.Y+int(editorEdge*e.scale):
			e.scroll, e.stale = e.scroll-int(8*e.scale), true
		case y > e.view.Max.Y-int(editorEdge*e.scale):
			e.scroll, e.stale = e.scroll+int(8*e.scale), true
		}
	}
	c.overlayPaint(&e.overlay, c.editorPaint)
}

// editorWaits reports whether a bay is still to be painted, or is carried at an end.
func (c *Canvas) editorWaits() bool {
	e := c.editor
	return e != nil && (e.sheet == nil || len(e.plates) < len(e.state.Bays) || e.dragging)
}

// editorPlatePaint paints the next bay that has no picture, one to a frame, so that the
// editor is up at once.
func (c *Canvas) editorPlatePaint() bool {
	e := c.editor
	if e.sheet == nil {
		sheet, err := SheetNew(e.rack.RackEditPicture())
		if err != nil {
			c.errText = err.Error()
			c.editorClose()
			return false
		}
		e.sheet, e.sheetScale = sheet, 0.5*max(1, math.Round(c.baseScale))
		sheet.ScaleSet(e.sheetScale)
		return true // and the bays from the next frame on
	}
	for i := range e.state.Bays {
		b := &e.state.Bays[i]
		if _, done := e.plates[b.Key]; done {
			continue
		}
		e.plates[b.Key] = e.platePaint(b)
		return true
	}
	return false
}

// platePaint is the bay b with its modules side by side, as the rack has them.
func (e *rackEditor) platePaint(b *rackedit.Bay) *image.RGBA {
	w, h := e.baySize()
	out := image.NewRGBA(image.Rect(0, 0, int(math.Ceil(w*e.sheetScale)), int(math.Ceil(h*e.sheetScale))))
	fill(out, out.Rect, colorPlate)
	x := 0
	for _, at := range b.Plates {
		from := e.sheet.canvas.pageToDevice(at[0], at[1], at[2], at[3])
		img := e.sheet.Paint(from)
		for y := img.Rect.Min.Y; y < img.Rect.Max.Y && y-img.Rect.Min.Y < out.Rect.Dy(); y++ {
			for sx := img.Rect.Min.X; sx < img.Rect.Max.X; sx++ {
				dx := x + sx - img.Rect.Min.X
				if dx >= out.Rect.Dx() {
					break
				}
				p := img.RGBAAt(sx, y)
				p.A = 255 // a screen is a hole in the sheet, and dark here
				out.SetRGBA(dx, y-img.Rect.Min.Y, p)
			}
		}
		x += from.Dx() + 1
	}
	return out
}

// baySize is how big a bay is in the panel's picture: as wide as the widest.
func (e *rackEditor) baySize() (w, h float64) {
	for _, b := range e.state.Bays {
		wide := 0.0
		for _, at := range b.Plates {
			wide, h = wide+at[2]+2, max(h, at[3])
		}
		w = max(w, wide)
	}
	return max(w, 1), max(h, 1)
}

// editorPlace gives the bays the width that the window has for them, one under another as
// on the rack.
func (c *Canvas) editorPlace() {
	e, bs := c.editor, c.baseScale
	px := func(v float64) int { return int(math.Round(v * bs)) }
	unitW, unitH := e.baySize()
	wide := max(px(60), e.view.Dx()-px(editorNames+2*editorPad))
	high := int(math.Round(float64(wide) * unitH / unitW))
	shown, gone := e.state.Shown(), e.state.Gone()
	e.total = len(shown)*(high+px(1)) + 2*px(editorPad)
	if len(gone) > 0 {
		e.total += px(editorAwayHead) + len(gone)*(high+px(6))
	}
	e.scroll = max(0, min(e.scroll, e.total-e.view.Dy()))
	y := e.view.Min.Y + px(editorPad) - e.scroll
	e.tiles = e.tiles[:0]
	put := func(b rackedit.Bay) {
		t := editorTile{bay: b, rect: image.Rect(e.view.Min.X+px(editorPad), y, e.view.Max.X-px(editorPad), y+high)}
		t.pic, t.caption = t.rect, t.rect
		t.pic.Max.X = t.pic.Min.X + wide
		t.caption.Min.X = t.pic.Max.X + px(8)
		e.tiles = append(e.tiles, t)
	}
	for _, b := range shown {
		put(b)
		y += high + px(1)
	}
	e.shelf = image.Rectangle{}
	if len(gone) > 0 {
		e.shelf = image.Rect(e.view.Min.X, y+px(editorPad/2), e.view.Max.X, max(e.view.Max.Y, e.view.Min.Y+e.total-e.scroll))
		y += px(editorAwayHead) + px(editorPad/2)
		for _, b := range gone {
			put(b)
			y += high + px(6)
		}
	}
}

// editorTops are the buttons over the bays: what ends it, the setups, and the name to
// type. They take as many rows as they need, and the bays the rest.
func (c *Canvas) editorTops() {
	e, bs := c.editor, c.baseScale
	px := func(v float64) int { return int(math.Round(v * bs)) }
	face := c.faces.faceOf("chakra", editorText*bs, true)
	e.buttons = e.buttons[:0]
	left, right, high := e.area.Min.X+px(editorPad), e.area.Max.X-px(editorPad), px(editorButton)
	add := func(x, y, wide int, b editorButtonAt) {
		b.rect, b.fixed = image.Rect(x, y, x+wide, y+high), true
		e.buttons = append(e.buttons, b)
	}
	x, y := right, e.area.Min.Y+(px(editorHead)-high)/2
	for _, b := range []editorButtonAt{
		{text: "DONE", what: editorDone, main: true, tip: "Close this window (Escape)"},
		{text: "UNDO", what: rackedit.Undo, tip: "The rack as it was when this window was opened"},
	} {
		wide := face.width(b.text) + px(20)
		add(x-wide, y, wide, b)
		x -= wide + px(8)
	}
	x, y = left, e.area.Min.Y+px(editorHead+(editorBar-editorButton)/2)
	room := func(wide int) {
		if x > left && x+wide > right {
			x, y = left, y+high+px(6)
		}
	}
	setup := func(b editorButtonAt, more int) {
		wide := min(face.width(b.text)+px(20), right-left-more)
		room(wide + more)
		add(x, y, wide, b)
		x += wide
	}
	setup(editorButtonAt{text: "STANDARD", what: rackedit.Standard, on: e.state.Standard, tip: "Every bay, in the order the rack is made in"}, 0)
	x += px(6)
	for _, s := range e.state.Setups {
		setup(editorButtonAt{text: s, what: rackedit.Load, key: s, on: s == e.state.Name && !e.state.Standard, tip: "Stand the rack as “" + s + "”"}, px(22))
		add(x, y, px(22), editorButtonAt{text: "×", what: rackedit.Forget, key: s, tip: "Forget the setup “" + s + "”"})
		x += px(28)
	}
	save := face.width("SAVE") + px(20)
	room(px(editorNameWide) + px(6) + save)
	e.field = image.Rect(x, y, right-save-px(6), y+high)
	add(right-save, y, save, editorButtonAt{text: "SAVE", what: rackedit.Save, tip: "Keep the rack as it stands under this name"})
	e.view = e.area.Inset(max(1, int(bs)))
	e.view.Min.Y = y + high + px((editorBar-editorButton)/2)
}

// editorBayButtons are those beside each bay.
func (c *Canvas) editorBayButtons() {
	e := c.editor
	px := func(v float64) int { return int(math.Round(v * c.baseScale)) }
	size := px(editorSmall)
	if c.finger {
		size = px(editorSmall + 8)
	}
	for i := range e.tiles {
		t := &e.tiles[i]
		x := t.caption.Max.X
		add := func(text, what, key, tip string) {
			x -= size
			e.buttons = append(e.buttons, editorButtonAt{rect: image.Rect(x, t.caption.Min.Y+px(2), x+size, t.caption.Min.Y+px(2)+size),
				text: text, what: what, key: key, tip: tip})
			x -= px(4)
		}
		if t.bay.Away {
			add("+", rackedit.Back, t.bay.Key, "Put this bay on the rack")
			continue
		}
		add("×", rackedit.Away, t.bay.Key, "Put this bay away. It goes on working")
		if t.bay.Copy != "" {
			add(editorCopy, rackedit.Back, t.bay.Copy, "Another bay with these knobs, which stays on one layer")
		}
	}
}

// editorPaint paints the editor into its picture.
func (c *Canvas) editorPaint() {
	e, bs := c.editor, c.baseScale
	px := func(v float64) int { return int(math.Round(v * bs)) }
	c.editorTops()
	c.editorPlace()
	c.editorBayButtons()
	line := max(1, int(bs))
	small := c.faces.faceOf("chakra", editorText*bs, true)
	plain := c.faces.faceOf("chakra", (editorText-1)*bs, false)
	fill(c.Image, e.area, colorEditorGround)
	if !e.shelf.Empty() {
		fill(c.Image, image.Rect(e.shelf.Min.X, e.shelf.Min.Y, e.shelf.Max.X, e.shelf.Min.Y+line).Intersect(e.view), colorEditorLine)
		small.drawSpaced(c.Image, e.shelf.Min.Add(image.Pt(px(editorPad), px(9))), colorEditorFaint, "NOT ON THE RACK", e.view, 1.5*bs)
	}
	held := e.tileOf(e.pressed)
	for i := range e.tiles {
		if t := &e.tiles[i]; !e.dragging || t != held {
			c.editorTilePaint(t, image.Point{}, small, plain)
		}
	}
	if e.dragging && held != nil {
		away, _, mark, ok := e.dropAt(e.pressed, e.pointer)
		if ok && away {
			blend(c.Image, e.shelf.Intersect(e.view), color.RGBA{R: 0xff, G: 0xb4, A: 36})
		}
		c.editorTilePaint(held, e.pointer.Sub(e.pressAt).Add(image.Pt(0, e.scroll-e.scrollAt)), small, plain)
		if ok && !away {
			fill(c.Image, mark.Intersect(e.view), colorEditorMark)
		}
	}
	top := e.area
	top.Max.Y = e.view.Min.Y
	fill(c.Image, top, colorEditorGround)
	fill(c.Image, image.Rect(top.Min.X, top.Max.Y-line, top.Max.X, top.Max.Y), colorEditorLine)
	head := top
	head.Max.Y = head.Min.Y + px(editorHead)
	fill(c.Image, head, colorEditorHead)
	title := c.faces.faceOf("chakra", 15*bs, true)
	title.drawSpaced(c.Image, image.Pt(head.Min.X+px(editorPad), head.Min.Y+(head.Dy()-title.height())/2), colorTitle, "RACK", head, 2*bs)
	for i := range e.buttons {
		if b := &e.buttons[i]; b.fixed {
			c.editorButtonPaint(b, top, small)
		}
	}
	c.editorFieldPaint(top, plain)
	if e.total > e.view.Dy() {
		pos, length := barOf(e.scroll, e.view.Dy(), e.total, e.view.Dy())
		fill(c.Image, image.Rect(e.view.Max.X-px(5), e.view.Min.Y+pos, e.view.Max.X, e.view.Min.Y+pos+length), colorEditorLine)
	}
	for i := range 3 { // the corner that sizes it
		for d := range px(float64(4 + 3*i)) {
			at := image.Pt(e.area.Max.X-px(float64(6+3*i))+d, e.area.Max.Y-px(2)-d)
			fill(c.Image, image.Rectangle{Min: at, Max: at.Add(image.Pt(line, line))}, colorEditorFaint)
		}
	}
	frame(c.Image, e.area, line, colorEditorFrame, e.area)
}

// editorTilePaint paints a bay, moved by as much as a hand carries it.
func (c *Canvas) editorTilePaint(t *editorTile, by image.Point, bold, plain *textFace) {
	e, bs := c.editor, c.baseScale
	pic, caption, clip := t.pic.Add(by), t.caption.Add(by), e.view
	if !t.rect.Add(by).Overlaps(clip) {
		return
	}
	first := caption.Max.X
	for i := range e.buttons {
		if b := e.buttons[i]; !b.fixed && b.rect.In(t.caption) {
			b.rect = b.rect.Add(by)
			first = min(first, b.rect.Min.X)
			c.editorButtonPaint(&b, clip, bold)
		}
	}
	x, y := caption.Min.X, caption.Min.Y+int(4*bs)
	word := func(text string, ink color.RGBA) {
		bold.draw(c.Image, image.Pt(x, y), ink, text, image.Rect(caption.Min.X, caption.Min.Y, first-int(4*bs), caption.Max.Y).Intersect(clip))
		x += bold.width(text) + int(5*bs)
	}
	if !t.bay.Away {
		word(strconv.Itoa(t.bay.Number), colorEditorMark)
	}
	word(t.bay.Title, colorEditorInk)
	plain.draw(c.Image, image.Pt(caption.Min.X, y+int(17*bs)), colorEditorFaint, strings.Join(t.bay.Modules, " · "), caption.Intersect(clip))
	if img := e.picOf(t); img != nil {
		for py := range img.Rect.Dy() {
			row := image.Rect(pic.Min.X, pic.Min.Y+py, pic.Min.X+img.Rect.Dx(), pic.Min.Y+py+1).Intersect(clip)
			if !row.Empty() {
				copy(c.Image.Pix[c.Image.PixOffset(row.Min.X, row.Min.Y):c.Image.PixOffset(row.Max.X, row.Min.Y)], img.Pix[img.PixOffset(row.Min.X-pic.Min.X, py):])
			}
		}
	} else {
		fill(c.Image, pic.Intersect(clip), colorPlate)
	}
	if t.bay.Away {
		blend(c.Image, pic.Intersect(clip), colorEditorGone)
	}
	if e.pressed == t.bay.Key || e.pressed == "" && e.pointer.In(t.rect) {
		frame(c.Image, pic, max(1, int(bs)), colorEditorMark, clip)
	}
}

// picOf is the tile's picture at its size, once it is painted.
func (e *rackEditor) picOf(t *editorTile) *image.RGBA {
	from := e.plates[t.bay.Key]
	if from == nil {
		return nil
	}
	if img := e.pics[t.bay.Key]; img != nil && img.Rect.Size() == t.pic.Size() {
		return img
	}
	img := image.NewRGBA(image.Rectangle{Max: t.pic.Size()})
	scaleMean(img, from)
	e.pics[t.bay.Key] = img
	return img
}

// scaleMean is src at the size of dst, each pixel the mean of those it covers.
func scaleMean(dst, src *image.RGBA) {
	dw, dh, sw, sh := dst.Rect.Dx(), dst.Rect.Dy(), src.Rect.Dx(), src.Rect.Dy()
	for y := range dh {
		y0 := y * sh / dh
		y1 := max(y0+1, (y+1)*sh/dh)
		for x := range dw {
			x0 := x * sw / dw
			x1 := max(x0+1, (x+1)*sw/dw)
			var sum [3]int
			for sy := y0; sy < y1; sy++ {
				row := src.Pix[sy*src.Stride+x0*4 : sy*src.Stride+x1*4]
				for i := 0; i < len(row); i += 4 {
					sum[0], sum[1], sum[2] = sum[0]+int(row[i]), sum[1]+int(row[i+1]), sum[2]+int(row[i+2])
				}
			}
			n := (y1 - y0) * (x1 - x0)
			p := dst.Pix[y*dst.Stride+x*4:]
			p[0], p[1], p[2], p[3] = uint8(sum[0]/n), uint8(sum[1]/n), uint8(sum[2]/n), 255 //nolint:gosec // means of bytes
		}
	}
}

func (c *Canvas) editorButtonPaint(b *editorButtonAt, clip image.Rectangle, face *textFace) {
	e := c.editor
	ground, edge, ink := colorEditorButton, colorEditorLine, colorEditorInk
	if b.main {
		ground = colorEditorMain
	}
	if e.pointer.In(b.rect) && !e.dragging {
		ground, ink = colorEditorHover, colorTitle
	}
	if b.on {
		edge, ink = colorEditorMark, colorEditorMark
	}
	r := b.rect.Intersect(clip)
	fill(c.Image, r, ground)
	frame(c.Image, b.rect, max(1, int(c.baseScale)), edge, clip)
	if b.text == editorCopy {
		s := int(7 * c.baseScale)
		for i := range 2 {
			at := b.rect.Min.Add(image.Pt((b.rect.Dx()-s)/2+(2*i-1)*s/4, (b.rect.Dy()-s)/2+(2*i-1)*s/4))
			sheet := image.Rectangle{Min: at, Max: at.Add(image.Pt(s, s))}
			fill(c.Image, sheet.Intersect(r), ground)
			frame(c.Image, sheet, max(1, int(c.baseScale)), ink, r)
		}
		return
	}
	at := image.Pt(b.rect.Min.X+(b.rect.Dx()-face.width(b.text))/2, b.rect.Min.Y+(b.rect.Dy()-face.height())/2)
	face.draw(c.Image, at, ink, b.text, r)
}

func (c *Canvas) editorFieldPaint(clip image.Rectangle, face *textFace) {
	e, bs := c.editor, c.baseScale
	edge, ink, text := colorEditorLine, colorEditorInk, string(e.name)
	if e.typing {
		edge = colorEditorMark
	}
	fill(c.Image, e.field, colorEditorField)
	frame(c.Image, e.field, max(1, int(bs)), edge, clip)
	in := e.field.Inset(int(7 * bs))
	in.Min.Y, in.Max.Y = e.field.Min.Y, e.field.Max.Y
	at := image.Pt(in.Min.X, e.field.Min.Y+(e.field.Dy()-face.height())/2)
	if text == "" && !e.typing {
		face.draw(c.Image, at, colorEditorFaint, "name this setup", in)
		return
	}
	at.X -= max(0, face.width(text)-in.Dx()+int(2*bs))
	face.draw(c.Image, at, ink, text, in)
	x := at.X + face.width(text) + max(1, int(bs))
	if !e.typing {
		return
	}
	fill(c.Image, image.Rect(x, in.Min.Y+int(6*bs), x+max(1, int(bs)), in.Max.Y-int(6*bs)).Intersect(clip), colorEditorMark)
}

// editorTip is the tooltip of what the pointer is over in the editor.
func (c *Canvas) editorTip() Tip {
	e := c.editor
	if i := e.buttonAt(c.pointerAt); i >= 0 && e.hand == editorHandNone {
		return Tip{Text: e.buttons[i].tip, At: c.pointerAt}
	}
	return Tip{}
}
