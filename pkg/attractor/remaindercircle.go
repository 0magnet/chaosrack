package attractor

import (
	"strconv"

	"github.com/0magnet/chaosrack/pkg/remaindercircle"
)

// The Remainder Circle, of the Sequences. It is drawn and heard as the Math
// models are (mathfigures.go).
var modelRemainderCircle = mathModel("remainder", "Remainder Circle", soundFigureOf(newRemainderCircle), modelColors(3, 8), ModelOpening{Pose: [3]float64{25, 35, 0}, Flat: "remainder-lift"},
	modelKnob("remainder-mod", "mod", 25, remaindercircle.ModMin, remaindercircle.ModMax, 1),
	modelDial("remainder-seq", "seq", 0, remaindercircle.SequenceNames, []string{"fib", "luc", "tri", "nat", "prm", "kn"}),
	modelKnob("remainder-mul", "mul", 1, 1, 12, 1),
	modelKnob("remainder-times", "k", 2, 1, remaindercircle.TimesMax, 0.01),
	modelKnob("remainder-lift", "lift", 0, 0, 1, 0.01),
).reads("round", "zero")

// remainderCircle is the Remainder Circle (pkg/remaindercircle) at a panel's
// knobs.
type remainderCircle struct {
	*remaindercircle.Circle
	*beamOnly
}

func newRemainderCircle() remainderCircle {
	return remainderCircle{remaindercircle.NewCircle(), &beamOnly{}}
}

func (c remainderCircle) Set(id string, v float32) bool {
	switch id {
	case "remainder-mod":
		c.Mod = knobInt(float64(v))
	case "remainder-seq":
		c.Seq = remaindercircle.Sequence(knobInt(float64(v)))
	case "remainder-mul":
		c.Mul = knobInt(float64(v))
	case "remainder-times":
		c.Times = knobSteps(v)
	case "remainder-lift":
		c.Lift = knobSteps(v)
	default:
		return false
	}
	return true
}

func (c remainderCircle) Hear(signals [4][]float32, rate int) {
	c.Circle.Hear(FoldChan(0, signals[0], signals[1]), rate)
}

func (c remainderCircle) FigureNext(dt float64) Figure { return c.figureNext(c, dt) }

// ReadoutTexts are after how many terms the remainders repeat, if they do, and
// how many of those are 0.
func (c remainderCircle) ReadoutTexts() []string {
	period, zeros := c.Counts()
	if period == 0 {
		return []string{FigureReadoutBlank, FigureReadoutBlank}
	}
	return []string{strconv.Itoa(period), strconv.Itoa(zeros)}
}
