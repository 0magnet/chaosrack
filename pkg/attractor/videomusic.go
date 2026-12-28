package attractor

import "github.com/0magnet/chaosrack/pkg/videomusic"

// The Atari Video Music (pkg/videomusic): RACK L and R as colored diamonds, a
// television picture drawn line by line by one beam. Its COLOR knob is the
// Colors module, whose SRC and MAP it opens on what the box's colors do.
var modelVideoMusic = Model{
	Key: "videomusic", Label: "Atari Video Music", Class: ClassParametric, Sound: true, Window: true, NeedsRack: true, Native: NativeMoving,
	SoundFigure: soundFigureOf(newVideoMusic),
	Colors:      modelColors(3, 4),
	Opens:       ModelOpening{Pose: [3]float64{35, 25, 0}, Links: true, Flat: "videomusic-depth"},
	Knobs: []ModelKnob{
		// Unswept: they show in a sound that goes on from the last frame.
		// The bank stands the first knob under the second, so left is over right.
		unswept(modelKnob("videomusic-gainr", "gainR", 0.45, 0, 1, 0.01)),
		unswept(modelKnob("videomusic-gainl", "gainL", 0.7, 0, 1, 0.01)),
		unswept(modelKnob("videomusic-contl", "contL", 0.5, 0, 1, 0.01)),
		unswept(modelKnob("videomusic-contr", "contR", 0.5, 0, 1, 0.01)),
		unswept(modelDial("videomusic-shape", "shape", 1, []string{"off", "solid", "hole", "ring", "auto"}, nil)),
		unswept(modelDial("videomusic-horiz", "horiz", 0, []string{"1", "2", "3", "5"}, nil)),
		unswept(modelDial("videomusic-vert", "vert", 0, []string{"1", "2", "4", "8"}, nil)),
		unswept(modelDial("videomusic-rate", "rate", 0, []string{"1 s", "2 s", "4 s", "8 s"}, nil)),
		unswept(modelDial("videomusic-scan", "scan", 3, []string{"solid", "hole", "ring", "all"}, nil)),
		unswept(modelKnob("videomusic-depth", "depth", 0, 0, 1, 0.01)),
	},
}

// videoMusic is the Atari Video Music at a panel's knobs.
type videoMusic struct {
	*videomusic.Unit
	*beamOnly
}

func newVideoMusic() videoMusic { return videoMusic{videomusic.New(), &beamOnly{}} }

func (m videoMusic) Set(id string, v float32) bool {
	x := float64(v)
	switch id {
	case "videomusic-gainl":
		m.Gain[0] = x
	case "videomusic-gainr":
		m.Gain[1] = x
	case "videomusic-contl":
		m.Contour[0] = x
	case "videomusic-contr":
		m.Contour[1] = x
	case "videomusic-shape":
		m.Shape = videomusic.Shape(knobInt(x))
	case "videomusic-horiz":
		m.Across = knobInt(x)
	case "videomusic-vert":
		m.Down = knobInt(x)
	case "videomusic-rate":
		m.AutoRate = knobInt(x)
	case "videomusic-scan":
		m.AutoScan = videomusic.ShapeSolid + videomusic.Shape(knobInt(x))
	case "videomusic-depth":
		m.Depth = x
	default:
		return false
	}
	return true
}

// Hear takes RACK L and R as the box's two inputs.
func (m videoMusic) Hear(signals [4][]float32, rate int) {
	m.Unit.Hear(signals[0], signals[1], rate)
}

func (m videoMusic) FigureNext(dt float64) Figure { return m.figureNext(m, dt) }

// Press does nothing: the picture is the sound, and has no notes of its own.
func (videoMusic) Press([]int, []int) {}
