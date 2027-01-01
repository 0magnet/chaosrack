//go:build js && wasm && !canvasonly

package attractor

// The model rows' monitors.
//
// Every category row has a screen on its left (rackcategory_js.go). The rack
// draws ONE model, so at most one of those screens can have a picture: the
// row that is driving shows the model, and the rest stand by. That is not a
// compromise, it is what a rack of instruments looks like — the one patched
// to the output has a picture and the others are powered and idle.
//
// The picture is beside the knobs it answers to, which is the point. The main
// canvas is behind the panel and is usually covered by it, scrolled away
// from, or letterboxed into a corner by the drawer; a panel-mounted screen is
// where your hands are.
//
// It is a MONITOR and not a second renderer: a copy out of the model's own
// drawing buffer ten times a second, the rate and the mechanism the Record
// monitor uses and for the reason given there. Every screen is also behind a
// power switch and a viewport check, so one nobody is looking at costs
// nothing — see screenpower_js.go.

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
)

// rowMonFPS is how often the live monitor redraws. Ten, as the Record
// monitor's does, and for the reason recPreviewFPS gives.
const rowMonFPS = 10

// rowMonPower is a screen's power state, one per category, keyed by label.
// Built lazily because the rows are built after the boot wiring runs.
var rowMonPower = map[string]*screenPower{}

// rowMonBlanked remembers which standby screens have had their one dark
// frame, so a row that is not driving costs one paint and then nothing.
var rowMonBlanked = map[string]bool{}

// rowMonScreens are the monitors' canvases and their 2D contexts, by switch
// id, kept between frames: looking each up again ten times a second was a new
// JS object for Go to finalize every time, and enough of those set off
// TinyGo's collections.
var rowMonScreens = map[string]*rowMonScreen{}

type rowMonScreen struct{ cv, ctx js.Value }

// canvas is the monitor with id and its context, found again if the one kept
// has left the page.
func (s *rowMonScreen) canvas(id string) (cv, ctx js.Value) {
	prev := s.cv
	cv = dom.ByID(&s.cv, id)
	if !cv.Truthy() {
		return cv, js.Undefined()
	}
	if !s.ctx.Truthy() || !cv.Equal(prev) {
		s.ctx = cv.Call("getContext", "2d")
	}
	return cv, s.ctx
}

// rowMonWidth is each caption's width in the monitors' one font, measured once.
var rowMonWidth = map[string]float64{}

// wireRowMonitors starts the bay monitors. Safe to call before the bays
// exist, and safe to call again.
func wireRowMonitors() {
	if !dom.Doc.Truthy() {
		return
	}
	for _, b := range rackBays {
		id := bayMonSwitchID(b.Label, b.N)
		p := &screenPower{switchID: id}
		rowMonPower[id] = p
		if sw := dom.Doc.Call("getElementById", id); sw.Truthy() {
			key := id
			dom.On(sw, "change", func(js.Value, []js.Value) any {
				p.invalidate()
				rowMonBlanked[key] = false
				return nil
			})
		}
	}
	wireMonitorHands()
	tick := dom.FuncOf(func(js.Value, []js.Value) any {
		if rackPowered() {
			drawRowMonitors()
		}
		return nil
	})
	js.Global().Call("setInterval", tick, 1000/rowMonFPS)
	drawRowMonitors()
}

// drawRowMonitors paints one frame: the driving bay's screen gets the model,
// and any screen that has just stopped driving gets its one dark frame.
func drawRowMonitors() {
	if !dom.Doc.Truthy() {
		return
	}
	live := bayOf(run.selectedMode)
	for _, b := range rackBays {
		key := bayMonSwitchID(b.Label, b.N)
		s := rowMonScreens[key]
		if s == nil {
			s = &rowMonScreen{}
			rowMonScreens[key] = s
		}
		cv, ctx := s.canvas(bayMonitorID(b.Label, b.N))
		if !cv.Truthy() || !ctx.Truthy() {
			continue
		}
		p := rowMonPower[key]
		if p == nil {
			continue
		}
		driving := !run.stopped && live != nil && live.Label == b.Label && live.N == b.N
		// A standby screen is not off — it is powered and showing nothing,
		// which is one paint and then silence until it is driving again.
		// MODEL's OFF puts every screen here.
		if !driving || !p.on(cv) {
			if !rowMonBlanked[key] {
				rowMonStandby(cv, ctx, b)
				rowMonBlanked[key] = true
			}
			continue
		}
		rowMonBlanked[key] = false
		drawRowMonitor(cv, ctx)
	}
}

// rowMonDark is the face of a screen with no picture on it.
const rowMonDark = "#05070a"

// drawRowMonitor paints the model onto one screen.
func drawRowMonitor(cv, ctx js.Value) {
	pw := cv.Get("width").Float()
	ph := cv.Get("height").Float()
	ctx.Set("fillStyle", rowMonDark)
	ctx.Call("fillRect", 0, 0, pw, ph)

	// Recurrence's model is on the main canvas already; with the head's TREND
	// switch on, this screen carries the history of RR, DET and LAM instead,
	// captioned with what the plot is of (rqaseries_js.go).
	if rqaTrendShown() {
		rqa.drawOnMonitor(ctx, pw, ph)
		rowMonID(ctx, ph, "RQA · "+rqaSource())
		return
	}

	canvas := modelCanvas()
	if !canvas.Truthy() {
		return
	}
	// The stage, where the model is drawn, not the canvas behind the panel.
	sx, sy, sw, sh := stageOn(canvas.Get("width").Float(), canvas.Get("height").Float())
	if sw < 1 || sh < 1 {
		return
	}
	// Fit, not fill. A monitor that stretched its picture would make every
	// model the shape of the monitor, which is the one thing a picture of a
	// three-dimensional figure must not do — the Record monitor letterboxes
	// for the same reason and says so there.
	k := pw / sw
	if ky := ph / sh; ky < k {
		k = ky
	}
	dw, dh := sw*k, sh*k
	ctx.Call("drawImage", near.captureCanvas(canvas),
		sx, sy, sw, sh, (pw-dw)/2, (ph-dh)/2, dw, dh)
	rowMonID(ctx, ph, modeLabel(run.selectedMode))
}

// rowMonStandby paints the dark face of a screen that is not driving, with
// the model its row would play burned in — which is the whole reason a
// standby screen is worth having rather than blank glass.
func rowMonStandby(cv, ctx js.Value, b bayRecord) {
	pw := cv.Get("width").Float()
	ph := cv.Get("height").Float()
	ctx.Set("fillStyle", rowMonDark)
	ctx.Call("fillRect", 0, 0, pw, ph)

	// The generator this bay is SET to, not the one it is playing — a bay
	// on standby is not playing anything, and what is worth knowing about
	// it is what comes back when you turn it on.
	name := modeLabel(bayModelOf(b))
	ctx.Set("font", "10px ui-monospace, monospace")
	ctx.Set("textAlign", "center")
	ctx.Set("textBaseline", "middle")
	ctx.Set("fillStyle", "#2a4a3a")
	ctx.Call("fillText", "STANDBY", pw/2, ph/2-7)
	if name != "" {
		ctx.Set("fillStyle", "#3a6a52")
		ctx.Call("fillText", name, pw/2, ph/2+8)
	}
	ctx.Set("textAlign", "left")
}

// rowMonID burns the running model's name into the bottom of the picture.
//
// A studio monitor carries a source ID for the reason this one does: a wall
// of them all showing pictures is unreadable without one, and these sit in a
// rack of rows that each name a category and not a model. Burned into the
// picture rather than printed beside it, the way an under-monitor display
// is, because it belongs to the signal and not to the furniture —
// drawRecOSD's own argument.
func rowMonID(ctx js.Value, ph float64, name string) {
	if name == "" {
		return
	}
	ctx.Set("font", "9px ui-monospace, monospace")
	ctx.Set("textBaseline", "alphabetic")
	w, ok := rowMonWidth[name]
	if !ok {
		w = ctx.Call("measureText", name).Get("width").Float()
		rowMonWidth[name] = w
	}
	ctx.Set("fillStyle", "rgba(0,0,0,0.55)")
	ctx.Call("fillRect", 0, ph-13, w+10, 13)
	ctx.Set("fillStyle", "#8fe3b0")
	ctx.Call("fillText", name, 5, ph-4)
}
