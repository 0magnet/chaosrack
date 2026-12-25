package attractor

import "github.com/0magnet/chaosrack/pkg/playedstring"

// The Played String (pkg/playedstring): a string to pluck, bow or strike with
// the pointer.

var modelPlayedString = mathModel("string", "Played String", soundFigureOf(newPlayedString), modelColors(3, 8), ModelOpening{Still: true, Links: true},
	unswept(modelDial("string-play", "play", 0, playedstring.Names, nil)),
	unswept(modelKnob("string-note", "note", 48, 24, 84, 1)),
	unswept(modelKnob("string-ring", "ring", 4, 0.5, 10, 0.1)),
	unswept(modelKnob("string-stiff", "stiff", 0.1, 0, 1, 0.01)),
	unswept(modelKnob("string-slow", "slow", 200, 20, 1000, 10)),
)

// playedString is it at a panel's knobs.
type playedString struct {
	*playedstring.String
	*beamOnly
}

func newPlayedString() playedString { return playedString{playedstring.NewString(), &beamOnly{}} }

func (p playedString) Set(id string, v float32) bool {
	switch id {
	case "string-play":
		p.How = playedstring.How(knobInt(float64(v)))
	case "string-note":
		p.Note = float64(v)
	case "string-ring":
		p.Ring = knobSteps(v)
	case "string-stiff":
		p.Stiff = knobSteps(v)
	case "string-slow":
		p.Slow = float64(v)
	default:
		return false
	}
	return true
}

func (p playedString) FigureNext(dt float64) Figure { return p.figureNext(p, dt) }

// Touch is a hand on it.
func (p playedString) Touch(see Seen, x, y float64, kind string) bool {
	return p.String.Touch(see, x, y, kind)
}

// StringFigure is a PlayedFigure whose touch is a sound of its own.
type StringFigure interface {
	PlayedFigure
	Stroke() playedstring.Stroke
}

// How a Stroke's sound begins, stops and gives way to the next, in seconds,
// and how loud it is.
const (
	StrokeBegins = 0.002
	StrokeSwells = 0.05 // a bow's
	StrokeStops  = 0.012
	StrokeLevel  = 0.35
)
