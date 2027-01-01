package attractor

import (
	"cmp"
	"strings"

	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/scanimate"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The Scanimate: a text, or what the Video bay has on, drawn by one beam whose
// raster three oscillators or the rack's sound bend (pkg/scanimate). The page draws
// it in scanimate_js.go and the native rack in rackhost.

// The Scanimate's knobs.
const (
	ScanimateArt         = "scanimate-art"
	ScanimateWave        = "scanimate-wave"
	ScanimateAcross      = "scanimate-x"
	ScanimateWavesAcross = "scanimate-xw"
	ScanimateUp          = "scanimate-y"
	ScanimateWavesUp     = "scanimate-yw"
	ScanimateSize        = "scanimate-size"
	ScanimateWavesSize   = "scanimate-sizew"
	ScanimateDim         = "scanimate-dim"
	ScanimateSections    = "scanimate-sect"
	ScanimatePhase       = "scanimate-phase"
	ScanimateRate        = "scanimate-rate"
	ScanimateLines       = "scanimate-lines"
)

var modelScanimate = Model{
	Key: "scanimate", Label: "Scanimate", Class: ClassGeometry, Native: NativeMoving,
	Opens:  ModelOpening{Still: true, Links: true},
	Colors: modelColors(gradientSourceTrail, 10),
	Knobs: []ModelKnob{
		{ID: ScanimateArt, Label: "art", Max: 1, Step: 1, Names: []string{"text", "video"}, Unswept: true},
		{ID: ScanimateWave, Label: "wave", Max: 3, Step: 1, Names: scanimate.WaveNames, Unswept: true},
		modelKnob(ScanimateAcross, "x", 0.12, 0, 1, 0.01),
		modelKnob(ScanimateWavesAcross, "xwav", 1, -scanimate.WavesMax, scanimate.WavesMax, 0.25),
		modelKnob(ScanimateUp, "y", 0.2, 0, 1, 0.01),
		modelKnob(ScanimateWavesUp, "ywav", -1, -scanimate.WavesMax, scanimate.WavesMax, 0.25),
		modelKnob(ScanimateSize, "size", 0.15, 0, 1, 0.01),
		modelKnob(ScanimateWavesSize, "swav", -1, -scanimate.WavesMax, scanimate.WavesMax, 0.25),
		modelKnob(ScanimateDim, "dim", 0.4, 0, 1, 0.01),
		modelKnob(ScanimateSections, "sect", 1, 1, scanimate.SectionsMax, 1),
		modelKnob(ScanimatePhase, "phase", 0, -1, 1, 0.01),
		{ID: ScanimateRate, Label: "rate", Min: -2, Max: 2, Step: 0.01, Unswept: true},
		modelKnob(ScanimateLines, "line", 120, scanimate.LinesMin, scanimate.LinesMax, 1),
	},
}

// ScanimateModel is its key.
var ScanimateModel = modelScanimate.Key

// ScanimateListens reports whether the sound bends the raster.
func ScanimateListens(knob func(id string) float64) bool {
	return scanimate.Wave(knobInt(knob(ScanimateWave))) == scanimate.WaveSound
}

// scanimateHalves is half the box that the picture is fitted into, and
// ScanimateOutline the tube's face, which the view is framed to and which leaves
// room for the bends of the rack as it opens.
var (
	scanimateHalves  = [2]float64{2.05, 1.16}
	ScanimateOutline = videoPlaneBox
)

// videoPlaneBox is the corners of the Video model's box.
var videoPlaneBox = [][3]float64{
	{-VideoPlaneHalfW, -VideoPlaneHalfH, 0}, {VideoPlaneHalfW, -VideoPlaneHalfH, 0},
	{-VideoPlaneHalfW, VideoPlaneHalfH, 0}, {VideoPlaneHalfW, VideoPlaneHalfH, 0},
}

// Scanimate is the machine as it runs.
type Scanimate struct {
	scanimate.Raster
	art   scanimate.Artwork
	drift scanimate.Drift
	at    float64 // the drift now
}

// Step has the oscillators go on for seconds at RATE.
func (s *Scanimate) Step(seconds float64, knob func(id string) float64) {
	s.at = s.drift.Step(seconds, knob(ScanimateRate))
}

// ScanimateFrame is what a frame is drawn from: the words Fourier Text has, the
// Video bay's picture, and the newest n samples of the rack's sound.
type ScanimateFrame struct {
	Words   string
	Picture func() *videoin.Frame
	Sound   func(n int) (left, right []float32)
	Rate    int
	// Source is SRC of the Colors module.
	Source int
}

// Draw makes the raster for the frame at the knobs.
func (s *Scanimate) Draw(f ScanimateFrame, knob func(id string) float64) {
	set := scanimate.Settings{
		Lines:    knobInt(knob(ScanimateLines)),
		Wave:     scanimate.Wave(knobInt(knob(ScanimateWave))),
		Across:   scanimate.Oscillator{Amount: knob(ScanimateAcross), Waves: knob(ScanimateWavesAcross)},
		Up:       scanimate.Oscillator{Amount: knob(ScanimateUp), Waves: knob(ScanimateWavesUp)},
		Size:     scanimate.Oscillator{Amount: knob(ScanimateSize), Waves: knob(ScanimateWavesSize)},
		Dim:      knob(ScanimateDim),
		Sections: knobInt(knob(ScanimateSections)),
		Phase:    knob(ScanimatePhase) + s.at,
	}
	var pic *videoin.Frame
	if knobInt(knob(ScanimateArt)) == 1 {
		pic = f.Picture()
	} else {
		pic, set.Still = s.art.Frame(cmp.Or(strings.TrimSpace(f.Words), FourierTextDefault)), true
	}
	sound := scanimate.Sound{Rate: f.Rate}
	if n := set.SoundNeed(f.Rate); n > 0 {
		sound.Left, sound.Right = f.Sound(n)
	}
	tint := scanimate.TintField
	switch SourcePictured(f.Source) {
	case linedraw.CameraSource:
		tint = scanimate.TintPicture
	case gradientSourceTrail:
		tint = scanimate.TintBrightness
	}
	halfWide, halfHigh := 0.0, 0.0
	if pic != nil {
		w, h := VideoPlaneHalves(pic.W, pic.H)
		k := min(scanimateHalves[0]/w, scanimateHalves[1]/h)
		halfWide, halfHigh = w*k, h*k
	}
	s.Scan(pic, set, sound, halfWide, halfHigh, tint)
}

// Figure is the raster as a figure, whose slices are its own.
func (s *Scanimate) Figure(source int) Figure {
	n := len(s.Lights)
	f := Figure{Kind: FigurePath, Points: make([][3]float64, n), Lights: append([]float32(nil), s.Lights...), Outline: ScanimateOutline}
	own := SourcePictured(source) == linedraw.CameraSource
	if own {
		f.Colors = make([][3]float32, n)
	} else {
		f.Ages = make([]float32, n)
	}
	for i := range n {
		v := s.Vertices[4*i:]
		f.Points[i] = [3]float64{float64(v[0]), float64(v[1]), 0}
		if own {
			f.Colors[i] = scanimate.Color(v[3])
		} else {
			f.Ages[i] = v[3]
		}
	}
	return f
}
