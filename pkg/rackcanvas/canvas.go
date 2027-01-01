// Package rackcanvas draws the rack's control surface on the CPU into one
// image and turns the pointer and keys on it into changes to the rack: the
// rack in a tab of a progterm window (glterm.TabSurface), on Gio or on X11
// alike. A frame redraws only the cells whose controls changed, and says
// which rectangles those were, so the window sends only them.
package rackcanvas

import (
	"fmt"
	"hash/fnv"
	"image"
	"image/color"
	"math"
	"strings"
	"time"

	"github.com/0magnet/chaosrack/pkg/controlhand"
	"github.com/0magnet/chaosrack/pkg/controlsurface"
	"github.com/0magnet/chaosrack/pkg/panelatlas"
)

// Colors of the rack's frame, from the page's (pkg/attractor/panel.css).
var (
	colorPlate      = color.RGBA{R: 24, G: 27, B: 34, A: 255}
	colorPlateEdge  = color.RGBA{R: 44, G: 48, B: 56, A: 255}
	colorTitle      = color.RGBA{R: 210, G: 214, B: 220, A: 255}
	colorSilkscreen = color.RGBA{R: 140, G: 144, B: 152, A: 255}
	colorHover      = color.RGBA{R: 255, G: 255, B: 255, A: 40}
	colorActive     = color.RGBA{R: 255, G: 59, B: 48, A: 200}
	colorScrollbar  = color.RGBA{R: 255, G: 255, B: 255, A: 60}
	colorStatus     = color.RGBA{R: 10, G: 12, B: 14, A: 255}
	colorBackground = color.RGBA{R: panelatlas.ColorBackground.R, G: panelatlas.ColorBackground.G, B: panelatlas.ColorBackground.B, A: 255}
	colorScene      = color.RGBA{A: 255}
)

// margin is the space round the surface, in logical pixels.
const margin = 8

// Canvas is the surface drawn into Image, with the view over it (zoom and
// scroll) and what the pointer is doing.
type Canvas struct {
	// scrollbarOff leaves the panel's scrollbar out, for a picture nobody turns.
	scrollbarOff bool

	// sheet is a Sheet's: its screens are holes in it.
	sheet bool
	// behind is the item a painting stops before, of a Sheet (PaintBehind).
	behind int

	// Image is the window's pixels, opaque.
	Image *image.RGBA

	surf    *controlsurface.Surface
	legends []panelatlas.Control
	atlas   *panelatlas.Atlas
	faces   textFaces
	sprites []panelatlas.Sprite

	zoom      float64
	zoomFit   bool       // the zoom follows the window, the rack as wide as it, as the page's panel is
	offset    [2]float64 // the surface's point at the rack area's top left, in device pixels
	baseScale float64    // the window's device pixels a logical pixel
	scale     float64    // baseScale times zoom

	rack, content, status, scenePane image.Rectangle
	// panelCover is the rack and its status line, which the model is not
	// drawn under.
	panelCover image.Rectangle
	chrome     Chrome             // the windows over the rack, or nil
	chromeAt   [2]image.Rectangle // the model's and the panel's areas it gave this frame

	sceneOn        bool
	sceneAvailable bool // the rack can draw its model
	scene          *image.RGBA
	sceneFresh     bool
	sceneErr       string

	hover        int // the cell under the pointer, or -1
	hoverControl int // the lamp or pin under the pointer, or -1
	drag         dragState
	roll         controlhand.WheelRoll // a touchpad's slide not yet a notch
	pinch        pinchState            // two fingers on the panel
	touched      bool                  // a hand has been on the panel, which ends the touch hint
	touchDown    touchPress            // what the finger now down began, with touch first
	held         map[int]bool          // buttons held, by glterm.Button
	errText      string
	soundErrText string     // why the rack's sound is off (SoundErrer)
	dropped      chan error // why the last drops were not taken (drop.go)

	// The page's own parts over the cells: screens, displays, keys, pads.
	parts      []part
	partOf     map[int]int         // picture item → index into parts
	screens    map[int]*image.RGBA // a screen's last picture, by item
	damage     []image.Rectangle   // what this frame must draw again, besides cells
	actor      Actor               // the rack, if it takes clicks on its parts
	sceneActor SceneActor          // the rack, if a hand turns its model
	keyPlayer  KeyPlayer           // the rack, if the keyboard plays it
	keypad     KeypadPlayer        // the rack, if the numeric keypad plays its Drums
	keysHeld   map[string]bool     // the keys played and not yet let go (keyPlay)
	keyDown    int                 // the part of the key the pointer holds, or -1
	edit       *textEdit           // the text control being typed into
	list       *optionList         // the list of a selector's options, when open
	finger     bool                // the last pointer event was a finger's
	now        func() time.Time    // the clock, for a finger's rest and a thrown list
	timing     map[string]string   // what the Timing displays say, by label

	// The page look (pagelook.go): the picture drawn as the page draws it,
	// rather than the cells. partsPage says which look the parts were
	// placed for.
	pageLook    bool
	partsPage   bool
	page        pageIndex
	knobs       map[pageKnobKey]*image.RGBA
	discs       map[pageDiscKey]*image.RGBA
	textLast    int // the text control T opened last
	drawnHover  image.Rectangle
	drawnActive image.Rectangle

	// What Image holds: the view it was drawn for, and each cell's state.
	drawnView   viewKey
	drawnCells  []uint64
	drawnStatus string

	// The tooltip (tips.go): where the pointer is, whether it is over the
	// panel, what the chrome was last told, and the title last looked up.
	pointerAt   image.Point
	pointerOver bool
	tipShown    Tip
	titleAt     image.Point
	titleGen    int
	title       string
	// toggles is each toggle as last drawn (toggles.go).
	toggles map[int]toggleShown
	// infoBay is the bay the Info window's manual is about, 0 until one is
	// pressed in (infobay.go).
	infoBay int
	// heard counts the events taken, for a check that sends them (probe.go).
	heard ProbeHeard
	// eventAt is when the event being acted on came, zero for one from no tab.
	eventAt time.Time
	// phone is the layout for a phone (phone.go).
	phone phoneState
	// editor is the rack's editor or its menu, while one is open (rackeditor.go).
	editor *rackEditor
	menu   *rackMenu
	// floating is how many of the two the chrome shows (Floated).
	floating int
	// found is what the search went to, while it is marked (panelsearch.go).
	found foundState
}

// viewKey is everything a change of which redraws the whole image.
type viewKey struct {
	size       image.Point
	scale      float64
	offset     [2]int
	sceneOn    bool
	pageLook   bool
	cells      int
	firstCell  *controlsurface.Cell
	layoutSize image.Point
	areas      [2]image.Rectangle
	phone      [3]int // on, the module shown and its page
}

// New is a canvas on surf, with a pane for the model when scene is set.
func New(surf *controlsurface.Surface, scene bool) *Canvas {
	c := &Canvas{surf: surf, faces: textFaces{}, zoom: 1, zoomFit: true, pageLook: true, textLast: -1, hover: -1, hoverControl: -1,
		sceneOn: scene, sceneAvailable: scene, held: map[int]bool{},
		partOf: map[int]int{}, screens: map[int]*image.RGBA{}, keyDown: -1, phone: phoneStateNew(), now: time.Now}
	if a, ok := surf.Rack().(SceneActor); ok {
		c.sceneActor = a
	}
	if p, ok := surf.Rack().(KeypadPlayer); ok {
		c.keypad = p
	}
	if p, ok := surf.Rack().(KeyPlayer); ok {
		c.keyPlayer = p
	}
	if a, ok := surf.Rack().(Actor); ok {
		c.actor = a
	}
	c.legends = make([]panelatlas.Control, 0, len(surf.Controls))
	for i := range surf.Controls {
		c.legends = append(c.legends, panelatlas.Control{Legend: controlsurface.Legend(&surf.Controls[i])})
	}
	return c
}

// SceneSize is the size the model is wanted at: half the pane's pixels, as
// it is drawn on the CPU and again every frame. Zero means no pane.
func (c *Canvas) SceneSize() image.Point {
	if !c.sceneOn {
		return image.Point{}
	}
	return image.Pt(c.scenePane.Dx()/2, c.scenePane.Dy()/2)
}

// SceneTake is a new picture of the model, or the error drawing it. With no picture
// the front end shows the model itself, and a pane left black for it stays as it is.
func (c *Canvas) SceneTake(img *image.RGBA, err error) {
	said := c.sceneErr
	if err != nil {
		c.sceneErr = err.Error()
	} else {
		c.sceneErr = ""
		c.sceneFresh = c.sceneFresh || img != nil || c.scene != nil
		c.scene = img
	}
	c.sceneFresh = c.sceneFresh || c.sceneErr != said
}

// layout places the panes in a window of size.
func (c *Canvas) layout(size image.Point) {
	statusH := max(12, int(math.Round(20*c.baseScale)))
	top := 0
	c.scenePane = image.Rectangle{}
	if c.sceneOn {
		h := max(int(120*c.baseScale), size.Y*35/100)
		c.scenePane = image.Rect(0, 0, size.X, h)
		top = h
	}
	c.rack = image.Rect(0, top, size.X, max(top, size.Y-statusH))
	c.status = image.Rect(0, c.rack.Max.Y, size.X, size.Y)
	if scene, panel, ok := c.chromeAreas(size); ok {
		c.scenePane = image.Rectangle{}
		if c.sceneOn {
			c.scenePane = scene
		}
		// The page has no status line under its panel: what it said is in
		// the tooltips (tipUpdate).
		statusH = 0
		c.rack = image.Rect(panel.Min.X, panel.Min.Y, panel.Max.X, max(panel.Min.Y, panel.Max.Y-statusH))
		c.status = image.Rect(panel.Min.X, c.rack.Max.Y, panel.Max.X, panel.Max.Y)
	}
	c.panelCover = c.rack.Union(c.status)
	if c.phone.on {
		c.phoneLayout(size)
		return
	}
	c.clampOffset()
	c.content = c.rack
	bar := c.scrollbarWidth()
	cw, ch := c.contentSize()
	if ch > c.rack.Dy() {
		c.content.Max.X -= bar
	}
	if cw > c.rack.Dx() {
		c.content.Max.Y -= bar
	}
}

// zoomSet sets the zoom for a window of size: the phone's, or the one that
// fits the rack to the panel when the zoom follows the window.
func (c *Canvas) zoomSet(size image.Point) {
	fit := size
	if _, panel, ok := c.chromeAreas(size); ok {
		fit = panel.Size()
	}
	switch {
	case c.phone.on:
		c.zoom = c.phoneZoom(fit.X)
	case c.zoomFit && fit.X > 0:
		c.zoom = c.zoomFitting(fit)
	}
}

// zoomFitting is the zoom that makes the rack as wide as a window of size,
// less a scrollbar, as the page scales its panel to the window. A narrow
// window driven by touch keeps the knobs big enough for a finger instead.
func (c *Canvas) zoomFitting(size image.Point) float64 {
	w := float64(c.surf.Layout.Size.X+2*margin) * c.baseScale
	if c.pageOn() {
		w = c.surf.Picture.W * c.baseScale
	}
	if w <= 0 {
		return 1
	}
	return zoomClamp(max(float64(size.X-c.scrollbarWidth())/w, c.touchZoomFloor(size.X)))
}

func zoomClamp(z float64) float64 { return max(0.25, min(3, z)) }

// contentSize is the surface's size with its margin, in device pixels.
func (c *Canvas) contentSize() (int, int) {
	if c.pageOn() {
		p := c.surf.Picture
		return int(math.Ceil(p.W * c.scale)), int(math.Ceil(p.H * c.scale))
	}
	s := c.surf.Layout.Size
	return int(float64(s.X+2*margin) * c.scale), int(float64(s.Y+2*margin) * c.scale)
}

// clampOffset keeps the view over the surface, and a surface narrower than
// the window in its middle.
func (c *Canvas) clampOffset() {
	cw, ch := c.contentSize()
	maxX := max(0, float64(cw-c.rack.Dx()))
	maxY := max(0, float64(ch-c.rack.Dy()))
	c.offset[0] = max(0, min(maxX, c.offset[0]))
	// The page's panel keeps its scrollbar's room at the right always.
	view := c.rack.Dx()
	if c.chrome != nil {
		view -= c.scrollbarWidth()
	}
	if cw < view {
		c.offset[0] = float64(cw-view) / 2
	}
	c.offset[1] = max(0, min(maxY, c.offset[1]))
}

// toDevice is a rectangle of the surface in the image's pixels.
func (c *Canvas) toDevice(r image.Rectangle) image.Rectangle {
	f := func(v int, o float64, at int) int { return at + int(math.Round(float64(v+margin)*c.scale-o)) }
	return image.Rect(f(r.Min.X, c.offset[0], c.rack.Min.X), f(r.Min.Y, c.offset[1], c.rack.Min.Y),
		f(r.Max.X, c.offset[0], c.rack.Min.X), f(r.Max.Y, c.offset[1], c.rack.Min.Y))
}

// toDevicePoint is a point of the surface in the image's pixels.
func (c *Canvas) toDevicePoint(p image.Point) image.Point {
	return c.toDevice(image.Rectangle{Min: p, Max: p}).Min
}

// toSurface is a point of the image on the surface, in logical pixels.
func (c *Canvas) toSurface(x, y float64) image.Point {
	return image.Pt(int(math.Floor((x-float64(c.rack.Min.X)+c.offset[0])/c.scale))-margin,
		int(math.Floor((y-float64(c.rack.Min.Y)+c.offset[1])/c.scale))-margin)
}

// Draw brings Image up to the surface in a window of size device pixels,
// scale of them to a logical pixel, and returns the rectangles it redrew.
func (c *Canvas) Draw(size image.Point, scale float64) []image.Rectangle {
	now := c.now()
	c.fingerSettle(now)
	c.listRun(now)
	c.menuHoldRun(now)
	return c.overlaysDraw(c.listDraw(c.panelDraw(size, scale)))
}

// panelDraw is Draw without the list over it.
func (c *Canvas) panelDraw(size image.Point, scale float64) []image.Rectangle {
	if touchFirst && !c.touched {
		defer c.tipUpdate() // the touch hint, until the panel is touched
	}
	size = image.Pt(max(1, size.X), max(1, size.Y))
	if scale <= 0 {
		scale = 1
	}
	c.baseScale = scale
	c.chromeRead(size)
	c.phoneDecide(size)
	c.zoomSet(size)
	c.scale = scale * c.zoom
	if c.atlas == nil || c.atlas.Scale != c.scale {
		c.atlas = panelatlas.AtlasMake(c.scale, c.legends)
	}
	c.layout(size)
	if c.found.away {
		c.foundScroll()
		c.layout(size)
	}
	l := &c.surf.Layout
	page := c.pageOn()
	key := viewKey{size: size, scale: c.scale, offset: [2]int{int(math.Round(c.offset[0])), int(math.Round(c.offset[1]))},
		sceneOn: c.sceneOn, pageLook: page, cells: len(l.Cells), layoutSize: l.Size, areas: c.chromeAt}
	if c.phone.on {
		key.phone = [3]int{1, c.phone.spot.Module, c.phone.spot.Page}
	}
	if len(l.Cells) > 0 {
		key.firstCell = &l.Cells[0]
	}
	if c.Image == nil || c.Image.Rect.Size() != size {
		c.Image = image.NewRGBA(image.Rectangle{Max: size})
		c.drawnView = viewKey{}
	}
	if page {
		c.pageIndexBuild()
	}
	if items, whole := c.surf.PictureChangesTake(); whole || c.parts == nil || c.partsPage != page {
		c.partsBuild()
		c.drawnView = viewKey{}
	} else if page {
		c.damage = append(c.damage, c.pageChangedRects(items)...)
	} else {
		for _, it := range items {
			if p, ok := c.partOf[it]; ok {
				c.damage = append(c.damage, c.partRect(&c.parts[p]))
			}
		}
	}
	c.tipUpdate()
	var shifted []image.Rectangle
	if key != c.drawnView {
		var ok bool
		if shifted, ok = c.scrollShift(key); !ok {
			c.drawWhole()
			if c.phone.on {
				c.phoneDraw()
			}
			c.phoneOfferDraw()
			c.drawnView = key
			c.damage = c.damage[:0]
			return []image.Rectangle{c.Image.Rect}
		}
	}
	changed := c.damage
	c.damage = nil
	changed = append(changed, c.foundDamage()...)
	if page {
		changed = append(changed, c.pageToggleDamage()...)
		if r := c.pageHoverRect(); r != c.drawnHover {
			changed = append(changed, c.drawnHover, r)
			c.drawnHover = r
		}
		var active image.Rectangle
		if c.dragTurning() {
			active = c.pageControlRect(c.drag.control)
		}
		if active != c.drawnActive {
			changed = append(changed, c.drawnActive, active)
			c.drawnActive = active
		}
	} else {
		for ci := range l.Cells {
			r := c.toDevice(l.Cells[ci].Rect).Intersect(c.content)
			if r.Empty() {
				continue
			}
			if k := c.cellKey(ci); k != c.drawnCells[ci] {
				c.drawnCells[ci] = k
				changed = append(changed, r)
			}
		}
	}
	changed = rectsMerge(changed, c.content)
	if c.phone.on {
		changed = phoneClip(changed, c.phone.module)
	}
	for _, r := range changed {
		if page {
			c.pageRepaint(r)
		} else {
			c.repaint(r)
		}
	}
	changed = append(changed, shifted...)
	if c.phone.offer && rectsTouch(changed, c.phone.back) {
		changed = append(changed, c.phoneOfferDraw()...)
	}
	if msg := c.statusText(); msg != c.drawnStatus && !c.status.Empty() {
		c.drawStatus(msg)
		changed = append(changed, c.status)
	}
	if c.sceneOn && c.sceneFresh {
		c.drawScene()
		changed = append(changed, c.scenePane)
	}
	return changed
}

// drawWhole draws every part in view.
func (c *Canvas) drawWhole() {
	// Round the page's windows is its black ground.
	ground := colorBackground
	if c.chrome != nil {
		ground = colorScene
	}
	fill(c.Image, c.Image.Rect, ground)
	c.foundDamage() // all is drawn, the mark where it is now
	if c.pageOn() {
		c.drawnHover = c.pageHoverRect()
		c.drawnActive = image.Rectangle{}
		if c.dragTurning() {
			c.drawnActive = c.pageControlRect(c.drag.control)
		}
		c.pageRepaint(c.content)
	} else {
		l := &c.surf.Layout
		c.drawnCells = make([]uint64, len(l.Cells))
		for ci := range l.Cells {
			if c.toDevice(l.Cells[ci].Rect).Overlaps(c.content) {
				c.drawnCells[ci] = c.cellKey(ci)
			}
		}
		c.repaint(c.content)
	}
	c.drawScrollbars()
	if !c.status.Empty() {
		c.drawStatus(c.statusText())
	}
	if c.sceneOn {
		c.drawScene()
	}
}

// repaint draws everything of the rack inside d: the panel, the modules'
// plates, the cells, the page's parts over them and the text being typed.
func (c *Canvas) repaint(d image.Rectangle) {
	d = d.Intersect(c.content)
	if d.Empty() {
		return
	}
	fill(c.Image, d, colorBackground)
	l := &c.surf.Layout
	px := 11 * c.scale
	for _, s := range l.Sections {
		r := c.toDevice(s.Rect)
		if r.Overlaps(d) {
			c.faces.faceAt(px, true).draw(c.Image, r.Min.Add(image.Pt(int(4*c.scale), int(2*c.scale))), colorSilkscreen, s.Name, d)
		}
	}
	for _, m := range l.Modules {
		r := c.toDevice(m.Rect)
		if !r.Overlaps(d) {
			continue
		}
		fill(c.Image, r.Intersect(d), colorPlateEdge)
		fill(c.Image, r.Inset(max(1, int(c.scale))).Intersect(d), colorPlate)
		c.faces.faceAt(px, true).draw(c.Image, r.Min.Add(image.Pt(int(6*c.scale), int(2*c.scale))), colorTitle, strings.ToUpper(m.Title), r.Intersect(d))
	}
	for ci := range l.Cells {
		if c.toDevice(l.Cells[ci].Rect).Overlaps(d) {
			c.drawCell(ci, d)
		}
	}
	for i := range c.parts {
		if r := c.partRect(&c.parts[i]); r.Overlaps(d) {
			c.drawPart(&c.parts[i], r, d)
		}
	}
	if c.edit != nil {
		if r := c.editRect(); r.Overlaps(d) {
			c.drawEdit(r, d)
		}
	}
	c.foundDraw(d)
}

// cellKey sums up what a cell shows, so a frame redraws it when it changes.
func (c *Canvas) cellKey(ci int) uint64 {
	h := fnv.New64a()
	cell := &c.surf.Layout.Cells[ci]
	fmt.Fprint(h, c.surf.Powered()) //nolint:errcheck // as below
	n, at := 0, 0
	if cell.Kind == controlsurface.CellDial {
		i := c.surf.Shown(ci)
		n, at = c.surf.ShownCount(ci)
		fmt.Fprintf(h, "%d\x00", i) //nolint:errcheck // a hash.Hash write never fails
		if i >= 0 {
			h.Write([]byte(c.surf.Controls[i].Value)) //nolint:errcheck,gosec // a hash cannot fail
		}
	} else {
		for _, i := range cell.Members {
			h.Write([]byte(c.surf.Controls[i].Value)) //nolint:errcheck,gosec // as above
			h.Write([]byte{0})                        //nolint:errcheck,gosec // as above
		}
	}
	hover := ci == c.hover && !c.drag.active
	active := c.dragTurning() && ci == c.drag.cell
	fmt.Fprintf(h, "\x00%d %d %t %t", n, at, hover, active) //nolint:errcheck // a hash.Hash write never fails
	return h.Sum64()
}

// drawCell draws the part of cell ci inside d over its module's plate.
func (c *Canvas) drawCell(ci int, d image.Rectangle) {
	l := &c.surf.Layout
	cell := &l.Cells[ci]
	r := c.toDevice(cell.Rect)
	clip := r.Intersect(c.content).Intersect(d)
	if cell.Module >= 0 && cell.Module < len(l.Modules) {
		clip = clip.Intersect(c.toDevice(l.Modules[cell.Module].Rect).Inset(max(1, int(c.scale))))
	}
	if clip.Empty() {
		return
	}
	fill(c.Image, clip, colorPlate)
	// The sprites' places, in logical pixels of the view.
	x := float64(cell.Rect.Min.X+margin) - c.offset[0]/c.scale
	y := float64(cell.Rect.Min.Y+margin) - c.offset[1]/c.scale
	type label struct {
		at   image.Point
		px   float64
		text string
	}
	var labels []label
	c.sprites = c.sprites[:0]
	powered := c.surf.Powered()
	switch cell.Kind {
	case controlsurface.CellDial:
		c.sprites = c.dialSprites(c.sprites, ci, x, y)
	case controlsurface.CellLamps:
		for k, i := range cell.Members {
			ctl := &c.surf.Controls[i]
			c.sprites = append(c.sprites, c.atlas.PinSprite(x+2, y+float64(k*controlsurface.LampPitch)+2, powered && controlsurface.SwitchOn(ctl)))
			at := c.toDevicePoint(image.Pt(cell.Rect.Min.X+14, cell.Rect.Min.Y+k*controlsurface.LampPitch))
			labels = append(labels, label{at, 9 * c.scale, strings.ToLower(ctl.Label)})
		}
	case controlsurface.CellPins:
		g := cell.Pins
		for row := range g.RowNames {
			at := c.toDevicePoint(image.Pt(cell.Rect.Min.X, cell.Rect.Min.Y+(row+1)*controlsurface.PinPitch))
			labels = append(labels, label{at, 9 * c.scale, g.RowNames[row]})
			for col, i := range g.At[row] {
				if i < 0 {
					continue
				}
				px := x + float64(controlsurface.PinLabelW+col*controlsurface.PinPitch)
				py := y + float64((row+1)*controlsurface.PinPitch)
				c.sprites = append(c.sprites, c.atlas.PinSprite(px, py, powered && controlsurface.SwitchOn(&c.surf.Controls[i])))
			}
		}
		for col, name := range g.ColumnNames {
			at := c.toDevicePoint(image.Pt(cell.Rect.Min.X+controlsurface.PinLabelW+col*controlsurface.PinPitch-1, cell.Rect.Min.Y))
			labels = append(labels, label{at, 8 * c.scale, name})
		}
	}
	for _, s := range c.sprites {
		s.At = s.At.Add(c.rack.Min)
		c.atlas.Compose(c.Image, s, clip)
	}
	for _, lb := range labels {
		c.faces.faceAt(lb.px, false).draw(c.Image, lb.at, colorSilkscreen, lb.text, clip)
	}
	if cell.Kind == controlsurface.CellDial {
		if n, at := c.surf.ShownCount(ci); n > 1 {
			for k := range n {
				d := image.Rect(r.Min.X+int(float64(4+5*k)*c.scale), r.Max.Y-int(3*c.scale), r.Min.X+int(float64(7+5*k)*c.scale), r.Max.Y-int(1*c.scale))
				col := colorPlateEdge
				if k == at && powered {
					col = colorActive
				}
				fill(c.Image, d.Intersect(clip), col)
			}
		}
	}
	w := max(1, int(c.scale))
	if ci == c.hover && !c.drag.active {
		frame(c.Image, r, w, colorHover, clip)
	}
	if c.dragTurning() && ci == c.drag.cell {
		frame(c.Image, r, w, colorActive, clip)
	}
}

// dialSprites appends a dial cell's sprites, its top left at x, y logical
// pixels of the view.
func (c *Canvas) dialSprites(out []panelatlas.Sprite, cell int, x, y float64) []panelatlas.Sprite {
	i := c.surf.Shown(cell)
	if i < 0 {
		// A bank's position its model does not use: the windows, dark.
		s := c.atlas.DialSprites(out, x, y, panelatlas.Dial{})
		return s[:len(s)-2]
	}
	ctl := &c.surf.Controls[i]
	switch {
	case !c.surf.Powered() && ctl.IsSwitch:
		return c.atlas.SwitchSprites(out, x, y, "", "", false)
	case !c.surf.Powered():
		// The windows dark, no ring, and the knob where it stands.
		s := c.atlas.DialSprites(out, x, y, panelatlas.Dial{Turn: controlsurface.Turn(ctl)})
		if n := len(s); !ctl.IsText {
			return append(s[:n-2], s[n-1])
		}
		return s[:len(s)-2]
	case ctl.IsSwitch:
		return c.atlas.SwitchSprites(out, x, y, controlsurface.Legend(ctl), controlsurface.Readout(ctl), controlsurface.SwitchOn(ctl))
	case ctl.IsText:
		s := c.atlas.DialSprites(out, x, y, panelatlas.Dial{Legend: controlsurface.Legend(ctl), Readout: controlsurface.Readout(ctl)})
		return s[:len(s)-2]
	}
	return c.atlas.DialSprites(out, x, y, panelatlas.Dial{Legend: controlsurface.Legend(ctl), Readout: controlsurface.Readout(ctl), Turn: controlsurface.Turn(ctl)})
}

func (c *Canvas) drawScrollbars() {
	if c.scrollbarOff {
		return
	}
	cw, ch := c.contentSize()
	view := c.rack.Size()
	if c.chrome != nil {
		if ch > view.Y {
			c.drawPageScrollbar(ch)
		}
		return
	}
	w := c.scrollbarWidth()
	if ch > view.Y {
		pos, length := barOf(int(c.offset[1]), view.Y, ch, view.Y)
		fill(c.Image, image.Rect(c.rack.Max.X-w, c.rack.Min.Y+pos, c.rack.Max.X, c.rack.Min.Y+pos+length), colorScrollbar)
	}
	if cw > view.X {
		pos, length := barOf(int(c.offset[0]), view.X, cw, view.X)
		fill(c.Image, image.Rect(c.rack.Min.X+pos, c.rack.Max.Y-w, c.rack.Min.X+pos+length, c.rack.Max.Y), colorScrollbar)
	}
}

// The page's panel scrollbar, as Brave draws its own: a light track, an
// arrow at each end and a round-ended grey thumb.
var (
	colorPageScrollTrack = color.RGBA{R: 0xfc, G: 0xfc, B: 0xfc, A: 0xff}
	colorPageScrollThumb = color.RGBA{R: 0x8b, G: 0x8b, B: 0x8b, A: 0xff}
)

// pageScrollbar is the page's panel scrollbar's width in CSS pixels.
const pageScrollbar = 15

// scrollbarWidth is the panel scrollbar's width in device pixels: the
// page's beside a panel in a window, a thin bar over a rack on its own.
func (c *Canvas) scrollbarWidth() int {
	if c.scrollbarOff {
		return 0
	}
	if c.chrome != nil {
		return max(1, int(math.Round(pageScrollbar*c.baseScale)))
	}
	return max(1, int(4*c.baseScale))
}

// pageScrollbarRect is the page's scrollbar's place at the panel's right.
func (c *Canvas) pageScrollbarRect() image.Rectangle {
	return image.Rect(c.rack.Max.X-c.scrollbarWidth(), c.rack.Min.Y, c.rack.Max.X, c.rack.Max.Y)
}

// drawPageScrollbar draws the page's scrollbar over content ch pixels tall.
func (c *Canvas) drawPageScrollbar(ch int) {
	r := c.pageScrollbarRect()
	fill(c.Image, r, colorPageScrollTrack)
	k := c.baseScale
	btn := r.Dx() // the arrows' squares
	cx := float64(r.Min.X+r.Max.X) / 2
	arrow := func(tipY, baseY float64) {
		tri := [3][2]float64{{cx, tipY}, {cx - 4.5*k, baseY}, {cx + 4.5*k, baseY}}
		box := image.Rect(int(cx-5*k), int(min(tipY, baseY))-1, int(cx+5*k)+1, int(max(tipY, baseY))+1)
		for y := box.Min.Y; y < box.Max.Y; y++ {
			for x := box.Min.X; x < box.Max.X; x++ {
				if inTriangle(float64(x)+0.5, float64(y)+0.5, tri) {
					fill(c.Image, image.Rect(x, y, x+1, y+1), colorPageScrollThumb)
				}
			}
		}
	}
	arrow(float64(r.Min.Y)+5.5*k, float64(r.Min.Y)+10.5*k)
	arrow(float64(r.Max.Y)-5.5*k, float64(r.Max.Y)-10.5*k)
	track := image.Rect(r.Min.X, r.Min.Y+btn, r.Max.X, r.Max.Y-btn)
	if track.Dy() <= 0 {
		return
	}
	pos, length := barOf(int(c.offset[1]), c.rack.Dy(), ch, track.Dy())
	in := int(math.Round(3 * k))
	thumb := image.Rect(r.Min.X+in, track.Min.Y+pos+in, r.Max.X-in, track.Min.Y+pos+length-in)
	roundBox(c.Image, thumb, float64(thumb.Dx())/2, func(float64) color.RGBA { return colorPageScrollThumb }, r)
}

// barOf is a scrollbar's thumb: where in a track of track pixels, and how
// long, for a window of window pixels at offset over total.
func barOf(offset, window, total, track int) (pos, length int) {
	length = max(window*track/total, 8)
	if span := total - window; span > 0 {
		pos = offset * (track - length) / span
	}
	return pos, length
}

// statusText is what the status line says: the control being turned or
// under the pointer, or how to drive the rack.
func (c *Canvas) statusText() string {
	if c.list != nil {
		return c.listStatus()
	}
	if c.edit != nil {
		return c.editStatus()
	}
	if c.rackErr() != "" {
		return "rack: " + c.rackErr()
	}
	i := c.statusControl()
	// Without a Chrome there is no tooltip: the page's title for what is
	// under the pointer goes on the status line instead.
	title := ""
	if c.chrome == nil && c.pointerOver {
		title = c.pageTitleAt(c.pointerAt)
	}
	if i < 0 {
		if title != "" {
			return title
		}
		if touchFirst {
			return touchHint
		}
		return "drag a knob up or down (Shift: fine), wheel to step, click a legend for the next control in its cell, Ctrl+click to reset, Enter to type a value · M model · L look · T text · +/- zoom, 0 fit · arrows, wheel or drag to scroll · Ctrl+C or Q stops the rack"
	}
	ctl := &c.surf.Controls[i]
	value := ctl.Value
	if f := c.drag.option(); f != nil {
		value = f.value
	}
	msg := fmt.Sprintf("%s · %s = %s", ctl.Module, ctl.Label, value)
	if ctl.IsSelect {
		msg += fmt.Sprintf("  [%s]", strings.Join(ctl.Options, " "))
	} else if !ctl.IsSwitch && !ctl.IsText && ctl.Max > ctl.Min {
		msg += fmt.Sprintf("  (%g .. %g)", ctl.Min, ctl.Max)
	}
	msg += "   " + ctl.ID
	if ctl.Loc != "" {
		msg += " @" + ctl.Loc
	}
	if title != "" {
		msg += "   " + title
	}
	return msg
}

// statusControl is the control the status line is about: the one being
// turned, or the one under the pointer.
func (c *Canvas) statusControl() int {
	if c.dragTurning() {
		return c.drag.control
	}
	if c.hover < 0 || c.hover >= len(c.surf.Layout.Cells) {
		return -1
	}
	if c.surf.Layout.Cells[c.hover].Kind == controlsurface.CellDial {
		return c.surf.Shown(c.hover)
	}
	return c.hoverControl
}

func (c *Canvas) drawStatus(msg string) {
	fill(c.Image, c.status, colorStatus)
	at := image.Pt(c.status.Min.X+int(6*c.baseScale), c.status.Min.Y+int(3*c.baseScale))
	c.faces.faceAt(11*c.baseScale, false).draw(c.Image, at, colorSilkscreen, msg, c.status)
	c.drawnStatus = msg
}

func (c *Canvas) drawScene() {
	r := c.scenePane
	c.sceneFresh = false
	// A floating panel's window sits over the model, which goes round it.
	for _, part := range rectRing(r, c.panelCover) {
		if c.scene == nil || c.scene.Rect.Dx() == 0 || c.scene.Rect.Dy() == 0 {
			fill(c.Image, part, colorScene)
		} else {
			scaleBilinear(c.Image, r, c.scene, part)
		}
	}
	if c.sceneErr != "" {
		c.faces.faceAt(12*c.baseScale, false).draw(c.Image, r.Min.Add(image.Pt(8, 8)), colorTitle, "model: "+c.sceneErr, r)
	}
}
