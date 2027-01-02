//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"slices"

	"github.com/0magnet/chaosrack/pkg/videodeck"
)

// A click on a face of the Video Solids with FACES on models has what is on it be on the
// input at the knobs: a station is heard and on the monitor, and a model is there with its
// knobs. A drag from a face turns the solid, as ever.

type facePressing struct {
	x, y, at float64
	down     bool
}

var facePress facePressing

// A press that goes farther or lasts longer than this, in pixels and ms, is a drag.
const (
	facePressFar  = 6
	facePressLong = 500
)

func (p *facePressing) begin(x, y float64) {
	*p = facePressing{x: x, y: y, at: perfNowMS(), down: true}
}

func (p *facePressing) end(x, y float64) {
	down := p.down
	p.down = false
	if !down || math.Hypot(x-p.x, y-p.y) > facePressFar || perfNowMS()-p.at > facePressLong {
		return
	}
	if run.selectedMode != modelVideoCube.Key || videoCubeShows() != VideoCubeModels || !rackPowered() {
		return
	}
	cx, cy, w, h, ok := canvasPoint(x, y)
	if !ok {
		return
	}
	solid := videoSolidNow()
	if face, on := solid.FaceAt(viewTurn(), measureProject(float64(w), float64(h)), float64(cx), float64(cy)); on {
		faceTake(FacesShown(solid.Faces(), int(videoCubeKnob(VideoCubeStations)+0.5))[face])
	}
}

// faceTake puts what a face shows on the input at the knobs.
func faceTake(f FaceShown) {
	if f.TV && f.Station < len(faceStations.on) {
		s := faceStations.on[f.Station]
		at := slices.IndexFunc(video.tv.shown, func(c videoClip) bool { return c.url == s.station.url })
		if at >= 0 && s.picture().Truthy() {
			video.bandChoose(videodeck.BandTV)
			video.play(at)
			return
		}
	}
	_ = inPageRack{}.Set(InsideModel, FaceModels[f.Model]) //nolint:errcheck // one of its positions
}
