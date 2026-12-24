package attractor

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/billiard"
	"github.com/0magnet/chaosrack/pkg/foldless"
)

// More of the Math models (mathfigures.go), all of them only a beam's path.

var modelFoldlessMap = mathModel("foldless", "Foldless Map", modelColors(3, 8), ModelOpening{Pose: [3]float64{20, 25, 0}, Links: true},
	modelKnob("foldless-bend", "bend", 1, 0, 1, 0.01),
	modelKnob("foldless-sheets", "sheets", 1, 1, foldless.SheetsMax, 1),
	modelKnob("foldless-wide", "wide", 1.05, foldless.WideMin, foldless.WideMax, 0.01),
)

var modelBilliards = mathModel("billiard", "Billiards", modelColors(3, 8), ModelOpening{Still: true},
	modelDial("billiard-table", "table", float32(billiard.TableEllipse), billiard.TableNames, []string{"tri", "ellip", "stad", "smth"}),
	modelKnob("billiard-bend", "shape", 0.5, 0, 1, 0.01),
	modelKnob("billiard-start", "start", 0.3, 0, 1, 0.005),
	modelKnob("billiard-aim", "aim", 20, 0, 360, 0.5),
	modelKnob("billiard-bounces", "bounce", 90, 1, billiard.BouncesMax, 1),
)

// knobSteps is a knob's value to its own steps, and not the float32 nearest.
func knobSteps(v float32) float64 { return math.Round(float64(v)*1000) / 1000 }

// foldlessGrid is the Foldless Map (pkg/foldless) at a panel's knobs.
type foldlessGrid struct {
	*foldless.Grid
	*beamOnly
}

func newFoldlessGrid() foldlessGrid { return foldlessGrid{foldless.NewGrid(), &beamOnly{}} }

func (g foldlessGrid) Set(id string, v float32) bool {
	switch id {
	case "foldless-bend":
		g.Bend = knobSteps(v)
	case "foldless-sheets":
		g.Sheets = knobInt(float64(v))
	case "foldless-wide":
		g.Wide = knobSteps(v)
	default:
		return false
	}
	return true
}

func (g foldlessGrid) Hear(signals [4][]float32, rate int) {
	g.Grid.Hear(FoldChan(0, signals[0], signals[1]), rate)
}

func (g foldlessGrid) FigureNext(dt float64) Figure { return g.figureNext(g, dt) }

// billiardBall is the Billiards (pkg/billiard) at a panel's knobs.
type billiardBall struct {
	*billiard.Ball
	*beamOnly
}

func newBilliardBall() billiardBall { return billiardBall{billiard.NewBall(), &beamOnly{}} }

func (b billiardBall) Set(id string, v float32) bool {
	switch id {
	case "billiard-table":
		b.Table = billiard.Table(knobInt(float64(v)))
	case "billiard-bend":
		b.Bend = knobSteps(v)
	case "billiard-start":
		b.Start = knobSteps(v)
	case "billiard-aim":
		b.Aim = knobSteps(v)
	case "billiard-bounces":
		b.Bounces = knobInt(float64(v))
	default:
		return false
	}
	return true
}

func (b billiardBall) Hear(signals [4][]float32, rate int) {
	b.Ball.Hear(FoldChan(0, signals[0], signals[1]), rate)
}

func (b billiardBall) FigureNext(dt float64) Figure { return b.figureNext(b, dt) }

// figureCycled reports whether model key's figure has a waveform of its own.
func figureCycled(key string) bool {
	_, own := NewSoundFigure(key).(CycledFigure)
	return own
}
