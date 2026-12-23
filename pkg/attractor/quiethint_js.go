//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/racklink"
)

// quietNote is what a sound model needs, written low on the stage while it
// hears nothing.
var quietNote struct {
	hint  QuietHint
	shown string
	el    js.Value
	l, r  []float32
}

// quietNoteStep looks for a sound, the given sixtieths of a second after the
// last look, and writes or clears the note.
func quietNoteStep(frames float64) {
	q := &quietNote
	mode := run.selectedMode
	peak := float32(1)
	if !opening.off && ModelOf(mode).Needs != "" {
		if q.l == nil {
			q.l, q.r = make([]float32, 2048), make([]float32, 2048)
		}
		aud.rackBus().TimeDomainStereo(q.l, q.r)
		peak = 0
		for i := range q.l {
			peak = max(peak, abs32(q.l[i]), abs32(q.r[i]))
		}
	}
	text := q.hint.Text(mode, float64(peak), frames)
	if text == "" && q.shown == "" {
		return
	}
	if !q.el.Truthy() {
		q.el = dom.Doc.Call("createElement", "div")
		q.el.Set("id", "quiet-note")
		q.el.Get("style").Set("cssText", gridLabelCSS+";color:#ebeef5;pointer-events:none;z-index:2147482000")
		dom.Body.Call("appendChild", q.el)
	}
	if text != q.shown {
		q.shown = text
		q.el.Set("textContent", text)
		display := "none"
		if text != "" {
			display = "block"
		}
		q.el.Get("style").Set("display", display)
	}
	if text != "" {
		captionPlace(q.el, racklink.Caption{Size: 1})
		// Not smaller than can be read on a stage a phone has left.
		size := max(12, 0.055*(stage.y1-stage.y0)*winH())
		q.el.Get("style").Set("fontSize", cssPX(min(size, 22)))
		q.el.Get("style").Set("whiteSpace", "normal")
	}
}
