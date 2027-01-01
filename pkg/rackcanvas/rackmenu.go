package rackcanvas

import (
	"image"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/0magnet/progterm/glterm"

	"github.com/0magnet/chaosrack/pkg/controlhand"
	"github.com/0magnet/chaosrack/pkg/rackedit"
)

// The menus of the right button, and of a finger that rests: on the rack, what opens the
// rack editor and puts the bay there away, and on the model, which layer the hand and the
// knobs have.

// RackLayered is a rack whose model can have another one inside. *rackhost.Rack is one.
type RackLayered interface {
	// SceneLayers are the layers of the model on the screen.
	SceneLayers() []rackedit.Layer
	// SceneLayerSet has the hand and the knobs be of layer.
	SceneLayerSet(layer string) error
}

const (
	menuRow  = 30
	menuWide = 190
	// menuHold is how long a finger rests for a menu, and menuSlop how far it may stray.
	menuHold = 600 * time.Millisecond
	menuSlop = 8
)

// menuLayer is what the button of a layer does.
const menuLayer = "layer"

// menuHeading is over the layers.
const menuHeading = "Mouse and knobs on layer"

// menuEntry is a line of a menu: a button, or a heading, which says nothing that it does.
type menuEntry struct {
	editorButtonAt
	dead bool
	rule bool // a line over it
}

// rackMenu is a menu while it is open.
type rackMenu struct {
	overlay
	rack    RackEdited
	entries []menuEntry
	at      image.Point // where it was asked for
	pointer image.Point
	pressed bool
}

// menuOpen opens the menu of the rack, or with scene of the model, at x, y of the image,
// and reports whether there is one.
func (c *Canvas) menuOpen(x, y float64, scene bool) bool {
	rack, ok := c.rackEdited()
	if !ok {
		return false
	}
	st := rack.RackEdit(rackedit.Look, "", "")
	if len(st.Bays) == 0 {
		return false
	}
	m := &rackMenu{rack: rack, at: image.Pt(int(x), int(y))}
	m.pointer = m.at
	edit := menuEntry{editorButtonAt: editorButtonAt{text: "Edit the rack…", what: rackedit.Open}}
	if scene {
		if layers := c.sceneLayers(); len(layers) > 1 {
			m.entries = append(m.entries, menuEntry{editorButtonAt: editorButtonAt{text: menuHeading}})
			for _, l := range layers {
				m.entries = append(m.entries, menuEntry{editorButtonAt: editorButtonAt{text: l.Text, what: menuLayer, key: l.Layer, on: l.On}, dead: l.Dead})
			}
			edit.rule = true
		}
		m.entries = append(m.entries, edit)
	} else {
		bay := ""
		if !c.phone.on {
			bay = rack.RackBayAt(c.deviceToPage(x, y))
		}
		m.entries = append([]menuEntry{edit}, menuOfBay(&st, bay)...)
	}
	c.menu = m
	c.drag = dragState{}
	return true
}

// menuOfBay is what the rack's menu has for the bay key, and for the whole rack.
func menuOfBay(st *rackedit.State, key string) (out []menuEntry) {
	add := func(text, what, key string) {
		out = append(out, menuEntry{editorButtonAt: editorButtonAt{text: text, what: what, key: key}})
	}
	if b, ok := st.Bay(key); ok && !b.Away && len(st.Shown()) > 1 {
		add("Put bay "+strconv.Itoa(b.Number)+" away", rackedit.Away, b.Key)
	}
	if !st.Standard {
		add("Standard rack", rackedit.Standard, "")
	}
	for _, s := range st.Setups {
		if s != st.Name {
			add("Setup: "+s, rackedit.Load, s)
		}
	}
	return out
}

// sceneLayers are the layers of the model on the screen, if the rack says.
func (c *Canvas) sceneLayers() []rackedit.Layer {
	if r, ok := c.surf.Rack().(RackLayered); ok {
		return r.SceneLayers()
	}
	return nil
}

func (c *Canvas) menuClose() {
	c.menu = nil
	c.overlayGone()
}

// menuPress opens the menu for a press of the right button, and reports whether it did.
func (c *Canvas) menuPress(e glterm.MouseEvent) bool {
	x, y := float64(e.X), float64(e.Y)
	scene := c.onScene(x, y) || c.onFront(x, y)
	if e.Button != glterm.ButtonRight || e.Action != glterm.Press || !scene && !c.pointerAt.In(c.rack) || !c.menuOpen(x, y, scene) {
		return false
	}
	c.editClose()
	c.touched, c.held[int(e.Button)] = true, true
	return true
}

// onFront reports whether x, y is on bare panel that the front of the model is over.
func (c *Canvas) onFront(x, y float64) bool {
	fr, ok := c.chrome.(Fronted)
	return ok && c.sceneActor != nil && c.pageOn() && c.pointerAt.In(c.rack) && fr.FrontShown() && c.pageControlAt(c.deviceToPage(x, y)) < 0
}

// menuPointer is the pointer while a menu is open.
func (c *Canvas) menuPointer(ev glterm.MouseEvent) {
	m := c.menu
	m.pointer, m.stale = image.Pt(int(ev.X), int(ev.Y)), true
	switch {
	case ev.Button == glterm.WheelUp || ev.Button == glterm.WheelDown:
	case ev.Action == glterm.Press:
		c.held[int(ev.Button)] = true
		if m.pressed = m.pointer.In(m.area); !m.pressed {
			c.menuClose()
		}
	case ev.Action == glterm.Release:
		delete(c.held, int(ev.Button))
		i := slices.IndexFunc(m.entries, func(e menuEntry) bool { return m.pointer.In(e.rect) })
		if ev.Button != glterm.ButtonLeft || !m.pressed || i < 0 || m.entries[i].dead || m.entries[i].what == "" {
			return
		}
		c.menuClose()
		c.menuAct(m, &m.entries[i])
	}
}

// menuAct does what an entry says.
func (c *Canvas) menuAct(m *rackMenu, e *menuEntry) {
	switch e.what {
	case rackedit.Open:
		c.RackEditorOpen()
	case menuLayer:
		if r, ok := c.surf.Rack().(RackLayered); ok {
			if err := r.SceneLayerSet(e.key); err != nil {
				c.errText = err.Error()
			}
		}
	default:
		st := m.rack.RackEdit(e.what, e.key, "")
		if c.editor != nil {
			c.editorTake(st)
		}
	}
}

// menuHoldRun opens the menu under a finger that has rested on bare panel, or on a model
// with another one inside.
func (c *Canvas) menuHoldRun(now time.Time) {
	if !c.menuHolds() || now.Sub(c.drag.pressed) < menuHold {
		return
	}
	at, scene := c.drag.start, c.drag.scene
	c.drag.pressed = time.Time{}
	if layers := c.sceneLayers(); scene && (len(layers) < 2 || layers[1].Dead) {
		return // it rests there to play the model
	}
	if scene {
		c.sceneAct(at[0], at[1], "up", 0)
	}
	c.menuOpen(at[0], at[1], scene)
}

// menuHolds reports whether a finger rests where that may open a menu.
func (c *Canvas) menuHolds() bool {
	return c.menu == nil && c.finger && c.drag.active && (c.drag.pan || c.drag.scene) && !c.drag.moved && !c.drag.pressed.IsZero()
}

// menuStray ends the wait for a finger on the model that has moved to x, y.
func (c *Canvas) menuStray(x, y float64) {
	if math.Hypot(x-c.drag.start[0], y-c.drag.start[1]) > menuSlop*c.baseScale {
		c.drag.pressed = time.Time{}
	}
}

// menuDraw brings the menu's picture up to date.
func (c *Canvas) menuDraw() {
	m := c.menu
	if area := c.menuPlace(); area != m.area || m.scale != c.baseScale {
		m.area, m.scale, m.stale = area, c.baseScale, true
	}
	c.overlayPaint(&m.overlay, c.menuPaint)
}

// menuPlace lays the entries out from where the menu was asked for, inside the window.
func (c *Canvas) menuPlace() image.Rectangle {
	m, bs, in := c.menu, c.baseScale, c.Image.Rect
	face := c.faces.faceOf("chakra", (editorText+1)*bs, false)
	row, pad, wide := int(menuRow*bs), int(4*bs), int(menuWide*bs)
	if c.finger {
		row = int(controlhand.FingerRowHeight * bs)
	}
	high := 2 * pad
	for i := range m.entries {
		e := &m.entries[i]
		wide = max(wide, face.width(e.text)+int(38*bs))
		h := row
		if e.what == "" {
			h = int(22 * bs)
		}
		if e.rule {
			high += 2 * pad
		}
		e.rect = image.Rect(pad, high-pad, 0, high-pad+h)
		high += h
	}
	size := image.Pt(wide+2*pad, high)
	at := image.Pt(max(in.Min.X, min(m.at.X, in.Max.X-size.X)), max(in.Min.Y, min(m.at.Y, in.Max.Y-size.Y)))
	for i := range m.entries {
		r := &m.entries[i].rect
		r.Max.X = pad + wide
		*r = r.Add(at)
	}
	return image.Rectangle{Min: at, Max: at.Add(size)}
}

func (c *Canvas) menuPaint() {
	m, bs := c.menu, c.baseScale
	line := max(1, int(bs))
	face, small := c.faces.faceOf("chakra", (editorText+1)*bs, false), c.faces.faceOf("chakra", (editorText-1)*bs, false)
	fill(c.Image, m.area, colorEditorGround)
	frame(c.Image, m.area, line, colorEditorLine, m.area)
	for i := range m.entries {
		e := &m.entries[i]
		use, ink, x := face, colorEditorInk, e.rect.Min.X+int(24*bs)
		switch {
		case e.what == "":
			use, ink, x = small, colorEditorFaint, e.rect.Min.X+int(10*bs)
		case e.dead:
			ink = colorEditorFaint
		case m.pointer.In(e.rect):
			fill(c.Image, e.rect, colorEditorMain)
		}
		if e.rule {
			y := e.rect.Min.Y - int(4*bs)
			fill(c.Image, image.Rect(e.rect.Min.X, y, e.rect.Max.X, y+line), colorEditorLine)
		}
		if e.on {
			mid := image.Pt(e.rect.Min.X+int(13*bs), (e.rect.Min.Y+e.rect.Max.Y)/2)
			r := int(3 * bs)
			fill(c.Image, image.Rectangle{Min: mid.Sub(image.Pt(r, r)), Max: mid.Add(image.Pt(r, r))}, colorEditorMark)
		}
		use.draw(c.Image, image.Pt(x, e.rect.Min.Y+(e.rect.Dy()-use.height())/2), ink, e.text, e.rect)
	}
}
