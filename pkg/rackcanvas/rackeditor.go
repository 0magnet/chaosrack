package rackcanvas

import (
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/0magnet/progterm/glterm"

	"github.com/0magnet/chaosrack/pkg/controlhand"
	"github.com/0magnet/chaosrack/pkg/rackedit"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// The rack editor of the window: the right button on the rack, or a finger that rests on
// bare panel, opens a menu, and that the view of all the bays at once, to put them in
// order, put some away and keep the setup by a name. The page's is pkg/attractor
// rackeditor.js, and this looks and works as it does.

// RackEdited is a rack whose bays can be put otherwise. *rackhost.Rack is one.
type RackEdited interface {
	// RackEdit does what (rackedit) to the bay or setup key, and says how the rack stands.
	RackEdit(what, key, to string) rackedit.State
	// RackEditPicture is the panel with every module on it, where the plates say.
	RackEditPicture() *rackpic.Picture
	// RackBayAt is the bay at x, y of the panel's picture, or "".
	RackBayAt(x, y float64) string
}

// The view's measures, in screen pixels, the page's.
const (
	editorBar      = 46
	editorGap      = 14
	editorCaption  = 24
	editorLeast    = 0.14 // of a bay's size: smaller than this they scroll
	editorAway     = 0.16
	editorAwayHead = 30
	editorButton   = 28
	editorText     = 12
	editorNameWide = 170
	editorNameMost = 32
	editorDragFrom = 5
	editorMenuRow  = 30
	editorMenuWide = 190
	// editorHold is how long a finger rests on bare panel for the menu.
	editorHold = 600 * time.Millisecond
)

// The view's colors, the page's (rackeditor.js CSS).
var (
	colorEditorGround = color.RGBA{R: 0x12, G: 0x17, B: 0x1c, A: 255}
	colorEditorBar    = color.RGBA{R: 0x12, G: 0x16, B: 0x19, A: 255}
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

// editorDone closes the view.
const editorDone = "done"

// editorButtonAt is something to press in the view: a button, or a bay's ✕ or ＋.
type editorButtonAt struct {
	rect      image.Rectangle
	text      string
	what, key string
	on, main  bool
	fixed     bool // in the bar, which does not scroll
}

// editorTile is a bay in the view.
type editorTile struct {
	bay      rackedit.Bay
	rect     image.Rectangle // its caption and its picture
	pic      image.Rectangle
	caption  image.Rectangle
	pressing image.Rectangle // of its ✕ or ＋
}

// rackEditor is the view while it is open, or the menu before it.
type rackEditor struct {
	rack  RackEdited
	state rackedit.State
	menu  bool
	at    image.Point // where the menu was asked for
	bay   string      // and over which bay

	area    image.Rectangle // what it covers, in Image
	scale   float64
	img     *image.RGBA // area as last painted
	stale   bool
	buttons []editorButtonAt
	tiles   []editorTile
	shelf   image.Rectangle // where a bay let go is put away
	field   image.Rectangle
	scroll  int
	total   int // how high the bays are
	name    []rune

	sheet      *Sheet
	sheetScale float64
	plates     map[string]*image.RGBA // each bay as it was painted, at sheetScale
	pics       map[string]*image.RGBA // and at the size of its tile

	pointer  image.Point
	pressed  string // the bay held
	pressAt  image.Point
	scrollAt int
	panning  bool
	dragging bool
}

// rackEdited is the rack, if its bays can be put otherwise.
func (c *Canvas) rackEdited() (RackEdited, bool) {
	e, ok := c.surf.Rack().(RackEdited)
	return e, ok && c.pageOn()
}

// editorMenu opens the menu at x, y of the image, and reports whether there is one.
func (c *Canvas) editorMenu(x, y float64) bool {
	rack, ok := c.rackEdited()
	if !ok {
		return false
	}
	st := rack.RackEdit(rackedit.Look, "", "")
	if len(st.Bays) == 0 {
		return false
	}
	e := &rackEditor{rack: rack, state: st, menu: true, at: image.Pt(int(x), int(y)), stale: true}
	if !c.phone.on {
		e.bay = rack.RackBayAt(c.deviceToPage(x, y))
	}
	c.editor = e
	c.drag = dragState{}
	return true
}

// RackEditorOpen opens the view, and reports whether this rack has one.
func (c *Canvas) RackEditorOpen() bool {
	rack, ok := c.rackEdited()
	if !ok {
		return false
	}
	st := rack.RackEdit(rackedit.Open, "", "")
	if len(st.Bays) == 0 {
		return false
	}
	c.editor = &rackEditor{rack: rack, state: st, stale: true, plates: map[string]*image.RGBA{}, pics: map[string]*image.RGBA{}}
	c.drag = dragState{}
	return true
}

func (c *Canvas) editorClose() {
	c.editor = nil
	c.drawnView = viewKey{} // the panel shows there again
}

// editorAct does what to key, as the button that says so.
func (c *Canvas) editorAct(what, key, to string) {
	e := c.editor
	menu := e.menu
	if menu {
		c.editorClose()
	}
	switch what {
	case rackedit.Open:
		c.RackEditorOpen()
		return
	case editorDone:
		c.editorClose()
		return
	case rackedit.Save:
		if key = strings.TrimSpace(string(e.name)); key == "" {
			return
		}
		e.name = nil
	}
	st := e.rack.RackEdit(what, key, to)
	if menu {
		return
	}
	for _, b := range st.Bays {
		if was, ok := e.state.Bay(b.Key); !ok || strings.Join(was.Modules, "|") != strings.Join(b.Modules, "|") {
			delete(e.plates, b.Key)
			delete(e.pics, b.Key)
		}
	}
	e.state, e.stale = st, true
}

// editorPointer is the pointer while the menu or the view is open.
func (c *Canvas) editorPointer(ev glterm.MouseEvent) {
	e := c.editor
	p := image.Pt(int(ev.X), int(ev.Y))
	e.pointer, e.stale = p, true
	switch {
	case ev.Button == glterm.WheelUp || ev.Button == glterm.WheelDown:
		d := float64(ev.Scroll)
		if d == 0 {
			d = wheelNotch * c.baseScale
			if ev.Button == glterm.WheelUp {
				d = -d
			}
		}
		e.scroll += int(math.Round(d))
	case ev.Action == glterm.Press:
		c.held[int(ev.Button)] = true
		if e.menu && !p.In(e.area) {
			c.editorClose()
			return
		}
		if ev.Button != glterm.ButtonLeft || e.buttonAt(p) >= 0 {
			return
		}
		e.pressAt, e.scrollAt = p, e.scroll
		if i := e.tileAt(p); i >= 0 && (!c.finger || p.In(e.tiles[i].caption)) {
			e.pressed = e.tiles[i].bay.Key
		} else {
			e.panning = !e.menu
		}
	case ev.Action == glterm.Move:
		d := p.Sub(e.pressAt)
		switch {
		case e.panning:
			e.scroll = e.scrollAt - d.Y
		case e.pressed != "" && !e.dragging:
			e.dragging = math.Hypot(float64(d.X), float64(d.Y)) >= editorDragFrom*c.baseScale
		}
	case ev.Action == glterm.Release:
		delete(c.held, int(ev.Button))
		if ev.Button != glterm.ButtonLeft {
			return
		}
		key, dragged, panned := e.pressed, e.dragging, e.panning
		e.pressed, e.dragging, e.panning = "", false, false
		if dragged {
			c.editorDrop(key, p)
			return
		}
		if i := e.buttonAt(p); i >= 0 && key == "" && !panned {
			c.editorAct(e.buttons[i].what, e.buttons[i].key, "")
		}
	}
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
	shown := e.state.Shown()
	least := math.Inf(1)
	for i, b := range shown {
		t := e.tileOf(b.Key)
		if b.Key == key || t == nil {
			continue
		}
		dx := p.X - min(max(p.X, t.rect.Min.X), t.rect.Max.X)
		dy := p.Y - min(max(p.Y, t.rect.Min.Y), t.rect.Max.Y)
		d := math.Hypot(float64(dx), float64(dy))
		if d >= least {
			continue
		}
		least, ok, before = d, true, b.Key
		half := int(editorGap * e.scale / 2)
		y := t.rect.Min.Y - half
		if p.Y > (t.rect.Min.Y+t.rect.Max.Y)/2 {
			y, before = t.rect.Max.Y+half, ""
			if i+1 < len(shown) {
				before = shown[i+1].Key
			}
		}
		thick := max(1, int(2*e.scale))
		mark = image.Rect(t.rect.Min.X, y-thick, t.rect.Max.X, y+thick)
	}
	return false, before, mark, ok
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
	if p.Y < e.area.Min.Y+int(editorBar*e.scale) {
		return -1
	}
	for i := range e.tiles {
		if p.In(e.tiles[i].rect) {
			return i
		}
	}
	return -1
}

func (e *rackEditor) buttonAt(p image.Point) int {
	barred := p.Y < e.area.Min.Y+int(editorBar*e.scale)
	for i := range e.buttons {
		if b := &e.buttons[i]; p.In(b.rect) && (e.menu || b.fixed == barred) {
			return i
		}
	}
	return -1
}

// editorKey is a key while the menu or the view is open: what is typed is the name of the
// setup, which Enter saves.
func (c *Canvas) editorKey(k glterm.KeyEvent) {
	e := c.editor
	e.stale = true
	page := int(float64(e.area.Dy()) * 0.8)
	switch k.Key {
	case glterm.KeyEscape:
		c.editorClose()
	case glterm.KeyEnter:
		if !e.menu {
			c.editorAct(rackedit.Save, "", "")
		}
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

// editorHoldRun opens the menu under a finger that has rested on bare panel.
func (c *Canvas) editorHoldRun(now time.Time) {
	if c.editorHolds() && now.Sub(c.drag.pressed) >= editorHold {
		at := c.drag.start
		if !c.editorMenu(at[0], at[1]) {
			c.drag.pressed = time.Time{}
		}
	}
}

// editorHolds reports whether a finger rests where that may open the menu.
func (c *Canvas) editorHolds() bool {
	return c.editor == nil && c.finger && c.drag.active && c.drag.pan && !c.drag.moved && !c.drag.pressed.IsZero()
}

// editorDraw draws the menu or the view over what was drawn, of which changed was new.
func (c *Canvas) editorDraw(changed []image.Rectangle) []image.Rectangle {
	e := c.editor
	if e == nil {
		return changed
	}
	over := c.panelCover
	if over.Empty() {
		over = c.Image.Rect
	}
	if e.menu {
		over = c.editorMenuPlace(over)
	}
	if e.img == nil || e.area != over || e.scale != c.baseScale {
		if !e.area.Empty() && e.area != over {
			c.drawnView = viewKey{}
		}
		e.area, e.scale, e.stale = over, c.baseScale, true
		e.img = image.NewRGBA(over)
	}
	painted := c.editorPlatePaint()
	if e.stale || painted {
		e.stale = false
		img := c.Image
		c.Image = e.img
		if e.menu {
			c.editorMenuPaint()
		} else {
			c.editorPaint()
		}
		c.Image = img
		changed = append(changed, e.area)
	}
	for _, r := range changed {
		imageCopy(c.Image, e.img, r.Intersect(e.area))
	}
	return changed
}

// imageCopy puts r of src in dst.
func imageCopy(dst, src *image.RGBA, r image.Rectangle) {
	r = r.Intersect(dst.Rect).Intersect(src.Rect)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		copy(dst.Pix[dst.PixOffset(r.Min.X, y):dst.PixOffset(r.Max.X, y)], src.Pix[src.PixOffset(r.Min.X, y):])
	}
}

// editorWaits reports whether a bay is still to be painted.
func (c *Canvas) editorWaits() bool {
	e := c.editor
	if e == nil || e.menu {
		return false
	}
	return e.sheet == nil || len(e.plates) < len(e.state.Bays)
}

// editorPlatePaint paints the next bay that has no picture, one to a frame, so that the
// view is up at once.
func (c *Canvas) editorPlatePaint() bool {
	e := c.editor
	if !c.editorWaits() {
		return false
	}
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

// editorPlace gives the bays the size at which all of them are seen, in as many columns
// as that takes, and no smaller than can be read.
func (c *Canvas) editorPlace() {
	e := c.editor
	bs := e.scale
	unitW, unitH := e.baySize()
	unitW, unitH = unitW*bs, unitH*bs
	gap, caption := editorGap*bs, editorCaption*bs
	shown, gone := e.state.Shown(), e.state.Gone()
	n := max(1, len(shown))
	w := float64(e.area.Dx()) - 2*gap
	h := float64(e.area.Dy()) - editorBar*bs - 2*gap
	small := min(editorAway, (w-gap)/2/unitW)
	across := max(1, int((w+gap)/(unitW*small+gap)))
	if len(gone) > 0 {
		rows := (len(gone) + across - 1) / across
		h -= editorAwayHead*bs + gap + float64(rows)*(unitH*small+caption+gap)
	}
	k, cols, rows := 0.0, 1, n
	for cs := 1; cs <= n; cs++ {
		rs := (n + cs - 1) / cs
		fit := min(1, ((w+gap)/float64(cs)-gap)/unitW, ((h+gap)/float64(rs)-gap-caption)/unitH)
		if fit > k+1e-3 {
			k, cols, rows = fit, cs, rs
		}
	}
	if k < editorLeast { // not all of them fit: they scroll
		cols = min(n, max(1, int((w+gap)/(unitW*editorLeast+gap))))
		k, rows = min(editorLeast, w/unitW), (n+cols-1)/cols
	}
	top := float64(e.area.Min.Y) + editorBar*bs + gap
	tileH := unitH*k + caption
	body := float64(rows)*(tileH+gap) - gap
	if len(gone) > 0 {
		body += gap + editorAwayHead*bs + float64((len(gone)+across-1)/across)*(unitH*small+caption+gap)
	}
	e.total = int(body)
	e.scroll = max(0, min(e.scroll, e.total-(e.area.Dy()-int(editorBar*bs+2*gap))))
	top -= float64(e.scroll)
	e.tiles = e.tiles[:0]
	put := func(b rackedit.Bay, x, y, k float64) {
		px := func(v float64) int { return int(math.Round(v)) }
		t := editorTile{bay: b, rect: image.Rect(px(x), px(y), px(x+unitW*k), px(y+caption+unitH*k))}
		t.caption, t.pic = t.rect, t.rect
		t.caption.Max.Y = px(y + caption - 2*bs)
		t.pic.Min.Y = px(y + caption)
		t.pressing = image.Rect(t.caption.Max.X-px(22*bs), t.caption.Min.Y+px(bs), t.caption.Max.X, t.caption.Max.Y-px(bs))
		e.tiles = append(e.tiles, t)
	}
	left := float64(e.area.Min.X) + gap + max(0, (w+gap-float64(cols)*(unitW*k+gap))/2)
	for i, b := range shown {
		put(b, left+float64(i/rows)*(unitW*k+gap), top+float64(i%rows)*(tileH+gap), k)
	}
	e.shelf = image.Rectangle{}
	if len(gone) > 0 {
		y := top + float64(rows)*(tileH+gap)
		e.shelf = image.Rect(e.area.Min.X, int(y-gap/2), e.area.Max.X, e.area.Max.Y)
		for i, b := range gone {
			put(b, float64(e.area.Min.X)+gap+float64(i%across)*(unitW*small+gap),
				y+editorAwayHead*bs+float64(i/across)*(unitH*small+caption+gap), small)
		}
	}
}

// editorBarPlace lays the bar out: the standard rack, the named ones, the name to type,
// and what ends it.
func (c *Canvas) editorBarPlace() {
	e, bs := c.editor, c.baseScale
	px := func(v float64) int { return int(math.Round(v * bs)) }
	face := c.faces.faceOf("chakra", editorText*bs, true)
	e.buttons = e.buttons[:0]
	top := e.area.Min.Y + px((editorBar-editorButton)/2)
	box := func(x, wide int) image.Rectangle { return image.Rect(x, top, x+wide, top+px(editorButton)) }
	right := e.area.Max.X - px(editorGap)
	for _, b := range []editorButtonAt{{text: "DONE", what: editorDone, main: true}, {text: "UNDO", what: rackedit.Undo}, {text: "SAVE", what: rackedit.Save}} {
		wide := face.width(b.text) + px(22)
		b.rect, b.fixed = box(right-wide, wide), true
		right -= wide + px(8)
		e.buttons = append(e.buttons, b)
	}
	e.field = box(right-px(editorNameWide), px(editorNameWide))
	right = e.field.Min.X - px(8)
	x := e.area.Min.X + px(editorGap)
	add := func(b editorButtonAt, pad float64) {
		wide := face.width(b.text) + px(pad)
		if x+wide > right { // no room: the menu of the right button has them all
			return
		}
		b.rect, b.fixed = box(x, wide), true
		x += wide
		e.buttons = append(e.buttons, b)
	}
	add(editorButtonAt{text: "STANDARD RACK", what: rackedit.Standard, on: e.state.Standard}, 22)
	for _, s := range e.state.Setups {
		x += px(8)
		add(editorButtonAt{text: s, what: rackedit.Load, key: s, on: s == e.state.Name && !e.state.Standard}, 22)
		add(editorButtonAt{text: "×", what: rackedit.Forget, key: s}, 14)
	}
	for i := range e.tiles {
		b := editorButtonAt{rect: e.tiles[i].pressing, text: "×", what: rackedit.Away, key: e.tiles[i].bay.Key}
		if e.tiles[i].bay.Away {
			b.text, b.what = "+", rackedit.Back
		}
		e.buttons = append(e.buttons, b)
	}
}

// editorPaint paints the view into its image.
func (c *Canvas) editorPaint() {
	e, bs := c.editor, c.baseScale
	c.editorPlace()
	c.editorBarPlace()
	fill(c.Image, e.area, colorEditorGround)
	bar := e.area
	bar.Max.Y = bar.Min.Y + int(editorBar*bs)
	view := e.area
	view.Min.Y = bar.Max.Y
	line := max(1, int(bs))
	small := c.faces.faceOf("chakra", editorText*bs, true)
	plain := c.faces.faceOf("chakra", (editorText-1)*bs, false)
	if !e.shelf.Empty() {
		fill(c.Image, image.Rect(e.shelf.Min.X, e.shelf.Min.Y, e.shelf.Max.X, e.shelf.Min.Y+line).Intersect(view), colorEditorLine)
		small.drawSpaced(c.Image, image.Pt(e.shelf.Min.X+int(editorGap*bs), e.shelf.Min.Y+int(10*bs)), colorEditorFaint, "PUT AWAY", view, 1.5*bs)
	}
	for i := range e.tiles {
		if t := &e.tiles[i]; !e.dragging || t.bay.Key != e.pressed {
			c.editorTilePaint(t, image.Point{}, view, small, plain)
		}
	}
	if e.dragging {
		if away, _, mark, ok := e.dropAt(e.pressed, e.pointer); ok && away {
			blend(c.Image, e.shelf.Intersect(view), color.RGBA{R: 0xff, G: 0xb4, A: 26})
		} else if ok {
			fill(c.Image, mark.Intersect(view), colorEditorMark)
		}
	}
	fill(c.Image, bar, colorEditorBar)
	fill(c.Image, image.Rect(bar.Min.X, bar.Max.Y-line, bar.Max.X, bar.Max.Y), colorEditorLine)
	for i := range e.buttons {
		if b := &e.buttons[i]; b.fixed {
			c.editorButtonPaint(b, bar, small)
		}
	}
	c.editorFieldPaint(bar, plain)
	if t := e.tileOf(e.pressed); e.dragging && t != nil {
		c.editorTilePaint(t, e.pointer.Sub(e.pressAt), view, small, plain)
	}
	if room := view.Dy() - int(2*editorGap*bs); e.total > room {
		pos, length := barOf(e.scroll, view.Dy(), e.total, room)
		fill(c.Image, image.Rect(view.Max.X-int(5*bs), view.Min.Y+pos, view.Max.X, view.Min.Y+pos+length), colorEditorLine)
	}
}

// editorTilePaint paints a bay, moved by as much as a hand carries it.
func (c *Canvas) editorTilePaint(t *editorTile, by image.Point, clip image.Rectangle, bold, plain *textFace) {
	e, bs := c.editor, c.baseScale
	pic, caption := t.pic.Add(by), t.caption.Add(by)
	if !t.rect.Add(by).Overlaps(clip) {
		return
	}
	x, y := caption.Min.X, caption.Min.Y+(caption.Dy()-bold.height())/2
	word := func(f *textFace, text string, ink color.RGBA, most int) {
		r := caption
		r.Max.X = most
		f.draw(c.Image, image.Pt(x, y), ink, text, r.Intersect(clip))
		x += f.width(text) + int(7*bs)
	}
	most := t.pressing.Min.X + by.X - int(4*bs)
	if !t.bay.Away {
		word(bold, strconv.Itoa(t.bay.Number), colorEditorMark, most)
	}
	word(bold, t.bay.Title, colorEditorInk, most)
	word(plain, strings.Join(t.bay.Modules, " · "), colorEditorFaint, most)
	b := editorButtonAt{rect: t.pressing.Add(by), text: "×"}
	if t.bay.Away {
		b.text = "+"
	}
	c.editorButtonPaint(&b, clip, bold)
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
	edge := colorEditorLine
	if e.pointer.In(t.rect) || e.pressed == t.bay.Key {
		edge = colorEditorMark
	}
	frame(c.Image, pic, max(1, int(bs)), edge, clip)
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
	at := image.Pt(b.rect.Min.X+(b.rect.Dx()-face.width(b.text))/2, b.rect.Min.Y+(b.rect.Dy()-face.height())/2)
	face.draw(c.Image, at, ink, b.text, r)
}

func (c *Canvas) editorFieldPaint(clip image.Rectangle, face *textFace) {
	e, bs := c.editor, c.baseScale
	edge, ink, text := colorEditorLine, colorEditorInk, string(e.name)
	if len(e.name) > 0 {
		edge = colorEditorMark
	}
	fill(c.Image, e.field, colorEditorField)
	frame(c.Image, e.field, max(1, int(bs)), edge, clip)
	in := e.field.Inset(int(7 * bs))
	in.Min.Y, in.Max.Y = e.field.Min.Y, e.field.Max.Y
	at := image.Pt(in.Min.X, e.field.Min.Y+(e.field.Dy()-face.height())/2)
	if text == "" {
		face.draw(c.Image, at, colorEditorFaint, "type a name for this setup", in)
		return
	}
	at.X -= max(0, face.width(text)-in.Dx()+int(2*bs))
	face.draw(c.Image, at, ink, text, in)
	x := at.X + face.width(text) + max(1, int(bs))
	fill(c.Image, image.Rect(x, in.Min.Y+int(6*bs), x+max(1, int(bs)), in.Max.Y-int(6*bs)).Intersect(clip), colorEditorMark)
}

// editorMenuPlace is where the menu is, inside within, with its entries laid out.
func (c *Canvas) editorMenuPlace(within image.Rectangle) image.Rectangle {
	e, bs := c.editor, c.baseScale
	face := c.faces.faceOf("chakra", (editorText+1)*bs, false)
	e.buttons = append(e.buttons[:0], editorButtonAt{text: "Edit the rack…", what: rackedit.Open})
	if b, ok := e.state.Bay(e.bay); ok && !b.Away && len(e.state.Shown()) > 1 {
		e.buttons = append(e.buttons, editorButtonAt{text: "Put bay " + strconv.Itoa(b.Number) + " away", what: rackedit.Away, key: b.Key})
	}
	if !e.state.Standard {
		e.buttons = append(e.buttons, editorButtonAt{text: "Standard rack", what: rackedit.Standard})
	}
	for _, s := range e.state.Setups {
		if s != e.state.Name {
			e.buttons = append(e.buttons, editorButtonAt{text: "Setup: " + s, what: rackedit.Load, key: s})
		}
	}
	row, pad, wide := int(editorMenuRow*bs), int(4*bs), int(editorMenuWide*bs)
	if c.finger {
		row = int(controlhand.FingerRowHeight * bs)
	}
	for _, b := range e.buttons {
		wide = max(wide, face.width(b.text)+int(24*bs))
	}
	size := image.Pt(wide+2*pad, row*len(e.buttons)+2*pad)
	at := image.Pt(max(within.Min.X, min(e.at.X, within.Max.X-size.X)), max(within.Min.Y, min(e.at.Y, within.Max.Y-size.Y)))
	for i := range e.buttons {
		e.buttons[i].rect = image.Rect(at.X+pad, at.Y+pad+i*row, at.X+pad+wide, at.Y+pad+(i+1)*row)
	}
	return image.Rectangle{Min: at, Max: at.Add(size)}
}

func (c *Canvas) editorMenuPaint() {
	e, bs := c.editor, c.baseScale
	face := c.faces.faceOf("chakra", (editorText+1)*bs, false)
	fill(c.Image, e.area, colorEditorGround)
	frame(c.Image, e.area, max(1, int(bs)), colorEditorLine, e.area)
	for _, b := range e.buttons {
		if e.pointer.In(b.rect) {
			fill(c.Image, b.rect, colorEditorMain)
		}
		face.draw(c.Image, image.Pt(b.rect.Min.X+int(10*bs), b.rect.Min.Y+(b.rect.Dy()-face.height())/2), colorEditorInk, b.text, b.rect)
	}
}
