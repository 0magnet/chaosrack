package attractor

// SoundFigure is a model drawn from the rack's sound that remembers what it
// has heard: a native rack and `chaosrack render` run it, a frame at a time.
type SoundFigure interface {
	// Set turns the knob id to v, reporting whether the figure has it.
	Set(id string, v float32) bool
	// Hear takes the next samples of RACK L and R and MOD A and B, as long
	// as one another or empty, at rate samples a second.
	Hear(signals [4][]float32, rate int)
	// FigureNext is the figure dt seconds after the last. No time at all
	// draws the same moment again, at other knobs.
	FigureNext(dt float64) Figure
	// Reach is how far the figure can go from its middle.
	Reach() float64
}

// PacedFigure is a SoundFigure that runs by itself, on SPEED, and has a trail.
type PacedFigure interface {
	SoundFigure
	// Pace sets TRAIL, and SPEED as how many times as fast it runs.
	Pace(trail int, speed float64)
}

// SoundFigures are the models that are a SoundFigure, in the selector's order.
var SoundFigures = []string{"quad", "soundtube", "harmony", "songsphere", "string", "padic", "bands", "unitdist", "chair", "zeta", "elliptic", "foldless", "billiard", "billiard3", "flatchord", "dcover", "mandelbrot", "hopf", "hilbert", "coupled"}

// NewSoundFigure is model key at its defaults, or as a renderer's --set has
// it (SetFigureKnob), or nil if it is not one of SoundFigures.
func NewSoundFigure(key string) SoundFigure {
	var f SoundFigure
	switch key {
	case "quad":
		f = NewQuadEmbedding()
	case "soundtube":
		f = newSoundTube()
	case "harmony":
		f = newHarmonyTorus()
	case "songsphere":
		f = newSongSphere()
	case "string":
		f = newPlayedString()
	case "padic":
		f = newNumberTree()
	case "bands":
		f = newRubberBands()
	case "unitdist":
		f = newUnitDistances()
	case modelCoupledPair.Key:
		f = NewCoupledPair()
	case "chair":
		f = newChairTiling()
	case "zeta":
		f = newZetaPath()
	case "elliptic":
		f = newEllipticAdder()
	case "foldless":
		f = newFoldlessGrid()
	case "billiard":
		f = newBilliardBall()
	case "billiard3":
		f = newBilliardRoom()
	case "flatchord":
		f = newFlatChord()
	case "dcover":
		f = newCoverLoops()
	case "mandelbrot":
		f = newMandelbrotOrbit()
	case "hopf":
		f = newHopfRings()
	case "hilbert":
		f = newHilbertCurve()
	default:
		return nil
	}
	m := ModelOf(key)
	for _, k := range m.Knobs {
		f.Set(k.ID, float32(m.figureKnob(k.ID)))
	}
	return f
}
