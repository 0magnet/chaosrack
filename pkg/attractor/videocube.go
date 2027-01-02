package attractor

import (
	"math"
	"slices"

	"github.com/0magnet/chaosrack/pkg/geom"
)

// The Video Solids, which began as the Video Cube: a solid with the Video bay's picture on
// its faces, which opens out (videosolid.go has the others and the channels that stand free).
// A model inside that picture can be seen by a camera behind each face, or through the
// faces as if it stood in the solid.

// The model's knobs.
const (
	VideoCubeFaces = "videocube-faces"
	VideoCubeOpen  = "videocube-open"
	// VideoCubeChannel is which channel the Video bay's knobs are of.
	VideoCubeChannel = "videocube-channel"
	// VideoCubeHear is what is heard with a channel on each face, VideoCubeFocus how
	// narrowly, and VideoCubeWidth how far apart (videocubesound.go).
	VideoCubeHear  = "videocube-hear"
	VideoCubeFocus = "videocube-focus"
	VideoCubeWidth = "videocube-width"
	// VideoCubeEdges is which of the edges are seen, and VideoCubeHue and VideoCubeLevel
	// their color, as a knob of the Colors module has one.
	VideoCubeEdges = "videocube-edges"
	VideoCubeHue   = "videocube-hue"
	VideoCubeLevel = "videocube-level"
	// VideoCubeSolid is what the faces are of, and VideoCubeCount how many stand free.
	VideoCubeSolid = "videocube-solid"
	VideoCubeCount = "videocube-count"
	// VideoCubeEndless has a face out of sight take the next channel (videofaces.go), and
	// VideoCubeShatter breaks the faces into pieces (videoshatter.go).
	VideoCubeEndless = "videocube-endless"
	VideoCubeShatter = "videocube-shatter"
)

// The positions of VideoCubeFaces.
const (
	VideoCubeSame     = iota // the picture on each face
	VideoCubeCameras         // a camera behind each, all of them on the model inside
	VideoCubeWindow          // the model inside where it would be seen through them
	VideoCubeChannels        // a channel of the Video bay on each
	videoCubeHeld            // VideoCubeWindow as it was seen from where the knob was turned to it
	VideoCubeModels          // a model of its own on each (facemodels.go)
)

// VideoCubeFree is what VideoCubeShows has for the channels with no solid, whatever
// VideoCubeFaces is at. It is no position of it.
const VideoCubeFree = 16

// VideoChannelled reports whether shows is of a channel for each face.
func VideoChannelled(shows int) bool { return shows == VideoCubeChannels || shows == VideoCubeFree }

// VideoChannels is how many the Video bay has: one for each face of the solid with the most.
const VideoChannels = 20

// VideoCubeModel is its key.
const VideoCubeModel = "videocube"

var videoSolidKnobs = []ModelKnob{
	modelDial(VideoCubeFaces, "faces", VideoCubeCameras, []string{"same", "cameras", "window", "channels", "held", "models"}, []string{"same", "cams", "wind", "chan", "held", "mods"}),
	modelKnob(VideoCubeOpen, "open", 0, 0, 1, 0.01),
	{ID: VideoCubeChannel, Label: "chan", Min: 1, Max: VideoChannels, Step: 1, Def: 1, Quiet: true, Unlinked: true, Unswept: true},
	modelDial(VideoCubeHear, "hear", VideoCubeHearFaces, []string{"channel", "faces"}, []string{"chan", "face"}),
	modelKnob(VideoCubeFocus, "focus", 1, 0, 8, 0.05),
	modelKnob(VideoCubeWidth, "width", 1, 0, 1, 0.01),
	modelDial(VideoCubeEdges, "edges", 0, []string{"front", "through"}, []string{"front", "thru"}),
	modelKnob(VideoCubeHue, "hue", 200, 0, 360, 1),
	modelKnob(VideoCubeLevel, "level", 70, 0, 100, 1),
	unrouted(modelDial(VideoCubeSolid, "solid", VideoSolidCube, videoSolidNames, videoSolidRing)),
	{ID: VideoCubeCount, Label: "count", Min: 1, Max: videoCountMost, Step: 1, Def: 3, Unswept: true, Unrouted: true},
	unrouted(modelDial(VideoCubeEndless, "endless", 0, []string{"off", "on"}, nil)),
	{ID: VideoCubeShatter, Label: "shatter", Max: 1, Step: 0.01, Unswept: true},
	{ID: VideoCubeSize, Label: "size", Min: videoSphereLeast, Max: VideoSphereMost, Step: 1, Def: 271, Unswept: true},
	{ID: VideoCubeStations, Label: "tv", Max: VideoSphereMost, Step: 1, Unswept: true, Unrouted: true},
}

// unrouted is k without a row in the Mod matrix.
func unrouted(k ModelKnob) ModelKnob {
	k.Unrouted = true
	return k
}

var modelVideoCube = Model{
	Key: VideoCubeModel, Label: "Video Solids", Class: ClassGeometry, Opens: opens(-25, 35, 0, 1, 0), Skin: true, Solid: true,
	Lines:   func(k []float64, _ bool) geom.Lines { return videoSolidAt(k).lines() },
	Skinned: func(k []float64) geom.Skin { return videoSolidAt(k).Skin(VideoCubeSame, turnIdentity, 1) },
	Knobs:   videoSolidKnobs,
}

// VideoCubeSides is how many faces a cube has: front, right, back, left, top and bottom.
const VideoCubeSides = 6

// videoCube is the cube opened by open, and drawn wider times smaller to reach no
// farther from its middle than it does closed.
type videoCube struct{ open, wider float64 }

func videoCubeOpened(open float64) videoCube {
	c, far := videoCube{open: open, wider: 1}, 0.
	for face := range VideoCubeSides {
		for _, at := range videoCubeCorners {
			p := c.place(face, at[0], at[1])
			far = max(far, math.Hypot(math.Hypot(p[0], p[1]), p[2]))
		}
	}
	c.wider = far / math.Sqrt(3)
	return c
}

var videoCubeCorners = [4][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}}

// place is where the point a across and b up a face is, each from -1 to 1. The others
// hinge on the front one, and the back on the right.
func (v videoCube) place(face int, a, b float64) (p [3]float64) {
	open := v.open
	s, c := math.Sincos((1 - open) * math.Pi / 2)
	switch face {
	case 0:
		p = [3]float64{a, b, 1}
	case 1:
		p = [3]float64{1 + (a+1)*c, b, 1 - (a+1)*s}
	case 2:
		s2, c2 := math.Sincos((1 - open) * math.Pi)
		p = [3]float64{1 + 2*c + (a+1)*c2, b, 1 - 2*s - (a+1)*s2}
	case 3:
		p = [3]float64{-1 - (1-a)*c, b, 1 - (1-a)*s}
	case 4:
		p = [3]float64{a, 1 + (b+1)*c, 1 - (b+1)*s}
	default:
		p = [3]float64{a, -1 - (1-b)*c, 1 - (1-b)*s}
	}
	p[0] -= open
	p[2] -= open
	for i := range p {
		p[i] /= v.wider
	}
	return p
}

// videoCubeSpan is half the height of the picture in halves of the cube's side, where it
// is seen through the faces: all of the solid is in it, however it is turned.
const videoCubeSpan = 1.9

// videoCubeFill is how far the model reaches toward the faces there.
const videoCubeFill = 0.85

// WindowFit is fit with the model as large as the solid holds it, for that picture.
func (s VideoSolid) WindowFit(fit GridModelFit) GridModelFit {
	const most = videoCubeSpan * GridFill / (videoCubeFill * gridModelNear)
	k := most / max(s.inside(), 0.7)
	fit.Reach *= k
	fit.Half[0] *= k
	fit.Half[1] *= k
	return fit
}

// VideoCubeShows is what the faces of model have: the position of its knob, the same on
// each where there is no model inside to look at, or VideoCubeFree.
func VideoCubeShows(model string, inside bool, knob func(id string) float64) int {
	if model != modelVideoCube.Key {
		return VideoCubeSame
	}
	if videoSolidFree(knobInt(knob(VideoCubeSolid))) {
		return VideoCubeFree
	}
	shows := knobInt(knob(VideoCubeFaces))
	if !inside && shows != VideoCubeChannels && shows != VideoCubeModels {
		return VideoCubeSame
	}
	if shows == videoCubeHeld {
		return VideoCubeWindow
	}
	return shows
}

// VideoCubeLine is how many times as wide a model inside has its lines for shows: a
// face has the whole picture at less than half its size, where thin ones fade.
func VideoCubeLine(model string, shows int) int {
	if model == modelVideoCube.Key && shows != VideoCubeCameras {
		return 2
	}
	return 1
}

// VideoCubeEdgeColor is the color of the solid's edges, and whether any are drawn.
func VideoCubeEdgeColor(knob func(id string) float64) ([3]float32, bool) {
	level := knob(VideoCubeLevel)
	return KnobColor(knob(VideoCubeHue), level), level > 0 && !videoSolidFree(knobInt(knob(VideoCubeSolid)))
}

// VideoCubeSeen is the edges fig of the solid in its color, without those behind it but
// where VideoCubeEdges has them seen through the faces, for what draws them
// over the faces. turn is how it is seen. Opened or in pieces, it hides none.
func VideoCubeSeen(fig Figure, knob func(id string) float64, turn Turn) Figure {
	color, drawn := VideoCubeEdgeColor(knob)
	if !drawn {
		fig.Edges = nil
		return fig
	}
	fig.Colors = slices.Repeat([][3]float32{color}, len(fig.Points))
	s := VideoSolidOf(knob)
	if knobInt(knob(VideoCubeEdges)) != 0 || s.Open > 0 || s.Shatter > 0 {
		return fig
	}
	all := fig.Edges
	fig.Edges = nil
	for _, f := range s.faces(turnIdentity) {
		ends := 2 * len(f.corners)
		if ends > len(all) { // the figure is not this solid's yet
			break
		}
		if turn.Of(f.out)[2] > vecDot(f.mid, f.out)/(InsideEye*videoCubeSpan) {
			fig.Edges = append(fig.Edges, all[:ends]...)
		}
		all = all[ends:]
	}
	return fig
}
