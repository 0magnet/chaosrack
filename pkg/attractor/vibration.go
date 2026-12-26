package attractor

import (
	"strconv"

	"github.com/0magnet/chaosrack/pkg/vibration"
)

// The Vibrating Shapes (pkg/vibration), a beam's path as the Math models are, for
// a note to choose the shape.

var modelVibration = mathModel("vibration", "Vibrating Shapes", soundFigureOf(newVibratingShape), modelColors(3, 4), ModelOpening{Pose: [3]float64{35, 30, 0}, Links: true},
	modelDial("vibration-form", "form", float32(vibration.SquarePlate), vibration.BodyNames, []string{"sqr", "rnd", "ball"}),
	modelKnob("vibration-a", "a", 4, 0, vibration.LinesMax, 1),
	modelKnob("vibration-b", "b", 2, 0, vibration.CirclesMax, 1),
	modelKnob("vibration-twin", "twin", 1, -1, 1, 0.01),
	modelKnob("vibration-phase", "phase", 0, 0, 360, 1),
	modelKnob("vibration-depth", "depth", 0.5, 0, 1, 0.01),
	modelDial("vibration-show", "show", float32(vibration.ShowBoth), vibration.ShowNames, nil),
	modelKnob("vibration-lines", "lines", 24, 4, vibration.LinesNetMax, 1),
	unswept(modelDial("vibration-follow", "foll", 0, []string{"off", "on"}, nil)),
).reads("mode").skinned()

// vibratingShape is the Vibrating Shapes at a panel's knobs.
type vibratingShape struct {
	*vibration.Shape
	*beamOnly
}

func newVibratingShape() vibratingShape {
	return vibratingShape{vibration.NewShape(), &beamOnly{}}
}

func (s vibratingShape) Set(id string, v float32) bool {
	switch id {
	case "vibration-form":
		s.Body = vibration.Body(knobInt(float64(v)))
	case "vibration-a":
		s.Mode.Lines = knobInt(float64(v))
	case "vibration-b":
		s.Mode.Circles = knobInt(float64(v))
	case "vibration-twin":
		s.Twin = knobSteps(v)
	case "vibration-phase":
		s.Phase = knobSteps(v)
	case "vibration-depth":
		s.Depth = knobSteps(v)
	case "vibration-show":
		s.Show = vibration.Show(knobInt(float64(v)))
	case "vibration-lines":
		s.Lines = knobInt(float64(v))
	case "vibration-follow":
		s.Follow = v > 0.5
	default:
		return false
	}
	return true
}

func (s vibratingShape) Hear(signals [4][]float32, rate int) {
	s.Shape.Hear(FoldChan(0, signals[0], signals[1]), rate)
}

func (s vibratingShape) FigureNext(dt float64) Figure { return s.figureNext(s, dt) }

// ReadoutTexts are the two numbers of the mode it rings in.
func (s vibratingShape) ReadoutTexts() []string {
	m := s.ModeNow()
	return []string{strconv.Itoa(m.Lines) + "," + strconv.Itoa(m.Circles)}
}
