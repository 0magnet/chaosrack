package attractor

import (
	"math"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/differentialmotion"
)

var modelWhitneyDots = mathModel("whitney", "Whitney's Dots", soundFigureOf(newWhitneyDots), modelColors(3, 8), ModelOpening{Pose: [3]float64{25, 35, 0}, Flat: "whitney-lift"},
	modelKnob("whitney-dots", "dots", 48, differentialmotion.DotsMin, differentialmotion.DotsMax, 1),
	modelKnob("whitney-phase", "phase", 0.335, 0, 1, 0.0005),
	unswept(modelKnob("whitney-run", "run", 0, 0, 2, 0.01)),
	modelKnob("whitney-spread", "sprd", 1, -1, 1, 0.01),
	modelKnob("whitney-lobes", "lobes", 0, 0, differentialmotion.LobesMost, 1),
	modelKnob("whitney-lift", "lift", 0, 0, 1, 0.01),
	modelDial("whitney-join", "join", 0, differentialmotion.JoinNames, nil),
	unswept(modelDial("whitney-play", "play", 0, differentialmotion.ScaleNames, []string{"off", "chr", "maj", "min", "pent"})),
	unswept(modelKnob("whitney-low", "low", 36, 24, 72, 1)),
).reads("at", "arms")

// whitneyDots are J. Whitney's dots (pkg/differentialmotion) at a panel's
// knobs.
type whitneyDots struct {
	*differentialmotion.Dots
	*beamOnly
}

func newWhitneyDots() whitneyDots {
	return whitneyDots{differentialmotion.NewDots(), &beamOnly{}}
}

func (w whitneyDots) Set(id string, v float32) bool {
	switch id {
	case "whitney-dots":
		w.Count = knobInt(float64(v))
	case "whitney-phase":
		w.Round = math.Round(float64(v)*1e5) / 1e5 // finer than a step, for a sweep
	case "whitney-run":
		w.Run = knobSteps(v)
	case "whitney-spread":
		w.Spread = knobSteps(v)
	case "whitney-lobes":
		w.Lobes = knobInt(float64(v))
	case "whitney-lift":
		w.Lift = knobSteps(v)
	case "whitney-join":
		w.Join = differentialmotion.Join(knobInt(float64(v)))
	case "whitney-play":
		w.Scale = differentialmotion.Scale(knobInt(float64(v)))
	case "whitney-low":
		w.Lowest = knobInt(float64(v))
	default:
		return false
	}
	return true
}

func (w whitneyDots) Hear(signals [4][]float32, rate int) {
	w.Dots.Hear(FoldChan(0, signals[0], signals[1]), rate)
}

func (w whitneyDots) FigureNext(dt float64) Figure { return w.figureNext(w, dt) }

// ReadoutTexts are how far round the first dot is, and how many arms the dots
// stand in, if they do.
func (w whitneyDots) ReadoutTexts() []string {
	now, arms := w.Now(), FigureReadoutBlank
	if n := now.Arms(); n > 0 {
		arms = strconv.Itoa(n)
	}
	at := strings.TrimPrefix(strconv.FormatFloat(now.Round, 'f', 3, 64), "0") // the display has four places
	return []string{at, arms}
}

// NotingFigure is a SoundFigure that plays notes on the Keys as it moves,
// while a knob of its own says so.
type NotingFigure interface {
	// NotesStruck are the notes since the last call.
	NotesStruck() []differentialmotion.Strike
}
