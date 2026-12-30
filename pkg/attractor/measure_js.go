//go:build js && wasm && !canvasonly

package attractor

// MEASURE: pick points on the figure and measure between them. It is a
// position of the model bank (1.12.3) under the figures of lines.
//
// MODE arms it — dist takes two points, angle three, the middle one the
// vertex — and while it is armed a press that lands near a point that
// matters takes that point instead of turning the view: a figure's centers,
// where its circles and lines meet (solved exactly), its corners, where two
// of its lines cross in space (pkg/measure). A press on empty space still
// turns the view, so the figure can be turned between picks. A ring follows
// the cursor to show which point a press would take.
//
// The first distance measured is the unit, and every one after it is read
// as a ratio to it and named when it is a number worth naming: measure the
// vesica's line of centers and then its chord, and the chord says √3. U
// makes the last distance the unit, 1 forgets the unit, C clears.
//
// What is measured is drawn over the figure on a canvas of its own, each
// frame, through the same matrix as the figure, so it turns with it.

import (
	"fmt"
	"math"
	"strconv"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/measure"
	"github.com/go-gl/mathgl/mgl32"
)

var meas struct {
	Measuring
	scene     measure.Scene
	sceneSeq  uint64
	sceneMode string
	sceneOK   bool

	overlay js.Value
	ctx     js.Value
	drawn   bool // whether the overlay has anything on it to clear
	w, h    float64
}

// measureMode is MODE's position: 0 off, 1 distance, 2 angle.
func measureMode() int {
	if !MeasureServes(run.selectedMode) {
		return 0 // armed, but under a model it does not serve: off
	}
	return max(selectAt("measure-mode"), 0)
}

// measureScene is the figure as measurable, rebuilt when the figure was.
// Only a figure of lines is: a flow's trail is a path, not a construction.
func measureScene() (*measure.Scene, bool) {
	if !gpu.indexMode.Truthy() || !gpu.indexMode.Equal(glctx.Types.Line) || len(gpu.indices) < 2 || len(gpu.verts) < 6 {
		return nil, false
	}
	if meas.sceneOK && meas.sceneSeq == gpu.uploadSeq && meas.sceneMode == run.selectedMode {
		return &meas.scene, true
	}
	v, idx := gpu.verts, gpu.indices
	at := func(i uint16) measure.P {
		k := int(i) * 3
		return measure.P{float64(v[k]), float64(v[k+1]), float64(v[k+2])}
	}
	s := measure.Scene{}
	for i := 0; i+1 < len(idx); i += 2 {
		if int(idx[i])*3+2 < len(v) && int(idx[i+1])*3+2 < len(v) {
			s.Segs = append(s.Segs, [2]measure.P{at(idx[i]), at(idx[i+1])})
		}
	}
	s.Prepare()
	meas.scene, meas.sceneSeq, meas.sceneMode, meas.sceneOK = s, gpu.uploadSeq, run.selectedMode, true
	return &meas.scene, true
}

// measureProject is a point of the figure on the canvas, in CSS pixels,
// through the matrix the figure is drawn with.
func measureProject(w, h float64) measure.Project {
	mvp := mvpNow()
	return func(p measure.P) (float64, float64, bool) {
		c := mvp.Mul4x1(mgl32.Vec4{float32(p[0]), float32(p[1]), float32(p[2]), 1})
		if c.W() <= 0 {
			return 0, 0, false
		}
		x, y := float64(c.X()/c.W()), float64(c.Y()/c.W())
		return (x + 1) / 2 * w, (1 - y) / 2 * h, true
	}
}

// measureSnap is the point a press at the client position would take.
func measureSnap(clientX, clientY float64) (measure.Snapped, bool) {
	if measureMode() == 0 || selectAt("view-n") > 0 {
		return measure.Snapped{}, false
	}
	s, ok := measureScene()
	if !ok {
		return measure.Snapped{}, false
	}
	cx, cy, w, h, ok := canvasPoint(clientX, clientY)
	if !ok {
		return measure.Snapped{}, false
	}
	return s.Snap(float64(cx), float64(cy), measureProject(float64(w), float64(h)), MeasureReach)
}

// measurePick takes the point under a press, if MODE is armed and one is
// near, and reports whether it did, so the press does not also turn the view.
func measurePick(clientX, clientY float64) bool {
	p, ok := measureSnap(clientX, clientY)
	if !ok {
		return false
	}
	meas.Take(p.P, measureMode())
	return true
}

// measureHover moves the ring that shows which point a press would take.
func measureHover(clientX, clientY float64) {
	if measureMode() == 0 {
		meas.Hover(measure.Snapped{}, false)
		return
	}
	p, near := measureSnap(clientX, clientY)
	meas.Hover(p, near)
	if near {
		setCanvasCursor("crosshair")
	} else {
		setCanvasCursor("")
	}
}

// measureModelChanged forgets the measurements: they were of another figure.
func measureModelChanged() {
	if meas.sceneMode != "" && meas.sceneMode != run.selectedMode {
		meas.Clear()
	}
}

// drawMeasureOverlay draws the measurements over the figure, each frame
// while there are any or MODE is armed.
func drawMeasureOverlay() {
	active := meas.Shown(measureMode())
	if !active && !meas.drawn {
		return
	}
	measureModelChanged()
	if !meas.overlay.Truthy() {
		c := dom.Doc.Call("createElement", "canvas")
		c.Set("id", "measure-overlay")
		c.Get("style").Set("cssText", "position:fixed;left:0;top:0;pointer-events:none;z-index:var(--z-crt);")
		dom.Doc.Get("body").Call("appendChild", c)
		meas.overlay, meas.ctx = c, c.Call("getContext", "2d")
	}
	if !glctx.Canvas.Truthy() {
		return
	}
	r := glctx.Canvas.Call("getBoundingClientRect")
	left, top := r.Get("left").Float(), r.Get("top").Float()
	w, h := r.Get("width").Float(), r.Get("height").Float()
	dpr := js.Global().Get("devicePixelRatio").Float()
	st := meas.overlay.Get("style")
	if w != meas.w || h != meas.h {
		meas.overlay.Set("width", int(w*dpr))
		meas.overlay.Set("height", int(h*dpr))
		st.Set("width", strconv.FormatFloat(w, 'f', 1, 64)+"px")
		st.Set("height", strconv.FormatFloat(h, 'f', 1, 64)+"px")
		meas.w, meas.h = w, h
	}
	st.Set("transform", "translate("+strconv.FormatFloat(left, 'f', 1, 64)+"px,"+strconv.FormatFloat(top, 'f', 1, 64)+"px)")
	g := meas.ctx
	g.Call("setTransform", dpr, 0, 0, dpr, 0, 0)
	g.Call("clearRect", 0, 0, w, h)
	meas.drawn = active
	if !active {
		return
	}
	proj := measureProject(w, h)
	g.Set("lineWidth", 1.5)
	g.Set("font", "13px ui-monospace, monospace")
	g.Set("textBaseline", "middle")
	for _, k := range meas.Marks(proj, measureMode()) {
		measureMarkDraw(g, k)
	}
}

// measureMarkDraw draws k with g.
func measureMarkDraw(g js.Value, k MeasureMark) {
	ink := fmt.Sprintf("#%02x%02x%02x", k.Color[0], k.Color[1], k.Color[2])
	switch {
	case k.Text != "":
		g.Set("fillStyle", "rgba(0,0,0,0.65)")
		tw := g.Call("measureText", k.Text).Get("width").Float()
		g.Call("fillRect", k.X-3, k.Y-9, tw+6, 18)
		g.Set("fillStyle", ink)
		g.Call("fillText", k.Text, k.X, k.Y)
	case k.Radius > 0:
		g.Call("beginPath")
		g.Call("arc", k.X, k.Y, k.Radius, 0, 2*math.Pi)
		if k.Filled {
			g.Set("fillStyle", ink)
			g.Call("fill")
			return
		}
		g.Set("strokeStyle", ink)
		g.Call("stroke")
	default:
		g.Set("strokeStyle", ink)
		g.Call("beginPath")
		g.Call("moveTo", k.X, k.Y)
		g.Call("lineTo", k.X1, k.Y1)
		g.Call("stroke")
	}
}

// measureReady is whether the cell's dial, buttons and control are made:
// once, however often the bay is built.
var measureReady bool

// measureCell is MEASURE's cell, ready for the bank: it is a position of
// the model bank, at 1.12.3 under the figures of lines, where Speed is
// under the models with a clock (rackcategory_js.go places it).
func measureCell() js.Value {
	c := dom.Doc.Call("getElementById", "measure-mode-cell")
	if !c.Truthy() || measureReady {
		return c
	}
	measureReady = true
	registerMeasureTrio()
	if sel, h := dom.Doc.Call("getElementById", "measure-mode"), dom.Doc.Call("getElementById", "measure-mode-stack"); sel.Truthy() && h.Truthy() {
		selectorReadout(h, sel, measureModeRing)
	}
	adoptDescControl(ControlDesc{ID: "measure-mode", Label: "measure", IsSelect: true, SelectDef: "0", ResetID: "rst-measure-mode"})
	// Turning it off ends a half-picked measurement; the finished ones stay
	// until C or a change of model.
	dom.On(dom.Doc.Call("getElementById", "measure-mode"), "change", func(js.Value, []js.Value) any {
		meas.Turned()
		if measureMode() == 0 {
			setCanvasCursor("")
		}
		return nil
	})
	return c
}

// measureModeRing is MODE's positions round its dial.
var measureModeRing = []string{"off", "dist", "ang"}

// registerMeasureTrio sets MODE's three buttons, before its cell is wired.
func registerMeasureTrio() {
	// U: the last distance is the unit. 1: forget the unit (the next
	// distance becomes it). C: clear everything measured.
	trioPrograms["measure-mode"] = trioProgram{
		keys:  []string{"U", "1", "C"},
		help:  []string{doc("trio.measure-mode=0"), doc("trio.measure-mode=1"), doc("trio.measure-mode=2")},
		press: meas.Key,
		lit: func() int {
			if meas.Unit() {
				return 0
			}
			return -1
		},
		drive: []string{"measure-mode"},
	}
}
