package attractor

import (
	"math"
	"slices"

	"github.com/0magnet/chaosrack/pkg/geom"
)

// The Video Cube: a cube with the Video bay's picture on its faces, which opens out flat.
// A model inside that picture can be seen by six cameras, one behind each face, or
// through the faces as if it stood in the cube.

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
)

// The positions of VideoCubeFaces.
const (
	VideoCubeSame     = iota // the picture on each face
	VideoCubeCameras         // a camera behind each, all six on the model inside
	VideoCubeWindow          // the model inside where it would be seen through them
	VideoCubeChannels        // a channel of the Video bay on each
	videoCubeHeld            // VideoCubeWindow as it was seen from where the knob was turned to it
)

// VideoChannels is how many the Video bay has: one for each face.
const VideoChannels = VideoCubeSides

// VideoCubeModel is its key.
const VideoCubeModel = "videocube"

var modelVideoCube = Model{
	Key: VideoCubeModel, Label: "Video Cube", Class: ClassGeometry, Opens: opens(-25, 35, 0, 1, 0), Skin: true, Solid: true,
	Lines:   linesVideoCube,
	Skinned: func(k []float64) geom.Skin { return VideoCubeSkin(k[1], VideoCubeSame, turnIdentity, 1) },
	Knobs: []ModelKnob{
		modelDial(VideoCubeFaces, "faces", VideoCubeCameras, []string{"same", "cameras", "window", "channels", "held"}, []string{"same", "cams", "wind", "chan", "held"}),
		modelKnob(VideoCubeOpen, "open", 0, 0, 1, 0.01),
		{ID: VideoCubeChannel, Label: "chan", Min: 1, Max: VideoChannels, Step: 1, Def: 1, Quiet: true, Unlinked: true, Unswept: true},
		modelDial(VideoCubeHear, "hear", VideoCubeHearFaces, []string{"channel", "faces"}, []string{"chan", "face"}),
		modelKnob(VideoCubeFocus, "focus", 1, 0, 8, 0.05),
		modelKnob(VideoCubeWidth, "width", 1, 0, 1, 0.01),
		modelDial(VideoCubeEdges, "edges", 0, []string{"front", "through"}, []string{"front", "thru"}),
		modelKnob(VideoCubeHue, "hue", 200, 0, 360, 1),
		modelKnob(VideoCubeLevel, "level", 70, 0, 100, 1),
	},
}

// VideoCubeSides is how many faces there are: front, right, back, left, top and bottom.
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

// VideoCubeSight is how the camera behind a face has what is in the cube turned.
func VideoCubeSight(face int) Turn {
	cube := videoCubeOpened(0)
	mid := cube.place(face, 0, 0)
	var rows Turn
	for along := range 3 {
		rows[0][along] = cube.place(face, 1, 0)[along] - mid[along]
		rows[1][along] = cube.place(face, 0, 1)[along] - mid[along]
		rows[2][along] = mid[along]
	}
	return rows
}

// VideoCubeTile is the camera's part of the picture: its column of three, and its row of
// two from the top.
func VideoCubeTile(face int) (column, row int) { return face % 3, face / 3 }

// videoCubeSpan is half the height of the picture in halves of the cube's side, where it
// is seen through the faces: all of the cube is in it, however it is turned.
const videoCubeSpan = 1.9

// videoCubeFill is how far the model reaches toward the faces there.
const videoCubeFill = 0.85

// VideoCubeFit is fit with the model as large as the cube holds it, for that picture.
func VideoCubeFit(fit GridModelFit) GridModelFit {
	const k = videoCubeSpan * GridFill / (videoCubeFill * gridModelNear)
	fit.Reach *= k
	fit.Half[0] *= k
	fit.Half[1] *= k
	return fit
}

// VideoCubeShows is what the faces of model have: the position of its knob, or the same
// on each where there is no model inside to look at.
func VideoCubeShows(model string, inside bool, knob func(id string) float64) int {
	if model != modelVideoCube.Key {
		return VideoCubeSame
	}
	shows := knobInt(knob(VideoCubeFaces))
	if !inside && shows != VideoCubeChannels {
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

// VideoCubeSkin is the faces with the cube opened by open and shows on them. turn is how
// the cube is seen, which only VideoCubeWindow is of. aspect is the picture's shape: a
// face has the middle of one that is the same on each.
func VideoCubeSkin(open float64, shows int, turn Turn, aspect float64) (out geom.Skin) {
	cube, parts := videoCubeOpened(open), 1
	if shows == VideoCubeWindow {
		parts = 12 // a picture is straight on a triangle only as it is seen
	}
	for face := range VideoCubeSides {
		from := uint16(len(out.Vertices) / 5) //nolint:gosec // a thousand at most
		for j := range parts + 1 {
			for i := range parts + 1 {
				u, v := float64(i)/float64(parts), float64(j)/float64(parts)
				p := cube.place(face, 2*u-1, 2*v-1)
				switch shows {
				case VideoCubeSame:
					u = 0.5 + (u-0.5)*min(1, 1/aspect)
					v = 0.5 + (v-0.5)*min(1, aspect)
				case VideoCubeCameras, VideoCubeChannels:
					// Half a pixel in, or the next camera's is seen along the edge.
					const insetU, insetV = 1.5 / InsideWide, 1. / InsideHigh
					column, row := VideoCubeTile(face)
					u = (float64(column)+u)/3 + insetU*(1-2*u)
					v = (float64(1-row)+v)/2 + insetV*(1-2*v)
				case VideoCubeWindow:
					q := turn.Of(p)
					larger := InsideEye * videoCubeSpan / max(InsideEye*videoCubeSpan-q[2], 0.1)
					u = 0.5 + q[0]*larger/videoCubeSpan/insideAspect/2
					v = 0.5 + q[1]*larger/videoCubeSpan/2
				}
				out.Vertices = append(out.Vertices, float32(p[0]), float32(p[1]), float32(p[2]), float32(u), float32(v))
			}
		}
		for j := range parts {
			for i := range parts {
				at := from + uint16(j*(parts+1)+i) //nolint:gosec // a thousand at most
				up := at + uint16(parts) + 1
				out.Triangles = append(out.Triangles, at, at+1, up+1, at, up+1, up)
			}
		}
	}
	return out
}

// linesVideoCube is the edges of each face in turn, a little outside it.
func linesVideoCube(k []float64, _ bool) (out geom.Lines) {
	const outside = 1.01
	cube := videoCubeOpened(k[1])
	for face := range VideoCubeSides {
		from := uint16(len(out.Vertices) / 3) //nolint:gosec // 24 in all
		for i, at := range videoCubeCorners {
			for _, v := range cube.place(face, at[0], at[1]) {
				out.Vertices = append(out.Vertices, float32(v*outside))
			}
			out.Indices = append(out.Indices, from+uint16(i), from+uint16((i+1)%4))
		}
	}
	return out
}

// videoCubeEnds is how many ends of edges a face has.
const videoCubeEnds = 8

// VideoCubeEdgeColor is the color of the cube's edges, and whether any are drawn.
func VideoCubeEdgeColor(knob func(id string) float64) ([3]float32, bool) {
	level := knob(VideoCubeLevel)
	return KnobColor(knob(VideoCubeHue), level), level > 0
}

// VideoCubeSeen is the edges fig of the cube in its color, without those behind it but
// where VideoCubeEdges has them seen through the faces, for what draws them
// over the faces. turn is how it is seen. Opened, it hides none.
func VideoCubeSeen(fig Figure, knob func(id string) float64, turn Turn) Figure {
	color, drawn := VideoCubeEdgeColor(knob)
	if !drawn {
		fig.Edges = nil
		return fig
	}
	fig.Colors = slices.Repeat([][3]float32{color}, len(fig.Points))
	open := knob(VideoCubeOpen)
	if knobInt(knob(VideoCubeEdges)) != 0 || open > 0 || len(fig.Edges) != videoCubeEnds*VideoCubeSides {
		return fig
	}
	all, cube := fig.Edges, videoCubeOpened(0)
	fig.Edges = nil
	for face := range VideoCubeSides {
		if toward := turn.Of(cube.place(face, 0, 0)); toward[2] > 1/(InsideEye*videoCubeSpan) {
			fig.Edges = append(fig.Edges, all[videoCubeEnds*face:videoCubeEnds*(face+1)]...)
		}
	}
	return fig
}
