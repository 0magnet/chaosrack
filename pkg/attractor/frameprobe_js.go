//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/frametrace"
	"github.com/0magnet/chaosrack/pkg/racklink"
)

// The page's side of pkg/rackmcp's smoothness_probe: every frame's rAF time
// and what happened between frames, on performance.now's clock, while an
// agent records.
var _ racklink.PageFrameProber = inPageRack{}

// frameProbe is the recording, and frameProbeHidden the listener that tells
// it the tab was hidden.
var (
	frameProbe       frametrace.Recorder
	frameProbeHidden js.Func
)

// perfNowMS is performance.now(), the clock rAF's times are on.
func perfNowMS() float64 { return js.Global().Get("performance").Call("now").Float() }

// frameProbeFrame records the frame drawn at the rAF time nowMs.
func frameProbeFrame(nowMs float64) {
	if frameProbe.On() {
		frameProbe.Frame(nowMs, dom.Doc.Get("visibilityState").String() != "visible")
	}
}

// frameProbeEvent records what happened, kind and what, now.
func frameProbeEvent(kind, what string) {
	if frameProbe.On() {
		frameProbe.Event(perfNowMS(), kind, what)
	}
}

// frameProbeTimed records what happened from startMS to now, as kind and
// what.
func frameProbeTimed(startMS float64, kind, what string) {
	if frameProbe.On() {
		frameProbe.EventTimed(startMS, perfNowMS(), kind, what)
	}
}

// FrameProbeStart starts recording.
func (inPageRack) FrameProbeStart() error {
	frameProbe.Start(perfNowMS())
	if !frameProbeHidden.Truthy() {
		frameProbeHidden = js.FuncOf(func(js.Value, []js.Value) any {
			frameProbe.Hidden()
			return nil
		})
		dom.Doc.Call("addEventListener", "visibilitychange", frameProbeHidden)
	}
	return nil
}

// FrameProbeStop ends the recording and answers it.
func (inPageRack) FrameProbeStop() (frametrace.Timeline, error) {
	return frameProbe.Stop(perfNowMS(), 0), nil
}
