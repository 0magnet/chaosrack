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

// FittedFigure is a SoundFigure that is fitted to the picture once and then held
// so (beampath.Fitting).
type FittedFigure interface {
	// Refit has it fitted again.
	Refit()
	// FitTimes is how often it was fitted.
	FitTimes() int
}

// FigureRefit has f fitted to the picture again, if it is a FittedFigure.
func FigureRefit(f SoundFigure) {
	if f, ok := f.(FittedFigure); ok {
		f.Refit()
	}
}

// ReadoutFigure is a SoundFigure of a model with Readouts.
type ReadoutFigure interface {
	// ReadoutTexts are what they say now, in their order.
	ReadoutTexts() []string
}

// FigureReadoutTexts are what f's readouts say now, none for one without any.
func FigureReadoutTexts(f SoundFigure) []string {
	if r, ok := f.(ReadoutFigure); ok {
		return r.ReadoutTexts()
	}
	return nil
}

// soundFigureOf is newFigure for a descriptor.
func soundFigureOf[F SoundFigure](newFigure func() F) func() SoundFigure {
	return func() SoundFigure { return newFigure() }
}

// SoundFigures are the models that are a SoundFigure, in the selector's order.
var SoundFigures = func() (out []string) {
	for _, g := range modelGroups {
		for _, m := range g.Models {
			if m.SoundFigure != nil {
				out = append(out, m.Key)
			}
		}
	}
	return out
}()

// NewSoundFigure is model key at its defaults, or as a renderer's --set has
// it (SetFigureKnob), or nil if it is not one of SoundFigures.
func NewSoundFigure(key string) SoundFigure {
	m := ModelOf(key)
	if m.SoundFigure == nil {
		return nil
	}
	f := m.SoundFigure()
	for _, k := range m.Knobs {
		f.Set(k.ID, float32(m.figureKnob(k.ID)))
	}
	return f
}
