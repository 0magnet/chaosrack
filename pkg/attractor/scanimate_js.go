//go:build js && wasm && !canvasonly

package attractor

import (
	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The Scanimate on the page (scanimate.go): its raster drawn anew each frame as a
// beam's path is, each point as bright as the picture there.

// scanimatePage is the model, and what its controls write.
type scanimatePage struct {
	Scanimate
	knobs  map[string]*float32
	last   float64 // the frame it was last drawn in
	fitted bool
}

var scanimates = scanimatePage{knobs: func() map[string]*float32 {
	out := map[string]*float32{}
	for _, k := range modelScanimate.Knobs {
		v := k.Def
		out[k.ID] = &v
	}
	return out
}()}

func (s *scanimatePage) knob(id string) float64 { return float64(*s.knobs[id]) }

// generate draws the picture there is now. A Grid's cells run it once each.
func (s *scanimatePage) generate() {
	if frameNowMs != s.last {
		seconds := min(max(frameNowMs-s.last, 0)/1000, 0.25)
		if s.last = frameNowMs; run.paused {
			seconds = 0
		}
		s.Step(seconds, s.knob)
	}
	source := style.gradientSource
	s.Draw(ScanimateFrame{Words: ftext.str, Picture: s.picture, Sound: stages.window, Rate: takensSourceRate(), Source: source}, s.knob)
	sim.centerOffset, sim.centerReady = [3]float32{}, true
	gpu.setGradientRange(-VideoPlaneHalfW, VideoPlaneHalfW, -VideoPlaneHalfH, VideoPlaneHalfH, -1, 1)
	gpu.ownColorsNext = SourcePictured(source) == linedraw.CameraSource
	gpu.uploadPath(s.Vertices, s.Lights)
	if !s.fitted {
		s.fitted = true
		view.fitOverride = VideoPlaneHalfW
		view.autoFitCamera()
	}
}

// picture is the Video bay's, or the test picture with the line that says how to put
// something on.
func (s *scanimatePage) picture() *videoin.Frame {
	f, live := cam.picture()
	if !live {
		cam.offSay(modelScanimate.Label)
	}
	return f
}
