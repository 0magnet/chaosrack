package attractor

import "github.com/0magnet/chaosrack/pkg/curlicue"

// The Curlicues, of the Sequences. They are drawn and heard as the Math models
// are (mathfigures.go).
var modelCurlicues = mathModel("curlicue", "Curlicues", soundFigureOf(newCurlicues), modelColors(3, 8), ModelOpening{Still: true},
	modelKnob("curlicue-turn", "turn", 0.003, 0, 1, 0.001),
	modelKnob("curlicue-fine", "fine", 0.1, -1, 1, 0.001),
	modelKnob("curlicue-steps", "steps", 4000, curlicue.StepsMin, curlicue.StepsMax, 10),
)

// curlicues are the Curlicues (pkg/curlicue) at a panel's knobs.
type curlicues struct {
	*curlicue.Curl
	*beamOnly
}

func newCurlicues() curlicues { return curlicues{curlicue.NewCurl(), &beamOnly{}} }

func (c curlicues) Set(id string, v float32) bool {
	switch id {
	case "curlicue-turn":
		c.Turn = knobSteps(v)
	case "curlicue-fine":
		c.Fine = knobSteps(v)
	case "curlicue-steps":
		c.Steps = knobInt(float64(v))
	default:
		return false
	}
	return true
}

func (c curlicues) Hear(signals [4][]float32, rate int) {
	c.Curl.Hear(FoldChan(0, signals[0], signals[1]), rate)
}

func (c curlicues) FigureNext(dt float64) Figure { return c.figureNext(c, dt) }
