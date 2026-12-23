//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/go-gl/mathgl/mgl32"
)

// beadGrab is dragging a dot of the Rubber Bands: a press on one takes it, and
// one off them turns the view as ever.
type beadGrab struct {
	held  bool
	bead  int
	depth float32 // the clip depth it was taken at, which it keeps
}

var beadHand beadGrab

// beadReach is how far from a dot a press still takes it, in pixels.
const beadReach = 30

// beadBands is the Rubber Bands on the screen, if they are and are not in a
// grid.
func beadBands() (rubberBands, bool) {
	if run.selectedMode != modelRubberBands.Key || viewSplit() {
		return rubberBands{}, false
	}
	b, ok := surfaceModes[modelRubberBands.Key].figure.(rubberBands)
	return b, ok
}

// hit is the dot nearest the pointer, if one is near enough.
func (g *beadGrab) hit(clientX, clientY float64) (bead int, depth float32, ok bool) {
	b, ok := beadBands()
	if !ok {
		return 0, 0, false
	}
	px, py, w, h, ok := canvasPoint(clientX, clientY)
	if !ok {
		return 0, 0, false
	}
	mvp := mvpNow()
	best := float32(beadReach * beadReach)
	ok = false
	for i, p := range b.BeadsShown() {
		c := mvp.Mul4x1(mgl32.Vec4{float32(p[0]), float32(p[1]), float32(p[2]), 1})
		if c.W() <= 0 {
			continue
		}
		dx := (c.X()/c.W()*0.5+0.5)*w - px
		dy := (0.5-c.Y()/c.W()*0.5)*h - py
		if d := dx*dx + dy*dy; d < best {
			best, bead, depth, ok = d, i, c.Z()/c.W(), true
		}
	}
	return bead, depth, ok
}

// take takes hold of a dot, if the press was on one.
func (g *beadGrab) take(clientX, clientY float64) bool {
	bead, depth, ok := g.hit(clientX, clientY)
	if !ok {
		return false
	}
	g.held, g.bead, g.depth = true, bead, depth
	g.move(clientX, clientY)
	setCanvasCursor("grabbing")
	return true
}

// move brings the dot in hand to the pointer.
func (g *beadGrab) move(clientX, clientY float64) {
	b, ok := beadBands()
	if !g.held || !ok {
		return
	}
	px, py, w, h, ok := canvasPoint(clientX, clientY)
	if !ok {
		return
	}
	p := mvpNow().Inv().Mul4x1(mgl32.Vec4{px/w*2 - 1, 1 - py/h*2, g.depth, 1})
	if p.W() == 0 {
		return
	}
	b.Drag(g.bead, [3]float64{float64(p.X() / p.W()), float64(p.Y() / p.W()), float64(p.Z() / p.W())})
}

// letGo leaves the dot where it is.
func (g *beadGrab) letGo() {
	if !g.held {
		return
	}
	g.held = false
	if b, ok := surfaceModes[modelRubberBands.Key].figure.(rubberBands); ok {
		b.Drop()
	}
	setCanvasCursor("")
}

// hover shows a hand over a dot. It reports whether the model has dots to
// take, so that no other cursor is due.
func (g *beadGrab) hover(clientX, clientY float64) bool {
	if _, ok := beadBands(); !ok {
		return false
	}
	name := ""
	if _, _, ok := g.hit(clientX, clientY); ok && !dragging {
		name = "grab"
	}
	setCanvasCursor(name)
	return true
}

// mouseMoved takes a mouse's move for the dot in hand, if there is one.
func (g *beadGrab) mouseMoved(e js.Value) bool {
	if !g.held {
		return false
	}
	if e.Get("buttons").Float() == 0 {
		g.letGo()
	} else {
		g.move(e.Get("clientX").Float(), e.Get("clientY").Float())
	}
	return true
}

// touchMoved is mouseMoved for a finger.
func (g *beadGrab) touchMoved(e js.Value) bool {
	if !g.held {
		return false
	}
	touches := e.Get("touches")
	if touches.Get("length").Int() == 0 {
		g.letGo()
		return true
	}
	e.Call("preventDefault")
	t := touches.Index(0)
	g.move(t.Get("clientX").Float(), t.Get("clientY").Float())
	return true
}
