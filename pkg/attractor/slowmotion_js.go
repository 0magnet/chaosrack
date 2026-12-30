//go:build js && wasm && !canvasonly

package attractor

import (
	"errors"
	"fmt"
	"math"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/racklink"
)

// The page's side of pkg/rackmcp's slow_motion. Each frame drawn is copied,
// small, onto its own cell of one canvas, which stays on the GPU: nothing is
// read back until the recording is over, so watching does not hold the page up.
var _ racklink.PageSlowMotioner = inPageRack{}

const (
	// slowPitch is what a cell's sides are a multiple of, a JPEG's blocks, so
	// two frames alike stay alike in one.
	slowPitch = 16
	// slowPixels is the most the canvas holds, about 64 MB on the GPU.
	slowPixels = 16 << 20
	// slowWidth is about how wide the canvas is.
	slowWidth = 5120
	// slowAnswer is the longest picture answered as a PNG: the rack link takes
	// 16 MiB a message.
	slowAnswer = 10 << 20
)

// slowMotioning is a recording of every frame.
type slowMotioning struct {
	on     bool
	canvas js.Value
	ctx    js.Value
	box    [4]float64 // the part of the scene's canvas that is copied
	most   int
	kept   racklink.SlowMotion
}

var slowMotion slowMotioning

// frame keeps the frame just drawn, while a recording runs. It is called in
// the frame's own turn, while its picture is still in the canvas.
func (s *slowMotioning) frame() {
	if s.on && len(s.kept.MS) < s.most {
		s.copied()
	}
}

func (s *slowMotioning) copied() {
	k, i := &s.kept, len(s.kept.MS)
	s.ctx.Call("drawImage", dom.Doc.Call("getElementById", "gocanvas"), s.box[0], s.box[1], s.box[2], s.box[3],
		i%k.Columns*k.PitchW, i/k.Columns*k.PitchH, k.W, k.H)
	k.MS = append(k.MS, frameNowMs)
	at := 0.0
	if sharedAudioCtx.Truthy() {
		at = sharedAudioCtx.Get("currentTime").Float()
	}
	k.Audio = append(k.Audio, at)
	scale := 1 / (math.Max(float64(view.defaultDist), 1e-3) * ViewTan)
	if OnTube(run.selectedMode) {
		scale = 1
		if modelListens(run.selectedMode) {
			scale = 1 / max(float64(soundView.shown), 1e-6)
		}
	}
	k.Camera = append(k.Camera, scale)
}

// SlowMotionStart keeps every frame drawn from now for seconds, w by h.
func (inPageRack) SlowMotionStart(seconds float64, w, h int) error {
	var box [4]float64
	if _, err := fmt.Sscanf(picCall(fmt.Sprintf("window.__rackpic.sceneBox(%d, %d, 1)", w, h)), "%g %g %g %g", &box[0], &box[1], &box[2], &box[3]); err != nil {
		return errors.New("the page has no scene to keep")
	}
	// Room for the display's frames, and some over for one faster than its
	// recent frames say.
	every := 1000.0 / 60
	if ms := (inPageRack{}).Measures()["frame/ms_mean"]; ms > 1 {
		every = min(every, ms)
	}
	most := int(seconds*1000/every*1.25) + 8
	pitch := func(n int) int { return (n + slowPitch - 1) / slowPitch * slowPitch }
	for most*pitch(w)*pitch(h) > slowPixels && w > 2*slowPitch {
		w, h = w*9/10, h*9/10
	}
	s := &slowMotion
	*s = slowMotioning{box: box, most: most}
	s.kept = racklink.SlowMotion{W: w, H: h, PitchW: pitch(w), PitchH: pitch(h), Columns: max(slowWidth/pitch(w), 1),
		MS: make([]float64, 0, most), Audio: make([]float64, 0, most), Camera: make([]float64, 0, most)}
	s.canvas = dom.Doc.Call("createElement", "canvas")
	s.canvas.Set("width", s.kept.Columns*s.kept.PitchW)
	s.canvas.Set("height", (most+s.kept.Columns-1)/s.kept.Columns*s.kept.PitchH)
	opts := js.Global().Get("Object").New()
	opts.Set("alpha", false) // begins black
	s.ctx = s.canvas.Call("getContext", "2d", opts)
	if !s.ctx.Truthy() {
		*s = slowMotioning{}
		return errors.New("the page has no canvas to keep its frames on")
	}
	s.ctx.Set("imageSmoothingQuality", "high")
	s.on = true
	return nil
}

// SlowMotionStop ends the recording and answers its frames, once they are read
// back and packed: that is left to the browser, which does it while the page
// goes on drawing, and until then the answer is Pending.
func (inPageRack) SlowMotionStop() (racklink.SlowMotion, error) {
	s := &slowMotion
	switch {
	case s.on:
		s.on = false
		s.pack("image/png")
	case !s.canvas.Truthy():
		return racklink.SlowMotion{}, errors.New("no slow motion is being recorded")
	}
	if s.kept.Sheet == "" {
		return racklink.SlowMotion{Pending: true}, nil
	}
	kept := s.kept
	s.canvas.Set("width", 0) // its memory, now
	*s = slowMotioning{}
	return kept, nil
}

// pack has the browser write the canvas as a picture of a type into kept.
func (s *slowMotioning) pack(as string) {
	reader, canvas := js.Global().Get("FileReader").New(), s.canvas
	var packed, read js.Func
	packed = js.FuncOf(func(_ js.Value, a []js.Value) any {
		packed.Release()
		reader.Call("readAsDataURL", a[0])
		return nil
	})
	read = js.FuncOf(func(js.Value, []js.Value) any {
		read.Release()
		if !s.canvas.Equal(canvas) {
			return nil // another recording has begun
		}
		sheet := reader.Get("result").String()
		if len(sheet) > slowAnswer && as == "image/png" {
			s.pack("image/jpeg")
			return nil
		}
		s.kept.Sheet = sheet
		return nil
	})
	reader.Set("onloadend", read)
	canvas.Call("toBlob", packed, as, 0.92)
}
