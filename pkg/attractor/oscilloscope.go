package attractor

import (
	"math"
	"strings"

	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/oscilloscope"
	"github.com/0magnet/chaosrack/pkg/scope"
	"github.com/0magnet/chaosrack/pkg/videochain"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The Oscilloscope model: the tube of pkg/oscilloscope with a knob for what steers its
// beam. The XY Scope is what it draws of the sound, on a tube that nothing is set on.

// The Oscilloscope's knobs. Those of the sound are the XY Scope's under names of their
// own, as knobs of two models stand at one place in the bank for both.
const (
	OscilloscopeInput     = "oscilloscope-input"
	oscilloscopePhosphor  = "oscilloscope-phosphor"
	oscilloscopeIntensity = "oscilloscope-intensity"
	oscilloscopeFocus     = "oscilloscope-focus"
	oscilloscopeGraticule = "oscilloscope-graticule"
	oscilloscopeBasis     = "oscilloscope-basis"
	oscilloscopeGain      = "oscilloscope-gain"
	oscilloscopeWindow    = "oscilloscope-win"
	oscilloscopeLag       = "oscilloscope-lag"
	oscilloscopeSmooth    = "oscilloscope-smooth"
)

// The positions of INPUT.
const (
	OscilloscopeVideo = iota
	OscilloscopeInside
	OscilloscopeSound
)

var oscilloscopeInputs = []string{"video", "model", "sound"}

// oscilloscopePhosphors are Style's without "none".
func oscilloscopePhosphors() (names, ring []string) {
	for _, p := range linedraw.Phosphors[1:] {
		number, _, _ := strings.Cut(p.Name, " ")
		names, ring = append(names, p.Name), append(ring, number)
	}
	return names, ring
}

// modelOscilloscope is a picture on a tube, which nothing turns.
var modelOscilloscope = func() Model {
	names, ring := oscilloscopePhosphors()
	own := []ModelKnob{
		modelDial(OscilloscopeInput, "input", OscilloscopeVideo, oscilloscopeInputs, nil),
		modelDial(oscilloscopePhosphor, "phos", 0, names, ring),
		modelKnob(oscilloscopeIntensity, "int", 1, 0, 2, 0.05),
		modelKnob(oscilloscopeFocus, "focus", scope.FocusBest, 0, 1, 0.02),
		modelKnob(oscilloscopeGraticule, "grat", 0.5, 0, 1, 0.05),
	}
	for i := range own {
		own[i].Unswept = true
	}
	return Model{
		Key: "oscilloscope", Label: "Oscilloscope", Class: ClassGeometry, Native: NativeMoving,

		Knobs: append(own,
			modelDial(oscilloscopeBasis, "axes", 0, xyBasisNames, xyBasisRing),
			modelKnob(oscilloscopeGain, "gain", 1, 0.1, 8, 0.1),
			modelKnob(oscilloscopeWindow, "win", 43, 2, xyWinMax, 1),
			modelKnob(oscilloscopeLag, "lag", 2.67, 0.1, 25, 0.1),
			modelKnob(oscilloscopeSmooth, "smth", 4, 1, 16, 1)),
	}
}()

// OscilloscopeModel is its key.
var OscilloscopeModel = modelOscilloscope.Key

// OnTube reports whether model is drawn by the XY Scope's beam, over the whole scene and
// from straight ahead.
func OnTube(model string) bool { return model == modelXY.Key || model == OscilloscopeModel }

// OscilloscopeInputNow is where INPUT stands.
func OscilloscopeInputNow(knob func(id string) float64) int {
	return min(max(int(math.Round(knob(OscilloscopeInput))), 0), len(oscilloscopeInputs)-1)
}

// OscilloscopeListens reports whether its beam is steered by the sound.
func OscilloscopeListens(knob func(id string) float64) bool {
	return OscilloscopeInputNow(knob) == OscilloscopeSound
}

// OscilloscopeTube is the tube as the knobs have it, with the Video bay's magnet at it.
func OscilloscopeTube(knob func(id string) float64, effects videochain.Settings) oscilloscope.Tube {
	at := min(max(int(math.Round(knob(oscilloscopePhosphor))), 0), len(linedraw.Phosphors)-2)
	return oscilloscope.Tube{
		Phosphor:  linedraw.Phosphors[1+at],
		Intensity: knob(oscilloscopeIntensity),
		Focus:     knob(oscilloscopeFocus),
		Graticule: knob(oscilloscopeGraticule),
		Magnet:    effects.Bend(scope.DivX, scope.DivY),
	}
}

// OscilloscopeScale is half the graticule's height as a share of half the shorter side of
// a scene of that shape, which holds all of it.
func OscilloscopeScale(aspect float64) float64 {
	return XYScale * min(1, max(aspect, 1)/oscilloscope.HalfWide)
}

// OscilloscopeApart is how far apart the lines of f are in such a scene, in heights of it.
func OscilloscopeApart(f *videoin.Frame, aspect float64) float64 {
	return oscilloscope.RasterApart(f) * OscilloscopeScale(aspect) * min(aspect, 1) / 2
}

// OscilloscopeLineMost is about how many points of a model's line the beam goes to.
const OscilloscopeLineMost = 12000

// OscilloscopeLine adds the line fig of a model to s, as large as its picture is on the
// tube, or reports that it has none: a solid drawn as a surface, or a picture. A line over
// one of those is only the way of one place in it.
func OscilloscopeLine(s oscilloscope.Signal, fig Figure, sight *InsideSight) (out oscilloscope.Signal, drawn bool) {
	if fig.Surface != nil {
		return s, false
	}
	half := oscilloscope.PictureHalf(insideAspect)
	at := func(i int) (x, y, light float32) {
		px, py, _ := sight.At(fig.Points[i])
		light = 1
		if len(fig.Lights) == len(fig.Points) {
			light = min(max(fig.Lights[i], 0), 1)
		}
		return float32(half * px), float32(half * py), light
	}
	step := len(fig.Points)/OscilloscopeLineMost + 1
	switch {
	case fig.Kind == FigurePath && len(fig.Points) > 1:
		if len(fig.Lights) == len(fig.Points) {
			step = 1 // what is dark in it would be lost
		}
		for i := 0; i < len(fig.Points); i += step {
			if x, y, light := at(i); i == 0 {
				s = s.Jump(x, y, light)
			} else {
				s = s.To(x, y, light)
			}
		}
	case fig.Kind == FigurePoints && len(fig.Points) > 0:
		for i := 0; i < len(fig.Points); i += step {
			s = s.Dot(at(i))
		}
	case fig.Kind == FigureLines && len(fig.Edges) > 1:
		last := -1
		for i := 1; i < len(fig.Edges); i += 2 {
			from, to := int(fig.Edges[i-1]), int(fig.Edges[i])
			if to == last {
				from, to = to, from
			}
			if from != last {
				s = s.Jump(at(from))
			}
			s, last = s.To(at(to)), to
		}
	default:
		return s, false
	}
	return s, true
}

// OscilloscopeReadout is the label of the display that says what the beam draws.
const OscilloscopeReadout = "beam"

// What it says. With no line, and with no model, the beam draws the picture instead.
const (
	OscilloscopeSaysPicture = "picture"
	OscilloscopeSaysTest    = "test pic"
	OscilloscopeSaysSound   = "sound"
	OscilloscopeSaysLine    = "line"
	OscilloscopeSaysNoLine  = "no line"
	OscilloscopeSaysNoModel = "no model"
)

// OscilloscopePictureSays is what it says of a picture: live for one that is the Video
// bay's or the camera's, and instead what stands in the way of a model's line.
func OscilloscopePictureSays(live bool, instead string) string {
	switch {
	case instead != "":
		return instead
	case live:
		return OscilloscopeSaysPicture
	}
	return OscilloscopeSaysTest
}
